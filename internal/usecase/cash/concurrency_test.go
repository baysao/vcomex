package cash_test

import (
	"context"
	"errors"
	"math/rand"
	"sync"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/usecase/cash"
)

// executeWithOptimisticRetry thực thi Use Case nộp tiền với cơ chế thử lại (Optimistic Retry Policy)
func executeDepositWithRetry(
	ctx context.Context,
	uc *cash.DepositTVKDUseCase,
	input cash.DepositTVKDInput,
	maxRetries int,
) (*cash.DepositTVKDOutput, error) {
	for attempt := 0; attempt < maxRetries; attempt++ {
		out, err := uc.Execute(ctx, input)
		if err == nil {
			return out, nil
		}
		if errors.Is(err, entity.ErrOptimisticLockConflict) {
			// Backoff ngẫu nhiên 1-5ms để giảm xung đột lock
			time.Sleep(time.Duration(1+rand.Intn(5)) * time.Millisecond)
			continue
		}
		return nil, err
	}
	return nil, entity.ErrOptimisticLockConflict
}

func TestConcurrency_OptimisticLocking_ZeroBalanceDiscrepancy(t *testing.T) {
	ctx := context.Background()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	cashRepo := inmemory.NewInMemoryCashTransactionRepository()

	initialBalance := decimal.NewFromInt(10_000_000) // 10M VND
	subAcc := &entity.SubAccount{
		SubAccountNo:    "045C-CONCURRENCY",
		AccountNumber:   "045C000123",
		SubAccountType:  entity.SubAccountStandard,
		CashBalanceTVKD: initialBalance,
		CashBalanceMXV:  decimal.Zero,
		VersionID:       1,
		Status:          "ACTIVE",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	require.NoError(t, subRepo.Save(ctx, subAcc))

	depositUC := cash.NewDepositTVKDUseCase(subRepo, cashRepo)

	// Kích hoạt 100 Goroutines nộp tiền đồng thời
	const numGoroutines = 100
	depositPerWorker := decimal.NewFromInt(100_000) // Mỗi lần nộp 100,000 VND

	var wg sync.WaitGroup
	wg.Add(numGoroutines)

	successCount := int64(0)
	var mu sync.Mutex

	for i := 0; i < numGoroutines; i++ {
		workerID := i
		go func(id int) {
			defer wg.Done()

			input := cash.DepositTVKDInput{
				TransID:      int64(100000 + id),
				SubAccountNo: subAcc.SubAccountNo,
				Amount:       depositPerWorker,
				MakerID:      "CONCURRENT_WORKER",
				Description:  "Concurrent Deposit Stress Test",
			}

			// Thử lại tối đa 50 lần khi có xung đột phiên bản
			out, err := executeDepositWithRetry(ctx, depositUC, input, 50)
			if err == nil && out != nil {
				mu.Lock()
				successCount++
				mu.Unlock()
			}
		}(workerID)
	}

	wg.Wait()

	// Đảm bảo toàn bộ 100 giao dịch đều được hoàn tất thành công
	assert.Equal(t, int64(numGoroutines), successCount, "All 100 concurrent transactions must succeed with optimistic retry")

	// Kiểm tra số dư cuối cùng: Initial + 100 * 100,000 = 10,000,000 + 10,000,000 = 20,000,000 VND
	finalSub, err := subRepo.FindBySubAccountNo(ctx, subAcc.SubAccountNo)
	require.NoError(t, err)

	expectedFinalBalance := initialBalance.Add(depositPerWorker.Mul(decimal.NewFromInt(int64(numGoroutines))))
	assert.True(t, finalSub.CashBalanceTVKD.Equal(expectedFinalBalance),
		"Final balance (%s) must exactly match expected balance (%s) - ZERO balance drift",
		finalSub.CashBalanceTVKD.String(), expectedFinalBalance.String())

	// VersionID phải tăng chính xác đúng 100 lần (từ 1 lên 101)
	expectedVersion := int64(1 + numGoroutines)
	assert.Equal(t, expectedVersion, finalSub.VersionID, "VersionID must increment exactly by number of successful operations")
}
