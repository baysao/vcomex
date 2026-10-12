package sact

import (
	"context"
	"sync"

	"fcom-trading-platform/internal/domain/port"
)

// idemRecord là kết quả đã chốt của một code (thành công hoặc reject xác định).
type idemRecord struct {
	orderID   string
	status    string
	price     string
	ec        int
	em        string
	confirmed bool
}

// InMemoryIdempotencyStore giữ intent SACT trong RAM (16-01 AC-3). Cùng
// process chặn double-submit; cross-process thuộc reconcile 16-03.
type InMemoryIdempotencyStore struct {
	mu      sync.Mutex
	records map[string]*idemRecord
}

// NewInMemoryIdempotencyStore khởi tạo store rỗng.
func NewInMemoryIdempotencyStore() *InMemoryIdempotencyStore {
	return &InMemoryIdempotencyStore{records: make(map[string]*idemRecord)}
}

func (s *InMemoryIdempotencyStore) Reserve(ctx context.Context, code string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.records[code]; ok {
		return false, nil
	}
	s.records[code] = &idemRecord{}
	return true, nil
}

func (s *InMemoryIdempotencyStore) Confirm(ctx context.Context, code, orderID, status, price string, ec int, em string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.records[code]
	if !ok {
		r = &idemRecord{}
		s.records[code] = r
	}
	r.orderID = orderID
	r.status = status
	r.price = price
	r.ec = ec
	r.em = em
	r.confirmed = true
	return nil
}

func (s *InMemoryIdempotencyStore) Lookup(ctx context.Context, code string) (string, string, string, int, string, bool, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.records[code]
	if !ok {
		return "", "", "", 0, "", false, false, nil
	}
	return r.orderID, r.status, r.price, r.ec, r.em, r.confirmed, true, nil
}

var _ port.SACTIdempotencyStore = (*InMemoryIdempotencyStore)(nil)
