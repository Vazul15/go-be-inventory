package inventoryRepository

import (
	"database/sql"
	"time"

	"inventory/internal/connector/db/sqlc"
	inventorymodel "inventory/internal/model/inventory"
)

func toCreateStockReceiptParams(receipt inventorymodel.NewStockReceipt) sqlc.CreateStockReceiptParams {
	return sqlc.CreateStockReceiptParams{
		PublicID:   receipt.PublicID,
		TotalCost:  receipt.TotalCost,
		Currency:   receipt.Currency,
		ReceivedAt: sql.NullTime{Time: nullableTime(receipt.ReceivedAt), Valid: receipt.ReceivedAt != nil},
	}
}

func toStockReceipt(receipt sqlc.StockReceipt, lines []inventorymodel.StockReceiptLine) inventorymodel.StockReceipt {
	return inventorymodel.StockReceipt{
		PublicID:   receipt.PublicID,
		TotalCost:  receipt.TotalCost,
		Currency:   receipt.Currency,
		ReceivedAt: receipt.ReceivedAt,
		CreatedAt:  receipt.CreatedAt,
		Lines:      lines,
	}
}

func nullableTime(value *time.Time) time.Time {
	if value == nil {
		return time.Time{}
	}
	return *value
}
