package risk

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/usecase/margin"
)

// mockExchangeRatePort tra cứu tỷ giá giả lập
type mockExchangeRatePort struct {
	rate decimal.Decimal
}

func (m *mockExchangeRatePort) GetRate(ctx context.Context, from, to string) (decimal.Decimal, error) {
	return m.rate, nil
}

// dynamicMarketDataPort cho phép thay đổi giá thị trường linh hoạt
type dynamicMarketDataPort struct {
	mu     sync.RWMutex
	prices map[string]decimal.Decimal
}

func newDynamicMarketDataPort() *dynamicMarketDataPort {
	return &dynamicMarketDataPort{
		prices: make(map[string]decimal.Decimal),
	}
}

func (m *dynamicMarketDataPort) SetPrice(contractCode string, price decimal.Decimal) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.prices[contractCode] = price
}

func (m *dynamicMarketDataPort) GetLatestPrice(ctx context.Context, contractCode string) (decimal.Decimal, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if p, ok := m.prices[contractCode]; ok {
		return p, nil
	}
	return decimal.Zero, nil
}

func (m *dynamicMarketDataPort) GetPriceRange(ctx context.Context, contractCode string) (decimal.Decimal, decimal.Decimal, error) {
	return decimal.NewFromInt(1000), decimal.NewFromInt(2000), nil
}

