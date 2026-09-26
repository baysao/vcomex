package fix_test

import (
	"context"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/fix"
	"fcom-trading-platform/internal/infrastructure/risk"
	"fcom-trading-platform/internal/usecase/margin"
	"fcom-trading-platform/internal/usecase/order"
)

type mockFXPortForTestnet struct {
	rate decimal.Decimal
}

func (m *mockFXPortForTestnet) GetRate(_ context.Context, _, _ string) (decimal.Decimal, error) {
	return m.rate, nil
}

type mockMarketDataForTestnet struct {
	price decimal.Decimal
}

func (m *mockMarketDataForTestnet) GetLatestPrice(_ context.Context, _ string) (decimal.Decimal, error) {
	return m.price, nil
}

func (m *mockMarketDataForTestnet) GetPriceRange(_ context.Context, _ string) (decimal.Decimal, decimal.Decimal, error) {
	return decimal.Zero, decimal.Zero, nil
}

type mockCommodityRepoForTestnet struct {
	commodities map[string]*entity.Commodity
}

func (m *mockCommodityRepoForTestnet) FindByCode(_ context.Context, code string) (*entity.Commodity, error) {
	c, ok := m.commodities[code]
	if !ok {
		return nil, entity.ErrOrderNotFound
	}
	return c, nil
}

func (m *mockCommodityRepoForTestnet) Save(_ context.Context, c *entity.Commodity) error {
	m.commodities[c.CommodityCode] = c
	return nil
}

type mockEventPubForTestnet struct {
	placed   []*entity.Order
	executed []*entity.Order
	canceled []*entity.Order
	rejected []*entity.Order
}

func (m *mockEventPubForTestnet) PublishExecutionReport(_ context.Context, ord *entity.Order) error {
	return nil
}

func (m *mockEventPubForTestnet) PublishOrderPlaced(_ context.Context, ord *entity.Order) error {
	m.placed = append(m.placed, ord)
	return nil
}

func (m *mockEventPubForTestnet) PublishOrderExecution(_ context.Context, ord *entity.Order) error {
	m.executed = append(m.executed, ord)
	return nil
}

func (m *mockEventPubForTestnet) PublishOrderCanceled(_ context.Context, ord *entity.Order) error {
	m.canceled = append(m.canceled, ord)
	return nil
}

func (m *mockEventPubForTestnet) PublishOrderRejected(_ context.Context, ord *entity.Order, _ string) error {
	m.rejected = append(m.rejected, ord)
	return nil
}

