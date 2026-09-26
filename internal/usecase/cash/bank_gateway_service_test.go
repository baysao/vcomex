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
	"fcom-trading-platform/internal/infrastructure/bank"
	"fcom-trading-platform/internal/usecase/cash"
)

// gwFixture dựng gateway với fake provider VCB + repos in-memory + config cho phép test nhanh.
func gwFixture(t *testing.T) (*cash.BankGatewayService, *bank.FakeProvider, *inmemory.InMemorySubAccountRepository, *inmemory.InMemoryCashTransactionRepository, *inmemory.InMemoryBankInstructionRepository) {
	t.Helper()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	cashRepo := inmemory.NewInMemoryCashTransactionRepository()
	instrRepo := inmemory.NewInMemoryBankInstructionRepository()
	provider := bank.NewFakeProvider(entity.BankCodeVCB)

	cfg := cash.DefaultGatewayConfig(entity.BankCodeVCB)
	cfg.PollInterval = 5 * time.Millisecond
	cfg.TerminalTimeout = 2 * time.Second

	return cash.NewBankGatewayService(provider, instrRepo, subRepo, cashRepo, cfg), provider, subRepo, cashRepo, instrRepo
}

// seedApprovedDT60 gieo sổ cái: sub-account đã phong tỏa PendingWithdrawBank + DT60 APPROVED chờ execute.
func seedApprovedDT60(t *testing.T, subRepo *inmemory.InMemorySubAccountRepository, cashRepo *inmemory.InMemoryCashTransactionRepository, transID int64, subNo string, withdrawAmt decimal.Decimal) *entity.CashTransaction {
	t.Helper()
	sub := &entity.SubAccount{
		SubAccountNo:        subNo,
		CashBalanceTVKD:     decimal.NewFromInt(50_000_000).Sub(withdrawAmt),
		PendingWithdrawBank: withdrawAmt,
		VersionID:           1,
		Status:              "ACTIVE",
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
	}
	require.NoError(t, subRepo.Save(context.Background(), sub))

	tx := &entity.CashTransaction{
		TransID:            transID,
		SubAccountNo:       subNo,
		TransCode:          entity.TransCodeDT60,
		Status:             entity.TransStatusApproved,
		Amount:             withdrawAmt,
		BeneficiaryAccount: "19034567890012",
		BeneficiaryBank:    "Techcombank",
		BeneficiaryName:    "NGUYEN VAN A",
		MakerID:            "MAKER_TELLER",
		CreatedAt:          time.Now(),
	}
	require.NoError(t, cashRepo.Save(context.Background(), tx))
	return tx
}

// AC-1: settle → gạch nợ PendingWithdrawBank (optimistic lock) + post DT62/COMPLETED + BankRefNo; elapsed < 45s.
func TestBankGatewayService_ExecuteAfterApproval_SettlesAndPostsDT62(t *testing.T) {
	ctx := context.Background()
	gw, _, subRepo, cashRepo, instrRepo := gwFixture(t)

	amt := decimal.NewFromInt(25_000_000)
	tx := seedApprovedDT60(t, subRepo, cashRepo, 6001, "045C-GW1", amt)

	start := time.Now()
	done, err := gw.ExecuteAfterApproval(ctx, tx)
	require.NoError(t, err)
	elapsed := time.Since(start)
	assert.Less(t, elapsed, 45*time.Second, "DT60 approve -> DT62 settle phải < 1 phút")

	// DT62 COMPLETED + BankRefNo
	assert.Equal(t, entity.TransCodeDT62, done.TransCode)
	assert.Equal(t, entity.TransStatusCompleted, done.Status)
	require.NotNil(t, done.BankRefNo)
	assert.NotEmpty(t, *done.BankRefNo)

	// Sổ cái khớp: PendingWithdrawBank = 0, VersionID tăng, tiền không bị nhân bản
	sub, err := subRepo.FindBySubAccountNo(ctx, tx.SubAccountNo)
	require.NoError(t, err)
	assert.True(t, sub.PendingWithdrawBank.IsZero())
	assert.True(t, sub.CashBalanceTVKD.Equal(decimal.NewFromInt(25_000_000)))
	assert.Equal(t, int64(2), sub.VersionID)

	// Chỉ 1 instruction duy nhất, đã SETTLED, có BankRefNo
	instr, err := instrRepo.FindByIdempotencyKey(ctx, "DT60-6001")
	require.NoError(t, err)
	assert.Equal(t, entity.BankTxSettled, instr.Status)
	require.NotNil(t, instr.BankRefNo)
	assert.NotEmpty(t, *instr.BankRefNo)
}

