package copy

import (
	"context"
	"fmt"
	"sync"
)

// MemStores là bộ nhớ RAM cho unit/handler-test (PG ở `copy_store.go`).
// ListActiveSubs = chưa detach (paused vẫn trả về để hạch toán fill cũ;
// FanOut tự bỏ paused — xem service.go).
type MemStores struct {
	mu         sync.RWMutex
	masters    map[string]*CopyMaster
	subs       map[string]*CopySubscription
	broadcasts []BroadcastRecord
}

func NewMemStores() *MemStores {
	return &MemStores{masters: map[string]*CopyMaster{}, subs: map[string]*CopySubscription{}}
}

func cpMaster(m *CopyMaster) *CopyMaster          { c := *m; return &c }
func cpSub(s *CopySubscription) *CopySubscription { c := *s; return &c }

func (m *MemStores) SaveMaster(_ context.Context, master *CopyMaster) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.masters[master.ID] = cpMaster(master)
	return nil
}

func (m *MemStores) GetMaster(_ context.Context, id string) (*CopyMaster, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	master, ok := m.masters[id]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrMasterNotFound, id)
	}
	return cpMaster(master), nil
}

func (m *MemStores) ListDiscoverableMasters(_ context.Context) ([]*CopyMaster, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []*CopyMaster
	for _, master := range m.masters {
		if master.Status == MasterApproved || master.Status == MasterRetired {
			out = append(out, cpMaster(master))
		}
	}
	return out, nil
}

func (m *MemStores) SaveSub(_ context.Context, s *CopySubscription) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, e := range m.subs {
		if e.MasterID == s.MasterID && e.FollowerSubNo == s.FollowerSubNo && e.ID != s.ID {
			return fmt.Errorf("%w: %s/%s", ErrSubExists, s.MasterID, s.FollowerSubNo)
		}
	}
	m.subs[s.ID] = cpSub(s)
	return nil
}

func (m *MemStores) GetSub(_ context.Context, id string) (*CopySubscription, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.subs[id]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrSubNotFound, id)
	}
	return cpSub(s), nil
}

func (m *MemStores) ListActiveSubs(_ context.Context, masterID string) ([]*CopySubscription, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []*CopySubscription
	for _, s := range m.subs {
		if s.MasterID == masterID && !s.Detached {
			out = append(out, cpSub(s))
		}
	}
	return out, nil
}

func (m *MemStores) UpdateSub(_ context.Context, s *CopySubscription) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.subs[s.ID]; !ok {
		return fmt.Errorf("%w: %s", ErrSubNotFound, s.ID)
	}
	m.subs[s.ID] = cpSub(s)
	return nil
}

func (m *MemStores) AppendBroadcast(_ context.Context, r BroadcastRecord) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, e := range m.broadcasts {
		if e.FollowerClientOrder == r.FollowerClientOrder {
			return fmt.Errorf("broadcast trùng leg %s", r.FollowerClientOrder)
		}
	}
	m.broadcasts = append(m.broadcasts, r)
	return nil
}

func (m *MemStores) ListByMasterIntent(_ context.Context, intentID string) ([]BroadcastRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []BroadcastRecord
	for _, r := range m.broadcasts {
		if r.MasterIntentID == intentID {
			out = append(out, r)
		}
	}
	return out, nil
}

func (m *MemStores) FindByFollowerOrder(_ context.Context, clientOrderID string) (*BroadcastRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, r := range m.broadcasts {
		if r.FollowerClientOrder == clientOrderID {
			c := r
			return &c, nil
		}
	}
	return nil, fmt.Errorf("không thấy leg %s", clientOrderID)
}
