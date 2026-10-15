package inmemory

import (
	"context"
	"sync"
	"time"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// InMemoryTradingBotRepository lưu instances + fills bot trong RAM (dev + test).
// Trùng id/code ⇒ lỗi, không ghi đè (giữ ngữ nghĩa UNIQUE của PG).
type InMemoryTradingBotRepository struct {
	mu      sync.RWMutex
	bots    map[string]*entity.TradingBot
	fills   map[string][]*port.TradingBotFill
	fillSeq int64
}

func NewInMemoryTradingBotRepository() *InMemoryTradingBotRepository {
	return &InMemoryTradingBotRepository{
		bots:  make(map[string]*entity.TradingBot),
		fills: make(map[string][]*port.TradingBotFill),
	}
}

func cloneBot(b *entity.TradingBot) *entity.TradingBot {
	cp := *b
	cp.ParamsJSON = append([]byte(nil), b.ParamsJSON...)
	return &cp
}

func cloneFill(f *port.TradingBotFill) *port.TradingBotFill {
	cp := *f
	return &cp
}

func (r *InMemoryTradingBotRepository) Save(ctx context.Context, b *entity.TradingBot) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.bots[b.ID]; ok {
		return port.ErrTradingBotExists
	}
	cp := cloneBot(b)
	cp.Version = 1
	r.bots[b.ID] = cp
	return nil
}

func (r *InMemoryTradingBotRepository) FindByID(ctx context.Context, id string) (*entity.TradingBot, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	b, ok := r.bots[id]
	if !ok {
		return nil, port.ErrTradingBotNotFound
	}
	return cloneBot(b), nil
}

func (r *InMemoryTradingBotRepository) ListByOwner(ctx context.Context, ownerSubNo string) ([]*entity.TradingBot, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []*entity.TradingBot{}
	for _, b := range r.bots {
		if b.OwnerSubNo == ownerSubNo {
			out = append(out, cloneBot(b))
		}
	}
	return out, nil
}

func (r *InMemoryTradingBotRepository) UpdateStatus(ctx context.Context, id string, version int64, status entity.BotStatus) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.bots[id]
	if !ok {
		return port.ErrTradingBotNotFound
	}
	if b.Version != version {
		return port.ErrTradingBotVersionConflict
	}
	b.Status = status
	b.Version++
	b.UpdatedAt = time.Now().UTC()
	return nil
}

func (r *InMemoryTradingBotRepository) AppendFill(ctx context.Context, f *port.TradingBotFill) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.bots[f.InstanceID]; !ok {
		return port.ErrTradingBotNotFound
	}
	for _, e := range r.fills[f.InstanceID] {
		if e.Code == f.Code {
			return port.ErrTradingBotFillExists
		}
	}
	r.fillSeq++
	cp := cloneFill(f)
	cp.ID = r.fillSeq
	now := time.Now().UTC()
	cp.FilledAt = &now
	r.fills[f.InstanceID] = append(r.fills[f.InstanceID], cp)
	f.ID = cp.ID
	f.FilledAt = cp.FilledAt
	return nil
}

func (r *InMemoryTradingBotRepository) ListFills(ctx context.Context, instanceID string) ([]*port.TradingBotFill, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []*port.TradingBotFill{}
	for _, f := range r.fills[instanceID] {
		out = append(out, cloneFill(f))
	}
	return out, nil
}
