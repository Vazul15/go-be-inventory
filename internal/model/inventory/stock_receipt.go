package inventory

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var ErrLotExpiryConflict = errors.New("lot already exists with a different expiry date")

type CreateStockReceiptRequest struct {
	TotalCost  int64                           `json:"total_cost" binding:"required,gt=0"`
	Currency   string                          `json:"currency" binding:"required,len=3"`
	ReceivedAt *time.Time                      `json:"received_at,omitempty"`
	Items      []CreateStockReceiptItemRequest `json:"items" binding:"required,min=1,dive"`
}

type CreateStockReceiptItemRequest struct {
	LotCode      string    `json:"lot_code" binding:"required"`
	ExpiresOn    string    `json:"expires_on" binding:"required"`
	PackPublicID uuid.UUID `json:"pack_id" binding:"required"`
	Quantity     int64     `json:"quantity" binding:"required,gt=0"`
}

type NewStockReceipt struct {
	PublicID   uuid.UUID
	TotalCost  int64
	Currency   string
	ReceivedAt *time.Time
	Lines      []NewStockReceiptLine
}

type NewStockReceiptLine struct {
	LotCode       string
	ExpiresOn     time.Time
	PackPublicID  uuid.UUID
	Quantity      int64
	AllocatedCost int64
}

type StockReceipt struct {
	PublicID   uuid.UUID          `json:"public_id"`
	TotalCost  int64              `json:"total_cost"`
	Currency   string             `json:"currency"`
	ReceivedAt time.Time          `json:"received_at"`
	CreatedAt  time.Time          `json:"created_at"`
	Lines      []StockReceiptLine `json:"items"`
}

type StockReceiptLine struct {
	LotCode       string    `json:"lot_code"`
	ExpiresOn     string    `json:"expires_on"`
	PackPublicID  uuid.UUID `json:"pack_id"`
	Quantity      int64     `json:"quantity"`
	AllocatedCost int64     `json:"allocated_cost"`
}

type PackProcurementSummary struct {
	PackPublicID uuid.UUID                    `json:"pack_id"`
	Currencies   []ProcurementCurrencySummary `json:"currencies"`
}

type ProcurementCurrencySummary struct {
	Currency        string `json:"currency"`
	ReceiptCount    int64  `json:"receipt_count"`
	TotalQuantity   int64  `json:"total_quantity"`
	TotalCost       int64  `json:"total_cost"`
	AverageUnitCost int64  `json:"average_unit_cost"`
}
