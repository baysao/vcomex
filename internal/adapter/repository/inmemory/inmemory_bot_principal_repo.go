package inmemory

import (
	"context"
	"sync"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// InMemoryBotPrincipalRepository lưu principal bot trong RAM (dev + test).
// Trùng id/name ⇒ lỗi, không ghi đè (giữ ngữ nghĩa UNIQUE của PG).
type InMemoryBotPrincipalRepository struct {
	mu     sync.RWMutex
	byID   map[string]*entity.BotPrincipal
	byName map[string]string
}

func NewInMemoryBotPrincipalRepository() *InMemoryBotPrincipalRepository {
	return &InMemoryBotPrincipalRepository{
		byID:   make(map[string]*entity.BotPrincipal),
		byName: make(map[string]string),
	}
}

func clonePrincipal(p *entity.BotPrincipal) *entity.BotPrincipal {
	cp := *p
	return &cp
}

func (r *InMemoryBotPrincipalRepository) Save(ctx context.Context, p *entity.BotPrincipal) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.byID[p.PrincipalID]; ok {
		return port.ErrBotPrincipalExists
	}
	if _, ok := r.byName[p.Name]; ok {
		return port.ErrBotPrincipalExists
	}
	r.byID[p.PrincipalID] = clonePrincipal(p)
	r.byName[p.Name] = p.PrincipalID
	return nil
}

func (r *InMemoryBotPrincipalRepository) FindByID(ctx context.Context, principalID string) (*entity.BotPrincipal, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.byID[principalID]
	if !ok {
		return nil, port.ErrBotPrincipalNotFound
	}
	return clonePrincipal(p), nil
}

func (r *InMemoryBotPrincipalRepository) Revoke(ctx context.Context, principalID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.byID[principalID]
	if !ok {
		return port.ErrBotPrincipalNotFound
	}
	p.Revoke()
	return nil
}
