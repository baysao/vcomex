package order_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/fix"
	"fcom-trading-platform/internal/infrastructure/pricefeed"
	"fcom-trading-platform/internal/usecase/order"
)

// ocoFixGateway ghi nhận các lệnh hủy (35=F) — MockFIXGateway không ghi nhận nhánh hủy.
type ocoFixGateway struct {
	*MockFIXGateway
	canceledOrders []*entity.Order
}

func (m *ocoFixGateway) SendOrderCancelRequest(ctx context.Context, ord *entity.Order) error {
	if m.shouldFail {
		return errors.New("network drop on FIX socket")
	}
	m.canceledOrders = append(m.canceledOrders, ord)
	return nil
}

// ocoEvents ghi nhận các sự kiện hủy — MockEventPublisher không ghi nhận nhánh canceled.
type ocoEvents struct {
	*MockEventPublisher
	canceledEvents []*entity.Order
}

func (m *ocoEvents) PublishOrderCanceled(ctx context.Context, ord *entity.Order) error {
	m.canceledEvents = append(m.canceledEvents, ord)
	return nil
}

// ocoFixture gom dependency cho các test OCO: repos + mock ghi nhận hành vi hủy.
type ocoFixture struct {
	subRepo   *inmemory.InMemorySubAccountRepository
	ctrRepo   *inmemory.InMemoryContractRepository
	orderRepo *inmemory.InMemoryOrderRepository
	posRepo   *inmemory.InMemoryPositionRepository
	feed      *pricefeed.InMemoryPriceFeed
	registry  *order.ConditionalRegistry
	engine    *order.TriggerEngine
	fix       *ocoFixGateway
	events    *ocoEvents
	ocon      *order.OcoManager
	handler   *order.ExecutionReportHandler
}

// setupOcoFixture khởi tạo stack đầy đủ (engine + manager + handler) với LTP cho trước.
func setupOcoFixture(t *testing.T, ltp string) *ocoFixture {
	subRepo, ctrRepo, orderRepo := setupTestEnvironment(t)
	posRepo := inmemory.NewInMemoryPositionRepository()
	commRepo := &mockCommodityRepoForOrder{commodities: map[string]*entity.Commodity{}}

	fixGW := &ocoFixGateway{MockFIXGateway: &MockFIXGateway{}}
	events := &ocoEvents{MockEventPublisher: &MockEventPublisher{}}
	feed := pricefeed.NewInMemoryPriceFeed()
	require.NoError(t, feed.SetPrice(context.Background(), "ZLEK26", decimal.RequireFromString(ltp)))

	registry := order.NewConditionalRegistry()
	engine := order.NewTriggerEngine(orderRepo, subRepo, ctrRepo, &MockRiskValidator{}, fixGW, events, registry)
	ocon := order.NewOcoManager(orderRepo, subRepo, ctrRepo, &MockRiskValidator{}, fixGW, events, engine, feed, registry)
	engine.AddObserver(ocon)
	handler := order.NewExecutionReportHandler(orderRepo, posRepo, subRepo, ctrRepo, commRepo, events, ocon)

	return &ocoFixture{
		subRepo: subRepo, ctrRepo: ctrRepo, orderRepo: orderRepo,
		posRepo: posRepo,
		feed:    feed, registry: registry, engine: engine,
		fix: fixGW, events: events, ocon: ocon, handler: handler,
	}
}

func decPtr(s string) *decimal.Decimal {
	d := decimal.RequireFromString(s)
	return &d
}

// placeOCO đặt cặp OCO chuẩn TC-ORD-OCO-01: Long ZLEK26 @45 → SELL TP LO 48.00 + SL STP 43.00.
func (fx *ocoFixture) placeOCO(t *testing.T, orderID int64, clientID string) (*entity.Order, string) {
	out, err := fx.ocon.PlaceOco(context.Background(), order.PlaceOrderInput{
		OrderID:       orderID,
		ClientOrderID: clientID,
		SubAccountNo:  "045C000123-1",
		ContractCode:  "ZLEK26",
		Side:          entity.SideSell,
		OrderType:     entity.OrderTypeOCO,
		Price:         decimal.RequireFromString("48.0000"),
		StopPrice:     decPtr("43.0000"),
		Quantity:      2,
	})
	require.NoError(t, err)
	require.NotNil(t, out)
	return out.Order, *out.Order.OcoGroupID
}

