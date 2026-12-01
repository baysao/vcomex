package order_test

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
	"fcom-trading-platform/internal/infrastructure/pricefeed"
	"fcom-trading-platform/internal/infrastructure/risk"
	"fcom-trading-platform/internal/usecase/margin"
	"fcom-trading-platform/internal/usecase/order"
)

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

// Helper setup test environment
func setupOrderTestContext(t *testing.T, initialMXVCash decimal.Decimal) (
	context.Context,
	*entity.SubAccount,
	*entity.Contract,
	*entity.Commodity,
	*order.PlaceOrderUseCase,
	*order.CancelOrderUseCase,
	*order.ExecutionReportHandler,
	*fix.QuickFIXGatewayAdapter,
	*inmemory.InMemoryOrderRepository,
	*inmemory.InMemoryPositionRepository,
) {
	ctx := context.Background()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	orderRepo := inmemory.NewInMemoryOrderRepository()
	posRepo := inmemory.NewInMemoryPositionRepository()
	contractRepo := inmemory.NewInMemoryContractRepository()

	subAcc := &entity.SubAccount{
		SubAccountNo:   "045C000123-1",
		AccountNumber:  "045C000123",
		CashBalanceMXV: initialMXVCash,
		VersionID:      1,
		Status:         "ACTIVE",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
	require.NoError(t, subRepo.Save(ctx, subAcc))

	commodity := &entity.Commodity{
		CommodityCode:     "ZCE",
		CommodityName:     "Ngô CBOT",
		InitialMarginOrig: decimal.NewFromInt(1200), // $1,200 USD/lot
		Currency:          "USD",
	}
	commRepo := &mockCommodityRepoForOrder{commodities: map[string]*entity.Commodity{"ZCE": commodity}}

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

	fxPort := &mockFXPort{rate: decimal.NewFromInt(25000)} // 25,000 VND/USD
	marketData := &mockMarketData{price: decimal.NewFromFloat(1420.25)}
	marginEngine := margin.NewMarginEngineService(subRepo, posRepo, marketData, fxPort)

	riskValidator := risk.NewPreTradeRiskEngine(marginEngine, commRepo, posRepo, fxPort, 50, 100)
	fixGateway := fix.NewQuickFIXGatewayAdapter("FCOM_TV045", "MXV_GW")
	eventPub := &mockEventPublisher{}

	placeUC := order.NewPlaceOrderUseCase(subRepo, contractRepo, orderRepo, riskValidator, fixGateway, eventPub)
	cancelUC := order.NewCancelOrderUseCase(orderRepo, fixGateway, eventPub)
	reportHandler := order.NewExecutionReportHandler(orderRepo, posRepo, subRepo, contractRepo, commRepo, eventPub)

	return ctx, subAcc, contract, commodity, placeUC, cancelUC, reportHandler, fixGateway, orderRepo, posRepo
}

// TC_ORD_001: Đặt lệnh Giới hạn (LO) Mua hợp lệ (P0)
// Tiền đề: Tài khoản đủ ký quỹ khả dụng
// Các bước:
// 1. Chọn Mua, Mã hợp đồng ZCEH26
// 2. Nhập Giá = 1420.25 (trong khoảng trần/sàn 1300-1500)
// 3. Nhập Khối lượng = 2
// Kỳ vọng: Lệnh khởi tạo, gửi MXV qua FIX 35=D, trạng thái SENT, nhận ExecutionReport New (OrdStatus=0)
func TestTC_ORD_001_NewLimitOrder_Valid(t *testing.T) {
	// Ký quỹ 2 lot = 2 * $1,200 * 25,000 = 60,000,000 VND -> Cung cấp 100M VND
	ctx, subAcc, contract, _, placeUC, _, reportHandler, fixGateway, orderRepo, _ :=
		setupOrderTestContext(t, decimal.NewFromInt(100_000_000))

	input := order.PlaceOrderInput{
		OrderID:       1001,
		ClientOrderID: "ORD_TC001_001",
		SubAccountNo:  subAcc.SubAccountNo,
		ContractCode:  contract.ContractCode,
		Side:          entity.SideBuy,
		OrderType:     entity.OrderTypeLO,
		Price:         decimal.NewFromFloat(1420.25),
		Quantity:      2,
	}

	// 1. Thực thi đặt lệnh
	out, err := placeUC.Execute(ctx, input)
	require.NoError(t, err)
	require.NotNil(t, out)
	assert.Equal(t, entity.OrderStatusSent, out.Order.Status)

	// 2. Kiểm tra điện FIX 35=D được định tuyến
	rawFIX := fixGateway.GetSentRawMessage(input.ClientOrderID)
	require.NotEmpty(t, rawFIX)
	assert.Contains(t, rawFIX, "35=D|")
	assert.Contains(t, rawFIX, "55=ZCEH26|")
	assert.Contains(t, rawFIX, "54=1|") // Buy
	assert.Contains(t, rawFIX, "44=1420.25|")

	// 3. Giả lập Sở MXV gửi phản hồi Execution Report New (35=8, OrdStatus=0)
	err = reportHandler.HandleExecutionReport(ctx, &fix.ExecutionReportDTO{
		ClOrdID:   input.ClientOrderID,
		OrderID:   "MXV_ORD_88912",
		OrdStatus: "0",
		Symbol:    contract.ContractCode,
	})
	require.NoError(t, err)

	// 4. Kiểm tra Sổ lệnh cập nhật trạng thái có mã lệnh sàn MXV
	savedOrd, err := orderRepo.FindByClientOrderID(ctx, input.ClientOrderID)
	require.NoError(t, err)
	assert.Equal(t, "MXV_ORD_88912", *savedOrd.MXVOrderID)
}

// TC_ORD_002: Đặt lệnh LO vượt quá Ký quỹ Khả dụng (P0)
// Tiền đề: Số dư ký quỹ khả dụng < Ký quỹ yêu cầu
// Hành động: Nhập khối lượng lớn (vd: 50 hợp đồng)
// Kỳ vọng: Hệ thống từ chối ngay tại Core với lỗi ERR_RISK_001: Ký quỹ khả dụng không đủ để đặt lệnh
func TestTC_ORD_002_PreTradeRisk_InsufficientMargin(t *testing.T) {
	// Ký quỹ khả dụng chỉ có 20M VND
	ctx, subAcc, contract, _, placeUC, _, _, fixGateway, orderRepo, _ :=
		setupOrderTestContext(t, decimal.NewFromInt(20_000_000))

	// Đặt 50 hợp đồng -> Cần 50 * $1,200 * 25,000 = 1,500,000,000 VND >> 20M VND
	input := order.PlaceOrderInput{
		OrderID:       1002,
		ClientOrderID: "ORD_TC002_REJECT",
		SubAccountNo:  subAcc.SubAccountNo,
		ContractCode:  contract.ContractCode,
		Side:          entity.SideBuy,
		OrderType:     entity.OrderTypeLO,
		Price:         decimal.NewFromFloat(1420.25),
		Quantity:      50,
	}

	_, err := placeUC.Execute(ctx, input)
	require.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrPreTradeRiskFailed)
	assert.Equal(t, "ERR_RISK_001: Ký quỹ khả dụng không đủ để đặt lệnh", err.Error())

	// Lệnh lưu ở trạng thái REJECTED trong repository
	savedOrd, err := orderRepo.FindByClientOrderID(ctx, input.ClientOrderID)
	require.NoError(t, err)
	assert.Equal(t, entity.OrderStatusRejected, savedOrd.Status)

	// Không có gói tin FIX 35=D nào được gửi sang Sở MXV
	rawFIX := fixGateway.GetSentRawMessage(input.ClientOrderID)
	assert.Empty(t, rawFIX, "No FIX message should be dispatched to MXV when risk check rejects")
}

