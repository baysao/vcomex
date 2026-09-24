package risk_test

import (
	"context"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/risk"
	"fcom-trading-platform/internal/usecase/margin"
)

// mocks for pre_trade_risk_test
type mockCommodityRepo struct {
	commodities map[string]*entity.Commodity
}

func (m *mockCommodityRepo) FindByCode(_ context.Context, code string) (*entity.Commodity, error) {
	c, ok := m.commodities[code]
	if !ok {
		return nil, entity.ErrOrderNotFound
	}
	return c, nil
}

func (m *mockCommodityRepo) Save(_ context.Context, c *entity.Commodity) error {
	m.commodities[c.CommodityCode] = c
	return nil
}

type mockFXPort struct {
	rate decimal.Decimal
}

func (m *mockFXPort) GetRate(_ context.Context, _, _ string) (decimal.Decimal, error) {
	return m.rate, nil
}

type mockMarketData struct {
	price decimal.Decimal
}

func (m *mockMarketData) GetLatestPrice(_ context.Context, _ string) (decimal.Decimal, error) {
	return m.price, nil
}

func (m *mockMarketData) GetPriceRange(_ context.Context, _ string) (decimal.Decimal, decimal.Decimal, error) {
	return decimal.Zero, decimal.Zero, nil
}

func TestPreTradeRiskEngine_5Steps(t *testing.T) {
	ctx := context.Background()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	posRepo := inmemory.NewInMemoryPositionRepository()

	// Tiểu khoản có 50,000,000 VND ký quỹ MXV
	subAcc := &entity.SubAccount{
		SubAccountNo:   "045C-RISK-TEST",
		CashBalanceMXV: decimal.NewFromInt(50_000_000),
		VersionID:      1,
		Status:         "ACTIVE",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
	require.NoError(t, subRepo.Save(ctx, subAcc))

	commodity := &entity.Commodity{
		CommodityCode:     "ZCE",
		CommodityName:     "Ngô CBOT",
		InitialMarginOrig: decimal.NewFromInt(1000), // $1,000 USD / lot
		Currency:          "USD",
	}
	commRepo := &mockCommodityRepo{commodities: map[string]*entity.Commodity{"ZCE": commodity}}

	contract := &entity.Contract{
		ContractCode:  "ZCEZ24",
		CommodityCode: "ZCE",
		CeilingPrice:  decimal.NewFromFloat(500.00),
		FloorPrice:    decimal.NewFromFloat(400.00),
		RefPrice:      decimal.NewFromFloat(450.00),
		Status:        "ACTIVE",
	}

	fxPort := &mockFXPort{rate: decimal.NewFromInt(25000)} // 25,000 VND/USD
	marketData := &mockMarketData{price: decimal.NewFromFloat(450.00)}
	marginEngine := margin.NewMarginEngineService(subRepo, posRepo, marketData, fxPort)

	// Max 10 lots per order, Max 20 lots position limit
	riskEngine := risk.NewPreTradeRiskEngine(marginEngine, commRepo, posRepo, fxPort, 10, 20)

	// Step 1a: Giá đặt vượt trần (> 500.00)
	t.Run("Step 1 - Price Ceiling Violation", func(t *testing.T) {
		ord, err := entity.NewOrder(1, "ORD-1", subAcc.SubAccountNo, contract.ContractCode,
			entity.SideBuy, entity.OrderTypeLO, decimal.NewFromFloat(505.00), 1)
		require.NoError(t, err)

		err = riskEngine.ValidatePreTradeRisk(ctx, ord, subAcc, contract)
		assert.ErrorIs(t, err, entity.ErrPriceOutOfBounds)
	})

	// Step 1b: Giá đặt dưới sàn (< 400.00)
	t.Run("Step 1 - Price Floor Violation", func(t *testing.T) {
		ord, err := entity.NewOrder(2, "ORD-2", subAcc.SubAccountNo, contract.ContractCode,
			entity.SideBuy, entity.OrderTypeLO, decimal.NewFromFloat(395.00), 1)
		require.NoError(t, err)

		err = riskEngine.ValidatePreTradeRisk(ctx, ord, subAcc, contract)
		assert.ErrorIs(t, err, entity.ErrPriceOutOfBounds)
	})

	// Step 1c: Số lượng đặt vượt quá max lot per order (15 > 10)
	t.Run("Step 1 - Max Lot Per Order Violation", func(t *testing.T) {
		ord, err := entity.NewOrder(3, "ORD-3", subAcc.SubAccountNo, contract.ContractCode,
			entity.SideBuy, entity.OrderTypeLO, decimal.NewFromFloat(450.00), 15)
		require.NoError(t, err)

		err = riskEngine.ValidatePreTradeRisk(ctx, ord, subAcc, contract)
		assert.ErrorIs(t, err, entity.ErrInvalidOrderQuantity)
	})

	// Step 2: Hạn mức vị thế rổ vượt quá 20 lot (đang mở 15 lot + đặt thêm 8 lot = 23 > 20)
	t.Run("Step 2 - Position Limit Basket Exceeded", func(t *testing.T) {
		existingPos := &entity.Position{
			PositionID:          "POS-ZCE",
			SubAccountNo:        subAcc.SubAccountNo,
			ContractCode:        contract.ContractCode,
			Side:                entity.SideBuy,
			OpenQuantity:        15,
			AvgCostPrice:        decimal.NewFromFloat(450.00),
			Multiplier:          decimal.NewFromInt(50),
			InitialMarginPerLot: decimal.NewFromInt(1000),
			Currency:            "USD",
		}
		require.NoError(t, posRepo.Save(ctx, existingPos))

		ord, err := entity.NewOrder(4, "ORD-4", subAcc.SubAccountNo, contract.ContractCode,
			entity.SideBuy, entity.OrderTypeLO, decimal.NewFromFloat(450.00), 8)
		require.NoError(t, err)

		err = riskEngine.ValidatePreTradeRisk(ctx, ord, subAcc, contract)
		assert.ErrorIs(t, err, entity.ErrPositionLimitExceeded)
	})

	// Step 4: Kiểm tra Sức mua Ký quỹ Khả dụng (TC_ORD_002)
	// Reset positions repo để kiểm tra sức mua độc lập
	t.Run("Step 4 - TC_ORD_002 Insufficient Usable Margin", func(t *testing.T) {
		emptyPosRepo := inmemory.NewInMemoryPositionRepository()
		engine := risk.NewPreTradeRiskEngine(
			margin.NewMarginEngineService(subRepo, emptyPosRepo, marketData, fxPort),
			commRepo, emptyPosRepo, fxPort, 10, 50,
		)

		// IM cho 3 lot = 3 * $1,000 * 25,000 VND = 75,000,000 VND > 50,000,000 VND khả dụng
		ord, err := entity.NewOrder(5, "ORD-5", subAcc.SubAccountNo, contract.ContractCode,
			entity.SideBuy, entity.OrderTypeLO, decimal.NewFromFloat(450.00), 3)
		require.NoError(t, err)

		err = engine.ValidatePreTradeRisk(ctx, ord, subAcc, contract)
		assert.ErrorIs(t, err, entity.ErrPreTradeRiskFailed)
		assert.Equal(t, "ERR_RISK_001: Ký quỹ khả dụng không đủ để đặt lệnh", err.Error())
	})

	// Step 5: Lệnh hợp lệ (1 lot = 25,000,000 VND <= 50,000,000 VND)
	t.Run("Step 5 - Valid Order Passed All 5 Steps", func(t *testing.T) {
		emptyPosRepo := inmemory.NewInMemoryPositionRepository()
		engine := risk.NewPreTradeRiskEngine(
			margin.NewMarginEngineService(subRepo, emptyPosRepo, marketData, fxPort),
			commRepo, emptyPosRepo, fxPort, 10, 50,
		)

		ord, err := entity.NewOrder(6, "ORD-6", subAcc.SubAccountNo, contract.ContractCode,
			entity.SideBuy, entity.OrderTypeLO, decimal.NewFromFloat(450.00), 1)
		require.NoError(t, err)

		err = engine.ValidatePreTradeRisk(ctx, ord, subAcc, contract)
		assert.NoError(t, err)
	})

	t.Run("Default Limits and Edge Cases", func(t *testing.T) {
		defaultEngine := risk.NewPreTradeRiskEngine(
			margin.NewMarginEngineService(subRepo, posRepo, marketData, fxPort),
			commRepo, posRepo, fxPort, 0, 0,
		)
		assert.NotNil(t, defaultEngine)

		// SubAccount equity calculation failure (not found)
		unregisteredSub := &entity.SubAccount{
			SubAccountNo: "UNREGISTERED-01",
		}
		ord, _ := entity.NewOrder(7, "ORD-7", unregisteredSub.SubAccountNo, contract.ContractCode,
			entity.SideBuy, entity.OrderTypeLO, decimal.NewFromFloat(450.00), 1)
		err := defaultEngine.ValidatePreTradeRisk(ctx, ord, unregisteredSub, contract)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "calculate account equity")

		// Commodity not found
		badContract := &entity.Contract{ContractCode: "UNKNOWN-1", CommodityCode: "UNKNOWN"}
		err = defaultEngine.ValidatePreTradeRisk(ctx, ord, subAcc, badContract)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "lookup commodity")

		// FX rate failure
		badFX := &mockFXPort{rate: decimal.Zero}
		badFXEngine := risk.NewPreTradeRiskEngine(
			margin.NewMarginEngineService(subRepo, posRepo, marketData, badFX),
			commRepo, posRepo, badFX, 10, 50,
		)
		err = badFXEngine.ValidatePreTradeRisk(ctx, ord, subAcc, contract)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid exchange rate")
	})
}