// TC-ORD-OCO-01 (P0): đặt OCO TP LO 48.00 + SL STP 43.00 cho vị thế Long ZLEK26 @45.
// Khi TP LO khớp (35=8 Filled) → SL STP 43.00 tự động HỦY (CANCELED_BY_OCO),
// group DONE, consumedBy TP, KHÔNG gửi 35=F (SL chưa từng tới sàn).
func TestOco_TC_ORD_OCO_01_TPFill_CancelsSL(t *testing.T) {
	fx := setupOcoFixture(t, "45.0000")
	tp, groupID := fx.placeOCO(t, 9301, "CL-OCO-001")

	// 1. Chân TP: LO SELL 48 đã gửi lên sàn (SENT, 35=D), gắn nhóm OCO chân TP.
	assert.Equal(t, entity.OrderTypeLO, tp.OrderType)
	assert.Equal(t, entity.OrderStatusSent, tp.Status)
	assert.Equal(t, entity.OcoLegTakeProfit, tp.OcoLeg)
	assert.Equal(t, "CL-OCO-001-TP", tp.ClientOrderID)
	require.Len(t, fx.fix.sentOrders, 1)
	assert.Equal(t, tp.ClientOrderID, fx.fix.sentOrders[0].ClientOrderID)

	// 2. Chân SL: STP SELL 43 giữ ARMED in-memory (PENDING_SEND, KHÔNG có 35=D).
	sl, err := fx.orderRepo.FindByID(context.Background(), tp.OrderID+1)
	require.NoError(t, err)
	assert.Equal(t, entity.OrderTypeSTP, sl.OrderType)
	assert.Equal(t, entity.OrderStatusPendingSend, sl.Status)
	assert.Equal(t, entity.OcoLegStopLoss, sl.OcoLeg)
	assert.True(t, sl.StopPrice.Equal(decimal.RequireFromString("43.0000")))
	assert.Equal(t, order.ConditionalArmed, mustCondState(t, fx.registry, sl.OrderID))
	assert.Len(t, fx.fix.sentOrders, 1) // SL chưa gửi lên sàn

	// 3. MXV khớp chân TP: 35=8 Filled LO 48.00.
	require.NoError(t, fx.handler.HandleExecutionReport(context.Background(), &fix.ExecutionReportDTO{
		ClOrdID:   tp.ClientOrderID,
		OrderID:   "MXV_OCO_TP_001",
		OrdStatus: "2",
		Symbol:    "ZLEK26",
		Side:      entity.SideSell,
		LastQty:   2,
		LastPx:    decimal.RequireFromString("48.0000"),
		CumQty:    2,
		AvgPx:     decimal.RequireFromString("48.0000"),
	}))

	// 4. SL tự động HỦY: engine state CANCELED_BY_OCO, persist CANCELED (enum DB không đổi),
	//    group DONE với consumedBy = TP.
	savedSL, err := fx.orderRepo.FindByID(context.Background(), sl.OrderID)
	require.NoError(t, err)
	assert.Equal(t, entity.OrderStatusCanceled, savedSL.Status)
	assert.Equal(t, order.ConditionalCanceledByOCO, mustCondState(t, fx.registry, sl.OrderID))

	status, ok := fx.ocon.GroupStatus(context.Background(), groupID)
	require.True(t, ok)
	assert.Equal(t, order.OcoGroupDone, status)
	grp, ok := fx.ocon.Group(context.Background(), groupID)
	require.True(t, ok)
	assert.Equal(t, entity.OcoLegTakeProfit, grp.ConsumedByLeg)
	assert.Empty(t, grp.CancelErr)

	// 5. Event hủy đúng chân SL; KHÔNG gửi 35=F (SL chưa từng tới sàn).
	require.Len(t, fx.events.canceledEvents, 1)
	assert.Equal(t, "CL-OCO-001-SL", fx.events.canceledEvents[0].ClientOrderID)
	assert.Empty(t, fx.fix.canceledOrders)
}

