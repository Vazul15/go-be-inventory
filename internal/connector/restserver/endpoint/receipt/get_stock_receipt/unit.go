package get_stock_receipt

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	endpoint "inventory/internal/connector/restserver/endpoint"
	"inventory/internal/logic/stockreceipt"
)

type Get struct {
	handler stockreceipt.IStockReceiptReader
}

func New(handler stockreceipt.IStockReceiptReader) (*Get, error) {
	if handler == nil {
		return nil, fmt.Errorf("receipt endpoint: handler must not be nil")
	}
	return &Get{handler: handler}, nil
}

func MustNew(handler stockreceipt.IStockReceiptReader) *Get {
	result, err := New(handler)
	if err != nil {
		panic(err)
	}
	return result
}

func (endpointHandler *Get) Endpoint(ctx *gin.Context) {
	publicID, err := uuid.Parse(ctx.Param("receipt_public_id"))
	if err != nil {
		endpoint.RespondBadRequest(ctx, err)
		return
	}

	storedReceipt, err := endpointHandler.handler.GetStockReceipt(ctx.Request.Context(), publicID)
	if err != nil {
		endpoint.RespondError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, storedReceipt)
}
