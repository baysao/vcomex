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

func TestDepositMXVUseCase_SuccessLifecycle_DT02_DT04(t *testing.T) {
	ctx := context.Background()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	cashRepo := inmemory.NewInMemoryCashTransactionRepository()

	subAcc := &entity.SubAccount{
		SubAccountNo:      "045C000123-1",
		AccountNumber:     "045C000123",
		SubAccountType:    entity.SubAccountStandard,
		CashBalanceTVKD:   decimal.NewFromInt(100_000_000), // 100M VND
		CashBalanceMXV:    decimal.Zero,
		PendingDepositMXV: decimal.Zero,
		VersionID:         1,
		Status:            "ACTIVE",
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}
	require.NoError(t, subRepo.Save(ctx, subAcc))

	uc := cash.NewDepositMXVUseCase(subRepo, cashRepo)

	// Bước 1: Maker lập YC nộp 50,000,000 VND lên MXV (DT02)
	depositAmt := decimal.NewFromInt(50_000_000)
	tx, err := uc.InitiateDeposit(ctx, cash.InitiateDepositMXVInput{
		TransID:      1001,
		SubAccountNo: subAcc.SubAccountNo,
		Amount:       depositAmt,
		MakerID:      "MAKER_01",
		Description:  "Nộp tiền ký quỹ MXV",
	})
	require.NoError(t, err)
	assert.Equal(t, entity.TransCodeDT02, tx.TransCode)
	assert.Equal(t, entity.TransStatusPendingApproval, tx.Status)

	// Kiểm tra số dư trung gian: TVKD giảm còn 50M, PendingDepositMXV tăng 50M, VersionID = 2
	updatedSub, err := subRepo.FindBySubAccountNo(ctx, subAcc.SubAccountNo)
	require.NoError(t, err)
	assert.True(t, updatedSub.CashBalanceTVKD.Equal(decimal.NewFromInt(50_000_000)))
	assert.True(t, updatedSub.PendingDepositMXV.Equal(depositAmt))
	assert.True(t, updatedSub.CashBalanceMXV.IsZero())
	assert.Equal(t, int64(2), updatedSub.VersionID)

	// Bước 2: Maker tự duyệt -> BỊ TỪ CHỐI (Maker-Checker violation)
	_, err = uc.ApproveDeposit(ctx, cash.ApproveDepositMXVInput{
		TransID:   1001,
		CheckerID: "MAKER_01", // Trùng maker
	})
	assert.ErrorIs(t, err, entity.ErrUnauthorizedChecker)

	// Bước 3: Checker độc lập phê duyệt (DT04)
	approvedTx, err := uc.ApproveDeposit(ctx, cash.ApproveDepositMXVInput{
		TransID:   1001,
		CheckerID: "CHECKER_99",
	})
	require.NoError(t, err)
	assert.Equal(t, entity.TransCodeDT04, approvedTx.TransCode)
	assert.Equal(t, entity.TransStatusCompleted, approvedTx.Status)
	assert.NotNil(t, approvedTx.ApprovedAt)

	// Kiểm tra số dư cuối cùng: PendingDepositMXV về 0, CashBalanceMXV = 50M, VersionID = 3
	finalSub, err := subRepo.FindBySubAccountNo(ctx, subAcc.SubAccountNo)
	require.NoError(t, err)
	assert.True(t, finalSub.CashBalanceTVKD.Equal(decimal.NewFromInt(50_000_000)))
	assert.True(t, finalSub.PendingDepositMXV.IsZero())
	assert.True(t, finalSub.CashBalanceMXV.Equal(depositAmt))
	assert.Equal(t, int64(3), finalSub.VersionID)
}

