package inmemory

import (
	"context"
	"fmt"
	"sync"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// InMemorySubAccountRepository cài đặt port.SubAccountRepository với kiểm tra version_id
type InMemorySubAccountRepository struct {
	mu       sync.RWMutex
	accounts map[string]*entity.SubAccount
}

func NewInMemorySubAccountRepository() *InMemorySubAccountRepository {
	return &InMemorySubAccountRepository{
		accounts: make(map[string]*entity.SubAccount),
	}
}

var _ port.SubAccountRepository = (*InMemorySubAccountRepository)(nil)

func (r *InMemorySubAccountRepository) Save(ctx context.Context, subAccount *entity.SubAccount) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	copied := *subAccount
	r.accounts[subAccount.SubAccountNo] = &copied
	return nil
}

func (r *InMemorySubAccountRepository) FindBySubAccountNo(ctx context.Context, subAccountNo string) (*entity.SubAccount, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	acc, exists := r.accounts[subAccountNo]
	if !exists {
		return nil, fmt.Errorf("sub-account %s not found", subAccountNo)
	}
	copied := *acc
	return &copied, nil
}

func (r *InMemorySubAccountRepository) UpdateBalanceWithVersion(ctx context.Context, subAccount *entity.SubAccount, expectedVersion int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	current, exists := r.accounts[subAccount.SubAccountNo]
	if !exists {
		return fmt.Errorf("sub-account %s not found", subAccount.SubAccountNo)
	}
	if current.VersionID != expectedVersion {
		return entity.ErrOptimisticLockConflict
	}
	copied := *subAccount
	r.accounts[subAccount.SubAccountNo] = &copied
	return nil
}

// InMemoryCashTransactionRepository cài đặt port.CashTransactionRepository
type InMemoryCashTransactionRepository struct {
	mu           sync.RWMutex
	transactions map[int64]*entity.CashTransaction
}

func NewInMemoryCashTransactionRepository() *InMemoryCashTransactionRepository {
	return &InMemoryCashTransactionRepository{
		transactions: make(map[int64]*entity.CashTransaction),
	}
}

var _ port.CashTransactionRepository = (*InMemoryCashTransactionRepository)(nil)

func (r *InMemoryCashTransactionRepository) Save(ctx context.Context, tx *entity.CashTransaction) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	copied := *tx
	r.transactions[tx.TransID] = &copied
	return nil
}

func (r *InMemoryCashTransactionRepository) FindByID(ctx context.Context, transID int64) (*entity.CashTransaction, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	tx, exists := r.transactions[transID]
	if !exists {
		return nil, fmt.Errorf("transaction %d not found", transID)
	}
	copied := *tx
	return &copied, nil
}

func (r *InMemoryCashTransactionRepository) FindPendingApproval(ctx context.Context, limit int) ([]*entity.CashTransaction, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]*entity.CashTransaction, 0)
	for _, tx := range r.transactions {
		if tx.Status == entity.TransStatusPending || tx.Status == entity.TransStatusPendingApproval {
			copied := *tx
			list = append(list, &copied)
			if limit > 0 && len(list) >= limit {
				break
			}
		}
	}
	return list, nil
}

