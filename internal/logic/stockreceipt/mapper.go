package stockreceipt

import (
	"fmt"
	"inventory/internal/model"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	inventorymodel "inventory/internal/model/inventory"
)

func toNewStockReceipt(request inventorymodel.CreateStockReceiptRequest) (inventorymodel.NewStockReceipt, error) {
	currency := strings.ToUpper(strings.TrimSpace(request.Currency))
	switch {
	case request.TotalCost <= 0:
		return inventorymodel.NewStockReceipt{}, fmt.Errorf("%w: total cost must be greater than zero", model.ErrInvalidReceipt)
	case !isCurrencyCode(currency):
		return inventorymodel.NewStockReceipt{}, fmt.Errorf("%w: currency must be a three-letter code", model.ErrInvalidReceipt)
	case len(request.Items) == 0:
		return inventorymodel.NewStockReceipt{}, fmt.Errorf("%w: at least one item is required", model.ErrInvalidReceipt)
	}

	type lotKey struct {
		pack uuid.UUID
		code string
	}
	seenLots := make(map[lotKey]struct{}, len(request.Items))
	lines := make([]inventorymodel.NewStockReceiptLine, 0, len(request.Items))
	var totalQuantity int64
	for index, item := range request.Items {
		switch {
		case item.PackPublicID == uuid.Nil:
			return inventorymodel.NewStockReceipt{}, fmt.Errorf("%w: item %d pack id is required", model.ErrInvalidReceipt, index)
		case item.Quantity <= 0:
			return inventorymodel.NewStockReceipt{}, fmt.Errorf("%w: item %d quantity must be greater than zero", model.ErrInvalidReceipt, index)
		}
		key := lotKey{item.PackPublicID, strings.TrimSpace(item.LotCode)}
		expiry, err := time.Parse(time.DateOnly, item.ExpiresOn)
		if key.code == "" || utf8.RuneCountInString(key.code) > 100 || strings.ContainsRune(key.code, 0) || err != nil || expiry.Year() < 1 {
			return inventorymodel.NewStockReceipt{}, fmt.Errorf("%w: invalid lot code or expiry on item %d", model.ErrInvalidReceipt, index)
		}
		if _, exists := seenLots[key]; exists {
			return inventorymodel.NewStockReceipt{}, fmt.Errorf("%w: duplicate pack and lot on item %d", model.ErrInvalidReceipt, index)
		}
		seenLots[key] = struct{}{}
		lines = append(lines, inventorymodel.NewStockReceiptLine{PackPublicID: key.pack, LotCode: key.code, ExpiresOn: expiry, Quantity: item.Quantity})
		if item.Quantity > int64(^uint64(0)>>1)-totalQuantity {
			return inventorymodel.NewStockReceipt{}, fmt.Errorf("%w: total quantity is too large", model.ErrInvalidReceipt)
		}
		totalQuantity += item.Quantity
	}

	unitCost := request.TotalCost / totalQuantity
	remainder := request.TotalCost % totalQuantity
	for index := range lines {
		extraCost := min(remainder, lines[index].Quantity)
		lines[index].AllocatedCost = unitCost*lines[index].Quantity + extraCost
		remainder -= extraCost
	}

	return inventorymodel.NewStockReceipt{
		PublicID:   uuid.New(),
		TotalCost:  request.TotalCost,
		Currency:   currency,
		ReceivedAt: request.ReceivedAt,
		Lines:      lines,
	}, nil
}

func isCurrencyCode(value string) bool {
	if len(value) != 3 {
		return false
	}
	for _, character := range []byte(value) {
		if character < 'A' || character > 'Z' {
			return false
		}
	}
	return true
}
