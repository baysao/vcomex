package copy

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"
)

// MemStores là bộ nhớ RAM cho unit/handler-test (PG ở `copy_store.go`).
// ListActiveSubs = chưa detach (paused vẫn trả về để hạch toán fill cũ;
// FanOut tự bỏ paused — xem service.go).
type MemStores struct {
	mu         sync.RWMutex
	masters    map[string]*CopyMaster
	subs       map[string]*CopySubscription
	broadcasts []BroadcastRecord
	fills      map[string]*MasterFill
	fillOrder  []string
	realized   []MasterRealized
	snaps      map[string]map[string]MasterEquitySnap
}

func NewMemStores() *MemStores {
	return &MemStores{masters: map[string]*CopyMaster{}, subs: map[string]*CopySubscription{},
		fills: map[string]*MasterFill{}, snaps: map[string]map[string]MasterEquitySnap{}}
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
		if (master.Status == MasterApproved || master.Status == MasterRetired) &&
			master.Visibility != MasterPrivate {
			out = append(out, cpMaster(master))
		}
	}
	return out, nil
}

func (m *MemStores) ListOwnerMasters(_ context.Context, ownerSubNo string) ([]*CopyMaster, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []*CopyMaster
	for _, master := range m.masters {
		if master.OwnerSubNo == ownerSubNo {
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

func (m *MemStores) ListFollowerSubs(_ context.Context, followerSubNo string) ([]*CopySubscription, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []*CopySubscription
	for _, s := range m.subs {
		if s.FollowerSubNo == followerSubNo {
			out = append(out, cpSub(s))
		}
	}
	return out, nil
}

// --- FillStore RAM (16-13) --------------------------------------------------

func (m *MemStores) AppendFill(_ context.Context, f MasterFill) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.fills[f.IntentID]; ok {
		return nil
	}
	c := f
	m.fills[f.IntentID] = &c
	m.fillOrder = append(m.fillOrder, f.IntentID)
	return nil
}

func (m *MemStores) ListOpenFills(_ context.Context, masterID, symbol string) ([]*MasterFill, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []*MasterFill
	for _, id := range m.fillOrder {
		f := m.fills[id]
		if f.MasterID == masterID && f.Symbol == symbol && f.MatchedLots < f.QtyLots {
			c := *f
			out = append(out, &c)
		}
	}
	return out, nil
}

func (m *MemStores) MarkFillMatched(_ context.Context, intentID string, matchedLots int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	f, ok := m.fills[intentID]
	if !ok {
		return fmt.Errorf("không thấy fill %s", intentID)
	}
	f.MatchedLots = matchedLots
	return nil
}

func (m *MemStores) ListFillsSince(_ context.Context, masterID string, since time.Time) ([]*MasterFill, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []*MasterFill
	for _, id := range m.fillOrder {
		f := m.fills[id]
		if f.MasterID == masterID && !f.CreatedAt.Before(since) {
			c := *f
			out = append(out, &c)
		}
	}
	return out, nil
}

func (m *MemStores) AppendRealized(_ context.Context, r MasterRealized) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, e := range m.realized {
		if e.CloseIntent == r.CloseIntent && e.OpenIntent == r.OpenIntent {
			return nil
		}
	}
	m.realized = append(m.realized, r)
	return nil
}

func (m *MemStores) GetFill(_ context.Context, intentID string) (*MasterFill, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	f, ok := m.fills[intentID]
	if !ok {
		return nil, fmt.Errorf("không thấy fill %s", intentID)
	}
	c := *f
	return &c, nil
}

func (m *MemStores) ListRealizedSince(_ context.Context, masterID string, since time.Time) ([]*MasterRealized, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []*MasterRealized
	for _, r := range m.realized {
		if r.MasterID == masterID && !r.CreatedAt.Before(since) {
			c := r
			out = append(out, &c)
		}
	}
	return out, nil
}

func (m *MemStores) UpsertSnap(_ context.Context, snap MasterEquitySnap) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.snaps[snap.MasterID] == nil {
		m.snaps[snap.MasterID] = map[string]MasterEquitySnap{}
	}
	m.snaps[snap.MasterID][snap.Day] = snap
	return nil
}

func (m *MemStores) ListSnaps(_ context.Context, masterID string, limit int) ([]*MasterEquitySnap, error) {
	if limit <= 0 {
		limit = 30
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	var days []string
	for day := range m.snaps[masterID] {
		days = append(days, day)
	}
	sort.Strings(days)
	if len(days) > limit {
		days = days[len(days)-limit:]
	}
	// Mới nhất trước (khớp PG DESC).
	out := make([]*MasterEquitySnap, 0, len(days))
	for i := len(days) - 1; i >= 0; i-- {
		c := m.snaps[masterID][days[i]]
		out = append(out, &c)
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
