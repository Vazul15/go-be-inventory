package availability

import (
	"errors"

	"inventory/internal/connector/db/inventoryRepository"
)

type AvailabilityOrchestrator struct {
	repo inventoryRepository.IAvailabilityRepository
}

var _ IAvailabilityHandler = (*AvailabilityOrchestrator)(nil)

func New(repo inventoryRepository.IAvailabilityRepository) (*AvailabilityOrchestrator, error) {
	if repo == nil {
		return nil, errors.New("availability: repository must not be nil")
	}
	return &AvailabilityOrchestrator{repo: repo}, nil
}

func MustNew(repo inventoryRepository.IAvailabilityRepository) *AvailabilityOrchestrator {
	orchestrator, err := New(repo)
	if err != nil {
		panic(err)
	}
	return orchestrator
}
