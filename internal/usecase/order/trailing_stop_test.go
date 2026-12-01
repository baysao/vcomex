package order_test

import (
	"context"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/pricefeed"
	"fcom-trading-platform/internal/usecase/order"
)

// trailFixture gom dependency cho các test Trailing Stop (12-03).
type trailFixture struct {
	subRepo   *inmemory.InMemorySubAccountRepository
	ctrRepo   *inmemory.InMemoryContractRepository
	orderRepo *inmemory.InMemoryOrderRepository
	risk      *MockRiskValidator
	fix       *MockFIXGateway
	events    *MockEventPublisher
	feed      *pricefeed.InMemoryPriceFeed
	registry  *order.ConditionalRegistry
	engine    *order.TriggerEngine
	trail     *order.TrailingStopManager
	uc        *order.PlaceOrderUseCase
}

// setupTrailFixture khởi tạo stack đầy đủ (manager + PlaceOrderUseCase) với LTP cho trước.
func setupTrailFixture(t *testing.T, ltp string) *trailFixture {
	subRepo, ctrRepo, orderRepo := setupTestEnvironment(t)
	risk := &MockRiskValidator{}
	fix := &MockFIXGateway{}
	events := &MockEventPublisher{}
	feed := pricefeed.NewInMemoryPriceFeed()
	require.NoError(t, feed.SetPrice(context.Background(), "ZLEK26", decimal.RequireFromString(ltp)))

	registry := order.NewConditionalRegistry()
	engine := order.NewTriggerEngine(orderRepo, subRepo, ctrRepo, risk, fix, events, registry)
	trail := order.NewTrailingStopManager(registry, engine, feed)
	uc := order.NewPlaceOrderUseCase(subRepo, ctrRepo, orderRepo, risk, fix, events, trail)

	return &trailFixture{
		subRepo: subRepo, ctrRepo: ctrRepo, orderRepo: orderRepo,
		risk: risk, fix: fix, events: events,
		feed: feed, registry: registry, engine: engine,
		trail: trail, uc: uc,
	}
}

// placeTrail đặt lệnh Trailing Stop qua PlaceOrderUseCase (AC-4) và trả Order (chính là con trỏ
// registry đang theo dõi — cập nhật CurrentStopPx theo tick thấy qua con trỏ này).
func (fx *trailFixture) placeTrail(t *testing.T, orderID int64, clientID string, side entity.OrderSide, refPrice, offset string) *entity.Order {
	out, err := fx.uc.Execute(context.Background(), order.PlaceOrderInput{
		OrderID:       orderID,
		ClientOrderID: clientID,
		SubAccountNo:  "045C000123-1",
		ContractCode:  "ZLEK26",
		Side:          side,
		OrderType:     entity.OrderTypeTrailingStop,
		Quantity:      2,
		TrailOffset:   decPtr(offset),
		RefPrice:      decPtr(refPrice),
	})
	require.NoError(t, err)
	return out.Order
}

func assertStop(t *testing.T, ord *entity.Order, want string) {
	t.Helper()
	require.NotNil(t, ord.CurrentStopPx, "CurrentStopPx must be set")
	require.True(t, ord.CurrentStopPx.Equal(decimal.RequireFromString(want)), "CurrentStopPx=%s want=%s", ord.CurrentStopPx, want)
}

// TC-ORD-TRL-01 (P0): Long ZLEK26 @45.00, Trailing Stop Bán offset 1.0000 →
// giá tăng 48.00 → stop nâng thành 47.00 → giá giảm về 47.00 → kích hoạt MKT bán (35=D OrdType MKT).
func TestTC_ORD_TRL_01_TrailingStopMovesThenActivatesMarket(t *testing.T) {
	fx := setupTrailFixture(t, "45.0000")

	ord := fx.placeTrail(t, 9501, "CL-TRL-001", entity.SideSell, "45.0000", "1.0000")
	assert.Equal(t, entity.OrderTypeTrailingStop, ord.OrderType)
	assertStop(t, ord, "44.0000") // stop khởi tạo = refPrice − offset = 44
	require.NotNil(t, ord.TrailOffset)
	require.True(t, ord.TrailOffset.Equal(decimal.RequireFromString("1.0000")))
	assert.Equal(t, order.ConditionalArmed, mustCondState(t, fx.registry, ord.OrderID))
	assert.Empty(t, fx.fix.sentOrders) // chưa gửi FIX khi nạp (hold-then-send)

	// Giá tăng 48.00 → stop nâng thành 47.00 (một chiều), KHÔNG gửi 35=G (trail in-memory).
	require.NoError(t, fx.engine.OnTick(context.Background(), tickAt("ZLEK26", "48.0000")))
	assertStop(t, ord, "47.0000")
	assert.Empty(t, fx.fix.sentOrders)

	// No-regress (AC-2): giá hạ nhưng vẫn trên stop mới (47.5 > 47) → stop GIỮ 47, không kích hoạt.
	require.NoError(t, fx.engine.OnTick(context.Background(), tickAt("ZLEK26", "47.5000")))
	assertStop(t, ord, "47.0000")
	assert.Empty(t, fx.fix.sentOrders)

	// Giá giảm về 47.00 → chạm CurrentStopPx → kích hoạt MKT BÁN (35=D OrdType MKT).
	require.NoError(t, fx.engine.OnTick(context.Background(), tickAt("ZLEK26", "47.0000")))
	require.Len(t, fx.fix.sentOrders, 1)
	sent := fx.fix.sentOrders[0]
	assert.Equal(t, entity.OrderTypeMKT, sent.OrderType)
	assert.Equal(t, entity.SideSell, sent.Side)
	assert.True(t, sent.Price.IsZero())
	assert.Nil(t, sent.StopPrice)
	assert.NotNil(t, sent.TriggeredAt)

	saved, err := fx.orderRepo.FindByID(context.Background(), ord.OrderID)
	require.NoError(t, err)
	assert.Equal(t, entity.OrderStatusSent, saved.Status)
	assert.Equal(t, entity.OrderTypeMKT, saved.OrderType)
	assert.Equal(t, order.ConditionalTriggered, mustCondState(t, fx.registry, ord.OrderID))
	require.Len(t, fx.events.placedEvents, 1)
}

