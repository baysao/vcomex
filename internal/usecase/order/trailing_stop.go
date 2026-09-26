package order

import (
	"context"
	"fmt"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// TrailingStopCalculator tính giá dừng trượt MỘT CHIỀU (decimal toàn bộ — Rule #1):
//
//	Trailing Bán (bảo vệ Long):  candidate = ltp − offset; kết quả = max(candidate, current) — chỉ nâng.
//	Trailing Mua (bảo vệ Short): candidate = ltp + offset; kết quả = min(candidate, current) — chỉ hạ.
//
// current == 0 (chưa khởi tạo) → khởi tạo từ giá tham chiếu ∓ offset. Không trạng thái — tĩnh,
// tái sử dụng cho cả khởi tạo (PlaceTrailingStop) và cập nhật theo tick (TriggerEngine).
type TrailingStopCalculator struct{}

// NextStop trả về stop kế tiếp theo trail một chiều. Validate: side hợp lệ, offset > 0, ltp > 0.
func (TrailingStopCalculator) NextStop(
	side entity.OrderSide,
	ltp, current, offset decimal.Decimal,
) (decimal.Decimal, error) {
	if side != entity.SideBuy && side != entity.SideSell {
		return decimal.Zero, fmt.Errorf("%w: invalid side %s", entity.ErrInvalidOrderStateTransition, side)
	}
	if !offset.IsPositive() {
		return decimal.Zero, fmt.Errorf("%w: trail offset must be positive, got %s", entity.ErrInvalidStopPrice, offset)
	}
	if !ltp.IsPositive() {
		return decimal.Zero, fmt.Errorf("%w: trail ltp/ref price must be positive, got %s", entity.ErrInvalidStopPrice, ltp)
	}

	if !current.IsPositive() {
		// Khởi tạo từ giá tham chiếu hiện tại ∓ offset.
		if side == entity.SideSell {
			return ltp.Sub(offset), nil
		}
		return ltp.Add(offset), nil
	}

	candidate := ltp.Sub(offset)
	if side == entity.SideBuy {
		candidate = ltp.Add(offset)
	}

	switch side {
	case entity.SideSell:
		// Chỉ nâng — giá lên có lợi cho Long: stop bám theo, không bao giờ lùi.
		if candidate.GreaterThan(current) {
			return candidate, nil
		}
	case entity.SideBuy:
		// Chỉ hạ — giá xuống có lợi cho Short: stop bám theo, không bao giờ nâng.
		if candidate.LessThan(current) {
			return candidate, nil
		}
	}
	return current, nil
}

// TrailingStopManager điều phối lệnh Trailing Stop theo mô hình hold-then-send (12-01):
// đặt lệnh → ArmOrder (ARMED in-memory, stop khởi tạo refPrice ∓ offset), tick cập nhật
// CurrentStopPx một chiều (in-memory, KHÔNG 35=G), khi LTP chạm → TriggerEngine kích hoạt
// MKT 35=D (đường activation chuẩn 12-01 — exactly-once + re-risk Rule #2).
type TrailingStopManager struct {
	registry  *ConditionalRegistry
	trigger   *TriggerEngine
	priceFeed port.PriceFeedPort
	calc      TrailingStopCalculator
}

// NewTrailingStopManager khởi tạo manager. Deps tối thiểu: registry + trigger (hold-then-send)
// + priceFeed (truyền tiếp cho TriggerEngine.ArmOrder — bắt buộc theo signature; trailing không
// dùng kiểm tra động §4 tại nạp — xem ArmOrder). orderRepo/eventPublisher KHÔNG cần: ArmOrder
// tự persist PENDING_SEND (events chỉ phát tại activation, đúng 12-01) — lệch danh sách deps
// plan, ghi ở SUMMARY.
func NewTrailingStopManager(
	registry *ConditionalRegistry,
	trigger *TriggerEngine,
	priceFeed port.PriceFeedPort,
) *TrailingStopManager {
	return &TrailingStopManager{
		registry:  registry,
		trigger:   trigger,
		priceFeed: priceFeed,
	}
}

// PlaceTrailingStop đặt lệnh Trailing Stop: validate offset/refPrice → khởi tạo stop từ
// refPrice ∓ offset → SetTrailing → ArmOrder (PENDING_SEND + ARMED). Risk tại KÍCH HOẠT
// (Rule #2 — giống STP/STL 12-01, không đặt cọc khi nạp vì lệnh chưa lên sàn).
func (m *TrailingStopManager) PlaceTrailingStop(ctx context.Context, input PlaceOrderInput) (*entity.Order, error) {
	if input.OrderType != entity.OrderTypeTrailingStop {
		return nil, fmt.Errorf("%w: expected trailing stop, got %s", entity.ErrInvalidOrderStateTransition, input.OrderType)
	}
	if input.TrailOffset == nil || input.RefPrice == nil {
		return nil, fmt.Errorf("%w: trailing stop requires trail offset and ref price", entity.ErrInvalidStopPrice)
	}

	initStop, err := m.calc.NextStop(input.Side, *input.RefPrice, decimal.Zero, *input.TrailOffset)
	if err != nil {
		return nil, err
	}

	orderID := input.OrderID
	if orderID == 0 {
		orderID = time.Now().UnixNano()
	}
	ord, err := entity.NewOrder(
		orderID,
		input.ClientOrderID,
		input.SubAccountNo,
		input.ContractCode,
		input.Side,
		entity.OrderTypeTrailingStop,
		decimal.Zero,
		input.Quantity,
	)
	if err != nil {
		return nil, fmt.Errorf("create trailing stop order: %w", err)
	}
	if err := ord.SetTrailing(*input.TrailOffset, initStop); err != nil {
		return nil, err
	}
	if err := m.trigger.ArmOrder(ctx, m.priceFeed, ord); err != nil {
		return nil, err
	}
	return ord, nil
}
