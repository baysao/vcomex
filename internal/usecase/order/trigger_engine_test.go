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
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/pricefeed"
	"fcom-trading-platform/internal/usecase/order"
)

// triggerFixture gom các dependency của TriggerEngine + các mock ghi nhận hành vi.
type triggerFixture struct {
	subRepo   *inmemory.InMemorySubAccountRepository
	ctrRepo   *inmemory.InMemoryContractRepository
	orderRepo *inmemory.InMemoryOrderRepository
	risk      *MockRiskValidator
	fix       *MockFIXGateway
	events    *MockEventPublisher
	feed      *pricefeed.InMemoryPriceFeed
	registry  *order.ConditionalRegistry
	engine    *order.TriggerEngine
}

// setupTriggerFixture khởi tạo fixture với LTP ZLEK25 = 45.0000.
func setupTriggerFixture(t *testing.T) *triggerFixture {
	subRepo, ctrRepo, orderRepo := setupTestEnvironment(t)
	risk := &MockRiskValidator{}
	fix := &MockFIXGateway{}
	events := &MockEventPublisher{}
	feed := pricefeed.NewInMemoryPriceFeed()
	require.NoError(t, feed.SetPrice(context.Background(), "ZLEK25", decimal.RequireFromString("45.0000")))
	registry := order.NewConditionalRegistry()
	engine := order.NewTriggerEngine(orderRepo, subRepo, ctrRepo, risk, fix, events, registry)
	return &triggerFixture{
		subRepo: subRepo, ctrRepo: ctrRepo, orderRepo: orderRepo,
		risk: risk, fix: fix, events: events,
		feed: feed, registry: registry, engine: engine,
	}
}

// arm tạo lệnh điều kiện, SetConditional và ArmOrder — thất bại nếu vi phạm ma trận §4.
func (fx *triggerFixture) arm(
	t *testing.T,
	orderID int64,
	clientID string,
	side entity.OrderSide,
	orderType entity.OrderType,
	price, stop string,
) *entity.Order {
	ord, err := entity.NewOrder(orderID, clientID, "045C000123-1", "ZLEK25", side, orderType, decimal.RequireFromString(price), 2)
	require.NoError(t, err)
	require.NoError(t, ord.SetConditional(decimal.RequireFromString(stop)))
	require.NoError(t, fx.engine.ArmOrder(context.Background(), fx.feed, ord))
	return ord
}

func tickAt(contract, ltp string) port.PriceTick {
	return port.PriceTick{ContractCode: contract, Price: decimal.RequireFromString(ltp), Timestamp: time.Now()}
}

func TestTriggerEngine_ArmsConditionalOrder(t *testing.T) {
	fx := setupTriggerFixture(t)

	// STP Mua stop hợp lệ (47 > LTP 45) → PENDING_SEND + ARMED, chưa gửi FIX
	ord := fx.arm(t, 9001, "CL-COND-001", entity.SideBuy, entity.OrderTypeSTP, "0", "47.0000")
	saved, err := fx.orderRepo.FindByID(context.Background(), ord.OrderID)
	require.NoError(t, err)
	assert.Equal(t, entity.OrderStatusPendingSend, saved.Status)
	assert.Equal(t, order.ConditionalArmed, mustCondState(t, fx.registry, ord.OrderID))
	assert.Empty(t, fx.fix.sentOrders)

	// STP Mua stop <= LTP → từ chối nạp (§4)
	badBuy, err := entity.NewOrder(9002, "CL-COND-002", "045C000123-1", "ZLEK25", entity.SideBuy, entity.OrderTypeSTP, decimal.Zero, 2)
	require.NoError(t, err)
	require.NoError(t, badBuy.SetConditional(decimal.RequireFromString("43.0000")))
	err = fx.engine.ArmOrder(context.Background(), fx.feed, badBuy)
	assert.ErrorIs(t, err, entity.ErrInvalidStopPrice)

	// STP Bán stop >= LTP → từ chối nạp (§4)
	badSell, err := entity.NewOrder(9003, "CL-COND-003", "045C000123-1", "ZLEK25", entity.SideSell, entity.OrderTypeSTP, decimal.Zero, 2)
	require.NoError(t, err)
	require.NoError(t, badSell.SetConditional(decimal.RequireFromString("47.0000")))
	err = fx.engine.ArmOrder(context.Background(), fx.feed, badSell)
	assert.ErrorIs(t, err, entity.ErrInvalidStopPrice)

	// Loại lệnh không phải STP/STL → từ chối
	lo, err := entity.NewOrder(9004, "CL-COND-004", "045C000123-1", "ZLEK25", entity.SideBuy, entity.OrderTypeLO, decimal.RequireFromString("50.0000"), 2)
	require.NoError(t, err)
	err = fx.engine.ArmOrder(context.Background(), fx.feed, lo)
	assert.ErrorIs(t, err, entity.ErrInvalidOrderStateTransition)

	// Thiếu stop_price → từ chối
	noStop, err := entity.NewOrder(9005, "CL-COND-005", "045C000123-1", "ZLEK25", entity.SideBuy, entity.OrderTypeSTP, decimal.Zero, 2)
	require.NoError(t, err)
	err = fx.engine.ArmOrder(context.Background(), fx.feed, noStop)
	assert.ErrorIs(t, err, entity.ErrInvalidStopPrice)

	// Không hợp đồng nào bị đăng ký nhầm
	assert.Equal(t, 1, fx.registry.Len())
}