// TestScenario_TC_RISK_001_CallMarginWarning nghiệm thu kịch bản kiểm thử bắt buộc TC_RISK_001
func TestScenario_TC_RISK_001_CallMarginWarning(t *testing.T) {
	ctx := context.Background()

	// 1. Khởi tạo kho dữ liệu in-memory và các ports
	subAccountRepo := inmemory.NewInMemorySubAccountRepository()
	positionRepo := inmemory.NewInMemoryPositionRepository()
	orderRepo := inmemory.NewInMemoryOrderRepository()
	mktDataPort := newDynamicMarketDataPort()
	exchangeRatePort := &mockExchangeRatePort{rate: decimal.NewFromInt(25400)} // USD/VND = 25,400
	fixGateway := &mockFIXGateway{}
	notifier := &mockAlertNotifier{}
	auditRepo := &mockAuditTrailRepo{}
	streamPort := newMockMarketDataStream()

	subAccountNo := "045C000123-1"
	contractCode := "ZCEH26"

	// 2. Thiết lập tiểu khoản ban đầu có 100,000,000 VND ký quỹ MXV
	subAcc := &entity.SubAccount{
		SubAccountNo:    subAccountNo,
		AccountNumber:   "045C000123",
		SubAccountType:  entity.SubAccountStandard,
		CashBalanceTVKD: decimal.NewFromInt(20000000),
		CashBalanceMXV:  decimal.NewFromInt(80000000),
		Status:          "ACTIVE",
		VersionID:       1,
	}
	_ = subAccountRepo.Save(ctx, subAcc)

	// Vị thế ban đầu: Long 2 hợp đồng ZCEH26 tại giá vốn 1400.00
	// Maintenance Margin = 1,800 USD/lot x 2 = 3,600 USD = 91,440,000 VND
	pos := &entity.Position{
		PositionID:              "POS-ZCEH26-01",
		SubAccountNo:            subAccountNo,
		ContractCode:            contractCode,
		Side:                    entity.SideBuy, // Long
		OpenQuantity:            2,
		AvgCostPrice:            decimal.NewFromInt(1400),
		Multiplier:              decimal.NewFromInt(50),
		InitialMarginPerLot:     decimal.NewFromInt(2000),
		MaintenanceMarginPerLot: decimal.NewFromInt(1800),
		Currency:                "USD",
	}
	_ = positionRepo.Save(ctx, pos)

	// Giá thị trường ban đầu = 1400.00 -> PnL = 0 -> Margin Ratio = 100,000,000 / 91,440,000 = 109.36% (SAFE)
	mktDataPort.SetPrice(contractCode, decimal.NewFromInt(1400))

	marginEngine := margin.NewMarginEngineService(subAccountRepo, positionRepo, mktDataPort, exchangeRatePort)
	initEval, err := marginEngine.EvaluateMarginRatio(ctx, subAccountNo)
	if err != nil {
		t.Fatalf("init eval failed: %v", err)
	}
	if initEval.Status != entity.MarginStatusSafe {
		t.Fatalf("expected initial status SAFE, got %s (ratio=%s)", initEval.Status, initEval.MarginRatio)
	}

	// 3. Khởi tạo Realtime Risk Engine components
	alertDispatcher := NewAlertDispatcher(notifier, auditRepo, 5*time.Minute)
	forceCloseEngine := NewAutoForceCloseEngine(
		subAccountRepo,
		positionRepo,
		orderRepo,
		fixGateway,
		notifier,
		auditRepo,
	)

	positionQuery := &mockPositionQueryPort{
		accountsByContract: map[string][]string{
			contractCode: {subAccountNo},
		},
	}

	scanner := NewRealtimeRiskScanner(
		streamPort,
		positionQuery,
		marginEngine,
		alertDispatcher,
		forceCloseEngine,
	)

	if err := scanner.Start(ctx); err != nil {
		t.Fatalf("start scanner failed: %v", err)
	}
	defer scanner.Stop()

	// 4. BƯỚC THỰC HIỆN TC_RISK_001:
	// Giả lập giá thị trường rớt xuống 1388.00 (-12 điểm)
	// Lỗ tạm tính = (1388 - 1400) * 2 * 50 = -1,200 USD = -30,480,000 VND
	// NAV mới = 100,000,000 - 30,480,000 = 69,520,000 VND
	// Margin Ratio = (69,520,000 / 91,440,000) * 100% = 76.03% (rơi vào khoảng 70% <= Ratio < 80% -> CALL_MARGIN)
	newPrice := decimal.NewFromInt(1388)
	mktDataPort.SetPrice(contractCode, newPrice)

	// Phát sinh sự kiện Tick giá mới
	tick := port.PriceTick{
		ContractCode: contractCode,
		Price:        newPrice,
		Timestamp:    time.Now().Unix(),
	}
	_ = streamPort.PublishTick(ctx, tick)

	// Đợi scanner xử lý
	time.Sleep(100 * time.Millisecond)

	// 5. KẾT QUẢ KỲ VỌNG TC_RISK_001:
	// 1. Trạng thái tài khoản chuyển CALL_MARGIN
	// 2. Hệ thống bắn SMS, Push Notification và Email yêu cầu NĐT bổ sung ký quỹ
	alerts := notifier.getAlerts()
	if len(alerts) != 1 {
		t.Fatalf("TC_RISK_001 FAIL: expected 1 alert event, got %d", len(alerts))
	}

	alertEvent := alerts[0]
	if alertEvent.SubAccountNo != subAccountNo {
		t.Errorf("expected alert for %s, got %s", subAccountNo, alertEvent.SubAccountNo)
	}
	if alertEvent.Status != entity.MarginStatusCallMargin {
		t.Errorf("TC_RISK_001 FAIL: expected status CALL_MARGIN, got %s", alertEvent.Status)
	}
	if alertEvent.MarginRatio.GreaterThanOrEqual(decimal.NewFromInt(80)) || alertEvent.MarginRatio.LessThan(decimal.NewFromInt(70)) {
		t.Errorf("expected margin ratio between 70%% and 80%%, got %s%%", alertEvent.MarginRatio)
	}
	if len(alertEvent.ChannelsSent) != 4 {
		t.Errorf("expected multi-channel notification (SMS, PUSH, EMAIL, BACKOFFICE), got %v", alertEvent.ChannelsSent)
	}

	t.Logf(">>> TC_RISK_001 PASSED: Alert ID=%s, Margin Ratio=%s%%, Channels=%v",
		alertEvent.AlertID, alertEvent.MarginRatio.StringFixed(2), alertEvent.ChannelsSent)
}

