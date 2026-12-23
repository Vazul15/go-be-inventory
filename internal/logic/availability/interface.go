package availability

import (
	"context"
	"github.com/google/uuid"
	"inventory/internal/model/availability"
)

type IAvailabilityHandler interface {
	IPackAvailabilityReader
	IProductAvailabilityReader
}

type IPackAvailabilityReader interface {
	GetPackAvailability(ctx context.Context, packPublicID uuid.UUID) (packRes availability.PackAvailabilityRes, err error)
}

type IProductAvailabilityReader interface {
	GetProductAvailability(ctx context.Context, productPublicID uuid.UUID) (productRes availability.ProductAvailabilityRes, err error)
}
