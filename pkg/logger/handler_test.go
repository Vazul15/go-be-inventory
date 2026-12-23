package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/slogtest"
	"time"

	"github.com/Vazul15/go-lib-logger/logctx"
)

func readRecords(t *testing.T, buffer *bytes.Buffer) []map[string]any {
	t.Helper()
	decoder := json.NewDecoder(buffer)
	var result []map[string]any
	for {
		var record map[string]any
		if err := decoder.Decode(&record); err != nil {
			if errors.Is(err, io.EOF) {
				return result
			}
			t.Fatal(err)
		}
		result = append(result, record)
	}
}

func TestSlogHandler(t *testing.T) {
	var buffer bytes.Buffer
	slogtest.Run(t, func(test *testing.T) slog.Handler {
		handler, err := NewHandler(NewConfig(), WithWriter(&buffer))
		if err != nil {
			test.Fatal(err)
		}
		return handler
	}, func(test *testing.T) map[string]any {
		record := readRecords(test, &buffer)[0]
		record[slog.MessageKey] = record[logctx.FieldMessage]
		record[slog.LevelKey] = record[logctx.FieldSeverity]
		// Corporate datetime is required even for zero Record.Time.
		if !strings.HasSuffix(test.Name(), "/zero-time") {
			record[slog.TimeKey] = record[logctx.FieldDateTime]
		}
		return record
	})
}

func TestCorporateRecord(t *testing.T) {
	var buffer bytes.Buffer
	handler, err := NewHandler(NewConfig(), WithWriter(&buffer))
	if err != nil {
		t.Fatal(err)
	}
	stamp := time.Date(2026, 12, 14, 12, 0, 0, 0, time.FixedZone("non-UTC", 3600))
	record := slog.NewRecord(stamp, slog.LevelInfo, "test", 0)
	record.AddAttrs(slog.Int("data", 42), slog.Int("status", 499), logctx.Data("metadata"), logctx.Security())
	if err := handler.Handle(nil, record); err != nil {
		t.Fatal(err)
	}
	before := time.Now().Truncate(time.Millisecond)
	if err := handler.Handle(nil, slog.NewRecord(time.Time{}, slog.LevelInfo, "fallback", 0)); err != nil {
		t.Fatal(err)
	}
	if strings.Count(buffer.String(), `"status":`) != 2 {
		t.Fatalf("duplicate status: %s", &buffer)
	}
	records := readRecords(t, &buffer)
	first := records[0]
	if first["datetime"] != "2026-12-14 11:00:00.000Z" || first["status"] != "INPROGRESS" || first["data"] != float64(42) || first["metaData"] != "metadata" || first["topic"] != "APPLICATION SECURITY" {
		t.Fatalf("unexpected record: %v", first)
	}
	fallback, err := time.Parse(logctx.DateTimeFormat, records[1]["datetime"].(string))
	if err != nil || fallback.Before(before) || fallback.After(time.Now()) {
		t.Fatalf("invalid fallback: %v (%v)", fallback, err)
	}
}

type failingWriter struct{}

func TestConfigAndConstructor(t *testing.T) {
	previous := slog.Default()
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("APP_NAME", "access-test")
	t.Setenv("APP_VERSION_TAG", "test-version")
	cfg, err := LoadConfigFromEnv()
	if err != nil || cfg.LogLevel != slog.LevelInfo || cfg.SourceIP == "" || cfg.AppName != "access-test" || cfg.AppVersionTag != "test-version" {
		t.Fatalf("unexpected defaults: %+v (%v)", cfg, err)
	}
	if _, err := New(cfg, WithWriter(io.Discard)); err != nil || slog.Default() != previous {
		t.Fatalf("constructor changed the default or failed: %v", err)
	}
	var typedNil *bytes.Buffer
	for _, option := range []Option{nil, WithWriter(typedNil), WithLeveler((*slog.LevelVar)(nil)), WithContextExtractor(nil)} {
		if _, err := New(cfg, option); !errors.Is(err, ErrConfiguration) {
			t.Fatalf("got %v", err)
		}
	}
	t.Setenv("LOG_LEVEL", "invalid")
	if _, err := New(EnvConfig()); !errors.Is(err, ErrConfiguration) {
		t.Fatalf("got %v", err)
	}
}

