package stockreceipt

import (
	"context"
	"database/sql"
	"errors"
	"inventory/internal/model"

	"github.com/google/uuid"

	inventorymodel "inventory/internal/model/inventory"
)

func (orchestrator *StkRcpOrchestrator) CreateStockReceipt(ctx context.Context, request inventorymodel.CreateStockReceiptRequest) (inventorymodel.StockReceipt, error) {
	receipt, err := toNewStockReceipt(request)
	if err != nil {
		return inventorymodel.StockReceipt{}, err
	}

	storedReceipt, err := orchestrator.repo.CreateStockReceipt(ctx, receipt)
	if errors.Is(err, sql.ErrNoRows) {
		return inventorymodel.StockReceipt{}, model.ErrPackNotFound
	}
	return storedReceipt, err
}

func (orchestrator *StkRcpOrchestrator) GetStockReceipt(ctx context.Context, publicID uuid.UUID) (inventorymodel.StockReceipt, error) {
	receipt, err := orchestrator.repo.GetStockReceipt(ctx, publicID)
	if errors.Is(err, sql.ErrNoRows) {
		return inventorymodel.StockReceipt{}, model.ErrReceiptNotFound
	}
	return receipt, err
}

func (orchestrator *StkRcpOrchestrator) GetPackProcurementSummary(ctx context.Context, packPublicID uuid.UUID) (inventorymodel.PackProcurementSummary, error) {
	currencies, err := orchestrator.repo.GetPackProcurementSummary(ctx, packPublicID)
	if err != nil {
		return inventorymodel.PackProcurementSummary{}, err
	}
	for index := range currencies {
		if currencies[index].TotalQuantity > 0 {
			currencies[index].AverageUnitCost = currencies[index].TotalCost / currencies[index].TotalQuantity
		}
	}
	return inventorymodel.PackProcurementSummary{
		PackPublicID: packPublicID,
		Currencies:   currencies,
	}, nil
}