// AC-2: gọi lại ExecuteAfterApproval với cùng tx → không post DT62 lần 2, số dư không đổi, vẫn 1 instruction.
func TestBankGatewayService_ExecuteAfterApproval_IdempotentNoDoublePost(t *testing.T) {
	ctx := context.Background()
	gw, _, subRepo, cashRepo, instrRepo := gwFixture(t)

	amt := decimal.NewFromInt(25_000_000)
	tx := seedApprovedDT60(t, subRepo, cashRepo, 6002, "045C-GW2", amt)

	_, err := gw.ExecuteAfterApproval(ctx, tx)
	require.NoError(t, err)

	// Lần 2: cùng tx object (vẫn APPROVED trên tay caller) — guard phải chặn double-post
	_, err = gw.ExecuteAfterApproval(ctx, tx)
	require.NoError(t, err)

	sub, err := subRepo.FindBySubAccountNo(ctx, tx.SubAccountNo)
	require.NoError(t, err)
	assert.True(t, sub.PendingWithdrawBank.IsZero())
	assert.Equal(t, int64(2), sub.VersionID, "version_id không được tăng lần 2")

	store, err := cashRepo.FindByID(ctx, tx.TransID)
	require.NoError(t, err)
	assert.Equal(t, entity.TransStatusCompleted, store.Status)
	assert.Equal(t, entity.TransCodeDT62, store.TransCode)

	instrs, err := instrRepo.FindByStatus(ctx, entity.BankTxSettled)
	require.NoError(t, err)
	assert.Len(t, instrs, 1, "chỉ đúng 1 instruction cho 1 DT60")
}

// preIssueInFlight mô phỏng instruction đã phát tới ngân hàng (có ProviderRef, SUBMITTED) trước khi execute/resume.
// Quan trọng: FakeProvider.IssueInstruction TẠO outcome mặc định khi issue — nên phải issue trước rồi mới cấu hình
// SettleAfter/SetOutcome theo ref; nếu cấu hình trước issue sẽ bị ghi đè.
func preIssueInFlight(t *testing.T, ctx context.Context, instrRepo *inmemory.InMemoryBankInstructionRepository, provider *bank.FakeProvider, key string, transID int64, subNo string, amt decimal.Decimal) string {
	t.Helper()
	instr := &entity.BankInstruction{
		IdempotencyKey: key,
		CashTransID:    transID,
		SubAccountNo:   subNo,
		Amount:         amt,
		BankCode:       entity.BankCodeVCB,
		Status:         entity.BankTxPending,
		CreatedAt:      time.Now(),
	}
	require.NoError(t, instrRepo.Save(ctx, instr))
	ref, err := provider.IssueInstruction(ctx, instr)
	require.NoError(t, err)
	instr.ProviderRef = &ref
	instr.Status = entity.BankTxSubmitted
	require.NoError(t, instrRepo.Update(ctx, instr))
	return ref
}

