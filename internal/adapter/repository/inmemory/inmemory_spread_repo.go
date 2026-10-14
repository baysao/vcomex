package inmemory

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"fcom-trading-platform/internal/domain/entity"
)

// Phase 15 - Spread (EPC-11) in-memory repos (nep inmemory_loan_repo.go).
// Bao dam: UpdateWithVersion khong ghi de khi lech; Save cap trung tu choi.

func spreadLegsKey(a, b string) string { return a + "|" + b }

type InMemorySpreadPairRepository struct {
	mu    sync.RWMutex
	pairs map[string]*entity.SpreadPair
	legs  map[string]string
}

func NewInMemorySpreadPairRepository() *InMemorySpreadPairRepository {
	return &InMemorySpreadPairRepository{pairs: make(map[string]*entity.SpreadPair), legs: make(map[string]string)}
}

func (r *InMemorySpreadPairRepository) GetByID(ctx context.Context, pairID string) (*entity.SpreadPair, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.pairs[pairID]
	if !ok {
		return nil, entity.ErrSpreadPairNotFound
	}
	copied := *p
	return &copied, nil
}

func (r *InMemorySpreadPairRepository) GetByLegs(ctx context.Context, legA, legB string) (*entity.SpreadPair, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	id, ok := r.legs[spreadLegsKey(legA, legB)]
	if !ok {
		return nil, entity.ErrSpreadPairNotFound
	}
	copied := *r.pairs[id]
	return &copied, nil
}

func (r *InMemorySpreadPairRepository) ListActive(ctx context.Context) ([]*entity.SpreadPair, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*entity.SpreadPair, 0)
	for _, p := range r.pairs {
		if p.Status == entity.SpreadPairActive {
			copied := *p
			out = append(out, &copied)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].PairID < out[j].PairID })
	return out, nil
}

func (r *InMemorySpreadPairRepository) Save(ctx context.Context, pair *entity.SpreadPair) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if pair.VersionID <= 0 {
		pair.VersionID = 1
	}
	if pair.CreatedAt.IsZero() {
		pair.CreatedAt = time.Now()
	}
	pair.UpdatedAt = time.Now()
	if err := pair.Validate(); err != nil {
		return err
	}
	if _, dup := r.pairs[pair.PairID]; dup {
		return fmt.Errorf("%w: %s", entity.ErrSpreadPairExists, pair.PairID)
	}
	if _, dup := r.legs[spreadLegsKey(pair.LegAContract, pair.LegBContract)]; dup {
		return fmt.Errorf("%w: %s|%s", entity.ErrSpreadPairExists, pair.LegAContract, pair.LegBContract)
	}
	copied := *pair
	r.pairs[pair.PairID] = &copied
	r.legs[spreadLegsKey(pair.LegAContract, pair.LegBContract)] = pair.PairID
	return nil
}

func (r *InMemorySpreadPairRepository) UpdateWithVersion(ctx context.Context, pair *entity.SpreadPair, expectedVersion int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cur, ok := r.pairs[pair.PairID]
	if !ok {
		return entity.ErrSpreadPairNotFound
	}
	if cur.VersionID != expectedVersion {
		return fmt.Errorf("%w: pair %s expected %d got %d", entity.ErrOptimisticLockConflict, pair.PairID, expectedVersion, cur.VersionID)
	}
	if err := pair.Validate(); err != nil {
		return err
	}
	updated := *pair
	updated.VersionID = cur.VersionID + 1
	updated.UpdatedAt = time.Now()
	r.pairs[pair.PairID] = &updated
	return nil
}

type InMemorySpreadPairApprovalRepository struct {
	mu        sync.RWMutex
	approvals map[string][]*entity.SpreadPairApproval
	nextID    int64
}

func NewInMemorySpreadPairApprovalRepository() *InMemorySpreadPairApprovalRepository {
	return &InMemorySpreadPairApprovalRepository{approvals: make(map[string][]*entity.SpreadPairApproval)}
}

func (r *InMemorySpreadPairApprovalRepository) Save(ctx context.Context, a *entity.SpreadPairApproval) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := a.Validate(); err != nil {
		return err
	}
	r.nextID++
	copied := *a
	copied.ApprovalID = r.nextID
	if copied.DecidedAt.IsZero() {
		copied.DecidedAt = time.Now()
	}
	r.approvals[a.PairID] = append(r.approvals[a.PairID], &copied)
	return nil
}

func (r *InMemorySpreadPairApprovalRepository) ListByPair(ctx context.Context, pairID string) ([]*entity.SpreadPairApproval, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	rows := r.approvals[pairID]
	out := make([]*entity.SpreadPairApproval, 0, len(rows))
	for _, a := range rows {
		copied := *a
		out = append(out, &copied)
	}
	return out, nil
}
