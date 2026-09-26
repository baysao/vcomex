package inmemory_test

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
)

func newBankInstruction(key string, status entity.BankTxStatus) *entity.BankInstruction {
	return &entity.BankInstruction{
		IdempotencyKey: key,
		CashTransID:    1,
		SubAccountNo:   "045C100001-1",
		Amount:         decimal.NewFromInt(10000000),
		BankCode:       entity.BankCodeVCB,
		Status:         status,
	}
}

func TestInMemoryBankInstructionRepo_SaveIdempotentByKey(t *testing.T) {
	repo := inmemory.NewInMemoryBankInstructionRepository()
	ctx := context.Background()

	first := newBankInstruction("DT60-1", entity.BankTxPending)
	require.NoError(t, repo.Save(ctx, first))

	// Lưu lại cùng IdempotencyKey (retry/restart) → ErrInstructionExists, KHÔNG ghi đè
	dup := newBankInstruction("DT60-1", entity.BankTxSettled)
	err := repo.Save(ctx, dup)
	assert.ErrorIs(t, err, entity.ErrInstructionExists)

	stored, err := repo.FindByIdempotencyKey(ctx, "DT60-1")
	require.NoError(t, err)
	assert.Equal(t, entity.BankTxPending, stored.Status)
	assert.Equal(t, first.InstructionID, stored.InstructionID)

	// Không có bản trùng: status cũ chỉ còn 1 bản
	pendings, err := repo.FindByStatus(ctx, entity.BankTxPending)
	require.NoError(t, err)
	assert.Len(t, pendings, 1)
}

func TestInMemoryBankInstructionRepo_UpdateAndFindByProviderRef(t *testing.T) {
	repo := inmemory.NewInMemoryBankInstructionRepository()
	ctx := context.Background()

	ins := newBankInstruction("DT60-9", entity.BankTxPending)
	require.NoError(t, repo.Save(ctx, ins))

	ref := "FAKE-DT60-9"
	ins.ProviderRef = &ref
	ins.Status = entity.BankTxSubmitted
	require.NoError(t, repo.Update(ctx, ins))

	found, err := repo.FindByProviderRef(ctx, ref)
	require.NoError(t, err)
	assert.Equal(t, entity.BankTxSubmitted, found.Status)

	// Index cũ được bỏ: nạp lại với ProviderRef mới
	newRef := "FAKE-DT60-9-v2"
	ins.ProviderRef = &newRef
	require.NoError(t, repo.Update(ctx, ins))
	_, err = repo.FindByProviderRef(ctx, ref)
	assert.ErrorIs(t, err, entity.ErrInstructionNotFound)

	_, err = repo.FindByIdempotencyKey(ctx, "DT60-nope")
	assert.ErrorIs(t, err, entity.ErrInstructionNotFound)
}

func TestInMemoryBankInstructionRepo_ConcurrentSaveAndFind(t *testing.T) {
	repo := inmemory.NewInMemoryBankInstructionRepository()
	ctx := context.Background()

	const n = 50
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func(i int) {
			defer wg.Done()
			key := fmt.Sprintf("DT60-conc-%d", i)
			_ = repo.Save(ctx, newBankInstruction(key, entity.BankTxSubmitted))
			_, _ = repo.FindByIdempotencyKey(ctx, key)
			_, _ = repo.FindByStatus(ctx, entity.BankTxSubmitted)
		}(i)
	}
	wg.Wait()

	all, err := repo.FindByStatus(ctx, entity.BankTxSubmitted)
	require.NoError(t, err)
	assert.Len(t, all, n)

	// Cùng key vẫn idempotent sau load đồng thời
	dup := newBankInstruction("DT60-conc-0", entity.BankTxSettled)
	assert.ErrorIs(t, repo.Save(ctx, dup), entity.ErrInstructionExists)
}
