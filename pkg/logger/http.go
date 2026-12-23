package logger

import (
	"context"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/Vazul15/go-lib-logger/logctx"
)

// MiddlewareOption configures HTTPMiddleware.
type MiddlewareOption func(*[]string)

// WithSkipPaths replaces the default segment-boundary prefixes for suppressing
// successful, uncanceled requests. With no prefixes, no access events are skipped.
func WithSkipPaths(prefixes ...string) MiddlewareOption {
	paths := slices.Clone(prefixes)
	return func(target *[]string) { *target = paths }
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (writer *statusWriter) Unwrap() http.ResponseWriter { return writer.ResponseWriter }

func (writer *statusWriter) WriteHeader(code int) {
	if writer.status == 0 && (code >= 200 || code == http.StatusSwitchingProtocols) {
		writer.status = code
	}
	writer.ResponseWriter.WriteHeader(code)
}

func (writer *statusWriter) Write(data []byte) (int, error) {
	if writer.status == 0 {
		writer.status = http.StatusOK
	}
	return writer.ResponseWriter.Write(data)
}

func (writer *statusWriter) FlushError() error {
	if writer.status == 0 {
		writer.status = http.StatusOK
	}
	return http.NewResponseController(writer.ResponseWriter).Flush()
}

// HTTPMiddleware propagates request metadata and optionally logs completed
// requests through slog.Default. Correlation IDs are echoed even without logging.
// The default skip prefixes are /health, /metrics, and /actuator.
func HTTPMiddleware(accessLogEnabled bool, opts ...MiddlewareOption) func(http.Handler) http.Handler {
	paths := []string{"/health", "/metrics", "/actuator"}
	for _, option := range opts {
		if option != nil {
			option(&paths)
		}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			serveHTTP(writer, request, next, accessLogEnabled, paths)
		})
	}
}

func serveHTTP(writer http.ResponseWriter, request *http.Request, next http.Handler, accessLogEnabled bool, skipPaths []string) {
	started := time.Now()
	correlation, valid := logctx.SanitizeHeaderID(request.Header.Get(logctx.CorrelationIDHeaderName))
	if !valid {
		correlation = logctx.NewID()
	}
	requestID, _ := logctx.SanitizeHeaderID(request.Header.Get(logctx.RequestIDHeaderName))
	ctx := logctx.WithRequestID(logctx.WithCorrelationID(request.Context(), correlation), requestID)
	writer.Header().Set(logctx.CorrelationIDHeaderName, correlation)
	request = request.WithContext(ctx)
	if !accessLogEnabled {
		next.ServeHTTP(writer, request)
		return
	}
	wrapped := &statusWriter{ResponseWriter: writer}
	next.ServeHTTP(wrapped, request)
	status := wrapped.status
	if status == 0 {
		status = http.StatusOK
	}
	logAccess(ctx, request, started, status, skipPaths)
}

func logAccess(ctx context.Context, request *http.Request, started time.Time, status int, skipPaths []string) {
	level, message, shouldLog := accessLogDecision(ctx, request.URL.Path, status, skipPaths)
	if !shouldLog {
		return
	}
	attrs := []slog.Attr{
		slog.String("method", boundedMethod(request.Method)),
		slog.Int("http_status", status),
		slog.Int64("duration_ms", time.Since(started).Milliseconds()),
	}
	if _, route, found := strings.Cut(request.Pattern, "/"); found {
		attrs = append(attrs, slog.String("route", "/"+route))
	}
	slog.LogAttrs(ctx, level, message, attrs...)
}

func accessLogDecision(ctx context.Context, path string, status int, skipPaths []string) (slog.Level, string, bool) {
	level, message := slog.LevelInfo, "request completed"
	if skipsPath(path, skipPaths) {
		switch {
		case status >= 500:
			level = slog.LevelError
		case status < 200 || status >= 300:
			level = slog.LevelWarn
		case ctx.Err() == nil:
			return 0, "", false
		}
	}
	if ctx.Err() != nil {
		level, message = max(level, slog.LevelWarn), "request canceled"
	}
	return level, message, true
}

func boundedMethod(method string) string {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodConnect, http.MethodOptions, http.MethodTrace:
		return method
	default:
		return "OTHER"
	}
}

func skipsPath(path string, prefixes []string) bool {
	for _, prefix := range prefixes {
		prefix = strings.TrimSpace(prefix)
		if prefix == "/" {
			return true
		}
		prefix = strings.TrimRight(prefix, "/")
		if prefix != "" && (path == prefix || strings.HasPrefix(path, prefix+"/")) {
			return true
		}
	}
	return false
}
