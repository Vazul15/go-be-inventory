package resterror

import (
	"errors"
	"strings"
	"testing"
)

func TestErrorConstructors(t *testing.T) {
	cause := errors.New("underlying failure")
	for _, scenario := range []struct {
		err    error
		status int
		code   string
	}{
		{Unauthorized("message", cause), 401, CodeUnauthorized},
		{AccessDenied("message", cause), 403, CodeAccessDenied},
		{Internal("message", cause), 500, CodeInternal},
		{NewError(422, "INVALID_INPUT", "message", cause), 422, "INVALID_INPUT"},
	} {
		var apiError *APIError
		if !errors.As(scenario.err, &apiError) || !errors.Is(scenario.err, cause) ||
			apiError.Status != scenario.status || apiError.Code != scenario.code || apiError.Message != "message" ||
			!strings.Contains(scenario.err.Error(), cause.Error()) {
			t.Errorf("unexpected error: %v", scenario.err)
		}
	}
	if got := Unauthorized("message", nil).Error(); got != "UNAUTHORIZED: message" {
		t.Errorf("error without cause = %q", got)
	}
}
