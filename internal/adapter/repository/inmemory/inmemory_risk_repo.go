package inmemory

import (
	"context"
	"errors"
	"sync"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

var (
	ErrRiskStatusNotFound = errors.New("account risk status not found")
	ErrViolationNotFound  = errors.New("margin violation not found")
)

type InMemoryRiskRepository struct {
	mu           sync.RWMutex
	accountRisks map[string]*entity.AccountRiskStatus
	violations   map[string]*entity.MarginViolation
	orderCancels map[string]*entity.PendingOrderCancel
	forceCloses  map[string]*entity.PositionForceClose
}

func NewInMemoryRiskRepository() port.RiskRepository {
	return &InMemoryRiskRepository{
		accountRisks: make(map[string]*entity.AccountRiskStatus),
		violations:   make(map[string]*entity.MarginViolation),
		orderCancels: make(map[string]*entity.PendingOrderCancel),
		forceCloses:  make(map[string]*entity.PositionForceClose),
	}
}

func (r *InMemoryRiskRepository) SaveAccountRiskStatus(ctx context.Context, status *entity.AccountRiskStatus) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.accountRisks[status.SubAccountID] = status
	return nil
}

func (r *InMemoryRiskRepository) GetAccountRiskStatus(ctx context.Context, subAccountID string) (*entity.AccountRiskStatus, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if s, ok := r.accountRisks[subAccountID]; ok {
		return s, nil
	}
	return nil, ErrRiskStatusNotFound
}

func (r *InMemoryRiskRepository) ListAccountRiskStatus(ctx context.Context, riskLevel string) ([]*entity.AccountRiskStatus, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]*entity.AccountRiskStatus, 0)
	for _, s := range r.accountRisks {
		if riskLevel == "" || string(s.Status) == riskLevel {
			list = append(list, s)
		}
	}
	return list, nil
}

func (r *InMemoryRiskRepository) CreateMarginViolation(ctx context.Context, violation *entity.MarginViolation) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.violations[violation.ID] = violation
	return nil
}

func (r *InMemoryRiskRepository) GetMarginViolation(ctx context.Context, id string) (*entity.MarginViolation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if v, ok := r.violations[id]; ok {
		return v, nil
	}
	return nil, ErrViolationNotFound
}

func (r *InMemoryRiskRepository) ListMarginViolations(ctx context.Context, vType entity.ViolationType, status string) ([]*entity.MarginViolation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]*entity.MarginViolation, 0)
	for _, v := range r.violations {
		matchesType := vType == "" || v.ViolationType == vType
		matchesStatus := status == "" || string(v.Status) == status
		if matchesType && matchesStatus {
			list = append(list, v)
		}
	}
	return list, nil
}

func (r *InMemoryRiskRepository) UpdateMarginViolation(ctx context.Context, violation *entity.MarginViolation) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.violations[violation.ID]; !ok {
		return ErrViolationNotFound
	}
	r.violations[violation.ID] = violation
	return nil
}

func (r *InMemoryRiskRepository) AddPendingOrderCancel(ctx context.Context, item *entity.PendingOrderCancel) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.orderCancels[item.ID] = item
	return nil
}

func (r *InMemoryRiskRepository) ListPendingOrdersForViolation(ctx context.Context, violationID string) ([]*entity.PendingOrderCancel, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]*entity.PendingOrderCancel, 0)
	for _, o := range r.orderCancels {
		if o.ViolationID == violationID {
			list = append(list, o)
		}
	}
	return list, nil
}

func (r *InMemoryRiskRepository) UpdatePendingOrderCancelStatus(ctx context.Context, id, status string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if o, ok := r.orderCancels[id]; ok {
		o.Status = status
		return nil
	}
	return errors.New("pending order cancel not found")
}

func (r *InMemoryRiskRepository) AddPositionForceClose(ctx context.Context, item *entity.PositionForceClose) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.forceCloses[item.ID] = item
	return nil
}

func (r *InMemoryRiskRepository) ListPositionsForViolation(ctx context.Context, violationID string) ([]*entity.PositionForceClose, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]*entity.PositionForceClose, 0)
	for _, p := range r.forceCloses {
		if p.ViolationID == violationID {
			list = append(list, p)
		}
	}
	return list, nil
}

func (r *InMemoryRiskRepository) UpdatePositionForceCloseStatus(ctx context.Context, id, status string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if p, ok := r.forceCloses[id]; ok {
		p.Status = status
		return nil
	}
	return errors.New("position force close item not found")
}
