package cash_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/usecase/cash"
)

// reconInstruction dựng một BankInstruction đơn giản cho đối soát.
func reconInstruction(key string, transID int64, subNo string, amt int64, status entity.BankTxStatus) *entity.BankInstruction {
	return &entity.BankInstruction{
		IdempotencyKey: key,
		CashTransID:    transID,
		SubAccountNo:   subNo,
		Amount:         decimal.NewFromInt(amt),
		BankCode:       entity.BankCodeVCB,
		Status:         status,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
}

// saveDT62Completed gieo một giao dịch DT62 COMPLETED vào sổ cái đối soát.
func saveDT62Completed(t *testing.T, cashRepo *inmemory.InMemoryCashRepository, transID int64, subNo string, amt int64) {
	t.Helper()
	tx := &entity.CashTransaction{
		TransID:      transID,
		SubAccountNo: subNo,
		TransCode:    entity.TransCodeDT62,
		Status:       entity.TransStatusCompleted,
		Amount:       decimal.NewFromInt(amt),
		MakerID:      "SYSTEM",
		CreatedAt:    time.Now(),
	}
	require.NoError(t, cashRepo.CreateTransaction(context.Background(), tx))
}

func newReconcileFixture(t *testing.T) (*cash.BankReconcileUseCase, *inmemory.InMemoryCashRepository, *inmemory.InMemoryBankInstructionRepository) {
	t.Helper()
	instrRepo := inmemory.NewInMemoryBankInstructionRepository()
	cashRepo := inmemory.NewInMemoryCashRepository()
	return cash.NewBankReconcileUseCase(instrRepo, cashRepo), cashRepo, instrRepo
}

// AC-1a: nhất quán (settled khớp DT62 COMPLETED đúng số tiền, không có DT62 thừa) → Balanced, 0 lệch, Drift = 0.
func TestBankReconcile_Consistent_ZeroDrift(t *testing.T) {
	uc, cashRepo, instrRepo := newReconcileFixture(t)
	ctx := context.Background()

	require.NoError(t, instrRepo.Save(ctx, reconInstruction("DT60-8001", 8001, "045C-RC-1", 20_000_000, entity.BankTxSettled)))
	require.NoError(t, instrRepo.Save(ctx, reconInstruction("DT60-8002", 8002, "045C-RC-2", 5_000_000, entity.BankTxSettled)))
	saveDT62Completed(t, cashRepo, 8001, "045C-RC-1", 20_000_000)
	saveDT62Completed(t, cashRepo, 8002, "045C-RC-2", 5_000_000)

	report, err := uc.ReconcileOnce(ctx)
	require.NoError(t, err)
	assert.Equal(t, 2, report.Checked)
	assert.Equal(t, 2, report.Matched)
	assert.Empty(t, report.Discrepancies)
	assert.Empty(t, report.Alerts)
	assert.True(t, report.Drift.IsZero(), "không có lệch → Drift phải = 0")
	assert.Equal(t, entity.ReconciliationBalanced, report.OverallStatus)
	assert.True(t, report.DurationMs >= 0)
	assert.NotEmpty(t, report.ReportID)
}

// AC-1b: settled nhưng sổ cái không có giao dịch → lệch "cash_transaction" + alert "Không cân".
func TestBankReconcile_SettledWithoutLedger(t *testing.T) {
	uc, _, instrRepo := newReconcileFixture(t)
	ctx := context.Background()

	require.NoError(t, instrRepo.Save(ctx, reconInstruction("DT60-8003", 8003, "045C-RC-3", 10_000_000, entity.BankTxSettled)))

	report, err := uc.ReconcileOnce(ctx)
	require.NoError(t, err)
	require.Len(t, report.Discrepancies, 1)
	d := report.Discrepancies[0]
	assert.Equal(t, "cash_transaction", d.Field)
	assert.Equal(t, entity.DiscrepancyCash, d.Type)
	assert.True(t, d.Difference.Equal(decimal.NewFromInt(10_000_000)))
	assert.True(t, report.Drift.Equal(decimal.NewFromInt(10_000_000)))
	assert.Equal(t, entity.ReconciliationUnbalanced, report.OverallStatus)
	require.Len(t, report.Alerts, 1)
	assert.Contains(t, report.Alerts[0], "Không cân")
}

// AC-1c: instruction settled nhưng sổ cái còn DT60 APPROVED (chưa post DT62) → lệch "transaction_code".
func TestBankReconcile_SettledButLedgerNotDT62(t *testing.T) {
	uc, cashRepo, instrRepo := newReconcileFixture(t)
	ctx := context.Background()

	require.NoError(t, instrRepo.Save(ctx, reconInstruction("DT60-8004", 8004, "045C-RC-4", 10_000_000, entity.BankTxSettled)))
	tx := &entity.CashTransaction{
		TransID:      8004,
		SubAccountNo: "045C-RC-4",
		TransCode:    entity.TransCodeDT60,
		Status:       entity.TransStatusApproved,
		Amount:       decimal.NewFromInt(10_000_000),
		MakerID:      "MAKER_TELLER",
		CreatedAt:    time.Now(),
	}
	require.NoError(t, cashRepo.CreateTransaction(ctx, tx))

	report, err := uc.ReconcileOnce(ctx)
	require.NoError(t, err)
	require.Len(t, report.Discrepancies, 1)
	assert.Equal(t, "transaction_code", report.Discrepancies[0].Field)
	assert.Equal(t, entity.ReconciliationUnbalanced, report.OverallStatus)
	assert.True(t, report.Drift.IsZero(), "sai trạng thái không tạo drift số tiền")
}

// AC-1d: sai số tiền giữa instruction settled và DT62 COMPLETED → lệch "amount", Drift = chênh lệch.
func TestBankReconcile_AmountMismatch(t *testing.T) {
	uc, cashRepo, instrRepo := newReconcileFixture(t)
	ctx := context.Background()

	require.NoError(t, instrRepo.Save(ctx, reconInstruction("DT60-8005", 8005, "045C-RC-5", 20_000_000, entity.BankTxSettled)))
	saveDT62Completed(t, cashRepo, 8005, "045C-RC-5", 25_000_000)

	report, err := uc.ReconcileOnce(ctx)
	require.NoError(t, err)
	require.Len(t, report.Discrepancies, 1)
	d := report.Discrepancies[0]
	assert.Equal(t, "amount", d.Field)
	assert.True(t, d.FComValue.Equal(decimal.NewFromInt(25_000_000)))
	assert.True(t, d.MXVValue.Equal(decimal.NewFromInt(20_000_000)))
	assert.True(t, d.Difference.Equal(decimal.NewFromInt(5_000_000)))
	assert.True(t, report.Drift.Equal(decimal.NewFromInt(5_000_000)))
	assert.Equal(t, entity.ReconciliationUnbalanced, report.OverallStatus)
	require.Len(t, report.Alerts, 1)
	assert.True(t, strings.Contains(report.Alerts[0], "lệch"))
}

// AC-1e: DT62 COMPLETED không có instruction tương ứng → "DT62 thừa", lệch "bank_instruction_missing".
func TestBankReconcile_ExtraDT62WithoutInstruction(t *testing.T) {
	uc, cashRepo, _ := newReconcileFixture(t)
	ctx := context.Background()

	saveDT62Completed(t, cashRepo, 8006, "045C-RC-6", 8_000_000)

	report, err := uc.ReconcileOnce(ctx)
	require.NoError(t, err)
	require.Len(t, report.Discrepancies, 1)
	d := report.Discrepancies[0]
	assert.Equal(t, "bank_instruction_missing", d.Field)
	assert.True(t, d.FComValue.Equal(decimal.NewFromInt(8_000_000)))
	assert.True(t, d.MXVValue.IsZero())
	assert.True(t, report.Drift.Equal(decimal.NewFromInt(8_000_000)))
	assert.Equal(t, entity.ReconciliationUnbalanced, report.OverallStatus)
}

// AC-1f: instruction FAILED + SUBMITTED quá terminal timeout → PendingManual (đếm, không phải lệch số dư).
func TestBankReconcile_PendingManualCounts(t *testing.T) {
	uc, _, instrRepo := newReconcileFixture(t)
	ctx := context.Background()

	require.NoError(t, instrRepo.Save(ctx, reconInstruction("DT60-8007", 8007, "045C-RC-7", 3_000_000, entity.BankTxFailed)))
	stuck := reconInstruction("DT60-8008", 8008, "045C-RC-8", 4_000_000, entity.BankTxSubmitted)
	past := time.Now().Add(-2 * time.Minute)
	stuck.SubmittedAt = &past
	require.NoError(t, instrRepo.Save(ctx, stuck))

	report, err := uc.ReconcileOnce(ctx)
	require.NoError(t, err)
	assert.Equal(t, 2, report.PendingManual, "FAILED + SUBMITTED quá hạn phải vào PendingManual")
	assert.Equal(t, 0, report.Matched)
	assert.Empty(t, report.Discrepancies, "FAILED/SUBMITTED không phải lệch số dư")
	assert.Equal(t, entity.ReconciliationBalanced, report.OverallStatus)
}
