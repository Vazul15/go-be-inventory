package stockreceipt

import (
	"fmt"

	"inventory/internal/connector/db/inventoryRepository"
)

type StkRcpOrchestrator struct {
	repo inventoryRepository.IStockReceiptRepository
}

var _ IStockReceiptHandler = (*StkRcpOrchestrator)(nil)

func New(repo inventoryRepository.IStockReceiptRepository) (*StkRcpOrchestrator, error) {
	if repo == nil {
		return nil, fmt.Errorf("stock receipt: repository must not be nil")
	}
	return &StkRcpOrchestrator{repo: repo}, nil
}

func MustNew(repo inventoryRepository.IStockReceiptRepository) *StkRcpOrchestrator {
	orchestrator, err := New(repo)
	if err != nil {
		panic(err)
	}
	return orchestrator
}
