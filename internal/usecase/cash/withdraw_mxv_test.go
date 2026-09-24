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
	"fcom-trading-platform/internal/usecase/margin"
)

// mock adapters for withdraw_mxv tests
type mockMarketData struct {
	prices map[string]decimal.Decimal
}

func (m *mockMarketData) GetLatestPrice(_ context.Context, code string) (decimal.Decimal, error) {
	return m.prices[code], nil
}

func (m *mockMarketData) GetPriceRange(_ context.Context, code string) (decimal.Decimal, decimal.Decimal, error) {
	return decimal.Zero, decimal.Zero, nil
}

type mockFX struct{}

func (m *mockFX) GetRate(_ context.Context, _, _ string) (decimal.Decimal, error) {
	return decimal.NewFromInt(25000), nil // 25,000 VND/USD
}

func TestWithdrawMXVUseCase_SuccessLifecycle_DT31_DT33(t *testing.T) {
	ctx := context.Background()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	cashRepo := inmemory.NewInMemoryCashTransactionRepository()
	posRepo := inmemory.NewInMemoryPositionRepository()
	marketData := &mockMarketData{prices: map[string]decimal.Decimal{}}
	fxPort := &mockFX{}

	marginEngine := margin.NewMarginEngineService(subRepo, posRepo, marketData, fxPort)
	uc := cash.NewWithdrawMXVUseCase(subRepo, cashRepo, marginEngine)

	subAcc := &entity.SubAccount{
		SubAccountNo:       "045C-WITHDRAW",
		CashBalanceTVKD:    decimal.NewFromInt(10_000_000),
		CashBalanceMXV:     decimal.NewFromInt(50_000_000),
		PendingWithdrawMXV: decimal.Zero,
		VersionID:          1,
		Status:             "ACTIVE",
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}
	require.NoError(t, subRepo.Save(ctx, subAcc))

	// Rút 20,000,000 VND từ MXV về TVKD (không có vị thế mở -> hợp lệ)
	withdrawAmt := decimal.NewFromInt(20_000_000)
	tx, err := uc.InitiateWithdraw(ctx, cash.InitiateWithdrawMXVInput{
		TransID:      3001,
		SubAccountNo: subAcc.SubAccountNo,
		Amount:       withdrawAmt,
		MakerID:      "MAKER_01",
		Description:  "Rút tiền ký quỹ MXV về TVKD",
	})
	require.NoError(t, err)
	assert.Equal(t, entity.TransCodeDT31, tx.TransCode)
	assert.Equal(t, entity.TransStatusPendingApproval, tx.Status)

	// Kiểm tra số dư trung gian: MXV giảm còn 30M, PendingWithdrawMXV = 20M, VersionID = 2
	sub, err := subRepo.FindBySubAccountNo(ctx, subAcc.SubAccountNo)
	require.NoError(t, err)
	assert.True(t, sub.CashBalanceMXV.Equal(decimal.NewFromInt(30_000_000)))
	assert.True(t, sub.PendingWithdrawMXV.Equal(withdrawAmt))
	assert.Equal(t, int64(2), sub.VersionID)

	// Phê duyệt bởi Checker độc lập (DT33)
	approvedTx, err := uc.ApproveWithdraw(ctx, cash.ApproveWithdrawMXVInput{
		TransID:   tx.TransID,
		CheckerID: "CHECKER_99",
	})
	require.NoError(t, err)
	assert.Equal(t, entity.TransCodeDT33, approvedTx.TransCode)
	assert.Equal(t, entity.TransStatusCompleted, approvedTx.Status)

	// Kiểm tra số dư hoàn tất: TVKD tăng lên 30M, PendingWithdrawMXV về 0, VersionID = 3
	finalSub, err := subRepo.FindBySubAccountNo(ctx, subAcc.SubAccountNo)
	require.NoError(t, err)
	assert.True(t, finalSub.CashBalanceTVKD.Equal(decimal.NewFromInt(30_000_000)))
	assert.True(t, finalSub.PendingWithdrawMXV.IsZero())
	assert.True(t, finalSub.CashBalanceMXV.Equal(decimal.NewFromInt(30_000_000)))
	assert.Equal(t, int64(3), finalSub.VersionID)
}

