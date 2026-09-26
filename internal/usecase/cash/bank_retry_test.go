package cash_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/bank"
	"fcom-trading-platform/internal/usecase/cash"
)

// newRetryFixture dựng gateway (cfg test nhanh) + repos cho retry engine.
func newRetryFixture(t *testing.T, terminalTimeout time.Duration) (*cash.BankGatewayService, *bank.FakeProvider, *inmemory.InMemorySubAccountRepository, *inmemory.InMemoryCashTransactionRepository, *inmemory.InMemoryBankInstructionRepository) {
	t.Helper()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	cashRepo := inmemory.NewInMemoryCashTransactionRepository()
	instrRepo := inmemory.NewInMemoryBankInstructionRepository()
	provider := bank.NewFakeProvider(entity.BankCodeVCB)

	cfg := cash.DefaultGatewayConfig(entity.BankCodeVCB)
	cfg.PollInterval = 5 * time.Millisecond
	cfg.TerminalTimeout = terminalTimeout

	return cash.NewBankGatewayService(provider, instrRepo, subRepo, cashRepo, cfg), provider, subRepo, cashRepo, instrRepo
}

// newRetryUC dựng retry engine với backoff cực nhỏ (test nhanh) và số lần thử theo ý muốn.
func newRetryUC(instrRepo *inmemory.InMemoryBankInstructionRepository, cashRepo *inmemory.InMemoryCashTransactionRepository, gw *cash.BankGatewayService, provider *bank.FakeProvider, maxAttempts int) *cash.BankRetryUseCase {
	rc := cash.RetryConfig{BaseDelay: 2 * time.Millisecond, MaxDelay: 5 * time.Millisecond, MaxAttempts: maxAttempts}
	return cash.NewBankRetryUseCase(instrRepo, cashRepo, gw, provider, rc)
}

// AC-2a: FAILED do lỗi tạm (FailNext(2)) → retry lần 3 settle → DT62 post đúng 1 lần, không nhân bản.
func TestBankRetry_TransientFailRecovers_ThirdSubmitSettles(t *testing.T) {
	ctx := context.Background()
	gw, provider, subRepo, cashRepo, instrRepo := newRetryFixture(t, 2*time.Second)
	provider.FailNext(2)

	amt := decimal.NewFromInt(25_000_000)
	tx := seedApprovedDT60(t, subRepo, cashRepo, 9001, "045C-RET1", amt)

	// Lượt đầu: nộp chỉ lệnh bị lỗi tạm thời (fail#1) → instruction FAILED, tx vẫn APPROVED
	_, err := gw.ExecuteAfterApproval(ctx, tx)
	require.Error(t, err)

	uc := newRetryUC(instrRepo, cashRepo, gw, provider, 3)
	res, err := uc.RetryStuck(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, res.Scanned)
	assert.Equal(t, 2, res.Attempts, "retry lần 1 còn fail (fail#2), lần 2 mới settle (submit thứ 3)")
	assert.Equal(t, 1, res.Settled)
	assert.Equal(t, 0, res.Parked)

	// Sổ cái khớp đúng 1 lần: DT62/COMPLETED/BankRefNo, PendingWithdrawBank = 0, version 2
	store, err := cashRepo.FindByID(ctx, tx.TransID)
	require.NoError(t, err)
	assert.Equal(t, entity.TransCodeDT62, store.TransCode)
	assert.Equal(t, entity.TransStatusCompleted, store.Status)
	require.NotNil(t, store.BankRefNo)
	assert.NotEmpty(t, *store.BankRefNo)

	sub, err := subRepo.FindBySubAccountNo(ctx, tx.SubAccountNo)
	require.NoError(t, err)
	assert.True(t, sub.PendingWithdrawBank.IsZero())
	assert.Equal(t, int64(2), sub.VersionID, "version_id chỉ tăng 1 lần — không double-post")

	settled, err := instrRepo.FindByStatus(ctx, entity.BankTxSettled)
	require.NoError(t, err)
	assert.Len(t, settled, 1, "retry không nhân bản chỉ lệnh — cùng IdempotencyKey")

	// Idempotent khi restart/retry lại: không còn candidate, không post lần nữa
	res2, err := uc.RetryStuck(ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, res2.Scanned)
	assert.Equal(t, 0, res2.Settled)
	assert.Equal(t, 0, res2.Parked)
}

// AC-2b: vẫn lỗi quá MaxAttempts → instruction FAILED (park, LastError sentinel), số dư giữ nguyên,
// lượt sau không retry vòng lặp vô hạn.
func TestBankRetry_MaxAttemptsParksAndNoInfiniteLoop(t *testing.T) {
	ctx := context.Background()
	gw, provider, subRepo, cashRepo, instrRepo := newRetryFixture(t, 2*time.Second)
	provider.FailNext(10)

	amt := decimal.NewFromInt(12_000_000)
	tx := seedApprovedDT60(t, subRepo, cashRepo, 9002, "045C-RET2", amt)

	_, err := gw.ExecuteAfterApproval(ctx, tx)
	require.Error(t, err) // FAILED tạm

	uc := newRetryUC(instrRepo, cashRepo, gw, provider, 3)
	res, err := uc.RetryStuck(ctx)
	require.NoError(t, err)
	assert.Equal(t, 3, res.Attempts)
	assert.Equal(t, 0, res.Settled)
	assert.Equal(t, 1, res.Parked)

	instr, err := instrRepo.FindByIdempotencyKey(ctx, "DT60-9002")
	require.NoError(t, err)
	assert.Equal(t, entity.BankTxFailed, instr.Status)
	assert.Equal(t, "max retry attempts exceeded — parked (manual intervention)", instr.LastError)

	// Sổ cái KHÔNG đổi khi park: DT60 APPROVED, không có DT62
	store, err := cashRepo.FindByID(ctx, tx.TransID)
	require.NoError(t, err)
	assert.Equal(t, entity.TransCodeDT60, store.TransCode)
	assert.Equal(t, entity.TransStatusApproved, store.Status)

	// Không retry lặp vô hạn: instruction đã park bị loại khỏi candidate lượt sau
	res2, err := uc.RetryStuck(ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, res2.Scanned)
	assert.Equal(t, 0, res2.Parked)
}