// TC_ORD_003: Đặt lệnh Thị trường (MKT) Khớp ngay (P0)
// Tiền đề: Thị trường đang mở cửa, đủ ký quỹ
// Hành động: Đặt lệnh MKT, Hướng Mua, Số lượng = 1
// Kỳ vọng: Lệnh gửi lên sàn, khớp ngay (OrdStatus=2 Filled), vị thế mở tăng thêm 1 Long
func TestTC_ORD_003_MarketOrder_ImmediateFill(t *testing.T) {
	ctx, subAcc, contract, _, placeUC, _, reportHandler, fixGateway, orderRepo, posRepo :=
		setupOrderTestContext(t, decimal.NewFromInt(80_000_000))

	input := order.PlaceOrderInput{
		OrderID:       1003,
		ClientOrderID: "ORD_TC003_MKT",
		SubAccountNo:  subAcc.SubAccountNo,
		ContractCode:  contract.ContractCode,
		Side:          entity.SideBuy,
		OrderType:     entity.OrderTypeMKT,
		Price:         decimal.Zero, // Lệnh thị trường không cần đặt trước giá
		Quantity:      1,
	}

	out, err := placeUC.Execute(ctx, input)
	require.NoError(t, err)
	assert.Equal(t, entity.OrderStatusSent, out.Order.Status)

	// Kiểm tra điện FIX 35=D gửi lên sàn có OrdType = 1 (Market)
	rawFIX := fixGateway.GetSentRawMessage(input.ClientOrderID)
	assert.Contains(t, rawFIX, "40=1|")

	// Giả lập Sở MXV khớp ngay tại giá Ask1 = 1421.00 (35=8, OrdStatus=2 Filled)
	err = reportHandler.HandleExecutionReport(ctx, &fix.ExecutionReportDTO{
		ClOrdID:   input.ClientOrderID,
		OrderID:   "MXV_MKT_MATCHED",
		OrdStatus: "2",
		Symbol:    contract.ContractCode,
		Side:      entity.SideBuy,
		LastQty:   1,
		LastPx:    decimal.NewFromFloat(1421.00),
		CumQty:    1,
		AvgPx:     decimal.NewFromFloat(1421.00),
	})
	require.NoError(t, err)

	// Trạng thái lệnh chuyển FILLED
	savedOrd, err := orderRepo.FindByClientOrderID(ctx, input.ClientOrderID)
	require.NoError(t, err)
	assert.Equal(t, entity.OrderStatusFilled, savedOrd.Status)
	assert.Equal(t, int64(1), savedOrd.FilledQuantity)
	assert.True(t, savedOrd.AverageFillPrice.Equal(decimal.NewFromFloat(1421.00)))

	// Vị thế mở tăng thêm 1 Long với giá vốn 1421.00
	pos, err := posRepo.FindByContract(ctx, subAcc.SubAccountNo, contract.ContractCode)
	require.NoError(t, err)
	require.NotNil(t, pos)
	assert.Equal(t, int64(1), pos.OpenQuantity)
	assert.Equal(t, entity.SideBuy, pos.Side)
	assert.True(t, pos.AvgCostPrice.Equal(decimal.NewFromFloat(1421.00)))
}