// Nhánh ngược (AC-2): SL kích hoạt khi tick chạm 43 → TriggerEngine gửi MKT bán;
// TP bị hủy qua 35=F NGAY trong cùng call (không async queue), group DONE, consumedBy SL.
func TestOco_SLTrigger_CancelsTPViaFix(t *testing.T) {
	fx := setupOcoFixture(t, "45.0000")
	tp, groupID := fx.placeOCO(t, 9302, "CL-OCO-002")
	slID := tp.OrderID + 1

	// Chưa chạm: LTP 44 (> stop 43) → không kích hoạt.
	require.NoError(t, fx.engine.OnTick(context.Background(), tickAt("ZLEK26", "44.0000")))
	assert.Len(t, fx.fix.sentOrders, 1)

	// Chạm: LTP 43 <= stop 43 → SL kích hoạt MKT + hủy TP (35=F) trong cùng call.
	require.NoError(t, fx.engine.OnTick(context.Background(), tickAt("ZLEK26", "43.0000")))

	require.Len(t, fx.fix.sentOrders, 2) // TP LO + SL MKT
	act := fx.fix.sentOrders[1]
	assert.Equal(t, entity.OrderTypeMKT, act.OrderType)
	assert.Equal(t, entity.SideSell, act.Side)
	assert.Equal(t, "CL-OCO-002-SL", act.ClientOrderID)

	// TP bị hủy qua 35=F với đúng ClOrdID — cùng call kích hoạt (observer đồng bộ).
	require.Len(t, fx.fix.canceledOrders, 1)
	assert.Equal(t, "CL-OCO-002-TP", fx.fix.canceledOrders[0].ClientOrderID)

	status, ok := fx.ocon.GroupStatus(context.Background(), groupID)
	require.True(t, ok)
	assert.Equal(t, order.OcoGroupDone, status)
	grp, ok := fx.ocon.Group(context.Background(), groupID)
	require.True(t, ok)
	assert.Equal(t, entity.OcoLegStopLoss, grp.ConsumedByLeg)

	// SL đã kích hoạt → registry TRIGGERED; TP vẫn SENT (CANCELED do ack 35=8 cập nhật sau).
	assert.Equal(t, order.ConditionalTriggered, mustCondState(t, fx.registry, slID))
	tpSaved, err := fx.orderRepo.FindByID(context.Background(), tp.OrderID)
	require.NoError(t, err)
	assert.Equal(t, entity.OrderStatusSent, tpSaved.Status)
}

