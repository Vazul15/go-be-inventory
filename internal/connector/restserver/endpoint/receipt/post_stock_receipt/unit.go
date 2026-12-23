package post_stock_receipt

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	endpoint "inventory/internal/connector/restserver/endpoint"
	"inventory/internal/logic/stockreceipt"
	inventorymodel "inventory/internal/model/inventory"
)

type Create struct {
	handler stockreceipt.IStockReceiptCreator
}

func New(handler stockreceipt.IStockReceiptCreator) (*Create, error) {
	if handler == nil {
		return nil, fmt.Errorf("receipt endpoint: handler must not be nil")
	}
	return &Create{handler: handler}, nil
}

func MustNew(handler stockreceipt.IStockReceiptCreator) *Create {
	result, err := New(handler)
	if err != nil {
		panic(err)
	}
	return result
}

func (endpointHandler *Create) Endpoint(ctx *gin.Context) {
	var request inventorymodel.CreateStockReceiptRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		endpoint.RespondBadRequest(ctx, err)
		return
	}

	created, err := endpointHandler.handler.CreateStockReceipt(ctx.Request.Context(), request)
	if err != nil {
		endpoint.RespondError(ctx, err)
		return
	}
	ctx.JSON(http.StatusCreated, created)
}
