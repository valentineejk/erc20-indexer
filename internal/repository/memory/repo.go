package memory

import (
	"context"
	"sync"

	abi "github.com/valentineejk/erc20-indexer"
)

type Repository struct {
	// Define fields here
	mu     *sync.RWMutex
	events []*abi.Erc20Transfer
}

func New() *Repository {
	return &Repository{
		events: make([]*abi.Erc20Transfer, 0),
		mu:     &sync.RWMutex{},
	}
}

func (r *Repository) SaveTransferEvent(event *abi.Erc20Transfer) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.events = append(r.events, event)
	return nil
}

func (r *Repository) LastEvents(ctx context.Context, limit int) ([]*abi.Erc20Transfer, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.events[len(r.events)-limit:], nil
}
