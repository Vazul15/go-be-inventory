package resterror

import (
	"fmt"
	"net/http"
)

// Default error codes used by this package's constructors when the caller
// does not need an application-specific code. Use NewError for custom codes.
const (
	CodeUnauthorized = "UNAUTHORIZED"
	CodeAccessDenied = "ACCESS_DENIED"
	CodeInternal     = "INTERNAL_ERROR"
)

// APIError carries the fields connector/restserver.RespondError needs
// to write the HTTP error envelope: the status code, the wire error code,
// and the human-readable message. The optional cause is preserved for
// internal inspection via Unwrap/errors.Is/errors.As but is never exposed in the JSON
// response.
//
// Log only an application-owned Message, never Error when it carries a cause.
type APIError struct {
	Status  int
	Code    string
	Message string
	Cause   error
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap exposes the wrapped cause for errors.Is/errors.As.
func (e *APIError) Unwrap() error {
	return e.Cause
}

// NewError builds an APIError with an application-specific status and code.
func NewError(status int, code, message string, cause error) error {
	return &APIError{Status: status, Code: code, Message: message, Cause: cause}
}

// Unauthorized builds an HTTP 401 error.
func Unauthorized(message string, cause error) error {
	return NewError(http.StatusUnauthorized, CodeUnauthorized, message, cause)
}

// AccessDenied builds an HTTP 403 error.
func AccessDenied(message string, cause error) error {
	return NewError(http.StatusForbidden, CodeAccessDenied, message, cause)
}

// Internal builds an HTTP 500 error for unexpected failures.
func Internal(message string, cause error) error {
	return NewError(http.StatusInternalServerError, CodeInternal, message, cause)
}