// TC_ORD_007: Hủy Lệnh Chờ Khớp thành công (P0)
// Tiền đề: Có lệnh LO đang chờ khớp trên sàn (SENT)
// Hành động: Nhấn "Hủy lệnh"
// Kỳ vọng: Lệnh chuyển trạng thái CANCELED sau khi nhận callback 35=8
func TestTC_ORD_007_CancelPendingOrder_Success(t *testing.T) {
	ctx, subAcc, contract, _, placeUC, cancelUC, reportHandler, fixGateway, orderRepo, _ :=
		setupOrderTestContext(t, decimal.NewFromInt(100_000_000))

	// 1. Đặt lệnh ban đầu vào sổ
	input := order.PlaceOrderInput{
		OrderID:       1007,
		ClientOrderID: "ORD_TC007_LO",
		SubAccountNo:  subAcc.SubAccountNo,
		ContractCode:  contract.ContractCode,
		Side:          entity.SideSell,
		OrderType:     entity.OrderTypeLO,
		Price:         decimal.NewFromFloat(1450.00),
		Quantity:      3,
	}
	_, err := placeUC.Execute(ctx, input)
	require.NoError(t, err)

	// 2. Người dùng gửi lệnh hủy (CancelOrderUseCase -> FIX 35=F)
	canceledOrd, err := cancelUC.Execute(ctx, order.CancelOrderInput{
		ClientOrderID: input.ClientOrderID,
		SubAccountNo:  subAcc.SubAccountNo,
	})
	require.NoError(t, err)
	assert.Equal(t, input.ClientOrderID, canceledOrd.ClientOrderID)

	// Kiểm tra điện FIX 35=F được tạo
	cancelClOrdID := "CANCEL_" + input.ClientOrderID
	rawCancel := fixGateway.GetSentRawMessage(cancelClOrdID)
	require.NotEmpty(t, rawCancel)
	assert.Contains(t, rawCancel, "35=F|")
	assert.Contains(t, rawCancel, "41=ORD_TC007_LO|")

	// 3. Sở MXV gửi phản hồi Execution Report Canceled (35=8, OrdStatus=4)
	err = reportHandler.HandleExecutionReport(ctx, &fix.ExecutionReportDTO{
		OrigClOrdID: input.ClientOrderID,
		OrdStatus:   "4",
		Symbol:      contract.ContractCode,
	})
	require.NoError(t, err)

	// 4. Lệnh chuyển trạng thái CANCELED
	finalOrd, err := orderRepo.FindByClientOrderID(ctx, input.ClientOrderID)
	require.NoError(t, err)
	assert.Equal(t, entity.OrderStatusCanceled, finalOrd.Status)
}

