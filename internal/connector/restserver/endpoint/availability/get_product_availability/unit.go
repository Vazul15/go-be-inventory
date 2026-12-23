package get_product_availability

import (
	"fmt"
	ep "inventory/internal/connector/restserver/endpoint"
	"inventory/internal/logic/availability"

	"github.com/Vazul15/go-lib-restserver"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"net/http"
)

type GetProductAvailability struct {
	handler availability.IProductAvailabilityReader
}

var _ restserver.IEndpoint = (*GetProductAvailability)(nil)

func New(ablHandler availability.IProductAvailabilityReader) (*GetProductAvailability, error) {
	if ablHandler == nil {
		return nil, fmt.Errorf("availabilityHandler must not be nil")
	}
	return &GetProductAvailability{handler: ablHandler}, nil
}

func MustNew(ablHandler availability.IProductAvailabilityReader) *GetProductAvailability {
	endpoint, err := New(ablHandler)
	if err != nil {
		panic(err)
	}
	return endpoint
}

func (endpoint *GetProductAvailability) Endpoint(ctx *gin.Context) {
	productPublicIDParam := ctx.Param("product_public_id")

	productPublicID, err := uuid.Parse(productPublicIDParam)
	if err != nil {
		ep.RespondBadRequest(ctx, err)
		return
	}

	availability, err := endpoint.handler.GetProductAvailability(ctx.Request.Context(), productPublicID)
	if err != nil {
		ep.RespondError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, availability)
}
