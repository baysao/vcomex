package copy

import (
	"fmt"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
)

// Lưu ý đơn vị: `entity.Order.Quantity` là int64 (lot), nên sizing trả về lot
// nguyên — round-down theo lotStep, dưới min thì skip có log (không làm tròn
// lên bao giờ). AC-1 đọc "0.5 → 0.01" là tỉ lệ 0.02, chứng minh bằng lot nguyên.

var (
	ErrSizingInvalid = fmt.Errorf("sizing sai tham số")
	ErrBelowMinQty   = fmt.Errorf("qty dưới min: skip leg, không làm tròn lên")
)

// SizeRatio tính lot follower = floor(masterLots × followerEquity/masterEquity / step) × step.
func SizeRatio(masterLots int64, masterEquity, followerEquity decimal.Decimal, lotStep int64, minLots int64) (int64, error) {
	if masterLots <= 0 || lotStep <= 0 || minLots <= 0 {
		return 0, fmt.Errorf("%w: lots/step/min phải > 0", ErrSizingInvalid)
	}
	if masterEquity.LessThanOrEqual(decimal.Zero) || followerEquity.IsNegative() {
		return 0, fmt.Errorf("%w: equity master phải > 0", ErrSizingInvalid)
	}
	raw := decimal.NewFromInt(masterLots).Mul(followerEquity).Div(masterEquity)
	lots := raw.Div(decimal.NewFromInt(lotStep)).Floor().Mul(decimal.NewFromInt(lotStep)).IntPart()
	if lots < minLots {
		return 0, fmt.Errorf("%w: ratio %s lot (min %d)", ErrBelowMinQty, raw.StringFixed(4), minLots)
	}
	return lots, nil
}

// SizeFixed tính lot follower = floor((amount/price) / step) × step.
func SizeFixed(amountMoney, price decimal.Decimal, lotStep int64, minLots int64) (int64, error) {
	if lotStep <= 0 || minLots <= 0 {
		return 0, fmt.Errorf("%w: step/min phải > 0", ErrSizingInvalid)
	}
	if amountMoney.LessThanOrEqual(decimal.Zero) || price.LessThanOrEqual(decimal.Zero) {
		return 0, fmt.Errorf("%w: amount/giá phải > 0", ErrSizingInvalid)
	}
	raw := amountMoney.Div(price)
	lots := raw.Div(decimal.NewFromInt(lotStep)).Floor().Mul(decimal.NewFromInt(lotStep)).IntPart()
	if lots < minLots {
		return 0, fmt.Errorf("%w: fixed %s lot (min %d)", ErrBelowMinQty, raw.StringFixed(4), minLots)
	}
	return lots, nil
}

// SlippageBps trượt giá follower so với master, đơn vị bps (dương = trượt xấu
// cả 2 chiều: BUY fill cao hơn, SELL fill thấp hơn — caller truyền đúng chiều).
func SlippageBps(masterPrice, followerPrice decimal.Decimal, side entity.OrderSide) (decimal.Decimal, error) {
	if masterPrice.LessThanOrEqual(decimal.Zero) {
		return decimal.Zero, fmt.Errorf("%w: giá master phải > 0", ErrSizingInvalid)
	}
	diff := followerPrice.Sub(masterPrice)
	if side == entity.SideSell {
		diff = masterPrice.Sub(followerPrice)
	}
	return diff.Div(masterPrice).Mul(decimal.NewFromInt(10000)), nil
}