// AC-2c: instruction SUBMITTED quá terminal timeout (restart/resume) → poll tiếp qua gateway → settle.
func TestBankRetry_SubmittedPastTimeoutSettles(t *testing.T) {
	ctx := context.Background()
	gw, provider, subRepo, cashRepo, instrRepo := newRetryFixture(t, 500*time.Millisecond)

	amt := decimal.NewFromInt(30_000_000)
	tx := seedApprovedDT60(t, subRepo, cashRepo, 9003, "045C-RET3", amt)

	ref := preIssueInFlight(t, ctx, instrRepo, provider, "DT60-9003", 9003, tx.SubAccountNo, amt)
	require.NotEmpty(t, ref)

	// Quá terminal timeout: đẩy SubmittedAt về quá khứ (in-flight từ trước khi restart)
	instr, err := instrRepo.FindByIdempotencyKey(ctx, "DT60-9003")
	require.NoError(t, err)
	past := time.Now().Add(-2 * time.Minute)
	instr.SubmittedAt = &past
	require.NoError(t, instrRepo.Update(ctx, instr))

	uc := newRetryUC(instrRepo, cashRepo, gw, provider, 2)
	res, err := uc.RetryStuck(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, res.Scanned)
	assert.Equal(t, 1, res.Settled)
	assert.Equal(t, 0, res.Parked)

	store, err := cashRepo.FindByID(ctx, tx.TransID)
	require.NoError(t, err)
	assert.Equal(t, entity.TransStatusCompleted, store.Status)

	settled, err := instrRepo.FindByStatus(ctx, entity.BankTxSettled)
	require.NoError(t, err)
	assert.Len(t, settled, 1)
}

// AC-3a: chỉ số tự động hóa = AutoSettled / Total > 98% trên batch 100 chỉ lệnh (99 settle + 1 fail).
func TestBankRetry_AutomationStats_Above98Percent(t *testing.T) {
	ctx := context.Background()
	instrRepo := inmemory.NewInMemoryBankInstructionRepository()

	for i := 1; i <= 99; i++ {
		ins := &entity.BankInstruction{
			IdempotencyKey: fmt.Sprintf("DT60-AUTO-%d", i),
			CashTransID:    int64(10_000 + i),
			SubAccountNo:   "045C-AUTO",
			Amount:         decimal.NewFromInt(1_000_000),
			BankCode:       entity.BankCodeVCB,
			Status:         entity.BankTxSettled,
			CreatedAt:      time.Now(),
		}
		require.NoError(t, instrRepo.Save(ctx, ins))
	}
	failed := &entity.BankInstruction{
		IdempotencyKey: "DT60-AUTO-FAIL",
		CashTransID:    10_200,
		SubAccountNo:   "045C-AUTO",
		Amount:         decimal.NewFromInt(1_000_000),
		BankCode:       entity.BankCodeVCB,
		Status:         entity.BankTxFailed,
		CreatedAt:      time.Now(),
	}
	require.NoError(t, instrRepo.Save(ctx, failed))

	uc := newRetryUC(instrRepo, inmemory.NewInMemoryCashTransactionRepository(),
		gatewayForStats(t, instrRepo), bank.NewFakeProvider(entity.BankCodeVCB), 3)

	stats, err := uc.CollectAutomationStats(ctx)
	require.NoError(t, err)
	assert.Equal(t, 100, stats.Total)
	assert.Equal(t, 99, stats.AutoSettled)
	assert.Equal(t, 1, stats.ManualIntervention)

	rate := stats.AutomationRate()
	threshold := decimal.RequireFromString("0.98")
	assert.True(t, rate.GreaterThan(threshold), "automation rate %s phải > 0.98", rate)
}

// gatewayForStats dựng gateway tối thiểu để khởi tạo retry usecase trong bài kiểm tra chỉ số.
func gatewayForStats(t *testing.T, instrRepo *inmemory.InMemoryBankInstructionRepository) *cash.BankGatewayService {
	t.Helper()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	cashRepo := inmemory.NewInMemoryCashTransactionRepository()
	cfg := cash.DefaultGatewayConfig(entity.BankCodeVCB)
	cfg.PollInterval = 5 * time.Millisecond
	cfg.TerminalTimeout = 2 * time.Second
	return cash.NewBankGatewayService(bank.NewFakeProvider(entity.BankCodeVCB), instrRepo, subRepo, cashRepo, cfg)
}

// AC-3b: không có chỉ lệnh → Total = 0 → quy ước AutomationRate = 1 (100%).
func TestBankRetry_AutomationStats_EmptyIsFullAutomation(t *testing.T) {
	ctx := context.Background()
	instrRepo := inmemory.NewInMemoryBankInstructionRepository()
	uc := newRetryUC(instrRepo, inmemory.NewInMemoryCashTransactionRepository(),
		gatewayForStats(t, instrRepo), bank.NewFakeProvider(entity.BankCodeVCB), 3)

	stats, err := uc.CollectAutomationStats(ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, stats.Total)
	assert.True(t, stats.AutomationRate().Equal(decimal.NewFromInt(1)), "Total=0 → 100% (không có chỉ lệnh cần can thiệp)")
}
