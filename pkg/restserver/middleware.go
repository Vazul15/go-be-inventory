package restserver

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
	"unicode"

	"github.com/Vazul15/go-lib-logger/logctx"

	"github.com/gin-gonic/gin"
)

// WithManagementAccessLogPaths sets the exact registered GET/HEAD routes whose
// successful access records are logged at DEBUG. Include any group prefix.
func WithManagementAccessLogPaths(paths ...string) Option {
	configured := append([]string(nil), paths...)
	return func(options *serverOptions) error {
		routes := make(map[string]struct{}, len(configured))
		for _, route := range configured {
			if !literalHTTPPath(route) {
				return fmt.Errorf("restserver: invalid management access log path %q", route)
			}
			routes[route] = struct{}{}
		}
		options.managementPaths = routes
		return nil
	}
}

func literalHTTPPath(route string) bool {
	return strings.HasPrefix(route, "/") && path.Clean(route) == route &&
		!strings.ContainsAny(route, ":*?#%\\") &&
		!strings.ContainsFunc(route, func(char rune) bool { return unicode.IsSpace(char) || unicode.IsControl(char) }) &&
		(&url.URL{Path: route}).EscapedPath() == route
}

func requestLogging(enabled bool, managementPaths map[string]struct{}) gin.HandlerFunc {
	return func(c *gin.Context) {
		started := time.Now()
		correlationID, valid := logctx.SanitizeHeaderID(c.GetHeader(logctx.CorrelationIDHeaderName))
		if !valid {
			correlationID = logctx.NewID()
		}
		requestID, _ := logctx.SanitizeHeaderID(c.GetHeader(logctx.RequestIDHeaderName))
		route := c.FullPath()
		method := c.Request.Method
		ctx := logctx.WithRequestID(logctx.WithCorrelationID(c.Request.Context(), correlationID), requestID)
		c.Request = c.Request.WithContext(ctx)
		c.Header(logctx.CorrelationIDHeaderName, correlationID)
		c.Next()
		if !enabled {
			return
		}
		status := c.Writer.Status()
		level := slog.LevelInfo
		_, management := managementPaths[route]
		management = management && (method == http.MethodGet || method == http.MethodHead)
		switch {
		case management && status >= 500:
			level = slog.LevelError
		case management && (status < 200 || status >= 300):
			level = slog.LevelWarn
		case management:
			level = slog.LevelDebug
		}
		message := "request completed"
		if ctx.Err() != nil {
			level = max(level, slog.LevelWarn)
			message = "request canceled"
		}
		attrs := append(requestLogFields(method, route), slog.Int("http_status", status), slog.Int64("duration_ms", time.Since(started).Milliseconds()))
		slog.LogAttrs(ctx, level, message, attrs...)
	}
}

func recoverRequest(c *gin.Context, _ any) {
	slog.LogAttrs(c.Request.Context(), slog.LevelError, "HTTP handler panic recovered", requestLogFields(c.Request.Method, c.FullPath())...)
	c.AbortWithStatus(http.StatusInternalServerError)
}

func requestLogFields(method, route string) []slog.Attr {
	attrs := []slog.Attr{slog.String("method", boundedHTTPMethod(method))}
	if route != "" {
		attrs = append(attrs, slog.String("route", route))
	}
	return attrs
}
