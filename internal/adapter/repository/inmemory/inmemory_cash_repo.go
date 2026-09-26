package inmemory

import (
	"context"
	"fmt"
	"sync"
	"time"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

type InMemoryCashRepository struct {
	mu           sync.RWMutex
	transactions map[int64]*entity.CashTransaction
	balances     map[string]*entity.CashBalance          // Key: SubAccountNo
	costBases    map[string]*entity.PositionCostBasis    // Key: SubAccountNo + ":" + ContractCode
	nextTransID  int64
	nextCostID   int64
}

func NewInMemoryCashRepository() *InMemoryCashRepository {
	return &InMemoryCashRepository{
		transactions: make(map[int64]*entity.CashTransaction),
		balances:     make(map[string]*entity.CashBalance),
		costBases:    make(map[string]*entity.PositionCostBasis),
		nextTransID:  1,
		nextCostID:   1,
	}
}

func (r *InMemoryCashRepository) CreateTransaction(ctx context.Context, tx *entity.CashTransaction) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if tx.TransID == 0 {
		tx.TransID = r.nextTransID
		r.nextTransID++
	}
	if tx.CreatedAt.IsZero() {
		tx.CreatedAt = time.Now()
	}

	copied := *tx
	r.transactions[tx.TransID] = &copied
	return nil
}

func (r *InMemoryCashRepository) GetTransaction(ctx context.Context, transID int64) (*entity.CashTransaction, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tx, exists := r.transactions[transID]
	if !exists {
		return nil, entity.ErrTransactionNotFound
	}
	copied := *tx
	return &copied, nil
}

func (r *InMemoryCashRepository) ListTransactions(ctx context.Context, filter port.CashFilter) ([]*entity.CashTransaction, int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*entity.CashTransaction
	for _, tx := range r.transactions {
		if filter.SubAccountNo != "" && tx.SubAccountNo != filter.SubAccountNo {
			continue
		}
		if filter.TransCode != "" && tx.TransCode != filter.TransCode {
			continue
		}
		if filter.Status != "" && tx.Status != filter.Status {
			continue
		}
		copied := *tx
		result = append(result, &copied)
	}

	total := len(result)

	// Simple pagination
	if filter.Offset >= total {
		return []*entity.CashTransaction{}, total, nil
	}
	end := filter.Offset + filter.Limit
	if filter.Limit <= 0 || end > total {
		end = total
	}

	return result[filter.Offset:end], total, nil
}

func (r *InMemoryCashRepository) UpdateTransactionStatus(ctx context.Context, transID int64, status entity.TransStatus, checkerID string, rejectReason string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	tx, exists := r.transactions[transID]
	if !exists {
		return entity.ErrTransactionNotFound
	}

	now := time.Now()
	tx.Status = status
	tx.CheckerID = &checkerID
	if status == entity.TransStatusApproved || status == entity.TransStatusCompleted {
		tx.ApprovedAt = &now
	}
	if status == entity.TransStatusRejected {
		tx.RejectedAt = &now
		tx.RejectReason = rejectReason
	}
	return nil
}

func (r *InMemoryCashRepository) GetBalance(ctx context.Context, subAccountNo string) (*entity.CashBalance, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	bal, exists := r.balances[subAccountNo]
	if !exists {
		// Return zero default balance
		return &entity.CashBalance{
			SubAccountNo: subAccountNo,
			VersionID:    1,
		}, nil
	}
	copied := *bal
	return &copied, nil
}

func (r *InMemoryCashRepository) UpdateBalance(ctx context.Context, balance *entity.CashBalance) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	existing, exists := r.balances[balance.SubAccountNo]
	if exists {
		// Optimistic locking check
		if existing.VersionID != balance.VersionID {
			return fmt.Errorf("%w: expected version %d, got %d", entity.ErrOptimisticLocking, existing.VersionID, balance.VersionID)
		}
	}

	balance.VersionID++
	balance.UpdatedAt = time.Now()
	balance.CalculateUsableBalances()

	copied := *balance
	r.balances[balance.SubAccountNo] = &copied
	return nil
}

func (r *InMemoryCashRepository) GetPositionCostBasis(ctx context.Context, subAccountNo string, contractCode string) (*entity.PositionCostBasis, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	key := subAccountNo + ":" + contractCode
	pc, exists := r.costBases[key]
	if !exists {
		return &entity.PositionCostBasis{
			SubAccountNo: subAccountNo,
			ContractCode: contractCode,
			VersionID:    1,
		}, nil
	}
	copied := *pc
	return &copied, nil
}

func (r *InMemoryCashRepository) UpdatePositionCostBasis(ctx context.Context, cost *entity.PositionCostBasis) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	key := cost.SubAccountNo + ":" + cost.ContractCode
	existing, exists := r.costBases[key]
	if exists {
		if existing.VersionID != cost.VersionID {
			return fmt.Errorf("%w: expected version %d, got %d", entity.ErrOptimisticLocking, existing.VersionID, cost.VersionID)
		}
	}

	if cost.CostBasisID == 0 {
		cost.CostBasisID = r.nextCostID
		r.nextCostID++
	}
	cost.VersionID++
	cost.UpdatedAt = time.Now()

	copied := *cost
	r.costBases[key] = &copied
	return nil
}