// AC-2 mirror: Trailing Mua (bảo vệ Short) — stop chỉ hạ, không bao giờ nâng.
func TestTrailingStop_BuyMirror_ProtectsShort(t *testing.T) {
	fx := setupTrailFixture(t, "50.0000") // Short @50

	ord := fx.placeTrail(t, 9502, "CL-TRL-002", entity.SideBuy, "50.0000", "1.5000")
	assertStop(t, ord, "51.5000") // stop khởi tạo = refPrice + offset = 51.5

	// Giá xuống 45 → stop hạ thành 46.5 (bám theo một chiều).
	require.NoError(t, fx.engine.OnTick(context.Background(), tickAt("ZLEK26", "45.0000")))
	assertStop(t, ord, "46.5000")
	assert.Empty(t, fx.fix.sentOrders)

	// No-regress: giá 46 (còn dưới stop) → candidate 47.5 > 46.5 → stop GIỮ 46.5, không kích hoạt.
	require.NoError(t, fx.engine.OnTick(context.Background(), tickAt("ZLEK26", "46.0000")))
	assertStop(t, ord, "46.5000")
	assert.Empty(t, fx.fix.sentOrders)

	// Giá lên chạm 46.5 → kích hoạt MKT MUA.
	require.NoError(t, fx.engine.OnTick(context.Background(), tickAt("ZLEK26", "46.5000")))
	require.Len(t, fx.fix.sentOrders, 1)
	assert.Equal(t, entity.OrderTypeMKT, fx.fix.sentOrders[0].OrderType)
	assert.Equal(t, entity.SideBuy, fx.fix.sentOrders[0].Side)
	assert.Equal(t, order.ConditionalTriggered, mustCondState(t, fx.registry, ord.OrderID))
}

// Validate (AC-4): offset/refPrice <= 0, thiếu offset, sai side → từ chối.
func TestTrailingStop_PlaceRejectsInvalid(t *testing.T) {
	fx := setupTrailFixture(t, "45.0000")
	base := order.PlaceOrderInput{
		OrderID:       9601,
		ClientOrderID: "CL-TRL-BAD",
		SubAccountNo:  "045C000123-1",
		ContractCode:  "ZLEK26",
		Side:          entity.SideSell,
		OrderType:     entity.OrderTypeTrailingStop,
		Quantity:      2,
	}

	cases := []struct {
		name   string
		mutate func(*order.PlaceOrderInput)
		errIs  error
	}{
		{"offset 0", func(in *order.PlaceOrderInput) { in.TrailOffset = decPtr("0"); in.RefPrice = decPtr("45.0000") }, entity.ErrInvalidStopPrice},
		{"offset âm", func(in *order.PlaceOrderInput) { in.TrailOffset = decPtr("-1"); in.RefPrice = decPtr("45.0000") }, entity.ErrInvalidStopPrice},
		{"refPrice 0", func(in *order.PlaceOrderInput) { in.TrailOffset = decPtr("1"); in.RefPrice = decPtr("0") }, entity.ErrInvalidStopPrice},
		{"thiếu offset", func(in *order.PlaceOrderInput) { in.TrailOffset = nil; in.RefPrice = decPtr("45.0000") }, entity.ErrInvalidStopPrice},
		{"thiếu refPrice", func(in *order.PlaceOrderInput) { in.TrailOffset = decPtr("1"); in.RefPrice = nil }, entity.ErrInvalidStopPrice},
		{"side sai", func(in *order.PlaceOrderInput) {
			in.TrailOffset = decPtr("1")
			in.RefPrice = decPtr("45.0000")
			in.Side = "HOLD"
		}, entity.ErrInvalidOrderStateTransition},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := base
			tc.mutate(&in)
			_, err := fx.uc.Execute(context.Background(), in)
			require.Error(t, err)
			assert.ErrorIs(t, err, tc.errIs)
			assert.Empty(t, fx.fix.sentOrders)
		})
	}
}

