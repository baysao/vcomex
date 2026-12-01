package margin

import (
	"context"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// Mock repos and ports for MarginEngine tests
type mockSubAccountRepo struct {
	subAccounts map[string]*entity.SubAccount
}

func (m *mockSubAccountRepo) FindBySubAccountNo(_ context.Context, no string) (*entity.SubAccount, error) {
	acc, ok := m.subAccounts[no]
	if !ok {
		return nil, entity.ErrAccountLocked
	}
	return acc, nil
}

func (m *mockSubAccountRepo) Save(_ context.Context, subAccount *entity.SubAccount) error {
	m.subAccounts[subAccount.SubAccountNo] = subAccount
	return nil
}

func (m *mockSubAccountRepo) ListByCustomerID(_ context.Context, customerID string) ([]*entity.SubAccount, error) {
	list := make([]*entity.SubAccount, 0)
	for _, acc := range m.subAccounts {
		if acc.CustomerID == customerID {
			list = append(list, acc)
		}
	}
	return list, nil
}

func (m *mockSubAccountRepo) UpdateBalanceWithVersion(_ context.Context, subAccount *entity.SubAccount, expectedVersion int64) error {
	acc, ok := m.subAccounts[subAccount.SubAccountNo]
	if !ok {
		return entity.ErrAccountLocked
	}
	if acc.VersionID != expectedVersion {
		return entity.ErrOptimisticLockConflict
	}
	m.subAccounts[subAccount.SubAccountNo] = subAccount
	return nil
}

// CreateSubAccount, UpdateSubAccount, DeleteSubAccount — implement port.SubAccountRepository (09-57).
func (m *mockSubAccountRepo) CreateSubAccount(_ context.Context, a *entity.SubAccount) error {
	m.subAccounts[a.SubAccountNo] = a
	return nil
}
func (m *mockSubAccountRepo) UpdateSubAccount(_ context.Context, a *entity.SubAccount, _ int64) error {
	m.subAccounts[a.SubAccountNo] = a
	return nil
}
func (m *mockSubAccountRepo) DeleteSubAccount(_ context.Context, _, no string) error {
	delete(m.subAccounts, no)
	return nil
}

// ListPagedWithCustomer — 09-69. Mock không có customer data → fields rỗng.
func (m *mockSubAccountRepo) ListPagedWithCustomer(_ context.Context, _ port.SubAccountFilter) ([]*entity.SubAccountWithCustomer, int, error) {
	list := make([]*entity.SubAccountWithCustomer, 0)
	for _, acc := range m.subAccounts {
		copied := *acc
		list = append(list, &entity.SubAccountWithCustomer{SubAccount: copied})
	}
	return list, len(list), nil
}

type mockPositionRepo struct {
	positions map[string][]*entity.Position
}

func (m *mockPositionRepo) ListOpenPositions(_ context.Context, subAccountNo string) ([]*entity.Position, error) {
	return m.positions[subAccountNo], nil
}

func (m *mockPositionRepo) FindByContract(_ context.Context, subAccountNo, contractCode string) (*entity.Position, error) {
	for _, p := range m.positions[subAccountNo] {
		if p.ContractCode == contractCode {
			return p, nil
		}
	}
	return nil, nil
}

func (m *mockPositionRepo) Save(_ context.Context, pos *entity.Position) error {
	m.positions[pos.SubAccountNo] = append(m.positions[pos.SubAccountNo], pos)
	return nil
}

type mockMarketDataPort struct {
	prices map[string]decimal.Decimal
}

func (m *mockMarketDataPort) GetLatestPrice(_ context.Context, contractCode string) (decimal.Decimal, error) {
	return m.prices[contractCode], nil
}

func (m *mockMarketDataPort) GetPriceRange(_ context.Context, contractCode string) (decimal.Decimal, decimal.Decimal, error) {
	p := m.prices[contractCode]
	return p.Mul(decimal.NewFromFloat(0.9)), p.Mul(decimal.NewFromFloat(1.1)), nil
}

type mockExchangeRatePort struct {
	rates map[string]decimal.Decimal
}

func (m *mockExchangeRatePort) GetRate(_ context.Context, from, to string) (decimal.Decimal, error) {
	key := from + "_" + to
	return m.rates[key], nil
}

func TestMarginEngine_CalculateAccountEquity_MultiCurrency(t *testing.T) {
	ctx := context.Background()

	subAcc := &entity.SubAccount{
		SubAccountNo:    "045C000123-1",
		AccountNumber:   "045C000123",
		CashBalanceTVKD: decimal.NewFromInt(100_000_000), // 100M VND
		CashBalanceMXV:  decimal.NewFromInt(200_000_000), // 200M VND
		Status:          "ACTIVE",
		VersionID:       1,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	subRepo := &mockSubAccountRepo{
		subAccounts: map[string]*entity.SubAccount{subAcc.SubAccountNo: subAcc},
	}

	// 1 Vị thế Mua (Long) 2 lot ZCEZ24 (Ngô), giá vốn = 450.00, thị trường = 460.00 (Lãi 10 cents)
	// Multiplier = 50 (50 giạ mỗi lot), IM/lot = $1,500, MM/lot = $1,200
	pos := &entity.Position{
		PositionID:              "POS-001",
		SubAccountNo:            subAcc.SubAccountNo,
		ContractCode:            "ZCEZ24",
		Side:                    entity.SideBuy,
		OpenQuantity:            2,
		AvgCostPrice:            decimal.NewFromFloat(450.00),
		Multiplier:              decimal.NewFromInt(50),
		InitialMarginPerLot:     decimal.NewFromInt(1500), // $1500
		MaintenanceMarginPerLot: decimal.NewFromInt(1200), // $1200
		Currency:                "USD",
	}

	posRepo := &mockPositionRepo{
		positions: map[string][]*entity.Position{subAcc.SubAccountNo: {pos}},
	}

	marketData := &mockMarketDataPort{
		prices: map[string]decimal.Decimal{
			"ZCEZ24": decimal.NewFromFloat(460.00), // Giá tăng -> Long có lãi
		},
	}

	fxPort := &mockExchangeRatePort{
		rates: map[string]decimal.Decimal{
			"USD_VND": decimal.NewFromInt(25400), // Tỷ giá 25,400 VND/USD
		},
	}

	engine := NewMarginEngineService(subRepo, posRepo, marketData, fxPort)

	equity, err := engine.CalculateAccountEquity(ctx, subAcc.SubAccountNo)
	require.NoError(t, err)

	// PnL USD = (460 - 450) * 2 * 50 = 10 * 100 = $1,000 USD
	expectedPnLUSD := decimal.NewFromInt(1000)
	assert.True(t, equity.TotalUnrealizedPnLUSD.Equal(expectedPnLUSD), "PnL USD must be 1,000")

	// PnL VND = 1,000 * 25,400 = 25,400,000 VND
	expectedPnLVND := decimal.NewFromInt(25_400_000)
	assert.True(t, equity.TotalUnrealizedPnLVND.Equal(expectedPnLVND), "PnL VND must be 25,400,000")

	// Total Equity = 100M (TVKD) + 200M (MXV) + 25.4M (PnL) = 325,400,000 VND
	expectedTotalEquity := decimal.NewFromInt(325_400_000)
	assert.True(t, equity.TotalEquityVND.Equal(expectedTotalEquity), "Total Equity must be 325,400,000")

	// Total MM VND = 2 lot * $1,200 * 25,400 = $2,400 * 25,400 = 60,960,000 VND
	expectedMMVND := decimal.NewFromInt(60_960_000)
	assert.True(t, equity.TotalMaintenanceMarginVND.Equal(expectedMMVND), "Total MM must be 60,960,000")
}

func TestMarginEngine_EvaluateMarginRatio_Thresholds(t *testing.T) {
	ctx := context.Background()

	fxPort := &mockExchangeRatePort{
		rates: map[string]decimal.Decimal{"USD_VND": decimal.NewFromInt(25000)},
	}

	setupEngineWithPrices := func(cashTVKD, cashMXV, costPrice, marketPrice decimal.Decimal) (*MarginEngineService, string) {
		subAcc := &entity.SubAccount{
			SubAccountNo:    "045C-TEST",
			CashBalanceTVKD: cashTVKD,
			CashBalanceMXV:  cashMXV,
			Status:          "ACTIVE",
			VersionID:       1,
		}
		// 1 lot, MM = $1,000 = 25,000,000 VND
		pos := &entity.Position{
			PositionID:              "POS-TEST",
			SubAccountNo:            subAcc.SubAccountNo,
			ContractCode:            "TEST",
			Side:                    entity.SideBuy,
			OpenQuantity:            1,
			AvgCostPrice:            costPrice,
			Multiplier:              decimal.NewFromInt(100),
			InitialMarginPerLot:     decimal.NewFromInt(1200),
			MaintenanceMarginPerLot: decimal.NewFromInt(1000),
			Currency:                "USD",
		}
		return NewMarginEngineService(
			&mockSubAccountRepo{subAccounts: map[string]*entity.SubAccount{subAcc.SubAccountNo: subAcc}},
			&mockPositionRepo{positions: map[string][]*entity.Position{subAcc.SubAccountNo: {pos}}},
			&mockMarketDataPort{prices: map[string]decimal.Decimal{"TEST": marketPrice}},
			fxPort,
		), subAcc.SubAccountNo
	}

	// 1. Test SAFE: Total Equity = 30M, MM = 25M -> Margin Ratio = 120% (>= 100%)
	t.Run("Margin Status SAFE", func(t *testing.T) {
		engine, accNo := setupEngineWithPrices(
			decimal.Zero,
			decimal.NewFromInt(30_000_000),
			decimal.NewFromInt(100),
			decimal.NewFromInt(100), // PnL = 0
		)
		eval, err := engine.EvaluateMarginRatio(ctx, accNo)
		require.NoError(t, err)
		assert.Equal(t, entity.MarginStatusSafe, eval.Status)
		assert.True(t, eval.MarginRatio.GreaterThanOrEqual(decimal.NewFromInt(100)))
		assert.True(t, eval.CanWithdraw)
	})

	// 2. Test WARNING: Total Equity = 22.5M, MM = 25M -> Margin Ratio = 90% (80% <= MR < 100%)
	t.Run("Margin Status WARNING", func(t *testing.T) {
		engine, accNo := setupEngineWithPrices(
			decimal.Zero,
			decimal.NewFromInt(22_500_000),
			decimal.NewFromInt(100),
			decimal.NewFromInt(100),
		)
		eval, err := engine.EvaluateMarginRatio(ctx, accNo)
		require.NoError(t, err)
		assert.Equal(t, entity.MarginStatusWarning, eval.Status)
		assert.False(t, eval.CanWithdraw) // Dưới 100% không được rút
	})

	// 3. Test CALL_MARGIN: Total Equity = 18.75M, MM = 25M -> Margin Ratio = 75% (70% <= MR < 80%)
	t.Run("Margin Status CALL_MARGIN", func(t *testing.T) {
		engine, accNo := setupEngineWithPrices(
			decimal.Zero,
			decimal.NewFromInt(18_750_000),
			decimal.NewFromInt(100),
			decimal.NewFromInt(100),
		)
		eval, err := engine.EvaluateMarginRatio(ctx, accNo)
		require.NoError(t, err)
		assert.Equal(t, entity.MarginStatusCallMargin, eval.Status)
		assert.False(t, eval.CanOpenPosition)
	})

	// 4. Test FORCE_CLOSE_PENDING: Total Equity = 15M, MM = 25M -> Margin Ratio = 60% (< 70%)
	t.Run("Margin Status FORCE_CLOSE_PENDING", func(t *testing.T) {
		engine, accNo := setupEngineWithPrices(
			decimal.Zero,
			decimal.NewFromInt(15_000_000),
			decimal.NewFromInt(100),
			decimal.NewFromInt(100),
		)
		eval, err := engine.EvaluateMarginRatio(ctx, accNo)
		require.NoError(t, err)
		assert.Equal(t, entity.MarginStatusForceClose, eval.Status)
	})
}

func TestMarginEngine_ValidateWithdrawalAllowed_SafetyCheck(t *testing.T) {
	ctx := context.Background()

	// Tài khoản có 50M tiền mặt MXV, Ký quỹ duy trì MM = 25M
	// Total Equity = 50M.
	// - Thử rút 20M: Sau rút còn 30M >= 25M (Margin Ratio = 120% >= 100%) -> HỢP LỆ
	// - Thử rút 30M: Sau rút còn 20M < 25M (Margin Ratio = 80% < 100%) -> TỪ CHỐI (ERR_CASH_003)
	fxPort := &mockExchangeRatePort{
		rates: map[string]decimal.Decimal{"USD_VND": decimal.NewFromInt(25000)},
	}

	subAcc := &entity.SubAccount{
		SubAccountNo:    "045C-SAFE",
		CashBalanceTVKD: decimal.Zero,
		CashBalanceMXV:  decimal.NewFromInt(50_000_000),
		Status:          "ACTIVE",
		VersionID:       1,
	}

	pos := &entity.Position{
		PositionID:              "POS-SAFE",
		SubAccountNo:            subAcc.SubAccountNo,
		ContractCode:            "SAFE-CONTRACT",
		Side:                    entity.SideBuy,
		OpenQuantity:            1,
		AvgCostPrice:            decimal.NewFromInt(100),
		Multiplier:              decimal.NewFromInt(1),
		InitialMarginPerLot:     decimal.NewFromInt(1200),
		MaintenanceMarginPerLot: decimal.NewFromInt(1000), // $1,000 * 25,000 = 25M VND
		Currency:                "USD",
	}

	engine := NewMarginEngineService(
		&mockSubAccountRepo{subAccounts: map[string]*entity.SubAccount{subAcc.SubAccountNo: subAcc}},
		&mockPositionRepo{positions: map[string][]*entity.Position{subAcc.SubAccountNo: {pos}}},
		&mockMarketDataPort{prices: map[string]decimal.Decimal{"SAFE-CONTRACT": decimal.NewFromInt(100)}},
		fxPort,
	)

	// Case 1: Rút 20M -> Được phép
	allowed, err := engine.ValidateWithdrawalAllowed(ctx, subAcc.SubAccountNo, decimal.NewFromInt(20_000_000))
	assert.NoError(t, err)
	assert.True(t, allowed)

	// Case 2: Rút 30M -> Vi phạm tỷ lệ ký quỹ an toàn (TC_CASH_003)
	allowed, err = engine.ValidateWithdrawalAllowed(ctx, subAcc.SubAccountNo, decimal.NewFromInt(30_000_000))
	assert.ErrorIs(t, err, entity.ErrWithdrawalViolatesMargin)
	assert.False(t, allowed)

	// Case 3: Rút vượt quá số dư hiện có (60M > 50M)
	allowed, err = engine.ValidateWithdrawalAllowed(ctx, subAcc.SubAccountNo, decimal.NewFromInt(60_000_000))
	assert.ErrorIs(t, err, entity.ErrInsufficientBalance)
	assert.False(t, allowed)
}