// Đồng thời (AC-3): cuộc đua giữa 2 nguồn tiêu thụ — 35=8 fill TP (handler) vs kích hoạt SL
// (engine: mark TRIGGERED rồi claim trước khi gửi). Chỉ 1 lần hủy chân còn lại (single-writer
// per group / exactly-once), group DONE không lỗi; bên thua cuộc báo engine dừng gửi.
func TestOco_ConcurrentConsume_ExactlyOnceCancel(t *testing.T) {
	fx := setupOcoFixture(t, "45.0000")
	tp, groupID := fx.placeOCO(t, 9303, "CL-OCO-003")
	slID := tp.OrderID + 1
	sl, err := fx.orderRepo.FindByID(context.Background(), slID)
	require.NoError(t, err)

	var wg sync.WaitGroup
	wg.Add(2)
	start := make(chan struct{})
	var errs [2]error
	go func() { // G1: 35=8 TP fill chạy tới ExecutionReportHandler
		<-start
		errs[0] = fx.ocon.OnLegConsumed(context.Background(), tp.OrderID)
		wg.Done()
	}()
	go func() { // G2: engine kích hoạt chân SL (mark TRIGGERED → claim trước khi gửi)
		<-start
		fx.registry.MarkTriggered(sl.OrderID)
		errs[1] = fx.ocon.OnConditionalActivated(context.Background(), sl)
		wg.Done()
	}()
	close(start)
	wg.Wait()
	require.NoError(t, errs[0])
	// G2 thắng claim → nil; thua (TP tiêu thụ trước) → sentinel báo engine dừng gửi.
	require.True(t, errs[1] == nil || errors.Is(errs[1], order.ErrOcoSiblingConsumed), "errs[1]=%v", errs[1])

	// Đúng 1 hành động hủy: hoặc SL in-memory (1 canceledEvent) hoặc TP 35=F (1 cancel request).
	total := len(fx.events.canceledEvents) + len(fx.fix.canceledOrders)
	assert.Equal(t, 1, total)

	status, ok := fx.ocon.GroupStatus(context.Background(), groupID)
	require.True(t, ok)
	assert.Equal(t, order.OcoGroupDone, status)
	grp, ok := fx.ocon.Group(context.Background(), groupID)
	require.True(t, ok)
	assert.Empty(t, grp.CancelErr)
	assert.Contains(t, []entity.OrderOcoLeg{entity.OcoLegTakeProfit, entity.OcoLegStopLoss}, grp.ConsumedByLeg)

	// SL kết thúc ở trạng thái hợp lệ: TP thắng → CANCELED_BY_OCO; SL thắng → TRIGGERED (đã gửi MKT).
	slState, _ := fx.registry.State(slID)
	assert.Contains(t, []order.ConditionalState{order.ConditionalCanceledByOCO, order.ConditionalTriggered}, slState)
}

// Validate (task 2): tương quan giá TP/SL sai, thiếu stop, sai loại input, vi phạm §4 động → từ chối.
func TestOco_Validate_RejectsInvalidPairs(t *testing.T) {
	fx := setupOcoFixture(t, "45.0000")

	// SELL (đóng Long): TP phải > SL stop → TP 43 < SL 48 sai tương quan → từ chối.
	_, err := fx.ocon.PlaceOco(context.Background(), order.PlaceOrderInput{
		OrderID:       9401,
		ClientOrderID: "CL-OCO-BAD1",
		SubAccountNo:  "045C000123-1",
		ContractCode:  "ZLEK26",
		Side:          entity.SideSell,
		OrderType:     entity.OrderTypeOCO,
		Price:         decimal.RequireFromString("43.0000"),
		StopPrice:     decPtr("48.0000"),
		Quantity:      2,
	})
	require.Error(t, err)

	// BUY (đóng Short): TP phải < SL stop → TP 48 > SL 43 sai tương quan → từ chối.
	_, err = fx.ocon.PlaceOco(context.Background(), order.PlaceOrderInput{
		OrderID:       9402,
		ClientOrderID: "CL-OCO-BAD2",
		SubAccountNo:  "045C000123-1",
		ContractCode:  "ZLEK26",
		Side:          entity.SideBuy,
		OrderType:     entity.OrderTypeOCO,
		Price:         decimal.RequireFromString("48.0000"),
		StopPrice:     decPtr("43.0000"),
		Quantity:      2,
	})
	require.Error(t, err)

	// Thiếu stop_price → từ chối.
	_, err = fx.ocon.PlaceOco(context.Background(), order.PlaceOrderInput{
		OrderID:       9403,
		ClientOrderID: "CL-OCO-BAD3",
		SubAccountNo:  "045C000123-1",
		ContractCode:  "ZLEK26",
		Side:          entity.SideSell,
		OrderType:     entity.OrderTypeOCO,
		Price:         decimal.RequireFromString("48.0000"),
		Quantity:      2,
	})
	require.Error(t, err)

	// Input không phải OCO → từ chối tường minh.
	_, err = fx.ocon.PlaceOco(context.Background(), order.PlaceOrderInput{
		OrderID:       9404,
		ClientOrderID: "CL-OCO-BAD4",
		SubAccountNo:  "045C000123-1",
		ContractCode:  "ZLEK26",
		Side:          entity.SideSell,
		OrderType:     entity.OrderTypeLO,
		Price:         decimal.RequireFromString("48.0000"),
		Quantity:      2,
	})
	require.Error(t, err)

	// §4 động: SELL stop 50 (>= LTP 45) → ArmOrder từ chối ErrInvalidStopPrice.
	_, err = fx.ocon.PlaceOco(context.Background(), order.PlaceOrderInput{
		OrderID:       9405,
		ClientOrderID: "CL-OCO-BAD5",
		SubAccountNo:  "045C000123-1",
		ContractCode:  "ZLEK26",
		Side:          entity.SideSell,
		OrderType:     entity.OrderTypeOCO,
		Price:         decimal.RequireFromString("52.0000"),
		StopPrice:     decPtr("50.0000"),
		Quantity:      2,
	})
	assert.ErrorIs(t, err, entity.ErrInvalidStopPrice)

	// Không có lệnh nào bị gửi / cặp nào được đăng ký.
	assert.Empty(t, fx.fix.sentOrders)
	assert.Empty(t, fx.fix.canceledOrders)
	assert.Empty(t, fx.events.canceledEvents)
}

