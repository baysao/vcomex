package cash_test

import (
	"context"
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

// newTestGateway dựng WithdrawBankUseCase với gateway fake-provider VCB (auto-settle) + instr repo in-memory.
func newTestGateway(subRepo *inmemory.InMemorySubAccountRepository, cashRepo *inmemory.InMemoryCashTransactionRepository, provider *bank.FakeProvider) (*cash.WithdrawBankUseCase, *inmemory.InMemoryBankInstructionRepository) {
	instrRepo := inmemory.NewInMemoryBankInstructionRepository()
	gw := cash.NewBankGatewayService(provider, instrRepo, subRepo, cashRepo, cash.DefaultGatewayConfig(entity.BankCodeVCB))
	return cash.NewWithdrawBankUseCase(subRepo, cashRepo, gw), instrRepo
}

func TestWithdrawBankUseCase_SuccessLifecycle_DT60_DT62(t *testing.T) {
	ctx := context.Background()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	cashRepo := inmemory.NewInMemoryCashTransactionRepository()

	subAcc := &entity.SubAccount{
		SubAccountNo:        "045C-BANK",
		CashBalanceTVKD:     decimal.NewFromInt(50_000_000),
		PendingWithdrawBank: decimal.Zero,
		VersionID:           1,
		Status:              "ACTIVE",
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
	}
	require.NoError(t, subRepo.Save(ctx, subAcc))

	uc, _ := newTestGateway(subRepo, cashRepo, bank.NewFakeProvider(entity.BankCodeVCB))

	// Bước 1: Lập YC rút 25,000,000 VND ra tài khoản ngân hàng thụ hưởng (DT60)
	withdrawAmt := decimal.NewFromInt(25_000_000)
	tx, err := uc.InitiateWithdraw(ctx, cash.InitiateWithdrawBankInput{
		TransID:       4001,
		SubAccountNo:  subAcc.SubAccountNo,
		Amount:        withdrawAmt,
		BankAccountNo: "19034567890012",
		BankName:      "Techcombank",
		MakerID:       "MAKER_TELLER",
		Description:   "Khách hàng yêu cầu rút tiền về STK chính chủ",
	})
	require.NoError(t, err)
	assert.Equal(t, entity.TransCodeDT60, tx.TransCode)
	assert.Equal(t, entity.TransStatusPendingApproval, tx.Status)

	// Kiểm tra số dư trung gian: TVKD giảm còn 25M, PendingWithdrawBank tăng 25M, VersionID = 2
	sub, err := subRepo.FindBySubAccountNo(ctx, subAcc.SubAccountNo)
	require.NoError(t, err)
	assert.True(t, sub.CashBalanceTVKD.Equal(decimal.NewFromInt(25_000_000)))
	assert.True(t, sub.PendingWithdrawBank.Equal(withdrawAmt))
	assert.Equal(t, int64(2), sub.VersionID)

	// Bước 2: Maker tự duyệt -> BỊ TỪ CHỐI
	_, err = uc.ApproveWithdraw(ctx, cash.ApproveWithdrawBankInput{
		TransID:   tx.TransID,
		CheckerID: "MAKER_TELLER",
	})
	assert.ErrorIs(t, err, entity.ErrUnauthorizedChecker)

	// Bước 3: Checker phê duyệt sau khi Bank Gateway xác nhận (DT62)
	approvedTx, err := uc.ApproveWithdraw(ctx, cash.ApproveWithdrawBankInput{
		TransID:   tx.TransID,
		CheckerID: "CHECKER_OFFICER",
	})
	require.NoError(t, err)
	assert.Equal(t, entity.TransCodeDT62, approvedTx.TransCode)
	assert.Equal(t, entity.TransStatusCompleted, approvedTx.Status)
	require.NotNil(t, approvedTx.BankRefNo, "DT62 phải ghi BankRefNo từ gateway")
	assert.NotEmpty(t, *approvedTx.BankRefNo)

	// Kiểm tra số dư hoàn tất: PendingWithdrawBank về 0, TVKD = 25M, VersionID = 3
	finalSub, err := subRepo.FindBySubAccountNo(ctx, subAcc.SubAccountNo)
	require.NoError(t, err)
	assert.True(t, finalSub.CashBalanceTVKD.Equal(decimal.NewFromInt(25_000_000)))
	assert.True(t, finalSub.PendingWithdrawBank.IsZero())
	assert.Equal(t, int64(3), finalSub.VersionID)
}

func TestWithdrawBankUseCase_Reject_DT61(t *testing.T) {
	ctx := context.Background()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	cashRepo := inmemory.NewInMemoryCashTransactionRepository()

	subAcc := &entity.SubAccount{
		SubAccountNo:    "045C-BANK-REJ",
		CashBalanceTVKD: decimal.NewFromInt(30_000_000),
		VersionID:       1,
		Status:          "ACTIVE",
	}
	require.NoError(t, subRepo.Save(ctx, subAcc))

	uc := cash.NewWithdrawBankUseCase(subRepo, cashRepo, nil)

	tx, err := uc.InitiateWithdraw(ctx, cash.InitiateWithdrawBankInput{
		TransID:       4002,
		SubAccountNo:  subAcc.SubAccountNo,
		Amount:        decimal.NewFromInt(10_000_000),
		BankAccountNo: "0011002233",
		BankName:      "Vietcombank",
		MakerID:       "MAKER_01",
	})
	require.NoError(t, err)

	rejectedTx, err := uc.RejectWithdraw(ctx, cash.RejectWithdrawBankInput{
		TransID:      tx.TransID,
		CheckerID:    "CHECKER_02",
		RejectReason: "Tên chủ tài khoản ngân hàng không khớp CCCD",
	})
	require.NoError(t, err)
	assert.Equal(t, entity.TransCodeDT61, rejectedTx.TransCode)
	assert.Equal(t, entity.TransStatusRejected, rejectedTx.Status)

	// Hoàn trả 100% tiền về TVKD: 30M
	sub, err := subRepo.FindBySubAccountNo(ctx, subAcc.SubAccountNo)
	require.NoError(t, err)
	assert.True(t, sub.CashBalanceTVKD.Equal(decimal.NewFromInt(30_000_000)))
	assert.True(t, sub.PendingWithdrawBank.IsZero())
	assert.Equal(t, int64(3), sub.VersionID)
}

func TestWithdrawBankUseCase_ErrorCases(t *testing.T) {
	ctx := context.Background()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	cashRepo := inmemory.NewInMemoryCashTransactionRepository()

	subAcc := &entity.SubAccount{
		SubAccountNo:    "045C-ERR-WBANK",
		CashBalanceTVKD: decimal.NewFromInt(40_000_000),
		VersionID:       1,
		Status:          "ACTIVE",
	}
	require.NoError(t, subRepo.Save(ctx, subAcc))

	uc, _ := newTestGateway(subRepo, cashRepo, bank.NewFakeProvider(entity.BankCodeVCB))

	// 1. Invalid Amount (<= 0)
	_, err := uc.InitiateWithdraw(ctx, cash.InitiateWithdrawBankInput{
		SubAccountNo: subAcc.SubAccountNo,
		Amount:       decimal.Zero,
	})
	assert.ErrorIs(t, err, entity.ErrInvalidAmount)

	// 2. SubAccount Not Found
	_, err = uc.InitiateWithdraw(ctx, cash.InitiateWithdrawBankInput{
		SubAccountNo: "NON-EXISTENT",
		Amount:       decimal.NewFromInt(1_000_000),
	})
	assert.Error(t, err)

	// 3. Insufficient balance on TVKD
	_, err = uc.InitiateWithdraw(ctx, cash.InitiateWithdrawBankInput{
		SubAccountNo: subAcc.SubAccountNo,
		Amount:       decimal.NewFromInt(50_000_000), // > 40M
	})
	assert.Error(t, err)

	// 4. Approve on non-existent transaction
	_, err = uc.ApproveWithdraw(ctx, cash.ApproveWithdrawBankInput{
		TransID:   777777,
		CheckerID: "CHECKER",
	})
	assert.Error(t, err)

	// 5. Reject on non-existent transaction
	_, err = uc.RejectWithdraw(ctx, cash.RejectWithdrawBankInput{
		TransID:   777777,
		CheckerID: "CHECKER",
	})
	assert.Error(t, err)

	// 6. Maker-checker rule on Reject
	tx, err := uc.InitiateWithdraw(ctx, cash.InitiateWithdrawBankInput{
		TransID:      4099,
		SubAccountNo: subAcc.SubAccountNo,
		Amount:       decimal.NewFromInt(10_000_000),
		MakerID:      "MAKER_SAME",
	})
	require.NoError(t, err)

	_, err = uc.RejectWithdraw(ctx, cash.RejectWithdrawBankInput{
		TransID:   tx.TransID,
		CheckerID: "MAKER_SAME",
	})
	assert.ErrorIs(t, err, entity.ErrUnauthorizedChecker)

	// 7. Maker-checker rule on Approve
	_, err = uc.ApproveWithdraw(ctx, cash.ApproveWithdrawBankInput{
		TransID:   tx.TransID,
		CheckerID: "MAKER_SAME",
	})
	assert.ErrorIs(t, err, entity.ErrUnauthorizedChecker)

	// Approve successfully
	_, err = uc.ApproveWithdraw(ctx, cash.ApproveWithdrawBankInput{
		TransID:   tx.TransID,
		CheckerID: "CHECKER_DIFF",
	})
	require.NoError(t, err)

	// Try approving completed transaction
	_, err = uc.ApproveWithdraw(ctx, cash.ApproveWithdrawBankInput{
		TransID:   tx.TransID,
		CheckerID: "CHECKER_DIFF_2",
	})
	assert.Error(t, err)

	// Try rejecting completed transaction
	_, err = uc.RejectWithdraw(ctx, cash.RejectWithdrawBankInput{
		TransID:   tx.TransID,
		CheckerID: "CHECKER_DIFF_2",
	})
	assert.Error(t, err)
}

// AC-3 (đường WithdrawBankUseCase): ngân hàng báo FAILED → approve trả error, tx giữ APPROVED,
// tiền park ở PendingWithdrawBank (không auto-reversal), instruction FAILED + LastError.
func TestWithdrawBankUseCase_ApproveWithdraw_FailNextParks(t *testing.T) {
	ctx := context.Background()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	cashRepo := inmemory.NewInMemoryCashTransactionRepository()

	subAcc := &entity.SubAccount{
		SubAccountNo:    "045C-BANK-FAIL",
		CashBalanceTVKD: decimal.NewFromInt(50_000_000),
		VersionID:       1,
		Status:          "ACTIVE",
	}
	require.NoError(t, subRepo.Save(ctx, subAcc))

	provider := bank.NewFakeProvider(entity.BankCodeVCB)
	provider.FailNext(1)
	uc, instrRepo := newTestGateway(subRepo, cashRepo, provider)

	tx, err := uc.InitiateWithdraw(ctx, cash.InitiateWithdrawBankInput{
		TransID:       4101,
		SubAccountNo:  subAcc.SubAccountNo,
		Amount:        decimal.NewFromInt(20_000_000),
		BankAccountNo: "19034567890012",
		BankName:      "Techcombank",
		MakerID:       "MAKER_03",
	})
	require.NoError(t, err)

	// Checker duyệt → gateway poll thấy FAILED → park, approve trả error mô tả
	_, err = uc.ApproveWithdraw(ctx, cash.ApproveWithdrawBankInput{
		TransID:   tx.TransID,
		CheckerID: "CHECKER_03",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "FAILED")

	// tx vẫn APPROVED (chỉ duyệt — chưa post DT62)
	stored, err := cashRepo.FindByID(ctx, tx.TransID)
	require.NoError(t, err)
	assert.Equal(t, entity.TransStatusApproved, stored.Status)
	assert.Equal(t, entity.TransCodeDT60, stored.TransCode)

	// Số dư park: PendingWithdrawBank giữ 20M, TVKD giữ 30M (không đảo sổ)
	sub, err := subRepo.FindBySubAccountNo(ctx, subAcc.SubAccountNo)
	require.NoError(t, err)
	assert.True(t, sub.PendingWithdrawBank.Equal(decimal.NewFromInt(20_000_000)))
	assert.True(t, sub.CashBalanceTVKD.Equal(decimal.NewFromInt(30_000_000)))
	assert.Equal(t, int64(2), sub.VersionID)

	// instruction FAILED + LastError rõ ràng cho can thiệp thủ công
	instr, err := instrRepo.FindByIdempotencyKey(ctx, "DT60-4101")
	require.NoError(t, err)
	assert.Equal(t, entity.BankTxFailed, instr.Status)
	assert.NotEmpty(t, instr.LastError)
}
