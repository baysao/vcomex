package risk

import (
	"context"
	"sync"
	"testing"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
)

type mockFIXGateway struct {
	mu             sync.Mutex
	sentOrders     []*entity.Order
	canceledOrders []*entity.Order
}

func (m *mockFIXGateway) SendNewOrderSingle(ctx context.Context, order *entity.Order) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	copied := *order
	m.sentOrders = append(m.sentOrders, &copied)
	return "CLORD-" + order.ClientOrderID, nil
}

func (m *mockFIXGateway) SendOrderCancelRequest(ctx context.Context, order *entity.Order) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	copied := *order
	m.canceledOrders = append(m.canceledOrders, &copied)
	return nil
}

func TestAutoForceCloseEngine_ExecuteForceClose(t *testing.T) {
	ctx := context.Background()

	subAccountRepo := inmemory.NewInMemorySubAccountRepository()
	positionRepo := inmemory.NewInMemoryPositionRepository()
	orderRepo := inmemory.NewInMemoryOrderRepository()
	fixGateway := &mockFIXGateway{}
	notifier := &mockAlertNotifier{}
	auditRepo := &mockAuditTrailRepo{}

	engine := NewAutoForceCloseEngine(
		subAccountRepo,
		positionRepo,
		orderRepo,
		fixGateway,
		notifier,
		auditRepo,
	)

	subAccountNo := "045C000999-1"
	subAcc := &entity.SubAccount{
		SubAccountNo:    subAccountNo,
		AccountNumber:   "045C000999",
		SubAccountType:  entity.SubAccountStandard,
		CashBalanceTVKD: decimal.NewFromInt(10000000),
		CashBalanceMXV:  decimal.NewFromInt(20000000),
		VersionID:       1,
		Status:          "ACTIVE",
	}
	_ = subAccountRepo.Save(ctx, subAcc)

	// 1. Tạo 2 lệnh chờ (1 PENDING_SEND, 1 SENT)
	ord1 := &entity.Order{
		OrderID:       101,
		ClientOrderID: "ORD-101",
		SubAccountNo:  subAccountNo,
		ContractCode:  "ZCEH26",
		Side:          entity.SideBuy,
		OrderType:     entity.OrderTypeLO,
		Price:         decimal.NewFromInt(1390),
		Quantity:      2,
		Status:        entity.OrderStatusPendingSend,
	}
	ord2 := &entity.Order{
		OrderID:       102,
		ClientOrderID: "ORD-102",
		SubAccountNo:  subAccountNo,
		ContractCode:  "ZCEH26",
		Side:          entity.SideBuy,
		OrderType:     entity.OrderTypeLO,
		Price:         decimal.NewFromInt(1385),
		Quantity:      1,
		Status:        entity.OrderStatusSent,
	}
	_ = orderRepo.Save(ctx, ord1)
	_ = orderRepo.Save(ctx, ord2)

	// 2. Tạo 2 vị thế mở: 1 Long ZCEH26 (5 lot), 1 Short ZSEH26 (2 lot)
	pos1 := &entity.Position{
		PositionID:              "POS-1",
		SubAccountNo:            subAccountNo,
		ContractCode:            "ZCEH26",
		Side:                    entity.SideBuy, // Long
		OpenQuantity:            5,
		AvgCostPrice:            decimal.NewFromInt(1400),
		Multiplier:              decimal.NewFromInt(50),
		InitialMarginPerLot:     decimal.NewFromInt(3000),
		MaintenanceMarginPerLot: decimal.NewFromInt(2500),
		Currency:                "USD",
	}
	pos2 := &entity.Position{
		PositionID:              "POS-2",
		SubAccountNo:            subAccountNo,
		ContractCode:            "ZSEH26",
		Side:                    entity.SideSell, // Short
		OpenQuantity:            2,
		AvgCostPrice:            decimal.NewFromInt(1050),
		Multiplier:              decimal.NewFromInt(50),
		InitialMarginPerLot:     decimal.NewFromInt(3500),
		MaintenanceMarginPerLot: decimal.NewFromInt(3000),
		Currency:                "USD",
	}
	_ = positionRepo.Save(ctx, pos1)
	_ = positionRepo.Save(ctx, pos2)

	// Đánh giá Margin Ratio vi phạm ngưỡng cưỡng chế (38% <= 40%)
	triggerResult := &entity.MarginEvaluationResult{
		SubAccountNo: subAccountNo,
		MarginRatio:  decimal.NewFromInt(38),
		Status:       entity.MarginStatusForceClose,
	}

	// 3. Kích hoạt Auto Force Close
	record, err := engine.ExecuteForceClose(ctx, subAccountNo, triggerResult)
	if err != nil {
		t.Fatalf("ExecuteForceClose failed: %v", err)
	}

	// 4. Kiểm tra SLA thực thi < 100ms
	if record.ExecutionDurationMs >= 100 {
		t.Errorf("Execution SLA violated: expected < 100ms, got %dms", record.ExecutionDurationMs)
	}

	// 5. Kiểm tra kết quả hủy lệnh chờ
	if record.CancelledOrdersCount != 2 {
		t.Errorf("expected 2 cancelled orders, got %d", record.CancelledOrdersCount)
	}
	if len(fixGateway.canceledOrders) != 2 {
		t.Errorf("expected 2 cancel requests sent to FIX, got %d", len(fixGateway.canceledOrders))
	}

	// Xác nhận trạng thái lệnh trong DB đã chuyển CANCELED
	savedOrd1, _ := orderRepo.FindByID(ctx, 101)
	if savedOrd1.Status != entity.OrderStatusCanceled {
		t.Errorf("expected ord1 status CANCELED, got %s", savedOrd1.Status)
	}
	savedOrd2, _ := orderRepo.FindByID(ctx, 102)
	if savedOrd2.Status != entity.OrderStatusCanceled {
		t.Errorf("expected ord2 status CANCELED, got %s", savedOrd2.Status)
	}

	// 6. Kiểm tra phát sinh lệnh MKT đối ứng
	if record.ClosedPositionsCount != 2 {
		t.Errorf("expected 2 closed positions, got %d", record.ClosedPositionsCount)
	}
	if len(fixGateway.sentOrders) != 2 {
		t.Fatalf("expected 2 liquidation orders sent to FIX, got %d", len(fixGateway.sentOrders))
	}

	// Kiểm tra chiều lệnh đối ứng:
	// pos1 Long 5 lot -> phải có lệnh MKT Bán 5 lot
	// pos2 Short 2 lot -> phải có lệnh MKT Mua 2 lot
	var sellQty, buyQty int64
	for _, ord := range fixGateway.sentOrders {
		if ord.OrderType != entity.OrderTypeMKT {
			t.Errorf("expected MKT order, got %s", ord.OrderType)
		}
		if ord.Side == entity.SideSell {
			sellQty += ord.Quantity
		} else if ord.Side == entity.SideBuy {
			buyQty += ord.Quantity
		}
	}
	if sellQty != 5 {
		t.Errorf("expected 5 sell qty, got %d", sellQty)
	}
	if buyQty != 2 {
		t.Errorf("expected 2 buy qty, got %d", buyQty)
	}

	// 7. Kiểm tra vị thế mở trở về 0
	openPositionsRemaining, _ := positionRepo.ListOpenPositions(ctx, subAccountNo)
	if len(openPositionsRemaining) != 0 {
		t.Errorf("expected 0 open positions remaining, got %d", len(openPositionsRemaining))
	}

	// 8. Kiểm tra trạng thái tài khoản mở khóa và bắn thông báo
	updatedSubAcc, _ := subAccountRepo.FindBySubAccountNo(ctx, subAccountNo)
	if updatedSubAcc.Status != "ACTIVE" {
		t.Errorf("expected sub-account status ACTIVE, got %s", updatedSubAcc.Status)
	}
	if len(notifier.getAlerts()) != 1 {
		t.Errorf("expected 1 liquidation alert sent, got %d", len(notifier.getAlerts()))
	}
	if len(auditRepo.logs) != 1 {
		t.Errorf("expected 1 audit log recorded, got %d", len(auditRepo.logs))
	}
}