// AC-4: PlaceOrderUseCase nhận OrderTypeOCO delegate sang OcoManager; thiếu OcoManager → lỗi
// tường minh; luồng LO/MKT hiện tại không đổi.
func TestOco_PlaceOrder_Branching(t *testing.T) {
	subRepo, ctrRepo, orderRepo := setupTestEnvironment(t)
	risk := &MockRiskValidator{}
	fixGW := &MockFIXGateway{}
	events := &MockEventPublisher{}
	feed := pricefeed.NewInMemoryPriceFeed()
	require.NoError(t, feed.SetPrice(context.Background(), "ZLEK26", decimal.RequireFromString("45.0000")))
	registry := order.NewConditionalRegistry()
	engine := order.NewTriggerEngine(orderRepo, subRepo, ctrRepo, risk, fixGW, events, registry)
	ocon := order.NewOcoManager(orderRepo, subRepo, ctrRepo, risk, fixGW, events, engine, feed, registry)
	engine.AddObserver(ocon)

	uc := order.NewPlaceOrderUseCase(subRepo, ctrRepo, orderRepo, risk, fixGW, events, ocon)

	in := order.PlaceOrderInput{
		OrderID:       9501,
		ClientOrderID: "CL-OCO-UC",
		SubAccountNo:  "045C000123-1",
		ContractCode:  "ZLEK26",
		Side:          entity.SideSell,
		OrderType:     entity.OrderTypeOCO,
		Price:         decimal.RequireFromString("48.0000"),
		StopPrice:     decPtr("43.0000"),
		Quantity:      2,
	}
	out, err := uc.Execute(context.Background(), in)
	require.NoError(t, err)
	assert.Equal(t, entity.OrderStatusSent, out.Order.Status)
	assert.Equal(t, "CL-OCO-UC-TP", out.Order.ClientOrderID)

	// Không có OcoManager → OCO bị từ chối tường minh.
	ucNoCon := order.NewPlaceOrderUseCase(subRepo, ctrRepo, orderRepo, risk, fixGW, events)
	_, err = ucNoCon.Execute(context.Background(), in)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "OcoManager")

	// LO vẫn chạy bình thường qua cùng use case (AC-4: backward-compatible).
	loOut, err := uc.Execute(context.Background(), order.PlaceOrderInput{
		OrderID:       9502,
		ClientOrderID: "CL-ORD-9502",
		SubAccountNo:  "045C000123-1",
		ContractCode:  "ZLEK26",
		Side:          entity.SideBuy,
		OrderType:     entity.OrderTypeLO,
		Price:         decimal.RequireFromString("62.5000"),
		Quantity:      2,
	})
	require.NoError(t, err)
	assert.Equal(t, entity.OrderStatusSent, loOut.Order.Status)
}