func TestWithdrawMXVUseCase_Reject_DT32(t *testing.T) {
	ctx := context.Background()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	cashRepo := inmemory.NewInMemoryCashTransactionRepository()
	posRepo := inmemory.NewInMemoryPositionRepository()
	marginEngine := margin.NewMarginEngineService(subRepo, posRepo, &mockMarketData{prices: map[string]decimal.Decimal{}}, &mockFX{})

	subAcc := &entity.SubAccount{
		SubAccountNo:    "045C-REJECT-W",
		CashBalanceMXV:  decimal.NewFromInt(40_000_000),
		VersionID:       1,
		Status:          "ACTIVE",
	}
	require.NoError(t, subRepo.Save(ctx, subAcc))

	uc := cash.NewWithdrawMXVUseCase(subRepo, cashRepo, marginEngine)

	tx, err := uc.InitiateWithdraw(ctx, cash.InitiateWithdrawMXVInput{
		TransID:      3002,
		SubAccountNo: subAcc.SubAccountNo,
		Amount:       decimal.NewFromInt(15_000_000),
		MakerID:      "MAKER_01",
	})
	require.NoError(t, err)

	rejectedTx, err := uc.RejectWithdraw(ctx, cash.RejectWithdrawMXVInput{
		TransID:      tx.TransID,
		CheckerID:    "CHECKER_02",
		RejectReason: "Yêu cầu hủy từ phía khách hàng",
	})
	require.NoError(t, err)
	assert.Equal(t, entity.TransCodeDT32, rejectedTx.TransCode)
	assert.Equal(t, entity.TransStatusRejected, rejectedTx.Status)

	// Tiền hoàn lại vào CashBalanceMXV: 40M
	sub, err := subRepo.FindBySubAccountNo(ctx, subAcc.SubAccountNo)
	require.NoError(t, err)
	assert.True(t, sub.CashBalanceMXV.Equal(decimal.NewFromInt(40_000_000)))
	assert.True(t, sub.PendingWithdrawMXV.IsZero())
	assert.Equal(t, int64(3), sub.VersionID)
}

func TestWithdrawMXVUseCase_TC_CASH_003_MarginViolationRejection(t *testing.T) {
	ctx := context.Background()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	cashRepo := inmemory.NewInMemoryCashTransactionRepository()
	posRepo := inmemory.NewInMemoryPositionRepository()

	// Tài khoản có 50M ký quỹ MXV
	subAcc := &entity.SubAccount{
		SubAccountNo:    "045C-RISK",
		CashBalanceMXV:  decimal.NewFromInt(50_000_000),
		CashBalanceTVKD: decimal.Zero,
		Status:          "ACTIVE",
		VersionID:       1,
	}
	require.NoError(t, subRepo.Save(ctx, subAcc))

	// Có vị thế mở 1 lot, MM = $1,500 * 25,000 = 37,500,000 VND
	pos := &entity.Position{
		PositionID:              "POS-RISK",
		SubAccountNo:            subAcc.SubAccountNo,
		ContractCode:            "ZCEZ24",
		Side:                    entity.SideBuy,
		OpenQuantity:            1,
		AvgCostPrice:            decimal.NewFromInt(100),
		Multiplier:              decimal.NewFromInt(1),
		InitialMarginPerLot:     decimal.NewFromInt(1800),
		MaintenanceMarginPerLot: decimal.NewFromInt(1500),
		Currency:                "USD",
	}
	require.NoError(t, posRepo.Save(ctx, pos))

	marketData := &mockMarketData{prices: map[string]decimal.Decimal{"ZCEZ24": decimal.NewFromInt(100)}}
	fxPort := &mockFX{}
	marginEngine := margin.NewMarginEngineService(subRepo, posRepo, marketData, fxPort)

	uc := cash.NewWithdrawMXVUseCase(subRepo, cashRepo, marginEngine)

	// Thử rút 20,000,000 VND -> Sau rút còn 30M < 37.5M MM (Margin Ratio = 80% < 100%)
	// Phải bị từ chối ngay lập tức với mã lỗi ERR_CASH_003 (TC_CASH_003)
	_, err := uc.InitiateWithdraw(ctx, cash.InitiateWithdrawMXVInput{
		TransID:      3003,
		SubAccountNo: subAcc.SubAccountNo,
		Amount:       decimal.NewFromInt(20_000_000),
		MakerID:      "MAKER_01",
	})
	assert.ErrorIs(t, err, entity.ErrWithdrawalViolatesMargin)

	// Xác nhận số dư không bị thay đổi
	sub, err := subRepo.FindBySubAccountNo(ctx, subAcc.SubAccountNo)
	require.NoError(t, err)
	assert.True(t, sub.CashBalanceMXV.Equal(decimal.NewFromInt(50_000_000)))
	assert.True(t, sub.PendingWithdrawMXV.IsZero())
	assert.Equal(t, int64(1), sub.VersionID)
}