func TestTriggerEngine_STPBuy_ActivatesMarketOnCross(t *testing.T) {
	fx := setupTriggerFixture(t)
	fx.arm(t, 9011, "CL-TRG-001", entity.SideBuy, entity.OrderTypeSTP, "0", "47.0000") // LTP 45

	// Chưa chạm: LTP 46 < stop 47 → không gửi
	require.NoError(t, fx.engine.OnTick(context.Background(), tickAt("ZLEK25", "46.0000")))
	assert.Empty(t, fx.fix.sentOrders)

	// Chạm: LTP 47 >= stop 47 → kích hoạt MKT
	require.NoError(t, fx.engine.OnTick(context.Background(), tickAt("ZLEK25", "47.0000")))
	require.Len(t, fx.fix.sentOrders, 1)
	sent := fx.fix.sentOrders[0]
	assert.Equal(t, entity.OrderTypeMKT, sent.OrderType)
	assert.Equal(t, entity.SideBuy, sent.Side)
	assert.True(t, sent.Price.IsZero())
	assert.NotNil(t, sent.TriggeredAt)
	assert.Nil(t, sent.StopPrice)

	saved, err := fx.orderRepo.FindByID(context.Background(), 9011)
	require.NoError(t, err)
	assert.Equal(t, entity.OrderStatusSent, saved.Status)
	assert.Equal(t, entity.OrderTypeMKT, saved.OrderType)
	assert.NotNil(t, saved.TriggeredAt)
	assert.Equal(t, order.ConditionalTriggered, mustCondState(t, fx.registry, 9011))
	assert.Len(t, fx.events.placedEvents, 1)
}

func TestTriggerEngine_STPSell_ActivatesMarketOnCross(t *testing.T) {
	fx := setupTriggerFixture(t)
	fx.arm(t, 9012, "CL-TRG-002", entity.SideSell, entity.OrderTypeSTP, "0", "43.0000") // LTP 45

	// Chạm: LTP 43 <= stop 43 → kích hoạt MKT bán
	require.NoError(t, fx.engine.OnTick(context.Background(), tickAt("ZLEK25", "43.0000")))
	require.Len(t, fx.fix.sentOrders, 1)
	sent := fx.fix.sentOrders[0]
	assert.Equal(t, entity.OrderTypeMKT, sent.OrderType)
	assert.Equal(t, entity.SideSell, sent.Side)
}

func TestTriggerEngine_STL_ActivatesAsLimitOnCross(t *testing.T) {
	fx := setupTriggerFixture(t)
	// STL Mua: stop 47 > LTP 45, price 48 >= stop 47 → hợp lệ; chạm LTP 47 → LO giữ giá 48
	fx.arm(t, 9013, "CL-TRG-003", entity.SideBuy, entity.OrderTypeSTL, "48.0000", "47.0000")

	require.NoError(t, fx.engine.OnTick(context.Background(), tickAt("ZLEK25", "47.0000")))
	require.Len(t, fx.fix.sentOrders, 1)
	sent := fx.fix.sentOrders[0]
	assert.Equal(t, entity.OrderTypeLO, sent.OrderType)
	assert.True(t, sent.Price.Equal(decimal.RequireFromString("48.0000")))
	assert.Nil(t, sent.StopPrice)
}

func TestTriggerEngine_TickStorm_SingleActivation(t *testing.T) {
	fx := setupTriggerFixture(t)
	fx.arm(t, 9014, "CL-TRG-STORM", entity.SideBuy, entity.OrderTypeSTP, "0", "47.0000")

	// 2 tick liên tiếp đều vượt stop → chỉ 1 lần gửi (exactly-once, MarkTriggered chặn lần 2)
	require.NoError(t, fx.engine.OnTick(context.Background(), tickAt("ZLEK25", "47.0000")))
	require.NoError(t, fx.engine.OnTick(context.Background(), tickAt("ZLEK25", "48.0000")))
	assert.Len(t, fx.fix.sentOrders, 1)
	assert.Len(t, fx.events.placedEvents, 1)
	assert.Equal(t, order.ConditionalTriggered, mustCondState(t, fx.registry, 9014))
}

func TestTriggerEngine_RiskFailAtActivation_RejectedNotSent(t *testing.T) {
	fx := setupTriggerFixture(t)
	fx.risk.shouldFail = true
	fx.arm(t, 9015, "CL-TRG-RISK", entity.SideBuy, entity.OrderTypeSTP, "0", "47.0000")

	require.NoError(t, fx.engine.OnTick(context.Background(), tickAt("ZLEK25", "47.0000")))

	// Rule #2: thiếu margin tại thời điểm kích hoạt → KHÔNG gửi FIX, REJECTED + event
	assert.Empty(t, fx.fix.sentOrders)
	require.Len(t, fx.events.rejectedEvents, 1)
	saved, err := fx.orderRepo.FindByID(context.Background(), 9015)
	require.NoError(t, err)
	assert.Equal(t, entity.OrderStatusRejected, saved.Status)
	assert.Contains(t, *saved.RejectReason, "margin")
	// Điều kiện đã chạm → lệnh bị tiêu thụ (không thể hồi sinh sau khi chạm)
	assert.Equal(t, order.ConditionalTriggered, mustCondState(t, fx.registry, 9015))
}