func TestDepositMXVUseCase_Reject_DT03(t *testing.T) {
	ctx := context.Background()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	cashRepo := inmemory.NewInMemoryCashTransactionRepository()

	subAcc := &entity.SubAccount{
		SubAccountNo:    "045C-REJECT",
		CashBalanceTVKD: decimal.NewFromInt(80_000_000),
		VersionID:       1,
		Status:          "ACTIVE",
	}
	require.NoError(t, subRepo.Save(ctx, subAcc))

	uc := cash.NewDepositMXVUseCase(subRepo, cashRepo)

	// Lập yêu cầu nộp 30M
	tx, err := uc.InitiateDeposit(ctx, cash.InitiateDepositMXVInput{
		TransID:      2001,
		SubAccountNo: subAcc.SubAccountNo,
		Amount:       decimal.NewFromInt(30_000_000),
		MakerID:      "MAKER_01",
	})
	require.NoError(t, err)

	// Checker từ chối với lý do tài khoản MXV bảo trì (DT03)
	rejectedTx, err := uc.RejectDeposit(ctx, cash.RejectDepositMXVInput{
		TransID:      tx.TransID,
		CheckerID:    "CHECKER_02",
		RejectReason: "MXV EOD Maintenance",
	})
	require.NoError(t, err)
	assert.Equal(t, entity.TransCodeDT03, rejectedTx.TransCode)
	assert.Equal(t, entity.TransStatusRejected, rejectedTx.Status)

	// Tiền phải được hoàn lại 100% về số dư TVKD: 80M
	sub, err := subRepo.FindBySubAccountNo(ctx, subAcc.SubAccountNo)
	require.NoError(t, err)
	assert.True(t, sub.CashBalanceTVKD.Equal(decimal.NewFromInt(80_000_000)))
	assert.True(t, sub.PendingDepositMXV.IsZero())
	assert.Equal(t, int64(3), sub.VersionID)
}

func TestDepositMXVUseCase_ErrorCases(t *testing.T) {
	ctx := context.Background()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	cashRepo := inmemory.NewInMemoryCashTransactionRepository()

	subAcc := &entity.SubAccount{
		SubAccountNo:    "045C-ERR",
		CashBalanceTVKD: decimal.NewFromInt(50_000_000),
		VersionID:       1,
		Status:          "ACTIVE",
	}
	require.NoError(t, subRepo.Save(ctx, subAcc))

	uc := cash.NewDepositMXVUseCase(subRepo, cashRepo)

	// 1. Invalid Amount (<= 0)
	_, err := uc.InitiateDeposit(ctx, cash.InitiateDepositMXVInput{
		SubAccountNo: subAcc.SubAccountNo,
		Amount:       decimal.Zero,
	})
	assert.ErrorIs(t, err, entity.ErrInvalidAmount)

	// 2. SubAccount Not Found
	_, err = uc.InitiateDeposit(ctx, cash.InitiateDepositMXVInput{
		SubAccountNo: "NON-EXISTENT",
		Amount:       decimal.NewFromInt(1_000_000),
	})
	assert.Error(t, err)

	// 3. Insufficient Balance
	_, err = uc.InitiateDeposit(ctx, cash.InitiateDepositMXVInput{
		SubAccountNo: subAcc.SubAccountNo,
		Amount:       decimal.NewFromInt(100_000_000), // > 50M
	})
	assert.Error(t, err)

	// 4. Approve on non-existent transaction
	_, err = uc.ApproveDeposit(ctx, cash.ApproveDepositMXVInput{
		TransID:   999999,
		CheckerID: "CHECKER",
	})
	assert.Error(t, err)

	// 5. Reject on non-existent transaction
	_, err = uc.RejectDeposit(ctx, cash.RejectDepositMXVInput{
		TransID:   999999,
		CheckerID: "CHECKER",
	})
	assert.Error(t, err)

	// 6. Maker-checker rule on Reject
	tx, err := uc.InitiateDeposit(ctx, cash.InitiateDepositMXVInput{
		TransID:      2099,
		SubAccountNo: subAcc.SubAccountNo,
		Amount:       decimal.NewFromInt(10_000_000),
		MakerID:      "MAKER_SAME",
	})
	require.NoError(t, err)

	_, err = uc.RejectDeposit(ctx, cash.RejectDepositMXVInput{
		TransID:   tx.TransID,
		CheckerID: "MAKER_SAME",
	})
	assert.ErrorIs(t, err, entity.ErrUnauthorizedChecker)

	// 7. Approve on already completed transaction
	_, err = uc.ApproveDeposit(ctx, cash.ApproveDepositMXVInput{
		TransID:   tx.TransID,
		CheckerID: "CHECKER_DIFF",
	})
	require.NoError(t, err)

	// Try approving again -> must fail
	_, err = uc.ApproveDeposit(ctx, cash.ApproveDepositMXVInput{
		TransID:   tx.TransID,
		CheckerID: "CHECKER_DIFF_2",
	})
	assert.Error(t, err)

	// Try rejecting completed transaction -> must fail
	_, err = uc.RejectDeposit(ctx, cash.RejectDepositMXVInput{
		TransID:   tx.TransID,
		CheckerID: "CHECKER_DIFF_2",
	})
	assert.Error(t, err)
}
