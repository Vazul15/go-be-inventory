package get_pack_availability

import (
	"fmt"
	ep "inventory/internal/connector/restserver/endpoint"
	"inventory/internal/logic/availability"

	"github.com/Vazul15/go-lib-restserver"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"net/http"
)

type GetPackAvailability struct {
	handler availability.IPackAvailabilityReader
}

var _ restserver.IEndpoint = (*GetPackAvailability)(nil)

func New(availabilityHandler availability.IPackAvailabilityReader) (*GetPackAvailability, error) {
	if availabilityHandler == nil {
		return nil, fmt.Errorf("availabilityHandler must not be nil")
	}
	return &GetPackAvailability{handler: availabilityHandler}, nil
}

func MustNew(availabilityHandler availability.IPackAvailabilityReader) *GetPackAvailability {
	endpoint, err := New(availabilityHandler)
	if err != nil {
		panic(err)
	}
	return endpoint
}

func (endpoint *GetPackAvailability) Endpoint(ctx *gin.Context) {
	packPublicIDParam := ctx.Param("pack_public_id")

	packPublicID, err := uuid.Parse(packPublicIDParam)
	if err != nil {
		ep.RespondBadRequest(ctx, err)
		return
	}

	availability, err := endpoint.handler.GetPackAvailability(ctx.Request.Context(), packPublicID)
	if err != nil {
		ep.RespondError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, availability)
}