// AC-5: risk fail tại kích hoạt (Rule #2) → trailing REJECTED, không gửi FIX; trail vẫn cập nhật.
func TestTrailingStop_RiskFailAtActivation_RejectedNotSent(t *testing.T) {
	fx := setupTrailFixture(t, "45.0000")
	ord := fx.placeTrail(t, 9801, "CL-TRL-RISK", entity.SideSell, "45.0000", "1.0000")

	fx.risk.shouldFail = true
	// Trail vẫn chạy bình thường khi giá lên 48 → stop 47.
	require.NoError(t, fx.engine.OnTick(context.Background(), tickAt("ZLEK26", "48.0000")))
	assertStop(t, ord, "47.0000")

	// Chạm 47 → re-risk fail → REJECTED + event, KHÔNG gửi (Rule #2 không gửi lệnh thiếu ký quỹ).
	require.NoError(t, fx.engine.OnTick(context.Background(), tickAt("ZLEK26", "47.0000")))
	assert.Empty(t, fx.fix.sentOrders)
	require.Len(t, fx.events.rejectedEvents, 1)
	saved, err := fx.orderRepo.FindByID(context.Background(), ord.OrderID)
	require.NoError(t, err)
	assert.Equal(t, entity.OrderStatusRejected, saved.Status)
	assert.Equal(t, order.ConditionalTriggered, mustCondState(t, fx.registry, ord.OrderID))
}

// Exactly-once (AC-3): bão tick chạm → chỉ 1 lần kích hoạt MKT.
func TestTrailingStop_TickStorm_SingleActivation(t *testing.T) {
	fx := setupTrailFixture(t, "45.0000")
	ord := fx.placeTrail(t, 9701, "CL-TRL-STORM", entity.SideSell, "45.0000", "1.0000")

	require.NoError(t, fx.engine.OnTick(context.Background(), tickAt("ZLEK26", "48.0000"))) // stop 44→47
	assertStop(t, ord, "47.0000")

	require.NoError(t, fx.engine.OnTick(context.Background(), tickAt("ZLEK26", "47.0000"))) // chạm → 1
	require.NoError(t, fx.engine.OnTick(context.Background(), tickAt("ZLEK26", "47.0000"))) // lặp → bỏ qua
	require.NoError(t, fx.engine.OnTick(context.Background(), tickAt("ZLEK26", "46.5000"))) // sâu hơn → bỏ qua

	require.Len(t, fx.fix.sentOrders, 1)
	require.Len(t, fx.events.placedEvents, 1)
	assert.Equal(t, order.ConditionalTriggered, mustCondState(t, fx.registry, ord.OrderID))
}

// Arithmetic (task 1): bảng test bộ tính trail một chiều.
func TestTrailingStopCalculator_NextStop(t *testing.T) {
	calc := order.TrailingStopCalculator{}
	cases := []struct {
		name             string
		side             entity.OrderSide
		ltp, cur, offset string
		want             string
		wantErr          bool
		errIs            error
	}{
		{"sell init", entity.SideSell, "45", "0", "1", "44", false, nil},
		{"sell trail up", entity.SideSell, "48", "44", "1", "47", false, nil},
		{"sell candidate lower keeps", entity.SideSell, "46.5", "47", "1", "47", false, nil},
		{"sell candidate equal keeps", entity.SideSell, "48", "47", "1", "47", false, nil},
		{"buy init", entity.SideBuy, "50", "0", "1.5", "51.5", false, nil},
		{"buy trail down", entity.SideBuy, "45", "51.5", "1.5", "46.5", false, nil},
		{"buy candidate higher keeps", entity.SideBuy, "46", "46.5", "1.5", "46.5", false, nil},
		{"bad side", "HOLD", "45", "44", "1", "", true, entity.ErrInvalidOrderStateTransition},
		{"zero offset", entity.SideSell, "45", "44", "0", "", true, entity.ErrInvalidStopPrice},
		{"negative offset", entity.SideSell, "45", "44", "-1", "", true, entity.ErrInvalidStopPrice},
		{"zero ltp", entity.SideSell, "0", "44", "1", "", true, entity.ErrInvalidStopPrice},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := calc.NextStop(
				tc.side,
				decimal.RequireFromString(tc.ltp),
				decimal.RequireFromString(tc.cur),
				decimal.RequireFromString(tc.offset),
			)
			if tc.wantErr {
				require.Error(t, err)
				if tc.errIs != nil {
					assert.ErrorIs(t, err, tc.errIs)
				}
				return
			}
			require.NoError(t, err)
			require.True(t, got.Equal(decimal.RequireFromString(tc.want)), "got=%s want=%s", got, tc.want)
		})
	}
}