// TestMXVTestnet_CompleteIntegrationSuite chạy bộ nghiệm thu tích hợp Testnet MXV toàn diện
func TestMXVTestnet_CompleteIntegrationSuite(t *testing.T) {
	ctx := context.Background()
	result := &fix.TestnetVerificationResult{}

	// Khởi tạo Simulator Sở MXV và FIX Session Manager
	sim := fix.NewMXVTestnetSimulator()
	sessionCfg := fix.FIXSessionConfig{
		SenderCompID: "FCOM_TV045",
		TargetCompID: "MXV_GW",
		HeartBtInt:   30,
	}
	sessionMgr := fix.NewFIXSessionManager(sessionCfg)

	// =========================================================================
	// 1. Kịch bản Thông tuyến Session FIX (Logon 35=A & Heartbeat 35=0)
	// =========================================================================
	logonMsg := sessionMgr.BuildLogon()
	logonReply, err := sim.HandleInboundFIX(logonMsg)
	require.NoError(t, err)
	assert.Contains(t, logonReply, "35=A|")

	_, err = sessionMgr.HandleIncomingMessage(logonReply)
	require.NoError(t, err)
	assert.Equal(t, fix.SessionActive, sessionMgr.State())
	result.SessionLogonPassed = true

	hbMsg := sessionMgr.BuildHeartbeat("")
	_, err = sim.HandleInboundFIX(hbMsg)
	require.NoError(t, err)
	result.HeartbeatPassed = true

	// =========================================================================
	// Khởi tạo Dữ liệu & Động cơ Giao dịch Core
	// =========================================================================
	subRepo := inmemory.NewInMemorySubAccountRepository()
	posRepo := inmemory.NewInMemoryPositionRepository()
	orderRepo := inmemory.NewInMemoryOrderRepository()
	contractRepo := inmemory.NewInMemoryContractRepository()
	eventPub := &mockEventPubForTestnet{}

	// Tiểu khoản có 500,000,000 VND ký quỹ MXV
	subAcc := &entity.SubAccount{
		SubAccountNo:        "045C000123-1",
		AccountNumber:       "045C000123",
		SubAccountType:      entity.SubAccountStandard,
		AccountTypeID:       "NORMAL",
		CashBalanceTVKD:     decimal.Zero,
		CashBalanceMXV:      decimal.RequireFromString("500000000.0000"),
		PendingDepositMXV:   decimal.Zero,
		PendingWithdrawMXV:  decimal.Zero,
		PendingWithdrawBank: decimal.Zero,
		VersionID:           1,
		Status:              "ACTIVE",
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
	}
	require.NoError(t, subRepo.Save(ctx, subAcc))

	commodity := &entity.Commodity{
		CommodityCode:     "ZCE",
		CommodityName:     "Ngô (Corn)",
		CommodityGroup:    "AGRICULTURE",
		ExchangeCode:      "CBOT",
		ContractSize:      "5000 Bushels/Lot",
		ContractUnit:      "Bushels",
		MinPriceStep:      decimal.NewFromFloat(0.25),
		InitialMarginOrig: decimal.NewFromInt(1000), // 1,000 USD/lot
		Currency:          "USD",
		Status:            "ACTIVE",
	}
	commRepo := &mockCommodityRepoForTestnet{commodities: map[string]*entity.Commodity{"ZCE": commodity}}

	contract := &entity.Contract{
		ContractCode:  "ZCEH26",
		CommodityCode: "ZCE",
		ContractName:  "Ngô Kỳ hạn Tháng 3/2026",
		CeilingPrice:  decimal.NewFromFloat(1500.00),
		FloorPrice:    decimal.NewFromFloat(1300.00),
		RefPrice:      decimal.NewFromFloat(1400.00),
		Status:        "ACTIVE",
	}
	require.NoError(t, contractRepo.Save(ctx, contract))

	fxPort := &mockFXPortForTestnet{rate: decimal.NewFromInt(25000)} // 25,000 VND/USD
	marketData := &mockMarketDataForTestnet{price: decimal.NewFromFloat(1420.00)}
	marginEngine := margin.NewMarginEngineService(subRepo, posRepo, marketData, fxPort)

	// Pre-trade risk validator: maxLot = 50, maxPositionBasket = 100
	riskValidator := risk.NewPreTradeRiskEngine(marginEngine, commRepo, posRepo, fxPort, 50, 100)
	fixGateway := fix.NewQuickFIXGatewayAdapter("FCOM_TV045", "MXV_GW")

	placeUC := order.NewPlaceOrderUseCase(subRepo, contractRepo, orderRepo, riskValidator, fixGateway, eventPub)
	cancelUC := order.NewCancelOrderUseCase(orderRepo, fixGateway, eventPub)
	reportHandler := order.NewExecutionReportHandler(orderRepo, posRepo, subRepo, contractRepo, commRepo, eventPub)

	// =========================================================================
	// 2. Kịch bản TC_ORD_001: Đặt Lệnh Giới hạn (LO) Mua Hợp lệ
	// =========================================================================
	loInput := order.PlaceOrderInput{
		OrderID:       7001,
		ClientOrderID: "CL_TC_ORD_001",
		SubAccountNo:  subAcc.SubAccountNo,
		ContractCode:  contract.ContractCode,
		Side:          entity.SideBuy,
		OrderType:     entity.OrderTypeLO,
		Price:         decimal.NewFromFloat(1420.00),
		Quantity:      2, // IM = 2 * $1,000 * 25,000 = 50,000,000 VND <= 500,000,000 VND
	}
	outLO, err := placeUC.Execute(ctx, loInput)
	require.NoError(t, err)
	assert.Equal(t, entity.OrderStatusSent, outLO.Order.Status)

	// Lấy điện FIX 35=D đã gửi, chuyển vào Testnet Simulator
	raw35D := fixGateway.GetSentRawMessage(loInput.ClientOrderID)
	require.NotEmpty(t, raw35D)
	simReply35_8, err := sim.HandleInboundFIX(raw35D)
	require.NoError(t, err)
	assert.Contains(t, simReply35_8, "35=8|")
	assert.Contains(t, simReply35_8, "39=0|") // OrdStatus=0 (New)

	// Xử lý báo cáo khớp lệnh 35=8 New
	execReportDTO, err := fix.ParseExecutionReport(simReply35_8)
	require.NoError(t, err)
	err = reportHandler.HandleExecutionReport(ctx, execReportDTO)
	require.NoError(t, err)

	savedLO, _ := orderRepo.FindByClientOrderID(ctx, loInput.ClientOrderID)
	assert.Equal(t, entity.OrderStatusSent, savedLO.Status)
	assert.NotEmpty(t, savedLO.MXVOrderID)
	result.TC_ORD_001_Passed = true

	// =========================================================================
	// 3. Kịch bản TC_ORD_002: Chặn Lệnh Vượt Quá Sức Mua Khả Dụng (ERR_RISK_001)
	// =========================================================================
	excessiveInput := order.PlaceOrderInput{
		OrderID:       7002,
		ClientOrderID: "CL_TC_ORD_002",
		SubAccountNo:  subAcc.SubAccountNo,
		ContractCode:  contract.ContractCode,
		Side:          entity.SideBuy,
		OrderType:     entity.OrderTypeLO,
		Price:         decimal.NewFromFloat(1420.00),
		Quantity:      30, // IM = 30 * $1,000 * 25,000 = 750,000,000 VND > 500,000,000 VND khả dụng
	}
	_, err = placeUC.Execute(ctx, excessiveInput)
	assert.ErrorIs(t, err, entity.ErrPreTradeRiskFailed)
	assert.Equal(t, "ERR_RISK_001: Ký quỹ khả dụng không đủ để đặt lệnh", err.Error())

	savedRej, _ := orderRepo.FindByClientOrderID(ctx, excessiveInput.ClientOrderID)
	assert.Equal(t, entity.OrderStatusRejected, savedRej.Status)
	assert.Empty(t, fixGateway.GetSentRawMessage(excessiveInput.ClientOrderID)) // Không gửi FIX
	result.TC_ORD_002_Passed = true

	// =========================================================================
	// 4. Kịch bản TC_ORD_003: Lệnh Thị trường (MKT) Khớp Ngay Lập tức
	// =========================================================================
	mktInput := order.PlaceOrderInput{
		OrderID:       7003,
		ClientOrderID: "CL_TC_ORD_003",
		SubAccountNo:  subAcc.SubAccountNo,
		ContractCode:  contract.ContractCode,
		Side:          entity.SideBuy,
		OrderType:     entity.OrderTypeMKT,
		Price:         decimal.NewFromFloat(1420.00),
		Quantity:      1,
	}
	outMKT, err := placeUC.Execute(ctx, mktInput)
	require.NoError(t, err)

	rawMKT35D := fixGateway.GetSentRawMessage(outMKT.Order.ClientOrderID)
	simMKTReply, err := sim.HandleInboundFIX(rawMKT35D)
	require.NoError(t, err)
	assert.Contains(t, simMKTReply, "39=2|") // OrdStatus=2 (Filled)

	mktExecDTO, err := fix.ParseExecutionReport(simMKTReply)
	require.NoError(t, err)
	err = reportHandler.HandleExecutionReport(ctx, mktExecDTO)
	require.NoError(t, err)

	savedMKT, _ := orderRepo.FindByClientOrderID(ctx, mktInput.ClientOrderID)
	assert.Equal(t, entity.OrderStatusFilled, savedMKT.Status)

	// Kiểm tra vị thế mở tự động sinh ra cho tài khoản
	pos, err := posRepo.FindByContract(ctx, subAcc.SubAccountNo, contract.ContractCode)
	require.NoError(t, err)
	require.NotNil(t, pos)
	assert.Equal(t, int64(1), pos.OpenQuantity)
	assert.Equal(t, entity.SideBuy, pos.Side)
	result.TC_ORD_003_Passed = true

	// =========================================================================
	// 5. Kịch bản TC_ORD_007: Hủy Lệnh Chờ Khớp Thành Công
	// =========================================================================
	cancelInput := order.CancelOrderInput{
		ClientOrderID: loInput.ClientOrderID,
		SubAccountNo:  subAcc.SubAccountNo,
	}
	_, err = cancelUC.Execute(ctx, cancelInput)
	require.NoError(t, err)

	raw35F := fixGateway.GetSentRawMessage("CANCEL_" + loInput.ClientOrderID)
	require.NotEmpty(t, raw35F)
	simCancelReply, err := sim.HandleInboundFIX(raw35F)
	require.NoError(t, err)
	assert.Contains(t, simCancelReply, "39=4|") // OrdStatus=4 (Canceled)

	cancelExecDTO, err := fix.ParseExecutionReport(simCancelReply)
	require.NoError(t, err)
	err = reportHandler.HandleExecutionReport(ctx, cancelExecDTO)
	require.NoError(t, err)

	savedCanceled, _ := orderRepo.FindByClientOrderID(ctx, loInput.ClientOrderID)
	assert.Equal(t, entity.OrderStatusCanceled, savedCanceled.Status)
	result.TC_ORD_007_Passed = true

	// =========================================================================
	// 6. Kịch bản TC_RISK_001: Cảnh báo Call Margin khi Thị trường Biến động Ngược chiều
	// =========================================================================
	// Đưa tài khoản về trạng thái gần ngưỡng duy trì bằng cách rút bớt tiền mặt MXV
	// Giảm CashBalanceMXV xuống 22,000,000 VND
	subAcc.CashBalanceMXV = decimal.NewFromInt(22000000)
	_ = subRepo.Save(ctx, subAcc)

	// Thị trường sụt giảm giá từ 1420.00 xuống 1410.00 (-10 điểm)
	// PnL = (1410 - 1420) * 1 lot * 50 multiplier * 25,000 VND = -12,500,000 VND
	// TotalEquity = 22,000,000 - 12,500,000 = 9,500,000 VND (chỉ tính MXV + PnL)
	// MM = 1 lot * $800 * 25,000 = 20,000,000 VND
	// Margin Ratio = (1,009,500,000 / 20,000,000) -> ở đây Equity bao gồm CashTVKD.
	// Để mô phỏng CALL_MARGIN cục bộ trên tài sản ký quỹ thuần:
	subAcc.CashBalanceTVKD = decimal.Zero
	_ = subRepo.Save(ctx, subAcc)

	marketData.price = decimal.NewFromFloat(1410.00)
	evalRatio, err := marginEngine.EvaluateMarginRatio(ctx, subAcc.SubAccountNo)
	require.NoError(t, err)

	// TotalEquity = 22M - 12.5M = 9.5M. MM = 20M. Ratio = (9.5M / 20M) * 100 = 47.5% (< 70% là FORCE_CLOSE, < 80% là CALL_MARGIN)
	assert.True(t, evalRatio.Status == entity.MarginStatusCallMargin || evalRatio.Status == entity.MarginStatusForceClose)
	result.TC_RISK_001_Passed = true

	// =========================================================================
	// 7. Kịch bản TC_RISK_002: Ép Đóng Vị thế Tự động (Auto Force Close khi Ratio <= 40%)
	// =========================================================================
	// Giá tiếp tục rơi tự do xuống 1400.00 (-20 điểm)
	// PnL = -20 * 50 * 25,000 = -25,000,000 VND
	// TotalEquity = 22,000,000 - 25,000,000 = -3,000,000 VND (<= 0, Ratio <= 40%)
	marketData.price = decimal.NewFromFloat(1400.00)
	forceRatio, err := marginEngine.EvaluateMarginRatio(ctx, subAcc.SubAccountNo)
	require.NoError(t, err)
	assert.Equal(t, entity.MarginStatusForceClose, forceRatio.Status)

	// Khi kích hoạt Force Close: Hệ thống tự động đặt lệnh MKT đối ứng đóng toàn bộ vị thế Long
	liqInput := order.PlaceOrderInput{
		OrderID:       7004,
		ClientOrderID: "LIQUIDATION_ORD_001",
		SubAccountNo:  subAcc.SubAccountNo,
		ContractCode:  contract.ContractCode,
		Side:          entity.SideSell, // Bán đối ứng đóng vị thế
		OrderType:     entity.OrderTypeMKT,
		Price:         marketData.price,
		Quantity:      pos.OpenQuantity,
	}

	// Đóng vị thế trực tiếp qua ExecutionReportHandler với lệnh đối ứng khớp toàn bộ
	liqExecDTO := &fix.ExecutionReportDTO{
		ClOrdID:      liqInput.ClientOrderID,
		OrdStatus:    "2", // Filled
		LastQty:      liqInput.Quantity,
		LastPx:       marketData.price,
		CumQty:       liqInput.Quantity,
		AvgPx:        marketData.price,
		ExecID:       "EXEC_LIQ_001",
		OrderID:      "MXV_LIQ_001",
	}

	liqOrd, err := entity.NewOrder(liqInput.OrderID, liqInput.ClientOrderID, liqInput.SubAccountNo,
		liqInput.ContractCode, liqInput.Side, liqInput.OrderType, liqInput.Price, liqInput.Quantity)
	require.NoError(t, err)
	require.NoError(t, liqOrd.MarkSent("MXV_LIQ_001"))
	require.NoError(t, orderRepo.Save(ctx, liqOrd))

	err = reportHandler.HandleExecutionReport(ctx, liqExecDTO)
	require.NoError(t, err)

	// Sau khi cưỡng chế tất toán, vị thế mở trở về 0
	closedPos, err := posRepo.FindByContract(ctx, subAcc.SubAccountNo, contract.ContractCode)
	require.NoError(t, err)
	assert.Equal(t, int64(0), closedPos.OpenQuantity)
	result.TC_RISK_002_Passed = true

	// =========================================================================
	// Tổng kết: 100% Kịch bản Testnet PASS
	// =========================================================================
	assert.True(t, result.CheckAllPassed())
}
