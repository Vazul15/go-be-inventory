package stockreceipt

import (
	"context"
	"errors"
	"inventory/internal/model"
	"testing"

	"github.com/google/uuid"

	inventorymodel "inventory/internal/model/inventory"
)

type repositoryStub struct {
	created inventorymodel.NewStockReceipt
}

func (stub *repositoryStub) CreateStockReceipt(_ context.Context, receipt inventorymodel.NewStockReceipt) (inventorymodel.StockReceipt, error) {
	stub.created = receipt
	return inventorymodel.StockReceipt{PublicID: receipt.PublicID}, nil
}

func (stub *repositoryStub) GetStockReceipt(_ context.Context, publicID uuid.UUID) (inventorymodel.StockReceipt, error) {
	return inventorymodel.StockReceipt{PublicID: publicID}, nil
}

func (stub *repositoryStub) GetPackProcurementSummary(_ context.Context, _ uuid.UUID) ([]inventorymodel.ProcurementCurrencySummary, error) {
	return []inventorymodel.ProcurementCurrencySummary{{
		Currency:      "HUF",
		ReceiptCount:  2,
		TotalQuantity: 6,
		TotalCost:     30001,
	}}, nil
}

func TestCreateStockReceiptAllocatesTotalCost(t *testing.T) {
	stub := &repositoryStub{}
	orchestrator := MustNew(stub)
	firstPackID := uuid.New()

	_, err := orchestrator.CreateStockReceipt(context.Background(), inventorymodel.CreateStockReceiptRequest{
		TotalCost: 30001,
		Currency:  " huf ",
		Items: []inventorymodel.CreateStockReceiptItemRequest{
			{PackPublicID: firstPackID, LotCode: "A", ExpiresOn: "2030-01-01", Quantity: 1},
			{PackPublicID: firstPackID, LotCode: "B", ExpiresOn: "2031-02-01", Quantity: 2},
		},
	})
	if err != nil {
		t.Fatalf("CreateStockReceipt() error = %v", err)
	}

	if stub.created.Currency != "HUF" || len(stub.created.Lines) != 2 {
		t.Fatalf("created receipt = %#v", stub.created)
	}
	if stub.created.Lines[0].AllocatedCost != 10001 || stub.created.Lines[1].AllocatedCost != 20000 {
		t.Fatalf("allocated costs = %d, %d", stub.created.Lines[0].AllocatedCost, stub.created.Lines[1].AllocatedCost)
	}
}

func TestCreateStockReceiptRejectsDuplicatePackLot(t *testing.T) {
	orchestrator := MustNew(&repositoryStub{})
	packID := uuid.New()

	_, err := orchestrator.CreateStockReceipt(context.Background(), inventorymodel.CreateStockReceiptRequest{
		TotalCost: 1000,
		Currency:  "HUF",
		Items: []inventorymodel.CreateStockReceiptItemRequest{
			{PackPublicID: packID, LotCode: "A", ExpiresOn: "2030-01-01", Quantity: 1},
			{PackPublicID: packID, LotCode: " A ", ExpiresOn: "2030-01-01", Quantity: 1},
		},
	})
	if !errors.Is(err, model.ErrInvalidReceipt) {
		t.Fatalf("error = %v, want model.ErrInvalidReceipt", err)
	}
}

func TestGetPackProcurementSummaryCalculatesAverage(t *testing.T) {
	orchestrator := MustNew(&repositoryStub{})
	summary, err := orchestrator.GetPackProcurementSummary(context.Background(), uuid.New())
	if err != nil {
		t.Fatalf("GetPackProcurementSummary() error = %v", err)
	}
	if len(summary.Currencies) != 1 || summary.Currencies[0].AverageUnitCost != 5000 {
		t.Fatalf("summary = %#v", summary)
	}
}
