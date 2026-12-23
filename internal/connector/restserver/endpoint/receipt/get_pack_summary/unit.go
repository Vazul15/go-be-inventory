package get_pack_summary

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	endpoint "inventory/internal/connector/restserver/endpoint"
	"inventory/internal/logic/stockreceipt"
)

type GetPackSummary struct {
	handler stockreceipt.IPackProcurementReader
}

func New(handler stockreceipt.IPackProcurementReader) (*GetPackSummary, error) {
	if handler == nil {
		return nil, fmt.Errorf("receipt endpoint: handler must not be nil")
	}
	return &GetPackSummary{handler: handler}, nil
}

func MustNew(handler stockreceipt.IPackProcurementReader) *GetPackSummary {
	result, err := New(handler)
	if err != nil {
		panic(err)
	}
	return result
}

func (endpointHandler *GetPackSummary) Endpoint(ctx *gin.Context) {
	packPublicID, err := uuid.Parse(ctx.Param("pack_public_id"))
	if err != nil {
		endpoint.RespondBadRequest(ctx, err)
		return
	}

	summary, err := endpointHandler.handler.GetPackProcurementSummary(ctx.Request.Context(), packPublicID)
	if err != nil {
		endpoint.RespondError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, summary)
}
