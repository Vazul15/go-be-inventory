package stockreceipt

import (
	"context"

	"github.com/google/uuid"

	inventorymodel "inventory/internal/model/inventory"
)

type IStockReceiptHandler interface {
	IStockReceiptCreator
	IStockReceiptReader
	IPackProcurementReader
}

type IStockReceiptCreator interface {
	CreateStockReceipt(ctx context.Context, request inventorymodel.CreateStockReceiptRequest) (inventorymodel.StockReceipt, error)
}

type IStockReceiptReader interface {
	GetStockReceipt(ctx context.Context, publicID uuid.UUID) (inventorymodel.StockReceipt, error)
}

type IPackProcurementReader interface {
	GetPackProcurementSummary(ctx context.Context, packPublicID uuid.UUID) (inventorymodel.PackProcurementSummary, error)
}
