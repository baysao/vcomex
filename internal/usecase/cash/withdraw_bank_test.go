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
	"fcom-trading-platform/internal/usecase/cash"
)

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

	uc := cash.NewWithdrawBankUseCase(subRepo, cashRepo)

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

	uc := cash.NewWithdrawBankUseCase(subRepo, cashRepo)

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

	uc := cash.NewWithdrawBankUseCase(subRepo, cashRepo)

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