// TC-ORD-OCO-01 (P0): Đặt Lệnh OCO end-to-end — cặp TP LO 48.00 + SL STP 43.00 cho vị thế
// Long ZLEK26. TP LO có điện 35=D (OrdType 2 Limit) vào sổ MXV; SL giữ ARMED in-memory
// (không có điện FIX). Khi TP khớp (35=8 Filled) → SL tự động HỦY (CANCELED_BY_OCO).
func TestTC_ORD_OCO_01_EndToEnd(t *testing.T) {
	ctx := context.Background()
	subRepo, ctrRepo, orderRepo := setupTestEnvironment(t)
	posRepo := inmemory.NewInMemoryPositionRepository()
	commRepo := &mockCommodityRepoForOrder{commodities: map[string]*entity.Commodity{}}
	risk := &MockRiskValidator{}
	fixGW := fix.NewQuickFIXGatewayAdapter("FCOM_TV045", "MXV_GW")
	events := &MockEventPublisher{}
	feed := pricefeed.NewInMemoryPriceFeed()
	require.NoError(t, feed.SetPrice(ctx, "ZLEK26", decimal.RequireFromString("45.0000")))

	registry := order.NewConditionalRegistry()
	engine := order.NewTriggerEngine(orderRepo, subRepo, ctrRepo, risk, fixGW, events, registry)
	ocon := order.NewOcoManager(orderRepo, subRepo, ctrRepo, risk, fixGW, events, engine, feed, registry)
	engine.AddObserver(ocon)

	placeUC := order.NewPlaceOrderUseCase(subRepo, ctrRepo, orderRepo, risk, fixGW, events, ocon)
	reportHandler := order.NewExecutionReportHandler(orderRepo, posRepo, subRepo, ctrRepo, commRepo, events, ocon)

	input := order.PlaceOrderInput{
		OrderID:       9701,
		ClientOrderID: "ORD_OCO_TC001",
		SubAccountNo:  "045C000123-1",
		ContractCode:  "ZLEK26",
		Side:          entity.SideSell,
		OrderType:     entity.OrderTypeOCO,
		Price:         decimal.RequireFromString("48.0000"),
		StopPrice:     decPtr("43.0000"),
		Quantity:      2,
	}

	// 1. Đặt cặp OCO — TP SENT trên sàn, SL ARMED in-memory.
	out, err := placeUC.Execute(ctx, input)
	require.NoError(t, err)
	require.NotNil(t, out)
	tp := out.Order
	assert.Equal(t, entity.OrderStatusSent, tp.Status)
	assert.Equal(t, entity.OcoLegTakeProfit, tp.OcoLeg)

	// 2. Điện FIX 35=D chỉ cho chân TP (LO SELL 48); chân SL không gửi lên sàn.
	rawTP := fixGW.GetSentRawMessage("ORD_OCO_TC001-TP")
	require.NotEmpty(t, rawTP)
	assert.Contains(t, rawTP, "35=D|")
	assert.Contains(t, rawTP, "40=2|") // Limit
	assert.Contains(t, rawTP, "55=ZLEK26|")
	assert.Contains(t, rawTP, "54=2|") // Sell
	assert.Contains(t, rawTP, "44=48|")
	assert.Empty(t, fixGW.GetSentRawMessage("ORD_OCO_TC001-SL"))

	slSaved, err := orderRepo.FindByClientOrderID(ctx, "ORD_OCO_TC001-SL")
	require.NoError(t, err)
	assert.Equal(t, entity.OrderStatusPendingSend, slSaved.Status)
	assert.Equal(t, order.ConditionalArmed, mustCondState(t, registry, slSaved.OrderID))

	// 3. MXV khớp chân TP: 35=8 Filled.
	require.NoError(t, reportHandler.HandleExecutionReport(ctx, &fix.ExecutionReportDTO{
		ClOrdID:   "ORD_OCO_TC001-TP",
		OrderID:   "MXV_OCO_TC001",
		OrdStatus: "2",
		Symbol:    "ZLEK26",
		Side:      entity.SideSell,
		LastQty:   2,
		LastPx:    decimal.RequireFromString("48.0000"),
		CumQty:    2,
		AvgPx:     decimal.RequireFromString("48.0000"),
	}))

	// 4. SL tự động HỦY, cặp kết thúc (DONE).
	slFinal, err := orderRepo.FindByClientOrderID(ctx, "ORD_OCO_TC001-SL")
	require.NoError(t, err)
	assert.Equal(t, entity.OrderStatusCanceled, slFinal.Status)
	assert.Equal(t, order.ConditionalCanceledByOCO, mustCondState(t, registry, slFinal.OrderID))

	status, ok := ocon.GroupStatus(ctx, *tp.OcoGroupID)
	require.True(t, ok)
	assert.Equal(t, order.OcoGroupDone, status)
}
