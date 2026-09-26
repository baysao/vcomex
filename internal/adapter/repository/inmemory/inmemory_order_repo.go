package inmemory

import (
	"context"
	"fmt"
	"sync"
	"time"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

type InMemoryOrderRepository struct {
	mu            sync.RWMutex
	orders        map[string]*entity.BrokerOrder
	coreOrders    map[int64]*entity.Order
	modifications map[int64]*entity.OrderModification
	closures      map[int64]*entity.PositionClosure
	matches       map[string]*entity.OrderMatch
	nextModID     int64
	nextClosureID int64
}

func NewInMemoryOrderRepository() *InMemoryOrderRepository {
	return &InMemoryOrderRepository{
		orders:        make(map[string]*entity.BrokerOrder),
		coreOrders:    make(map[int64]*entity.Order),
		modifications: make(map[int64]*entity.OrderModification),
		closures:      make(map[int64]*entity.PositionClosure),
		matches:       make(map[string]*entity.OrderMatch),
		nextModID:     1,
		nextClosureID: 1,
	}
}

func (r *InMemoryOrderRepository) Save(ctx context.Context, order *entity.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	cp := *order
	r.coreOrders[order.OrderID] = &cp
	return nil
}

func (r *InMemoryOrderRepository) FindByID(ctx context.Context, orderID int64) (*entity.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	ord, exists := r.coreOrders[orderID]
	if !exists {
		return nil, entity.ErrOrderNotFound
	}
	cp := *ord
	return &cp, nil
}

func (r *InMemoryOrderRepository) FindByClientOrderID(ctx context.Context, clientOrderID string) (*entity.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, ord := range r.coreOrders {
		if ord.ClientOrderID == clientOrderID {
			cp := *ord
			return &cp, nil
		}
	}
	return nil, entity.ErrOrderNotFound
}

func (r *InMemoryOrderRepository) ListPendingBySubAccount(ctx context.Context, subAccountNo string) ([]*entity.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*entity.Order
	for _, ord := range r.coreOrders {
		if ord.SubAccountNo == subAccountNo && (ord.Status == entity.OrderStatusPendingSend || ord.Status == entity.OrderStatusSent || ord.Status == entity.OrderStatusPartialFilled) {
			cp := *ord
			result = append(result, &cp)
		}
	}
	return result, nil
}

func (r *InMemoryOrderRepository) CreateOrder(ctx context.Context, order *entity.BrokerOrder) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if order.OrderID == "" {
		order.OrderID = fmt.Sprintf("ORD-%d", time.Now().UnixNano())
	}
	if _, exists := r.orders[order.OrderID]; exists {
		return fmt.Errorf("order_id %s already exists", order.OrderID)
	}

	order.VersionID = 1
	order.CreatedAt = time.Now()
	order.UpdatedAt = time.Now()

	// Clone to prevent external mutation
	copyOrder := *order
	r.orders[order.OrderID] = &copyOrder
	return nil
}

func (r *InMemoryOrderRepository) GetOrder(ctx context.Context, orderID string) (*entity.BrokerOrder, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	order, exists := r.orders[orderID]
	if !exists {
		return nil, entity.ErrOrderNotFound
	}
	copyOrder := *order
	return &copyOrder, nil
}

func (r *InMemoryOrderRepository) ListOrders(ctx context.Context, filter port.OrderFilter) ([]*entity.BrokerOrder, int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*entity.BrokerOrder
	for _, o := range r.orders {
		if filter.SubAccountNo != "" && o.SubAccountNo != filter.SubAccountNo {
			continue
		}
		if filter.ContractCode != "" && o.ContractCode != filter.ContractCode {
			continue
		}
		if filter.Status != "" && o.Status != filter.Status {
			continue
		}
		if filter.Side != "" && o.Side != filter.Side {
			continue
		}
		cp := *o
		result = append(result, &cp)
	}

	total := len(result)
	start := filter.Offset
	if start > total {
		return []*entity.BrokerOrder{}, total, nil
	}
	end := total
	if filter.Limit > 0 && start+filter.Limit < total {
		end = start + filter.Limit
	}

	return result[start:end], total, nil
}

func (r *InMemoryOrderRepository) UpdateOrderStatus(ctx context.Context, orderID string, status entity.OrderStatus, checkerID string, reason string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	order, exists := r.orders[orderID]
	if !exists {
		return entity.ErrOrderNotFound
	}

	now := time.Now()
	order.Status = status
	order.UpdatedAt = now
	order.VersionID++

	if checkerID != "" {
		order.CheckerID = &checkerID
	}
	if status == entity.OrderStatusApproved {
		order.ApprovedAt = &now
	}
	if status == entity.OrderStatusRejected {
		order.RejectedAt = &now
		order.RejectReason = reason
	}

	return nil
}

func (r *InMemoryOrderRepository) CreateModification(ctx context.Context, mod *entity.OrderModification) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	mod.ID = r.nextModID
	r.nextModID++
	mod.CreatedAt = time.Now()

	cp := *mod
	r.modifications[mod.ID] = &cp
	return nil
}

func (r *InMemoryOrderRepository) CreatePositionClosure(ctx context.Context, closure *entity.PositionClosure) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	closure.ID = r.nextClosureID
	r.nextClosureID++
	closure.CreatedAt = time.Now()

	cp := *closure
	r.closures[closure.ID] = &cp
	return nil
}

func (r *InMemoryOrderRepository) RecordMatch(ctx context.Context, match *entity.OrderMatch) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	cp := *match
	r.matches[match.MatchID] = &cp
	return nil
}

func (r *InMemoryOrderRepository) ListMatches(ctx context.Context, subAccountNo string, limit int) ([]*entity.OrderMatch, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var list []*entity.OrderMatch
	for _, m := range r.matches {
		if subAccountNo != "" && m.SubAccountNo != subAccountNo {
			continue
		}
		cp := *m
		list = append(list, &cp)
	}

	if limit > 0 && len(list) > limit {
		return list[:limit], nil
	}
	return list, nil
}
