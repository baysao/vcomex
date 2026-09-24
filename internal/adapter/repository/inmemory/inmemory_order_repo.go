package inmemory

import (
	"context"
	"sync"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// InMemoryOrderRepository là mock adapter cài đặt port.OrderRepository
type InMemoryOrderRepository struct {
	mu           sync.RWMutex
	ordersByID   map[int64]*entity.Order
	ordersByClID map[string]*entity.Order
}

// NewInMemoryOrderRepository khởi tạo mock repository cho Order
func NewInMemoryOrderRepository() *InMemoryOrderRepository {
	return &InMemoryOrderRepository{
		ordersByID:   make(map[int64]*entity.Order),
		ordersByClID: make(map[string]*entity.Order),
	}
}

var _ port.OrderRepository = (*InMemoryOrderRepository)(nil)

func (r *InMemoryOrderRepository) Save(ctx context.Context, order *entity.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	// Deep copy order to prevent test side effects
	copied := *order
	r.ordersByID[order.OrderID] = &copied
	r.ordersByClID[order.ClientOrderID] = &copied
	return nil
}

func (r *InMemoryOrderRepository) FindByID(ctx context.Context, orderID int64) (*entity.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	ord, exists := r.ordersByID[orderID]
	if !exists {
		return nil, entity.ErrOrderNotFound
	}
	copied := *ord
	return &copied, nil
}

func (r *InMemoryOrderRepository) FindByClientOrderID(ctx context.Context, clientOrderID string) (*entity.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	ord, exists := r.ordersByClID[clientOrderID]
	if !exists {
		return nil, entity.ErrOrderNotFound
	}
	copied := *ord
	return &copied, nil
}

func (r *InMemoryOrderRepository) UpdateStatus(ctx context.Context, orderID int64, status entity.OrderStatus) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	ord, exists := r.ordersByID[orderID]
	if !exists {
		return entity.ErrOrderNotFound
	}
	ord.Status = status
	return nil
}

// GetAll returns all saved orders (useful for test assertions)
func (r *InMemoryOrderRepository) GetAll() []*entity.Order {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]*entity.Order, 0, len(r.ordersByID))
	for _, ord := range r.ordersByID {
		copied := *ord
		list = append(list, &copied)
	}
	return list
}
