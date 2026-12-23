package endpoint

import (
	"errors"
	"log/slog"

	"github.com/gin-gonic/gin"

	"github.com/Vazul15/go-lib-restserver"
	"github.com/Vazul15/go-lib-restserver/model/resterror"
	"inventory/internal/model"
	"inventory/internal/model/apierror"
	inventorymodel "inventory/internal/model/inventory"
)

// respondError logs err and writes the corresponding HTTP error response.
func RespondError(c *gin.Context, err error) {
	apiErr := apierror.Classify(ToAPIError(err))
	slog.ErrorContext(c.Request.Context(), "request failed", "code", apiErr.Code, "status", apiErr.Status)
	restserver.RespondError(c, resterror.NewError(apiErr.Status, apiErr.Code, apiErr.Message, err))
}

// respondBadRequest reports a malformed client request (body, query or path) as a 400.
func RespondBadRequest(c *gin.Context, err error) {
	RespondError(c, apierror.Generic(err.Error()))
}

func ToAPIError(err error) error {
	switch {
	case errors.Is(err, inventorymodel.ErrLotExpiryConflict):
		return apierror.Conflict(err.Error())
	case errors.Is(err, model.ErrNotFound):
		return apierror.NotFound(err.Error())
	case errors.Is(err, model.ErrInvalidPack):
		return apierror.Generic(err.Error())
	case errors.Is(err, model.ErrReceiptNotFound), errors.Is(err, model.ErrPackNotFound):
		return apierror.NotFound(err.Error())
	case errors.Is(err, model.ErrInvalidReceipt):
		return apierror.Generic(err.Error())
	default:
		return err
	}
}
