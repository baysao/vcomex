package bot

import (
	"errors"
	"fmt"

	"github.com/shopspring/decimal"
)

// GridSide là phía của một level so với giá vào lệnh.
type GridSide string

const (
	GridSideBuy  GridSide = "BUY"
	GridSideSell GridSide = "SELL"
)

// GridConfig là toàn bộ tham số một grid số học (16-02 AC-1). Pure data +
// validate thuần túy — không đọc market, không chạm venue. Engine (Task 2)
// tính mid/ATR từ klines rồi gọi Validate.
type GridConfig struct {
	Symbol string
	// Band: Lower/Upper tuyệt đối (đã qua ATR hoặc tay). Bắt buộc Lower < Upper.
	Lower decimal.Decimal
	Upper decimal.Decimal
	// N là số grid (số khoảng). Levels = N+1.
	N int
	// Capital là vốn quote cho toàn grid.
	Capital decimal.Decimal
	// FeeBps là fee một chiều (basis points, ví dụ 10 = 0.10%).
	FeeBps decimal.Decimal
	// SlippageBps là trượt+spread một chiều ước tính.
	SlippageBps decimal.Decimal
	// TargetBps là net tối thiểu mỗi flip sau fee (vượt breakeven mới đáng chạy).
	TargetBps decimal.Decimal
	// MinNotional là notional tối thiểu mỗi level (venue).
	MinNotional decimal.Decimal
	// MaxOutCloses: số close ngoài band thì dừng entry (mặc định 3 nếu <=0).
	MaxOutCloses int
}

var ErrGridConfigInvalid = errors.New("grid config invalid")

// bpsOf đổi phần trăm decimal thành basis points (1% = 100bps).
func bpsOf(pct decimal.Decimal) decimal.Decimal {
	return pct.Mul(decimal.NewFromInt(100))
}

// BandFromATR tính band từ mid ± k·ATR (16-02 AC-1). k<=0 ⇒ lỗi; atr<=0 ⇒ lỗi.
func BandFromATR(mid, atr decimal.Decimal, k float64) (lower, upper decimal.Decimal, err error) {
	if k <= 0 {
		return decimal.Zero, decimal.Zero, fmt.Errorf("%w: k phải > 0", ErrGridConfigInvalid)
	}
	if atr.LessThanOrEqual(decimal.Zero) {
		return decimal.Zero, decimal.Zero, fmt.Errorf("%w: ATR phải > 0", ErrGridConfigInvalid)
	}
	half := atr.Mul(decimal.NewFromFloat(k))
	return mid.Sub(half), mid.Add(half), nil
}

// SpacingPct trả về % spacing mỗi grid: arithmetic, lấy Lower làm đáy
// (step/U-L/N chia cho Lower). Geometric cho số nhỏ hơn vài bps — chênh lệch
// đã biết, test khóa theo công thức này.
func (c GridConfig) SpacingPct() decimal.Decimal {
	if c.N <= 0 || c.Lower.LessThanOrEqual(decimal.Zero) {
		return decimal.Zero
	}
	step := c.Upper.Sub(c.Lower).Div(decimal.NewFromInt(int64(c.N)))
	return step.Div(c.Lower).Mul(decimal.NewFromInt(100))
}

// NetPerFlipBps ước tính net mỗi flip: spacing − 2f − 2s (công thức (1)).
func (c GridConfig) NetPerFlipBps() decimal.Decimal {
	g := bpsOf(c.SpacingPct())
	two := decimal.NewFromInt(2)
	return g.Sub(c.FeeBps.Mul(two)).Sub(c.SlippageBps.Mul(two))
}

// QuotePerLevel là vốn mỗi level = capital / số level BUY... — ước tính bảo thủ:
// capital/N (mỗi khoảng một phần vốn). Caller chịu trách nhiệm ánh xạ buy/sell.
func (c GridConfig) QuotePerLevel() decimal.Decimal {
	if c.N <= 0 {
		return decimal.Zero
	}
	return c.Capital.Div(decimal.NewFromInt(int64(c.N)))
}

// Validate kiểm tra toàn bộ config, từ chối kèm lý do (không đoán, không sửa).
func (c GridConfig) Validate() error {
	if c.N < 2 {
		return fmt.Errorf("%w: N phải >= 2 (nhận %d)", ErrGridConfigInvalid, c.N)
	}
	if c.Lower.LessThanOrEqual(decimal.Zero) || c.Upper.LessThanOrEqual(c.Lower) {
		return fmt.Errorf("%w: cần 0 < lower < upper", ErrGridConfigInvalid)
	}
	if c.Capital.LessThanOrEqual(decimal.Zero) {
		return fmt.Errorf("%w: capital phải > 0", ErrGridConfigInvalid)
	}
	if c.FeeBps.IsNegative() || c.SlippageBps.IsNegative() || c.TargetBps.IsNegative() {
		return fmt.Errorf("%w: fee/slippage/target không âm", ErrGridConfigInvalid)
	}
	need := c.FeeBps.Mul(decimal.NewFromInt(2)).Add(c.SlippageBps.Mul(decimal.NewFromInt(2))).Add(c.TargetBps)
	// NetPerFlipBps đã trừ 2f+2s nên chỉ cần net >= target là đạt sàn fee.
	if c.NetPerFlipBps().LessThan(c.TargetBps) {
		return fmt.Errorf("%w: spacing không đạt fee floor (net %s bps < target %s bps + fee/slip %s bps — bleed chắc chắn)",
			ErrGridConfigInvalid, c.NetPerFlipBps().StringFixed(2),
			c.TargetBps.StringFixed(2), need.Sub(c.TargetBps).StringFixed(2))
	}
	if c.QuotePerLevel().LessThan(c.MinNotional) {
		return fmt.Errorf("%w: capital/N=%s < minNotional=%s (dust/reject chắc chắn)", ErrGridConfigInvalid, c.QuotePerLevel().StringFixed(2), c.MinNotional.StringFixed(2))
	}
	return nil
}

// SuggestMaxN trả về N lớn nhất vẫn đạt fee floor + notional (gợi ý, không ép).
// N tối thiểu 2; 0 nghĩa là ngay cả N=2 cũng bleed (range quá hẹp).
func SuggestMaxN(lower, upper, capital, feeBps, slipBps, targetBps, minNotional decimal.Decimal) int {
	best := 0
	for n := 2; n <= 500; n++ {
		c := GridConfig{Lower: lower, Upper: upper, N: n, Capital: capital,
			FeeBps: feeBps, SlippageBps: slipBps, TargetBps: targetBps, MinNotional: minNotional}
		if c.Validate() != nil {
			break
		}
		best = n
	}
	return best
}
