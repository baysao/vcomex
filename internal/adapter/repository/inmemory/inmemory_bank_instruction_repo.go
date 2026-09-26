package inmemory

import (
	"context"
	"sync"
	"time"

	"fcom-trading-platform/internal/domain/entity"
)

// InMemoryBankInstructionRepository repo in-memory thread-safe, idempotent theo IdempotencyKey.
type InMemoryBankInstructionRepository struct {
	mu     sync.RWMutex
	byKey  map[string]*entity.BankInstruction // key: IdempotencyKey
	byRef  map[string]*entity.BankInstruction // key: ProviderRef
	nextID int64
}

func NewInMemoryBankInstructionRepository() *InMemoryBankInstructionRepository {
	return &InMemoryBankInstructionRepository{
		byKey:  make(map[string]*entity.BankInstruction),
		byRef:  make(map[string]*entity.BankInstruction),
		nextID: 1,
	}
}

// Save lưu chỉ lệnh mới; trùng IdempotencyKey → ErrInstructionExists, không ghi đè (idempotent).
func (r *InMemoryBankInstructionRepository) Save(ctx context.Context, instruction *entity.BankInstruction) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.byKey[instruction.IdempotencyKey]; exists {
		return entity.ErrInstructionExists
	}
	if instruction.InstructionID == 0 {
		instruction.InstructionID = r.nextID
		r.nextID++
	}
	now := time.Now()
	if instruction.CreatedAt.IsZero() {
		instruction.CreatedAt = now
	}
	instruction.UpdatedAt = now

	copied := *instruction
	r.byKey[instruction.IdempotencyKey] = &copied
	if copied.ProviderRef != nil && *copied.ProviderRef != "" {
		r.byRef[*copied.ProviderRef] = &copied
	}
	return nil
}

func (r *InMemoryBankInstructionRepository) FindByIdempotencyKey(ctx context.Context, idempotencyKey string) (*entity.BankInstruction, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	ins, exists := r.byKey[idempotencyKey]
	if !exists {
		return nil, entity.ErrInstructionNotFound
	}
	copied := *ins
	return &copied, nil
}

func (r *InMemoryBankInstructionRepository) FindByProviderRef(ctx context.Context, providerRef string) (*entity.BankInstruction, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	ins, exists := r.byRef[providerRef]
	if !exists {
		return nil, entity.ErrInstructionNotFound
	}
	copied := *ins
	return &copied, nil
}

func (r *InMemoryBankInstructionRepository) FindByStatus(ctx context.Context, status entity.BankTxStatus) ([]*entity.BankInstruction, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*entity.BankInstruction
	for _, ins := range r.byKey {
		if ins.Status == status {
			copied := *ins
			result = append(result, &copied)
		}
	}
	return result, nil
}

// Update ghi đè chỉ lệnh theo IdempotencyKey, đồng bộ index ProviderRef, bảo toàn ID/CreatedAt.
func (r *InMemoryBankInstructionRepository) Update(ctx context.Context, instruction *entity.BankInstruction) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	existing, exists := r.byKey[instruction.IdempotencyKey]
	if !exists {
		return entity.ErrInstructionNotFound
	}
	if existing.ProviderRef != nil && *existing.ProviderRef != "" {
		delete(r.byRef, *existing.ProviderRef)
	}

	copied := *instruction
	copied.InstructionID = existing.InstructionID
	copied.CreatedAt = existing.CreatedAt
	copied.UpdatedAt = time.Now()

	r.byKey[instruction.IdempotencyKey] = &copied
	if copied.ProviderRef != nil && *copied.ProviderRef != "" {
		r.byRef[*copied.ProviderRef] = &copied
	}
	return nil
}
