package inventoryRepository

import (
	"context"
	"time"

	"github.com/google/uuid"

	"inventory/internal/connector/db/sqlc"
	availabilitymodel "inventory/internal/model/availability"
	inventorymodel "inventory/internal/model/inventory"
)

func (repository *Repository) GetPackItemCount(ctx context.Context, packPublicID uuid.UUID) (availabilitymodel.PackAvailabilityRes, error) {
	row, err := repository.queries.GetInventoryByPackPublicID(ctx, packPublicID)
	if err != nil {
		return availabilitymodel.PackAvailabilityRes{}, err
	}
	return availabilitymodel.PackAvailabilityRes{
		PackPublicID: row.ProductPackPublicID.String(),
		Availability: row.Available,
	}, nil
}

func (repository *Repository) GetProductAvailability(ctx context.Context, productPublicID uuid.UUID) (availabilitymodel.ProductAvailabilityRes, error) {
	row, err := repository.queries.GetInventoryByProductPublicID(ctx, productPublicID)
	if err != nil {
		return availabilitymodel.ProductAvailabilityRes{}, err
	}
	return availabilitymodel.ProductAvailabilityRes{
		ProductPublicID: row.ProductPublicID.String(),
		Availability:    row.Available,
	}, nil
}

func (repository *Repository) CreateStockReceipt(ctx context.Context, receipt inventorymodel.NewStockReceipt) (inventorymodel.StockReceipt, error) {
	tx, err := repository.db.BeginTx(ctx, nil)
	if err != nil {
		return inventorymodel.StockReceipt{}, err
	}
	queries := repository.queries.WithTx(tx)

	storedReceipt, err := queries.CreateStockReceipt(ctx, toCreateStockReceiptParams(receipt))
	if err != nil {
		_ = tx.Rollback()
		return inventorymodel.StockReceipt{}, err
	}

	lines := make([]inventorymodel.StockReceiptLine, 0, len(receipt.Lines))
	for _, line := range receipt.Lines {
		packID, err := queries.GetActiveReceiptPack(ctx, line.PackPublicID)
		if err != nil {
			_ = tx.Rollback()
			return inventorymodel.StockReceipt{}, err
		}
		changed, err := queries.RestockInventoryForReceipt(ctx, sqlc.RestockInventoryForReceiptParams{
			Quantity:      line.Quantity,
			ProductPackID: packID,
			LotCode:       line.LotCode,
			ExpiresOn:     line.ExpiresOn,
		})
		if err != nil {
			_ = tx.Rollback()
			return inventorymodel.StockReceipt{}, err
		}
		if changed == 0 {
			_ = tx.Rollback()
			return inventorymodel.StockReceipt{}, inventorymodel.ErrLotExpiryConflict
		}
		if err := queries.CreateStockReceiptLine(ctx, sqlc.CreateStockReceiptLineParams{
			LotCode:        line.LotCode,
			ExpiresOn:      line.ExpiresOn,
			StockReceiptID: storedReceipt.ID,
			ProductPackID:  packID,
			Quantity:       line.Quantity,
			AllocatedCost:  line.AllocatedCost,
		}); err != nil {
			_ = tx.Rollback()
			return inventorymodel.StockReceipt{}, err
		}
		lines = append(lines, inventorymodel.StockReceiptLine{
			PackPublicID:  line.PackPublicID,
			LotCode:       line.LotCode,
			ExpiresOn:     line.ExpiresOn.Format(time.DateOnly),
			Quantity:      line.Quantity,
			AllocatedCost: line.AllocatedCost,
		})
	}

	if err := tx.Commit(); err != nil {
		return inventorymodel.StockReceipt{}, err
	}
	return toStockReceipt(storedReceipt, lines), nil
}

func (repository *Repository) GetStockReceipt(ctx context.Context, publicID uuid.UUID) (inventorymodel.StockReceipt, error) {
	storedReceipt, err := repository.queries.GetStockReceiptByPublicID(ctx, publicID)
	if err != nil {
		return inventorymodel.StockReceipt{}, err
	}
	storedLines, err := repository.queries.ListStockReceiptLines(ctx, storedReceipt.ID)
	if err != nil {
		return inventorymodel.StockReceipt{}, err
	}

	lines := make([]inventorymodel.StockReceiptLine, 0, len(storedLines))
	for _, line := range storedLines {
		lines = append(lines, inventorymodel.StockReceiptLine{
			PackPublicID:  line.ProductPackPublicID,
			LotCode:       line.LotCode,
			ExpiresOn:     line.ExpiresOn.Format(time.DateOnly),
			Quantity:      line.Quantity,
			AllocatedCost: line.AllocatedCost,
		})
	}
	return toStockReceipt(storedReceipt, lines), nil
}

func (repository *Repository) GetPackProcurementSummary(ctx context.Context, packPublicID uuid.UUID) ([]inventorymodel.ProcurementCurrencySummary, error) {
	rows, err := repository.queries.GetPackProcurementSummary(ctx, packPublicID)
	if err != nil {
		return nil, err
	}

	summaries := make([]inventorymodel.ProcurementCurrencySummary, 0, len(rows))
	for _, row := range rows {
		summaries = append(summaries, inventorymodel.ProcurementCurrencySummary{
			Currency:      row.Currency,
			ReceiptCount:  row.ReceiptCount,
			TotalQuantity: row.TotalQuantity,
			TotalCost:     row.TotalCost,
		})
	}
	return summaries, nil
}