// Poll nhiều vòng: settle sau 3 lượt QueryStatus vẫn hoàn tất DT62.
func TestBankGatewayService_ExecuteAfterApproval_SettleAfterPolls(t *testing.T) {
	ctx := context.Background()
	gw, provider, subRepo, cashRepo, instrRepo := gwFixture(t)

	amt := decimal.NewFromInt(20_000_000)
	tx := seedApprovedDT60(t, subRepo, cashRepo, 6003, "045C-GW3", amt)

	// Instruction đã ở ngân hàng (ref deterministic) — ngân hàng settle sau 3 lượt poll
	ref := preIssueInFlight(t, ctx, instrRepo, provider, "DT60-6003", tx.TransID, tx.SubAccountNo, amt)
	provider.SettleAfter(ref, 3)

	done, err := gw.ExecuteAfterApproval(ctx, tx)
	require.NoError(t, err)
	assert.Equal(t, entity.TransCodeDT62, done.TransCode)
	assert.Equal(t, entity.TransStatusCompleted, done.Status)

	sub, err := subRepo.FindBySubAccountNo(ctx, tx.SubAccountNo)
	require.NoError(t, err)
	assert.True(t, sub.PendingWithdrawBank.IsZero())
}

// AC-3: ngân hàng báo FAILED → park: tx giữ APPROVED, tiền vẫn PendingWithdrawBank, instruction FAILED + LastError.
func TestBankGatewayService_ExecuteAfterApproval_FailParks(t *testing.T) {
	ctx := context.Background()
	gw, provider, subRepo, cashRepo, instrRepo := gwFixture(t)

	amt := decimal.NewFromInt(25_000_000)
	tx := seedApprovedDT60(t, subRepo, cashRepo, 6004, "045C-GW4", amt)
	provider.FailNext(1)

	_, err := gw.ExecuteAfterApproval(ctx, tx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "FAILED")

	// Không đảo sổ: tx APPROVED, tiền vẫn phong tỏa
	stored, err := cashRepo.FindByID(ctx, tx.TransID)
	require.NoError(t, err)
	assert.Equal(t, entity.TransStatusApproved, stored.Status)
	assert.Equal(t, entity.TransCodeDT60, stored.TransCode)

	sub, err := subRepo.FindBySubAccountNo(ctx, tx.SubAccountNo)
	require.NoError(t, err)
	assert.True(t, sub.PendingWithdrawBank.Equal(amt), "không auto-reversal")
	assert.Equal(t, int64(1), sub.VersionID, "không đổi số dư khi park")

	instr, err := instrRepo.FindByIdempotencyKey(ctx, "DT60-6004")
	require.NoError(t, err)
	assert.Equal(t, entity.BankTxFailed, instr.Status)
	assert.NotEmpty(t, instr.LastError)
}

// Timeout: instruction chưa terminal trong hạn → in-flight, instruction giữ SUBMITTED, tx APPROVED.
func TestBankGatewayService_ExecuteAfterApproval_TimeoutKeepsInFlight(t *testing.T) {
	ctx := context.Background()
	_, provider, subRepo, cashRepo, instrRepo := gwFixture(t)

	amt := decimal.NewFromInt(25_000_000)
	tx := seedApprovedDT60(t, subRepo, cashRepo, 6005, "045C-GW5", amt)

	// Instruction đã gửi ngân hàng nhưng chưa settle trong hạn → timeout → in-flight (không đảo sổ)
	ref := preIssueInFlight(t, ctx, instrRepo, provider, "DT60-6005", tx.TransID, tx.SubAccountNo, amt)
	provider.SettleAfter(ref, 1000)

	cfg := cash.DefaultGatewayConfig(entity.BankCodeVCB)
	cfg.PollInterval = 5 * time.Millisecond
	cfg.TerminalTimeout = 120 * time.Millisecond
	fastGw := cash.NewBankGatewayService(provider, instrRepo, subRepo, cashRepo, cfg)

	_, err := fastGw.ExecuteAfterApproval(ctx, tx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "in-flight")

	stored, err := cashRepo.FindByID(ctx, tx.TransID)
	require.NoError(t, err)
	assert.Equal(t, entity.TransStatusApproved, stored.Status)

	sub, err := subRepo.FindBySubAccountNo(ctx, tx.SubAccountNo)
	require.NoError(t, err)
	assert.True(t, sub.PendingWithdrawBank.Equal(amt), "không đảo sổ khi timeout")

	instr, err := instrRepo.FindByIdempotencyKey(ctx, "DT60-6005")
	require.NoError(t, err)
	assert.Equal(t, entity.BankTxSubmitted, instr.Status, "in-flight giữ SUBMITTED chờ resume")
}