func TestHTTPMiddlewareAccessMatrix(test *testing.T) {
	var output bytes.Buffer
	previous := slog.Default()
	test.Cleanup(func() { slog.SetDefault(previous) })
	slog.SetDefault(MustNew(NewConfig(), WithWriter(&output)))
	for _, scenario := range []struct {
		name, method, path, pattern, level, bounded, route string
		status                                             int
		canceled, disableSkip, disableLog                  bool
	}{
		{name: "skip POST", method: "POST", path: "/health/ready", status: 204},
		{name: "segment lookalike", method: "GET", path: "/healthy", status: 500, level: "INFO", bounded: "GET"},
		{name: "matching 5xx", method: "GET", path: "/metrics", status: 503, level: "ERROR", bounded: "GET"},
		{name: "matching 4xx", method: "GET", path: "/health", status: 404, level: "WARN", bounded: "GET"},
		{name: "canceled success", method: "GET", path: "/health", status: 204, level: "WARN", bounded: "GET", canceled: true},
		{name: "canceled 5xx", method: "GET", path: "/health", status: 503, level: "ERROR", bounded: "GET", canceled: true},
		{name: "pattern", method: "PURGE", path: "/orders/private", pattern: "PURGE example.com/orders/{id}", route: "/orders/{id}", status: 200, level: "INFO", bounded: "OTHER"},
		{name: "skip disabled", method: "GET", path: "/health", status: 200, level: "INFO", bounded: "GET", disableSkip: true},
		{name: "access disabled", method: "GET", path: "/orders", status: 200, disableLog: true},
	} {
		test.Run(scenario.name, func(test *testing.T) {
			output.Reset()
			ctx, cancel := context.WithCancel(test.Context())
			defer cancel()
			if scenario.canceled {
				cancel()
			}
			request := httptest.NewRequestWithContext(ctx, scenario.method, "http://example.com"+scenario.path, nil)
			request.Header.Set(logctx.CorrelationIDHeaderName, "inbound-id")
			request.Header.Set(logctx.RequestIDHeaderName, "request-id")
			response := httptest.NewRecorder()
			var options []MiddlewareOption
			if scenario.disableSkip {
				options = append(options, WithSkipPaths())
			}
			next := http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				if id, _ := logctx.GetRequestID(request.Context()); id != "request-id" {
					test.Errorf("request ID = %q", id)
				}
				writer.WriteHeader(scenario.status)
			})
			var handler http.Handler = next
			if scenario.pattern != "" {
				mux := http.NewServeMux()
				mux.Handle(scenario.pattern, next)
				handler = mux
			}
			HTTPMiddleware(!scenario.disableLog, options...)(handler).ServeHTTP(response, request)
			if response.Code != scenario.status || response.Header().Get(logctx.CorrelationIDHeaderName) != "inbound-id" {
				test.Fatalf("response %d %v", response.Code, response.Header())
			}
			if scenario.level == "" {
				if output.Len() != 0 {
					test.Fatalf("unexpected access event: %s", &output)
				}
				return
			}
			if strings.Count(output.String(), `"correlationId"`) != 1 {
				test.Fatalf("duplicated or missing correlation: %s", &output)
			}
			records := readRecords(test, &output)
			if len(records) != 1 {
				test.Fatalf("records=%v", records)
			}
			record := records[0]
			_, hasRoute := record["route"]
			if record["severity"] != scenario.level || record["method"] != scenario.bounded || record["http_status"] != float64(scenario.status) || hasRoute != (scenario.route != "") || (hasRoute && record["route"] != scenario.route) {
				test.Fatalf("unexpected access event: %v", record)
			}
			if _, ok := record["duration_ms"].(float64); !ok {
				test.Fatalf("non-numeric duration: %v", record)
			}
		})
	}
}

func (failingWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestWriterErrorAndDisabledLevel(t *testing.T) {
	handler, err := NewHandler(NewConfig(), WithWriter(failingWriter{}))
	if err != nil {
		t.Fatal(err)
	}
	if err := handler.Handle(nil, slog.NewRecord(time.Time{}, slog.LevelDebug, "disabled", 0)); err != nil {
		t.Fatal(err)
	}
	if err := handler.Handle(nil, slog.NewRecord(time.Time{}, slog.LevelInfo, "enabled", 0)); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("got %v", err)
	}
}

func TestHTTPMiddlewareCanceled(t *testing.T) {
	var buffer bytes.Buffer
	previous := slog.Default()
	t.Cleanup(func() { slog.SetDefault(previous) })
	slog.SetDefault(MustNew(NewConfig(), WithWriter(&buffer)))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	request := httptest.NewRequestWithContext(ctx, http.MethodGet, "/private-id", nil)
	request.Header.Set(logctx.CorrelationIDHeaderName, "bad id")
	request.Header.Set(logctx.RequestIDHeaderName, "bad id")
	response := httptest.NewRecorder()
	HTTPMiddleware(true)(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if _, ok := logctx.GetRequestID(request.Context()); ok {
			t.Error("invalid request ID survived")
		}
		writer.WriteHeader(http.StatusAccepted)
	})).ServeHTTP(response, request)
	if strings.Contains(buffer.String(), "private-id") {
		t.Fatal("raw path was logged")
	}
	record := readRecords(t, &buffer)[0]
	if record["correlationId"] != response.Header().Get(logctx.CorrelationIDHeaderName) || record["correlationId"] == "" || record["correlationId"] == "bad id" || record["status"] != "INPROGRESS" || record["http_status"] != float64(202) || record["severity"] != "WARN" {
		t.Fatalf("unexpected access record: %v", record)
	}
}
