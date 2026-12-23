package availability

import (
	"context"
	"database/sql"
	"errors"
	"inventory/internal/model"
	"inventory/internal/model/availability"

	"github.com/google/uuid"
)

func (o *AvailabilityOrchestrator) GetPackAvailability(ctx context.Context, publicID uuid.UUID) (availability.PackAvailabilityRes, error) {
	result, err := o.repo.GetPackItemCount(ctx, publicID)
	if errors.Is(err, sql.ErrNoRows) {
		return result, model.ErrNotFound
	}
	return result, err
}

func (o *AvailabilityOrchestrator) GetProductAvailability(ctx context.Context, publicID uuid.UUID) (availability.ProductAvailabilityRes, error) {
	result, err := o.repo.GetProductAvailability(ctx, publicID)
	if errors.Is(err, sql.ErrNoRows) {
		return result, model.ErrNotFound
	}
	return result, err
}