// TestScenario_TC_RISK_002_AutoForceCloseExecution nghiệm thu kịch bản kiểm thử bắt buộc TC_RISK_002
func TestScenario_TC_RISK_002_AutoForceCloseExecution(t *testing.T) {
	ctx := context.Background()

	// 1. Khởi tạo kho dữ liệu in-memory và các ports
	subAccountRepo := inmemory.NewInMemorySubAccountRepository()
	positionRepo := inmemory.NewInMemoryPositionRepository()
	orderRepo := inmemory.NewInMemoryOrderRepository()
	mktDataPort := newDynamicMarketDataPort()
	exchangeRatePort := &mockExchangeRatePort{rate: decimal.NewFromInt(25400)}
	fixGateway := &mockFIXGateway{}
	notifier := &mockAlertNotifier{}
	auditRepo := &mockAuditTrailRepo{}
	streamPort := newMockMarketDataStream()

	subAccountNo := "045C000888-1"
	contractCode := "ZCEH26"

	// 2. Thiết lập tiểu khoản ban đầu có 100,000,000 VND
	subAcc := &entity.SubAccount{
		SubAccountNo:    subAccountNo,
		AccountNumber:   "045C000888",
		SubAccountType:  entity.SubAccountStandard,
		CashBalanceTVKD: decimal.NewFromInt(10000000),
		CashBalanceMXV:  decimal.NewFromInt(90000000),
		Status:          "ACTIVE",
		VersionID:       1,
	}
	_ = subAccountRepo.Save(ctx, subAcc)

	// Vị thế mở: Long 2 hợp đồng ZCEH26 tại giá 1400.00
	pos := &entity.Position{
		PositionID:              "POS-ZCEH26-888",
		SubAccountNo:            subAccountNo,
		ContractCode:            contractCode,
		Side:                    entity.SideBuy, // Long
		OpenQuantity:            2,
		AvgCostPrice:            decimal.NewFromInt(1400),
		Multiplier:              decimal.NewFromInt(50),
		InitialMarginPerLot:     decimal.NewFromInt(2000),
		MaintenanceMarginPerLot: decimal.NewFromInt(1800),
		Currency:                "USD",
	}
	_ = positionRepo.Save(ctx, pos)

	// Có 1 lệnh chờ Mua LO đang treo trên sàn: Mua 1 HĐ tại 1360.00 (Status = SENT)
	pendingOrd := &entity.Order{
		OrderID:       88801,
		ClientOrderID: "PENDING-ORD-88801",
		SubAccountNo:  subAccountNo,
		ContractCode:  contractCode,
		Side:          entity.SideBuy,
		OrderType:     entity.OrderTypeLO,
		Price:         decimal.NewFromInt(1360),
		Quantity:      1,
		Status:        entity.OrderStatusSent,
	}
	_ = orderRepo.Save(ctx, pendingOrd)

	marginEngine := margin.NewMarginEngineService(subAccountRepo, positionRepo, mktDataPort, exchangeRatePort)
	alertDispatcher := NewAlertDispatcher(notifier, auditRepo, 5*time.Minute)
	forceCloseEngine := NewAutoForceCloseEngine(
		subAccountRepo,
		positionRepo,
		orderRepo,
		fixGateway,
		notifier,
		auditRepo,
	)

	positionQuery := &mockPositionQueryPort{
		accountsByContract: map[string][]string{
			contractCode: {subAccountNo},
		},
	}

	scanner := NewRealtimeRiskScanner(
		streamPort,
		positionQuery,
		marginEngine,
		alertDispatcher,
		forceCloseEngine,
	)

	if err := scanner.Start(ctx); err != nil {
		t.Fatalf("start scanner failed: %v", err)
	}
	defer scanner.Stop()

	// 3. BƯỚC THỰC HIỆN TC_RISK_002:
	// Giả lập giá giảm sâu làm Margin Ratio <= 40% (Crash Scenario):
	// Giá giảm về 1373.00 (-27 điểm)
	// Lỗ tạm tính = (1373 - 1400) * 2 * 50 = -2,700 USD = -68,580,000 VND
	// NAV mới = 100,000,000 - 68,580,000 = 31,420,000 VND
	// Margin Ratio = (31,420,000 / 91,440,000) * 100% = 34.36% (<= 40% -> FORCE_CLOSE!)
	crashPrice := decimal.NewFromInt(1373)
	mktDataPort.SetPrice(contractCode, crashPrice)

	crashTick := port.PriceTick{
		ContractCode: contractCode,
		Price:        crashPrice,
		Timestamp:    time.Now().Unix(),
	}
	_ = streamPort.PublishTick(ctx, crashTick)

	// Đợi scanner xử lý tự động
	time.Sleep(100 * time.Millisecond)

	// 4. KẾT QUẢ KỲ VỌNG TC_RISK_002:
	// 1. Tự động hủy toàn bộ lệnh chờ
	savedPendingOrd, err := orderRepo.FindByID(ctx, 88801)
	if err != nil {
		t.Fatalf("find pending order failed: %v", err)
	}
	if savedPendingOrd.Status != entity.OrderStatusCanceled {
		t.Errorf("TC_RISK_002 FAIL: pending order status should be CANCELED, got %s", savedPendingOrd.Status)
	}
	if len(fixGateway.canceledOrders) != 1 {
		t.Errorf("expected 1 cancel order request sent to FIX Gateway, got %d", len(fixGateway.canceledOrders))
	}

	// 2. Phát sinh lệnh MKT đối ứng đóng toàn bộ vị thế mở để đưa tài khoản về mức an toàn
	if len(fixGateway.sentOrders) != 1 {
		t.Fatalf("expected 1 liquidation order sent, got %d", len(fixGateway.sentOrders))
	}
	liqOrder := fixGateway.sentOrders[0]
	if liqOrder.OrderType != entity.OrderTypeMKT {
		t.Errorf("expected OrderType MKT, got %s", liqOrder.OrderType)
	}
	if liqOrder.Side != entity.SideSell {
		t.Errorf("expected opposing side SELL for Long position, got %s", liqOrder.Side)
	}
	if liqOrder.Quantity != 2 {
		t.Errorf("expected liquidation quantity 2, got %d", liqOrder.Quantity)
	}

	// 3. Vị thế mở sau xử lý trở về 0
	openPositions, err := positionRepo.ListOpenPositions(ctx, subAccountNo)
	if err != nil {
		t.Fatalf("list open positions failed: %v", err)
	}
	if len(openPositions) != 0 {
		t.Errorf("TC_RISK_002 FAIL: open positions should be 0, got %d", len(openPositions))
	}

	// 4. Kiểm tra thông báo tất toán cưỡng chế đã phát đi
	alerts := notifier.getAlerts()
	var foundForceCloseNotice bool
	for _, a := range alerts {
		if a.SubAccountNo == subAccountNo && a.Status == entity.MarginStatusForceClose {
			foundForceCloseNotice = true
			break
		}
	}
	if !foundForceCloseNotice {
		t.Errorf("expected Force Close notification dispatched to investor and broker")
	}

	// 5. Kiểm tra audit log lưu vết an toàn
	if len(auditRepo.logs) == 0 {
		t.Errorf("expected audit trail recorded for force close action")
	}

	t.Logf(">>> TC_RISK_002 PASSED: Cancelled Orders=%d, Liquidated Lots=%d, Remaining Positions=0",
		len(fixGateway.canceledOrders), liqOrder.Quantity)
}
