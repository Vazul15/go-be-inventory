package inventoryRepository

import (
	"context"

	"github.com/google/uuid"

	"inventory/internal/model/availability"
	"inventory/internal/model/inventory"
)

type IAvailabilityRepository interface {
	GetPackItemCount(context.Context, uuid.UUID) (availability.PackAvailabilityRes, error)
	GetProductAvailability(context.Context, uuid.UUID) (availability.ProductAvailabilityRes, error)
}

type IStockReceiptRepository interface {
	CreateStockReceipt(context.Context, inventory.NewStockReceipt) (inventory.StockReceipt, error)
	GetStockReceipt(context.Context, uuid.UUID) (inventory.StockReceipt, error)
	GetPackProcurementSummary(context.Context, uuid.UUID) ([]inventory.ProcurementCurrencySummary, error)
}

var _ IAvailabilityRepository = (*Repository)(nil)
var _ IStockReceiptRepository = (*Repository)(nil)