// AC-4: restart → ResumeInFlight poll lại instruction SUBMITTED và settle đúng 1 lần (exactly-once).
func TestBankGatewayService_ResumeInFlight_SettlesExactlyOnce(t *testing.T) {
	ctx := context.Background()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	cashRepo := inmemory.NewInMemoryCashTransactionRepository()
	instrRepo := inmemory.NewInMemoryBankInstructionRepository()
	provider := bank.NewFakeProvider(entity.BankCodeVCB)

	amt := decimal.NewFromInt(20_000_000)
	tx := seedApprovedDT60(t, subRepo, cashRepo, 6006, "045C-GW6", amt)

	// Mô phỏng crash giữa chừng: instruction đã SUBMITTED có ProviderRef, chưa settle
	preIssueInFlight(t, ctx, instrRepo, provider, "DT60-6006", tx.TransID, tx.SubAccountNo, amt)

	// Service mới trên cùng repos (restart) → resume
	cfg := cash.DefaultGatewayConfig(entity.BankCodeVCB)
	cfg.PollInterval = 5 * time.Millisecond
	cfg.TerminalTimeout = 2 * time.Second
	restarted := cash.NewBankGatewayService(provider, instrRepo, subRepo, cashRepo, cfg)

	n, err := restarted.ResumeInFlight(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, n)

	stored, err := cashRepo.FindByID(ctx, tx.TransID)
	require.NoError(t, err)
	assert.Equal(t, entity.TransCodeDT62, stored.TransCode)
	assert.Equal(t, entity.TransStatusCompleted, stored.Status)
	require.NotNil(t, stored.BankRefNo)

	sub, err := subRepo.FindBySubAccountNo(ctx, tx.SubAccountNo)
	require.NoError(t, err)
	assert.True(t, sub.PendingWithdrawBank.IsZero())
	assert.Equal(t, int64(2), sub.VersionID)

	// Resume lần 2: không còn SUBMITTED → 0, không double-post
	n2, err := restarted.ResumeInFlight(ctx)
	require.NoError(t, err)
	assert.Zero(t, n2)

	sub2, err := subRepo.FindBySubAccountNo(ctx, tx.SubAccountNo)
	require.NoError(t, err)
	assert.Equal(t, int64(2), sub2.VersionID, "không post lần 2")

	instrs, err := instrRepo.FindByStatus(ctx, entity.BankTxSettled)
	require.NoError(t, err)
	assert.Len(t, instrs, 1)
}

// ExecuteAfterApproval chỉ nhận tx APPROVED — từ chối PENDING_APPROVAL/COMPLETED sai ngữ cảnh.
func TestBankGatewayService_ExecuteAfterApproval_RejectsNonApproved(t *testing.T) {
	ctx := context.Background()
	gw, _, _, cashRepo, _ := gwFixture(t)

	tx := &entity.CashTransaction{
		TransID:      6007,
		SubAccountNo: "045C-GW7",
		TransCode:    entity.TransCodeDT60,
		Status:       entity.TransStatusPendingApproval, // chưa approve
		Amount:       decimal.NewFromInt(10_000_000),
		MakerID:      "MAKER",
		CreatedAt:    time.Now(),
	}
	require.NoError(t, cashRepo.Save(ctx, tx))

	_, err := gw.ExecuteAfterApproval(ctx, tx)
	require.Error(t, err)
	assert.True(t, strings.Contains(err.Error(), "must be APPROVED"))
}
