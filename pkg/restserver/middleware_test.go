package restserver

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/Vazul15/go-lib-logger"
	"github.com/Vazul15/go-lib-logger/logctx"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
)

func TestHTTPObservability(t *testing.T) {
	var logs bytes.Buffer
	previous := slog.Default()
	defer slog.SetDefault(previous)
	for _, scenario := range []struct {
		name, method, route, level string
		status                     int
		enabled, debug, canceled   bool
	}{
		{"normal", "GET", "/work", "INFO", 200, true, false, false},
		{"quiet", "GET", "/ops/probe", "", 200, true, false, false},
		{"debug", "HEAD", "/ops/probe", "DEBUG", 200, true, true, false},
		{"lookalike", "GET", "/ops/probe-extra", "INFO", 200, true, false, false},
		{"failed", "GET", "/ops/fail", "ERROR", 503, true, false, false},
		{"canceled", "GET", "/ops/probe", "WARN", 200, true, false, true},
		{"panic", "GET", "/panic", "INFO", 500, true, false, false},
		{"disabled", "GET", "/panic", "", 500, false, false, false},
		{"invalid-headers", "GET", "/work", "INFO", 200, true, false, false},
		{"absent-headers", "PURGE", "/work", "INFO", 200, true, false, false},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			logs.Reset()
			threshold := slog.LevelInfo
			if scenario.debug {
				threshold = slog.LevelDebug
			}
			logConfig := logger.NewConfig()
			logConfig.LogLevel = threshold
			slog.SetDefault(logger.MustNew(logConfig, logger.WithWriter(&logs)))
			invalid := scenario.name == "invalid-headers" || scenario.name == "absent-headers"
			var attachedCorrelation string
			cfg := NewConfig()
			cfg.AccessLogEnabled = scenario.enabled
			server := MustNew(cfg, WithManagementAccessLogPaths("/ops/probe", "/ops/fail"))
			server.Router().Handle(scenario.method, scenario.route, func(c *gin.Context) {
				ctx := c.Request.Context()
				id, ok := logctx.GetCorrelationID(ctx)
				attachedCorrelation = id
				if !ok || (!invalid && id != "test-correlation") || (invalid && id == "bad id") {
					t.Errorf("unexpected correlation ID %q", id)
				}
				if id, ok := logctx.GetRequestID(ctx); (!invalid && (!ok || id != "test-request")) || (invalid && ok) {
					t.Errorf("unexpected request ID %q", id)
				}
				if scenario.route == "/panic" {
					panic("private-value")
				}
				c.Status(scenario.status)
			})
			request := httptest.NewRequest(scenario.method, scenario.route+"?private-value=secret", nil)
			request.Header.Set("Cookie", "private-value")
			request.Header.Set("X-Correlation-ID", "test-correlation")
			request.Header.Set("X-Request-ID", "test-request")
			if scenario.name == "invalid-headers" {
				request.Header.Set(logctx.CorrelationIDHeaderName, "bad id")
				request.Header.Set(logctx.RequestIDHeaderName, "bad id")
			} else if invalid {
				request.Header.Del(logctx.CorrelationIDHeaderName)
				request.Header.Del(logctx.RequestIDHeaderName)
			}
			if scenario.canceled {
				ctx, cancel := context.WithCancel(request.Context())
				cancel()
				request = request.WithContext(ctx)
			}
			response := httptest.NewRecorder()
			server.Handler().ServeHTTP(response, request)
			output := logs.String()
			if response.Code != scenario.status || attachedCorrelation == "" || response.Header().Get(logctx.CorrelationIDHeaderName) != attachedCorrelation || strings.Contains(output, "private-value") {
				t.Fatalf("unexpected response %d or log %s", response.Code, output)
			}
			if invalid && !regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`).MatchString(attachedCorrelation) {
				t.Errorf("invalid UUID v4 fallback %q", attachedCorrelation)
			}
			count := 0
			for _, record := range strings.Split(output, "\n") {
				if record == "" {
					continue
				}
				var fields map[string]any
				if err := json.Unmarshal([]byte(record), &fields); err != nil {
					t.Fatal(err)
				}
				message, _ := fields["message"].(string)
				if fields["correlationId"] != attachedCorrelation || strings.Count(record, `"correlationId":`) != 1 || fields["correlation_id"] != nil || fields["request_id"] != nil {
					t.Errorf("unexpected correlation fields: %s", record)
				}
				if (!invalid && (fields["requestId"] != "test-request" || strings.Count(record, `"requestId":`) != 1)) || (invalid && fields["requestId"] != nil) {
					t.Errorf("unexpected request ID: %s", record)
				}
				if strings.HasPrefix(message, "request ") {
					count++
					if fields["severity"] != scenario.level || fields["http_status"] != float64(scenario.status) || fields["method"] != boundedHTTPMethod(scenario.method) || fields["route"] != scenario.route {
						t.Errorf("wrong access level: %s", record)
					}
				}
			}
			if (scenario.level == "" && count != 0) || (scenario.level != "" && count != 1) {
				t.Errorf("unexpected access records: %s", output)
			}
			if scenario.route == "/panic" && !strings.Contains(output, "HTTP handler panic recovered") {
				t.Errorf("missing correlated recovery: %s", output)
			}
		})
	}
}

func TestUnmatchedRouteIsOmittedFromLogButNotMetrics(test *testing.T) {
	var logs bytes.Buffer
	previous := slog.Default()
	defer slog.SetDefault(previous)
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
	registry := prometheus.NewRegistry()
	server := MustNew(NewConfig(), WithMetricsRegisterer(registry))
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/private-object-id", nil))
	var record map[string]any
	if err := json.Unmarshal(logs.Bytes(), &record); err != nil || response.Code != 404 || record["http_status"] != float64(404) || strings.Contains(logs.String(), "private-object-id") {
		test.Fatalf("response %d, log %s (%v)", response.Code, &logs, err)
	}
	if _, exists := record["route"]; exists {
		test.Fatalf("unexpected route: %v", record)
	}
	families, err := registry.Gather()
	if err != nil {
		test.Fatal(err)
	}
	for _, family := range families {
		if family.GetName() != "http_server_requests_total" {
			continue
		}
		for _, metric := range family.Metric {
			for _, label := range metric.Label {
				if label.GetName() == "route" && label.GetValue() == "unmatched" {
					return
				}
			}
		}
	}
	test.Fatal("missing unmatched metric")
}

func TestTrustedProxies(t *testing.T) {
	server := MustNew(NewConfig())
	server.Router().GET("/", func(c *gin.Context) { c.String(http.StatusOK, c.ClientIP()) })
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.RemoteAddr = "192.0.2.1:1234"
	request.Header.Set("X-Forwarded-For", "198.51.100.1")
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if got := response.Body.String(); got != "192.0.2.1" {
		t.Errorf("client IP = %q, want peer address", got)
	}
}
