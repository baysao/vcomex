package inmemory

import (
	"context"
	"sync"

	"fcom-trading-platform/internal/domain/entity"
)

// InMemoryPositionRepository cài đặt in-memory cho PositionRepository
type InMemoryPositionRepository struct {
	mu        sync.RWMutex
	positions map[string][]*entity.Position // key = subAccountNo
}

// NewInMemoryPositionRepository khởi tạo repository
func NewInMemoryPositionRepository() *InMemoryPositionRepository {
	return &InMemoryPositionRepository{
		positions: make(map[string][]*entity.Position),
	}
}

// ListOpenPositions lấy danh sách các vị thế mở của tiểu khoản
func (r *InMemoryPositionRepository) ListOpenPositions(_ context.Context, subAccountNo string) ([]*entity.Position, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var openPositions []*entity.Position
	for _, p := range r.positions[subAccountNo] {
		if p.OpenQuantity > 0 {
			copied := *p
			openPositions = append(openPositions, &copied)
		}
	}
	return openPositions, nil
}

// FindByContract tìm vị thế mở theo hợp đồng
func (r *InMemoryPositionRepository) FindByContract(_ context.Context, subAccountNo, contractCode string) (*entity.Position, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, p := range r.positions[subAccountNo] {
		if p.ContractCode == contractCode {
			return p, nil
		}
	}
	return nil, nil
}

// Save lưu hoặc cập nhật vị thế
func (r *InMemoryPositionRepository) Save(_ context.Context, position *entity.Position) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	list := r.positions[position.SubAccountNo]
	for i, p := range list {
		if p.PositionID == position.PositionID {
			list[i] = position
			return nil
		}
	}
	r.positions[position.SubAccountNo] = append(list, position)
	return nil
}
