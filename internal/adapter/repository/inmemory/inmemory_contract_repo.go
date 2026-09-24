package inmemory

import (
	"context"
	"fmt"
	"sync"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// InMemoryContractRepository cài đặt port.ContractRepository
type InMemoryContractRepository struct {
	mu        sync.RWMutex
	contracts map[string]*entity.Contract
}

func NewInMemoryContractRepository() *InMemoryContractRepository {
	return &InMemoryContractRepository{
		contracts: make(map[string]*entity.Contract),
	}
}

var _ port.ContractRepository = (*InMemoryContractRepository)(nil)

func (r *InMemoryContractRepository) Save(ctx context.Context, contract *entity.Contract) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	copied := *contract
	r.contracts[contract.ContractCode] = &copied
	return nil
}

func (r *InMemoryContractRepository) FindByCode(ctx context.Context, contractCode string) (*entity.Contract, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, exists := r.contracts[contractCode]
	if !exists {
		return nil, fmt.Errorf("contract %s not found", contractCode)
	}
	copied := *c
	return &copied, nil
}

func (r *InMemoryContractRepository) ListActive(ctx context.Context) ([]*entity.Contract, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]*entity.Contract, 0, len(r.contracts))
	for _, c := range r.contracts {
		if c.Status == "ACTIVE" {
			copied := *c
			list = append(list, &copied)
		}
	}
	return list, nil
}