func TestWithdrawMXVUseCase_ErrorCases(t *testing.T) {
	ctx := context.Background()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	cashRepo := inmemory.NewInMemoryCashTransactionRepository()
	posRepo := inmemory.NewInMemoryPositionRepository()
	marginEngine := margin.NewMarginEngineService(subRepo, posRepo, &mockMarketData{prices: map[string]decimal.Decimal{}}, &mockFX{})

	subAcc := &entity.SubAccount{
		SubAccountNo:   "045C-ERR-WMXV",
		CashBalanceMXV: decimal.NewFromInt(40_000_000),
		VersionID:      1,
		Status:         "ACTIVE",
	}
	require.NoError(t, subRepo.Save(ctx, subAcc))

	uc := cash.NewWithdrawMXVUseCase(subRepo, cashRepo, marginEngine)

	// 1. Invalid Amount (<= 0)
	_, err := uc.InitiateWithdraw(ctx, cash.InitiateWithdrawMXVInput{
		SubAccountNo: subAcc.SubAccountNo,
		Amount:       decimal.Zero,
	})
	assert.ErrorIs(t, err, entity.ErrInvalidAmount)

	// 2. SubAccount Not Found
	_, err = uc.InitiateWithdraw(ctx, cash.InitiateWithdrawMXVInput{
		SubAccountNo: "NON-EXISTENT",
		Amount:       decimal.NewFromInt(1_000_000),
	})
	assert.Error(t, err)

	// 3. Approve on non-existent transaction
	_, err = uc.ApproveWithdraw(ctx, cash.ApproveWithdrawMXVInput{
		TransID:   888888,
		CheckerID: "CHECKER",
	})
	assert.Error(t, err)

	// 4. Reject on non-existent transaction
	_, err = uc.RejectWithdraw(ctx, cash.RejectWithdrawMXVInput{
		TransID:   888888,
		CheckerID: "CHECKER",
	})
	assert.Error(t, err)

	// 5. Maker-checker rule on Reject
	tx, err := uc.InitiateWithdraw(ctx, cash.InitiateWithdrawMXVInput{
		TransID:      3099,
		SubAccountNo: subAcc.SubAccountNo,
		Amount:       decimal.NewFromInt(10_000_000),
		MakerID:      "MAKER_SAME",
	})
	require.NoError(t, err)

	_, err = uc.RejectWithdraw(ctx, cash.RejectWithdrawMXVInput{
		TransID:   tx.TransID,
		CheckerID: "MAKER_SAME",
	})
	assert.ErrorIs(t, err, entity.ErrUnauthorizedChecker)

	// 6. Maker-checker rule on Approve
	_, err = uc.ApproveWithdraw(ctx, cash.ApproveWithdrawMXVInput{
		TransID:   tx.TransID,
		CheckerID: "MAKER_SAME",
	})
	assert.ErrorIs(t, err, entity.ErrUnauthorizedChecker)

	// Approve successfully
	_, err = uc.ApproveWithdraw(ctx, cash.ApproveWithdrawMXVInput{
		TransID:   tx.TransID,
		CheckerID: "CHECKER_DIFF",
	})
	require.NoError(t, err)

	// Try approving completed transaction
	_, err = uc.ApproveWithdraw(ctx, cash.ApproveWithdrawMXVInput{
		TransID:   tx.TransID,
		CheckerID: "CHECKER_DIFF_2",
	})
	assert.Error(t, err)

	// Try rejecting completed transaction
	_, err = uc.RejectWithdraw(ctx, cash.RejectWithdrawMXVInput{
		TransID:   tx.TransID,
		CheckerID: "CHECKER_DIFF_2",
	})
	assert.Error(t, err)
}
