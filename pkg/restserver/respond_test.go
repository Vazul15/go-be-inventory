package restserver_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Vazul15/go-lib-restserver"
	"github.com/Vazul15/go-lib-restserver/model/resterror"
)

func TestOwnedRESTDiagnosticMatrix(test *testing.T) {
	const marker = "rest-dependency-canary"
	const approved = "  lookup temporarily unavailable  "
	cause := &net.DNSError{Err: marker}
	for _, scenario := range []struct {
		name, message, code string
		input               error
		status              int
	}{
		{"plain", approved, resterror.CodeInternal, errors.New(approved), http.StatusInternalServerError},
		{"api", approved, "LOOKUP_UNAVAILABLE", resterror.NewError(http.StatusServiceUnavailable, "LOOKUP_UNAVAILABLE", approved, cause), http.StatusServiceUnavailable},
		{"raw", "lookup failed", resterror.CodeInternal, cause, http.StatusInternalServerError},
		{"wrapped", "lookup failed", resterror.CodeInternal, fmt.Errorf("lookup: %w", cause), http.StatusInternalServerError},
	} {
		test.Run(scenario.name, func(test *testing.T) {
			var logs bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&logs, nil))
			config := restserver.NewConfig()
			config.AccessLogEnabled = false
			server := restserver.MustNew(config)
			server.Router().GET("/", func(ctx *gin.Context) {
				mapped := scenario.input
				var apiError *resterror.APIError
				var dependency *net.DNSError
				message := approved
				switch {
				case errors.As(mapped, &apiError):
					message = apiError.Message
				case errors.As(mapped, &dependency):
					message = "lookup failed"
					mapped = resterror.Internal(message, mapped)
				}
				if scenario.name != "plain" && (!errors.Is(mapped, cause) || !errors.As(mapped, &dependency) || dependency != cause) {
					test.Error("error mapping lost the dependency cause")
				}
				logger.ErrorContext(ctx.Request.Context(), message, "operation", "lookup")
				restserver.RespondError(ctx, mapped)
			})
			response := httptest.NewRecorder()
			server.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))
			if response.Code != scenario.status || strings.Contains(logs.String()+response.Body.String(), marker) {
				test.Fatalf("status=%d body=%s logs=%s", response.Code, response.Body, &logs)
			}
			var event map[string]any
			if err := json.Unmarshal(logs.Bytes(), &event); err != nil || event["msg"] != scenario.message || event["level"] != "ERROR" || event["operation"] != "lookup" {
				test.Fatalf("expected one owned log event: %s (%v)", &logs, err)
			}
			var envelope resterror.ErrorResponse
			if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil || envelope.Data != nil || len(envelope.Errors) != 1 || envelope.Errors[0].Code != scenario.code || envelope.Errors[0].Params["message"] != scenario.message {
				test.Fatalf("unexpected error envelope %s (%v)", response.Body, err)
			}
		})
	}
}

func TestRespondError_Envelope(t *testing.T) {
	cause := errors.New("boom")

	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
		wantMsg    string
	}{
		{
			name:       "typed nil API error falls back to internal",
			err:        (*resterror.APIError)(nil),
			wantStatus: http.StatusInternalServerError,
			wantCode:   resterror.CodeInternal,
			wantMsg:    "unknown error",
		},
		{
			name:       "unauthorized",
			err:        resterror.Unauthorized("missing authorization header", cause),
			wantStatus: http.StatusUnauthorized,
			wantCode:   resterror.CodeUnauthorized,
			wantMsg:    "missing authorization header",
		},
		{
			name:       "access denied",
			err:        resterror.AccessDenied("Access denied: missing permission 'x'", nil),
			wantStatus: http.StatusForbidden,
			wantCode:   resterror.CodeAccessDenied,
			wantMsg:    "Access denied: missing permission 'x'",
		},
		{
			name:       "internal",
			err:        resterror.Internal("user lookup failed", cause),
			wantStatus: http.StatusInternalServerError,
			wantCode:   resterror.CodeInternal,
			wantMsg:    "user lookup failed",
		},
		{
			name:       "application-specific code",
			err:        resterror.NewError(http.StatusForbidden, "ACTION_FORBIDDEN", "forbidden", nil),
			wantStatus: http.StatusForbidden,
			wantCode:   "ACTION_FORBIDDEN",
			wantMsg:    "forbidden",
		},
		{
			name:       "plain error falls back to internal",
			err:        errors.New("unexpected"),
			wantStatus: http.StatusInternalServerError,
			wantCode:   resterror.CodeInternal,
			wantMsg:    "unexpected",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := restserver.NewConfig()
			cfg.AccessLogEnabled = false
			server := restserver.MustNew(cfg)
			server.Router().GET("/", func(ctx *gin.Context) {
				restserver.RespondError(ctx, tt.err)
			})
			w := httptest.NewRecorder()
			server.Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))

			if w.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", w.Code, tt.wantStatus)
			}

			var got resterror.ErrorResponse
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatalf("unmarshal response: %v", err)
			}

			if got.Data != nil {
				t.Fatalf("data = %v, want nil", got.Data)
			}
			if len(got.Errors) != 1 {
				t.Fatalf("errors length = %d, want 1", len(got.Errors))
			}
			if got.Errors[0].Code != tt.wantCode {
				t.Fatalf("code = %q, want %q", got.Errors[0].Code, tt.wantCode)
			}
			if got.Errors[0].Params["message"] != tt.wantMsg {
				t.Fatalf("message = %q, want %q", got.Errors[0].Params["message"], tt.wantMsg)
			}

			// Assert the raw JSON shape/field names/nesting exactly, not just
			// the decoded struct (guards against silent field renames).
			var raw map[string]any
			if err := json.Unmarshal(w.Body.Bytes(), &raw); err != nil {
				t.Fatalf("unmarshal raw response: %v", err)
			}
			if _, ok := raw["errors"]; !ok {
				t.Fatalf("raw response missing %q key: %v", "errors", raw)
			}
			dataVal, ok := raw["data"]
			if !ok {
				t.Fatalf("raw response missing %q key: %v", "data", raw)
			}
			if dataVal != nil {
				t.Fatalf("raw data = %v, want nil", dataVal)
			}
			errList, ok := raw["errors"].([]any)
			if !ok || len(errList) != 1 {
				t.Fatalf("raw errors = %v, want single-element array", raw["errors"])
			}
			errObj, ok := errList[0].(map[string]any)
			if !ok {
				t.Fatalf("raw errors[0] is not an object: %v", errList[0])
			}
			if _, ok := errObj["code"]; !ok {
				t.Fatalf("raw errors[0] missing %q key: %v", "code", errObj)
			}
			params, ok := errObj["params"].(map[string]any)
			if !ok {
				t.Fatalf("raw errors[0].params is not an object: %v", errObj["params"])
			}
			if _, ok := params["message"]; !ok {
				t.Fatalf("raw errors[0].params missing %q key: %v", "message", params)
			}
		})
	}
}
