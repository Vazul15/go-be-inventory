package restserver

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Vazul15/go-lib-restserver/model/resterror"
)

// RespondError writes the standard resterror.ErrorResponse envelope for err and
// aborts the Gin handler chain. If err (or something it wraps) is a
// *resterror.APIError, its Status/Code/Message are used verbatim; otherwise the
// response falls back to HTTP 500 with resterror.CodeInternal. Pass only
// errors with messages that are safe to expose to clients. Map direct or
// wrapped dependency errors to application-owned messages before calling.
func RespondError(c *gin.Context, err error) {
	status := http.StatusInternalServerError
	code := resterror.CodeInternal
	var message string

	var apiErr *resterror.APIError
	switch {
	case err == nil:
		message = "unknown error"
	case errors.As(err, &apiErr):
		if apiErr == nil {
			message = "unknown error"
		} else {
			status = apiErr.Status
			code = apiErr.Code
			message = apiErr.Message
		}
	default:
		message = err.Error()
	}

	c.AbortWithStatusJSON(status, newErrorResponse(code, message))
}

// newErrorResponse builds an envelope with one message and no data.
func newErrorResponse(code, message string) resterror.ErrorResponse {
	return resterror.ErrorResponse{
		Errors: []resterror.ErrorMessage{
			{
				Code:   code,
				Params: map[string]string{"message": message},
			},
		},
		Data: nil,
	}
}
