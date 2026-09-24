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
)

// mockMarketDataStream cài đặt giả lập port.MarketDataStreamPort
type mockMarketDataStream struct {
	mu     sync.Mutex
	chans  []chan port.PriceTick
	closed bool
}

func newMockMarketDataStream() *mockMarketDataStream {
	return &mockMarketDataStream{}
}

func (m *mockMarketDataStream) SubscribeTicks(ctx context.Context) (<-chan port.PriceTick, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	ch := make(chan port.PriceTick, 100)
	m.chans = append(m.chans, ch)
	return ch, nil
}

func (m *mockMarketDataStream) PublishTick(ctx context.Context, tick port.PriceTick) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, ch := range m.chans {
		select {
		case ch <- tick:
		default:
		}
	}
	return nil
}

// mockPositionQueryPort cài đặt port.PositionQueryPort
type mockPositionQueryPort struct {
	accountsByContract map[string][]string
}

func (m *mockPositionQueryPort) ListAccountsWithPositionsInContract(ctx context.Context, contractCode string) ([]string, error) {
	return m.accountsByContract[contractCode], nil
}

// mockMarginEvaluator cài đặt MarginEvaluator
type mockMarginEvaluator struct {
	results map[string]*entity.MarginEvaluationResult
}

func (m *mockMarginEvaluator) EvaluateMarginRatio(ctx context.Context, subAccountNo string) (*entity.MarginEvaluationResult, error) {
	if res, exists := m.results[subAccountNo]; exists {
		return res, nil
	}
	return &entity.MarginEvaluationResult{
		SubAccountNo: subAccountNo,
		MarginRatio:  decimal.NewFromInt(120),
		Status:       entity.MarginStatusSafe,
	}, nil
}

func TestRealtimeRiskScanner_LifecycleAndTickProcessing(t *testing.T) {
	ctx := context.Background()

	streamPort := newMockMarketDataStream()
	positionQuery := &mockPositionQueryPort{
		accountsByContract: map[string][]string{
			"ZCEH26": {"045C001-1", "045C002-1"},
		},
	}

	evaluator := &mockMarginEvaluator{
		results: map[string]*entity.MarginEvaluationResult{
			"045C001-1": {
				SubAccountNo: "045C001-1",
				MarginRatio:  decimal.NewFromInt(75),
				Status:       entity.MarginStatusCallMargin,
				Equity: entity.AccountEquity{
					TotalEquityVND:            decimal.NewFromInt(75000000),
					TotalMaintenanceMarginVND: decimal.NewFromInt(100000000),
				},
			},
			"045C002-1": {
				SubAccountNo: "045C002-1",
				MarginRatio:  decimal.NewFromInt(35),
				Status:       entity.MarginStatusForceClose,
				Equity: entity.AccountEquity{
					TotalEquityVND:            decimal.NewFromInt(35000000),
					TotalMaintenanceMarginVND: decimal.NewFromInt(100000000),
				},
			},
		},
	}

	notifier := &mockAlertNotifier{}
	auditRepo := &mockAuditTrailRepo{}
	dispatcher := NewAlertDispatcher(notifier, auditRepo, 1*time.Minute)

	subAccountRepo := inmemory.NewInMemorySubAccountRepository()
	positionRepo := inmemory.NewInMemoryPositionRepository()
	orderRepo := inmemory.NewInMemoryOrderRepository()
	fixGateway := &mockFIXGateway{}

	// Chuẩn bị dữ liệu tài khoản 045C002-1 để sẵn sàng cho Auto Force Close
	subAcc2 := &entity.SubAccount{
		SubAccountNo:  "045C002-1",
		AccountNumber: "045C002",
		Status:        "ACTIVE",
		VersionID:     1,
	}
	_ = subAccountRepo.Save(ctx, subAcc2)
	pos2 := &entity.Position{
		PositionID:   "POS-002",
		SubAccountNo: "045C002-1",
		ContractCode: "ZCEH26",
		Side:         entity.SideBuy,
		OpenQuantity: 2,
		AvgCostPrice: decimal.NewFromInt(1400),
		Multiplier:   decimal.NewFromInt(50),
	}
	_ = positionRepo.Save(ctx, pos2)

	forceCloseEngine := NewAutoForceCloseEngine(
		subAccountRepo,
		positionRepo,
		orderRepo,
		fixGateway,
		notifier,
		auditRepo,
	)

	scanner := NewRealtimeRiskScanner(
		streamPort,
		positionQuery,
		evaluator,
		dispatcher,
		forceCloseEngine,
	)

	// 1. Khởi động scanner
	if err := scanner.Start(ctx); err != nil {
		t.Fatalf("start scanner failed: %v", err)
	}

	// Kiểm tra không cho start 2 lần
	if err := scanner.Start(ctx); err == nil {
		t.Errorf("expected error when starting already running scanner")
	}

	// 2. Bắn tick giá ZCEH26
	tick := port.PriceTick{
		ContractCode: "ZCEH26",
		Price:        decimal.NewFromInt(1380),
		Timestamp:    time.Now().Unix(),
	}
	_ = streamPort.PublishTick(ctx, tick)

	// Chờ ngắn để worker goroutine xử lý tick
	time.Sleep(100 * time.Millisecond)

	// 3. Xác thực:
	// - 045C001-1 (Call Margin) -> Alert Dispatcher bắn cảnh báo
	// - 045C002-1 (Force Close) -> Auto Force Close Engine tự động thanh lý vị thế
	alerts := notifier.getAlerts()
	if len(alerts) < 2 {
		t.Fatalf("expected at least 2 alerts (1 Call Margin + 1 Liquidation), got %d", len(alerts))
	}

	var hasCallMarginAlert, hasForceCloseAlert bool
	for _, a := range alerts {
		if a.SubAccountNo == "045C001-1" && a.Status == entity.MarginStatusCallMargin {
			hasCallMarginAlert = true
		}
		if a.SubAccountNo == "045C002-1" && a.Status == entity.MarginStatusForceClose {
			hasForceCloseAlert = true
		}
	}

	if !hasCallMarginAlert {
		t.Errorf("expected Call Margin alert for 045C001-1")
	}
	if !hasForceCloseAlert {
		t.Errorf("expected Force Close alert for 045C002-1")
	}

	// Xác nhận vị thế của 045C002-1 đã bị đóng về 0
	openPositions, _ := positionRepo.ListOpenPositions(ctx, "045C002-1")
	if len(openPositions) != 0 {
		t.Errorf("expected 0 open positions for 045C002-1, got %d", len(openPositions))
	}

	// 4. Dừng scanner an toàn
	scanner.Stop()
}
