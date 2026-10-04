package persistence

import (
	"context"
	"sync"
	"time"
)

// InMemRevocationStore là denylist RAM cho dev/test và in-memory mode.
// Chết theo tiến trình (ghi rõ trong log boot) — DB mode dùng bản Postgres.
type InMemRevocationStore struct {
	mu    sync.Mutex
	items map[string]time.Time // tokenHash -> expiresAt
}

// NewInMemRevocationStore khởi tạo store rỗng.
func NewInMemRevocationStore() *InMemRevocationStore {
	return &InMemRevocationStore{items: make(map[string]time.Time)}
}

func (s *InMemRevocationStore) Revoke(_ context.Context, tokenHash string, expiresAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[tokenHash] = expiresAt
	return nil
}

func (s *InMemRevocationStore) IsRevoked(_ context.Context, tokenHash string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	expiresAt, ok := s.items[tokenHash]
	if !ok {
		return false, nil
	}
	if !time.Now().UTC().Before(expiresAt) {
		delete(s.items, tokenHash)
		return false, nil
	}
	return true, nil
}

func (s *InMemRevocationStore) PurgeExpired(_ context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	for hash, expiresAt := range s.items {
		if !now.Before(expiresAt) {
			delete(s.items, hash)
		}
	}
	return nil
}
