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
	"fcom-trading-platform/internal/usecase/margin"
)

// TC_CASH_001: Nộp tiền Ký quỹ từ TVKD lên MXV (P0)
// Tiền đề: Số dư TVKD đủ
// Hành động: Nhập 50,000,000 VND, gửi Maker -> Checker duyệt
// Kỳ vọng: Tiền chuyển sang Ký quỹ MXV, Tỷ lệ ký quỹ an toàn
func TestTC_CASH_001_DepositToMXV(t *testing.T) {
	ctx := context.Background()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	cashRepo := inmemory.NewInMemoryCashTransactionRepository()

	subAcc := &entity.SubAccount{
		SubAccountNo:    "045C-TC001",
		CashBalanceTVKD: decimal.NewFromInt(100_000_000), // 100M TVKD
		CashBalanceMXV:  decimal.Zero,
		VersionID:       1,
		Status:          "ACTIVE",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	require.NoError(t, subRepo.Save(ctx, subAcc))

	depositUC := cash.NewDepositMXVUseCase(subRepo, cashRepo)

	// 1. Nhập số tiền = 50,000,000 VND -> Gửi YC (DT02)
	depositAmount := decimal.NewFromInt(50_000_000)
	tx, err := depositUC.InitiateDeposit(ctx, cash.InitiateDepositMXVInput{
		TransID:      50001,
		SubAccountNo: subAcc.SubAccountNo,
		Amount:       depositAmount,
		MakerID:      "MAKER_TELLER",
		Description:  "Nộp tiền ký quỹ MXV theo kịch bản TC_CASH_001",
	})
	require.NoError(t, err)
	assert.Equal(t, entity.TransCodeDT02, tx.TransCode)
	assert.Equal(t, entity.TransStatusPendingApproval, tx.Status)

	// 2. Cán bộ BO duyệt lệnh (DT04)
	approvedTx, err := depositUC.ApproveDeposit(ctx, cash.ApproveDepositMXVInput{
		TransID:   tx.TransID,
		CheckerID: "BO_CHECKER",
	})
	require.NoError(t, err)
	assert.Equal(t, entity.TransCodeDT04, approvedTx.TransCode)
	assert.Equal(t, entity.TransStatusCompleted, approvedTx.Status)

	// 3. Kiểm tra số dư cuối cùng
	finalAcc, err := subRepo.FindBySubAccountNo(ctx, subAcc.SubAccountNo)
	require.NoError(t, err)
	assert.True(t, finalAcc.CashBalanceTVKD.Equal(decimal.NewFromInt(50_000_000)), "TVKD balance must decrease by 50M")
	assert.True(t, finalAcc.CashBalanceMXV.Equal(decimal.NewFromInt(50_000_000)), "MXV balance must increase by 50M")
	assert.True(t, finalAcc.PendingDepositMXV.IsZero(), "Pending deposit must be zero")
	assert.Equal(t, int64(3), finalAcc.VersionID)
}

// TC_CASH_002: Rút tiền Ký quỹ từ MXV về TVKD (P0)
// Tiền đề: Ký quỹ khả dụng trên MXV đủ
// Hành động: Nhập rút 20,000,000 VND
// Kỳ vọng: Hệ thống kiểm tra điều kiện rút an toàn. Duyệt thành công -> Tiền về số dư TVKD
func TestTC_CASH_002_WithdrawFromMXV(t *testing.T) {
	ctx := context.Background()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	cashRepo := inmemory.NewInMemoryCashTransactionRepository()
	posRepo := inmemory.NewInMemoryPositionRepository()
	marketData := &mockMarketData{prices: map[string]decimal.Decimal{}}
	fxPort := &mockFX{}
	marginEngine := margin.NewMarginEngineService(subRepo, posRepo, marketData, fxPort)

	subAcc := &entity.SubAccount{
		SubAccountNo:    "045C-TC002",
		CashBalanceTVKD: decimal.NewFromInt(10_000_000),
		CashBalanceMXV:  decimal.NewFromInt(80_000_000), // 80M MXV
		VersionID:       1,
		Status:          "ACTIVE",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	require.NoError(t, subRepo.Save(ctx, subAcc))

	withdrawUC := cash.NewWithdrawMXVUseCase(subRepo, cashRepo, marginEngine)

	// 1. Nhập rút 20,000,000 VND
	withdrawAmount := decimal.NewFromInt(20_000_000)
	tx, err := withdrawUC.InitiateWithdraw(ctx, cash.InitiateWithdrawMXVInput{
		TransID:      50002,
		SubAccountNo: subAcc.SubAccountNo,
		Amount:       withdrawAmount,
		MakerID:      "MAKER_TELLER",
		Description:  "Rút tiền ký quỹ MXV về TVKD theo kịch bản TC_CASH_002",
	})
	require.NoError(t, err)
	assert.Equal(t, entity.TransCodeDT31, tx.TransCode)

	// 2. Checker duyệt thành công (DT33)
	approvedTx, err := withdrawUC.ApproveWithdraw(ctx, cash.ApproveWithdrawMXVInput{
		TransID:   tx.TransID,
		CheckerID: "BO_CHECKER",
	})
	require.NoError(t, err)
	assert.Equal(t, entity.TransCodeDT33, approvedTx.TransCode)

	// 3. Tiền rút về số dư TVKD
	finalAcc, err := subRepo.FindBySubAccountNo(ctx, subAcc.SubAccountNo)
	require.NoError(t, err)
	assert.True(t, finalAcc.CashBalanceTVKD.Equal(decimal.NewFromInt(30_000_000)), "TVKD balance must increase from 10M to 30M")
	assert.True(t, finalAcc.CashBalanceMXV.Equal(decimal.NewFromInt(60_000_000)), "MXV balance must decrease from 80M to 60M")
	assert.True(t, finalAcc.PendingWithdrawMXV.IsZero())
	assert.Equal(t, int64(3), finalAcc.VersionID)
}

// TC_CASH_003: Từ chối Rút tiền MXV khi Vi phạm Tỷ lệ Ký quỹ (P0)
// Tiền đề: Đang mở vị thế lớn, rút tiền sẽ làm Margin Ratio < 100%
// Hành động: Thử rút số tiền vượt mức khả dụng cho phép
// Kỳ vọng: Hệ thống từ chối ngay lập tức: ERR_CASH_003: Số tiền yêu cầu rút vượt quá hạn mức rút an toàn
func TestTC_CASH_003_RejectWithdrawalViolatingMargin(t *testing.T) {
	ctx := context.Background()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	cashRepo := inmemory.NewInMemoryCashTransactionRepository()
	posRepo := inmemory.NewInMemoryPositionRepository()

	// Tài khoản có 60M tại MXV
	subAcc := &entity.SubAccount{
		SubAccountNo:    "045C-TC003",
		CashBalanceTVKD: decimal.Zero,
		CashBalanceMXV:  decimal.NewFromInt(60_000_000),
		VersionID:       1,
		Status:          "ACTIVE",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	require.NoError(t, subRepo.Save(ctx, subAcc))

	// Vị thế mở 2 lot ngô, Ký quỹ duy trì MM = $1,000/lot * 2 lot * 25,000 VND = 50,000,000 VND
	pos := &entity.Position{
		PositionID:              "POS-TC003",
		SubAccountNo:            subAcc.SubAccountNo,
		ContractCode:            "ZCEZ24",
		Side:                    entity.SideBuy,
		OpenQuantity:            2,
		AvgCostPrice:            decimal.NewFromInt(450),
		Multiplier:              decimal.NewFromInt(50),
		InitialMarginPerLot:     decimal.NewFromInt(1200),
		MaintenanceMarginPerLot: decimal.NewFromInt(1000), // $1000
		Currency:                "USD",
	}
	require.NoError(t, posRepo.Save(ctx, pos))

	marketData := &mockMarketData{prices: map[string]decimal.Decimal{"ZCEZ24": decimal.NewFromInt(450)}}
	fxPort := &mockFX{}
	marginEngine := margin.NewMarginEngineService(subRepo, posRepo, marketData, fxPort)

	withdrawUC := cash.NewWithdrawMXVUseCase(subRepo, cashRepo, marginEngine)

	// Thử rút 25,000,000 VND
	// Tổng tài sản ròng sau rút = 60M - 25M = 35M < 50M (Ký quỹ duy trì yêu cầu)
	// Margin Ratio sau rút = 35M / 50M = 70% < 100% -> Vi phạm nghiêm trọng!
	_, err := withdrawUC.InitiateWithdraw(ctx, cash.InitiateWithdrawMXVInput{
		TransID:      50003,
		SubAccountNo: subAcc.SubAccountNo,
		Amount:       decimal.NewFromInt(25_000_000),
		MakerID:      "MAKER_TELLER",
		Description:  "Thử rút tiền vượt hạn mức ký quỹ an toàn",
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrWithdrawalViolatesMargin, "Must return sentinel ERR_CASH_003")
	assert.Equal(t, "ERR_CASH_003: Số tiền yêu cầu rút vượt quá hạn mức rút an toàn", err.Error())

	// Số dư tài khoản được bảo toàn nguyên vẹn
	sub, err := subRepo.FindBySubAccountNo(ctx, subAcc.SubAccountNo)
	require.NoError(t, err)
	assert.True(t, sub.CashBalanceMXV.Equal(decimal.NewFromInt(60_000_000)))
	assert.True(t, sub.PendingWithdrawMXV.IsZero())
	assert.Equal(t, int64(1), sub.VersionID)
}

// TC_CASH_004: Rút tiền ra Ngân hàng Thụ hưởng (Bank Transfer Out) (P1)
// Tiền đề: Đã đăng ký STK thụ hưởng chính chủ
// Hành động: Chọn STK, nhập tiền rút, gửi YC -> BO duyệt
// Kỳ vọng: Lệnh tạo PENDING_APPROVAL. Cán bộ BO duyệt -> Tiền chuyển ra ngân hàng, số dư TVKD giảm
func TestTC_CASH_004_WithdrawToBank(t *testing.T) {
	ctx := context.Background()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	cashRepo := inmemory.NewInMemoryCashTransactionRepository()

	subAcc := &entity.SubAccount{
		SubAccountNo:    "045C-TC004",
		CashBalanceTVKD: decimal.NewFromInt(70_000_000), // 70M TVKD
		VersionID:       1,
		Status:          "ACTIVE",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	require.NoError(t, subRepo.Save(ctx, subAcc))

	// Wire Bank Gateway (fake-provider VCB, outbound polling): approve tự động execute instruction tới terminal
	provider := bank.NewFakeProvider(entity.BankCodeVCB)
	instrRepo := inmemory.NewInMemoryBankInstructionRepository()
	gw := cash.NewBankGatewayService(provider, instrRepo, subRepo, cashRepo, cash.DefaultGatewayConfig(entity.BankCodeVCB))
	withdrawBankUC := cash.NewWithdrawBankUseCase(subRepo, cashRepo, gw)

	// 1. Nhập số tiền rút = 40,000,000 VND ra Techcombank (DT60)
	withdrawAmt := decimal.NewFromInt(40_000_000)
	tx, err := withdrawBankUC.InitiateWithdraw(ctx, cash.InitiateWithdrawBankInput{
		TransID:       50004,
		SubAccountNo:  subAcc.SubAccountNo,
		Amount:        withdrawAmt,
		BankAccountNo: "19034567890012",
		BankName:      "Techcombank",
		MakerID:       "TELLER_MAKER",
		Description:   "Rút tiền ra ngân hàng thụ hưởng TC_CASH_004",
	})
	require.NoError(t, err)
	assert.Equal(t, entity.TransCodeDT60, tx.TransCode)
	assert.Equal(t, entity.TransStatusPendingApproval, tx.Status)

	// 2. Cán bộ BO duyệt → gateway tự động execute: settle → DT62 hoàn tất
	start := time.Now()
	approvedTx, err := withdrawBankUC.ApproveWithdraw(ctx, cash.ApproveWithdrawBankInput{
		TransID:   tx.TransID,
		CheckerID: "BO_SUPERVISOR",
	})
	require.NoError(t, err)
	assert.Less(t, time.Since(start), 45*time.Second, "DT60 approve -> DT62 phải < 1 phút (exit criteria TC_CASH_004)")
	assert.Equal(t, entity.TransCodeDT62, approvedTx.TransCode)
	assert.Equal(t, entity.TransStatusCompleted, approvedTx.Status)
	require.NotNil(t, approvedTx.BankRefNo, "DT62 phải ghi BankRefNo từ gateway")
	assert.NotEmpty(t, *approvedTx.BankRefNo)

	// 3. Số dư TVKD giảm từ 70M xuống 30M, tiền Pending về 0
	finalAcc, err := subRepo.FindBySubAccountNo(ctx, subAcc.SubAccountNo)
	require.NoError(t, err)
	assert.True(t, finalAcc.CashBalanceTVKD.Equal(decimal.NewFromInt(30_000_000)))
	assert.True(t, finalAcc.PendingWithdrawBank.IsZero())
	assert.Equal(t, int64(3), finalAcc.VersionID)
}
