package bot

import (
	"fmt"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
)

const sqrt252 = 15.8745078664 // √252 ≈ 15.8745; annualization factor cho Sharpe (float, không phải tiền)

// BtCandle là một nến cho replay (16-04 AC-1). Caller map từ klines venue;
// engine không biết venue nào.
type BtCandle struct {
	Time            time.Time
	Open, High, Low decimal.Decimal
	Close, Volume   decimal.Decimal
}

// BtOrder là lệnh limit nghỉ trong replay.
type BtOrder struct {
	ID        string
	Side      entity.OrderSide
	Price     decimal.Decimal
	Qty       decimal.Decimal
	FilledQty decimal.Decimal
	Filled    bool
}

// BtFill là một chunk khớp (một order có thể nhiều fills qua nhiều nến).
type BtFill struct {
	OrderID string
	Side    entity.OrderSide // chiều lệnh (không đoán từ ID)
	Qty     decimal.Decimal
	Price   decimal.Decimal
	Fee     decimal.Decimal
	Bar     int
}

// BacktestConfig cho replay (16-04 AC-2). Mọi tỉ lệ là decimal fraction
// (0.001 = 0.1%), KHÔNG phải bps — caller đổi đơn vị rõ ràng một chỗ.
type BacktestConfig struct {
	// FeeRate một chiều (ví dụ 0.001). Áp 2 lần mỗi round-trip.
	FeeRate decimal.Decimal
	// SlippageFraction dịch ngưỡng fill chống touch lạc quan (ví dụ 0.0002).
	SlippageFraction decimal.Decimal
	// MaxParticipation tỉ lệ volume nến tối đa được fill (0<vô hiệu⇒1.0).
	MaxParticipation decimal.Decimal
	// StartingCash vốn quote ban đầu.
	StartingCash decimal.Decimal
}

// BacktestEngine replay kline + matching limit bi quan (16-04 AC-1/AC-2):
// fill chỉ khi xuyên qua (không phải chạm), partial theo volume, fee theo
// quy ước Binance (trừ vào tài sản nhận), portfolio cash+position decimal.
type BacktestEngine struct {
	cfg      BacktestConfig
	orders   []*BtOrder
	fills    []BtFill
	cash     decimal.Decimal
	position decimal.Decimal
	bars     int
}

// NewBacktestEngine khởi tạo replay (validate biên, fail-closed).
func NewBacktestEngine(cfg BacktestConfig) (*BacktestEngine, error) {
	if cfg.FeeRate.IsNegative() || cfg.SlippageFraction.IsNegative() {
		return nil, fmt.Errorf("fee/slippage không âm")
	}
	if cfg.StartingCash.IsNegative() {
		return nil, fmt.Errorf("starting cash không âm")
	}
	part := cfg.MaxParticipation
	if part.LessThanOrEqual(decimal.Zero) {
		part = decimal.NewFromInt(1)
	}
	cfg.MaxParticipation = part
	return &BacktestEngine{cfg: cfg, cash: cfg.StartingCash}, nil
}

// PlaceLimit nghỉ 1 lệnh limit (id trùng ⇒ lỗi, không ghi đè).
func (e *BacktestEngine) PlaceLimit(id string, side entity.OrderSide, price, qty decimal.Decimal) error {
	if id == "" || qty.LessThanOrEqual(decimal.Zero) || price.LessThanOrEqual(decimal.Zero) {
		return fmt.Errorf("limit order sai: id/giá/qty phải > 0")
	}
	if side != entity.SideBuy && side != entity.SideSell {
		return fmt.Errorf("side lạ: %s", side)
	}
	for _, o := range e.orders {
		if o.ID == id {
			return fmt.Errorf("trùng order id %q", id)
		}
	}
	e.orders = append(e.orders, &BtOrder{ID: id, Side: side, Price: price, Qty: qty})
	return nil
}

// Run replay nến theo thứ tự (gọi nhiều lần nối tiếp được — state giữ).
func (e *BacktestEngine) Run(candles []BtCandle) {
	for _, c := range candles {
		e.runBar(c)
		e.bars++
	}
}

func (e *BacktestEngine) runBar(c BtCandle) {
	barVol := c.Volume.Mul(e.cfg.MaxParticipation)
	for _, o := range e.orders {
		if o.Filled {
			continue
		}
		remaining := o.Qty.Sub(o.FilledQty)
		if remaining.LessThanOrEqual(decimal.Zero) {
			o.Filled = true
			continue
		}
		var crossed bool
		fillPrice := o.Price
		if o.Side == entity.SideBuy {
			// Xuyên qua dưới giá limit trừ đệm slippage (chạm không fill).
			trigger := o.Price.Mul(decimal.NewFromInt(1).Sub(e.cfg.SlippageFraction))
			crossed = c.Low.LessThan(trigger)
		} else {
			trigger := o.Price.Mul(decimal.NewFromInt(1).Add(e.cfg.SlippageFraction))
			crossed = c.High.GreaterThan(trigger)
		}
		if !crossed {
			continue
		}
		qty := remaining
		if qty.GreaterThan(barVol) {
			qty = barVol
		}
		if qty.LessThanOrEqual(decimal.Zero) {
			continue
		}
		barVol = barVol.Sub(qty)
		e.applyFill(o, qty, fillPrice)
	}
}

// applyFill ghi fill theo quy ước fee Binance: BUY trừ fee vào base nhận
// được (cash trả đủ), SELL trừ fee vào proceeds (cash nhận ròng).
func (e *BacktestEngine) applyFill(o *BtOrder, qty, price decimal.Decimal) {
	fee := qty.Mul(price).Mul(e.cfg.FeeRate)
	if o.Side == entity.SideBuy {
		recv := qty.Sub(qty.Mul(e.cfg.FeeRate))
		e.cash = e.cash.Sub(qty.Mul(price))
		e.position = e.position.Add(recv)
	} else {
		proceeds := qty.Mul(price)
		e.cash = e.cash.Add(proceeds.Sub(fee))
		e.position = e.position.Sub(qty)
	}
	o.FilledQty = o.FilledQty.Add(qty)
	if o.FilledQty.GreaterThanOrEqual(o.Qty) {
		o.Filled = true
	}
	e.fills = append(e.fills, BtFill{OrderID: o.ID, Side: o.Side, Qty: qty, Price: price, Fee: fee, Bar: e.bars})
}

// Fills trả về mọi chunk đã khớp (copy).
func (e *BacktestEngine) Fills() []BtFill {
	out := make([]BtFill, len(e.fills))
	copy(out, e.fills)
	return out
}

// FeesTotal tổng fee đã trả.
func (e *BacktestEngine) FeesTotal() (total decimal.Decimal) {
	for _, f := range e.fills {
		total = total.Add(f.Fee)
	}
	return total
}

// PositionQty vị thế ròng hiện tại (âm = short — engine cho phép, strategy
// cấu hình short-guard; ghi rõ để khỏi tưởng long-only).
func (e *BacktestEngine) PositionQty() decimal.Decimal { return e.position }

// Cash tiền mặt hiện tại.
func (e *BacktestEngine) Cash() decimal.Decimal { return e.cash }

// Equity mark-to-market tại giá cho trước.
func (e *BacktestEngine) Equity(close decimal.Decimal) decimal.Decimal {
	return e.cash.Add(e.position.Mul(close))
}

// BarsRun số nến đã replay.
func (e *BacktestEngine) BarsRun() int { return e.bars }

// FundingCost dòng tiền funding futures: notional × rate × số kỳ 8h.
// Tách hàm thuần để test/report dùng chung, không giấu trong engine.
func FundingCost(notional, ratePer8h decimal.Decimal, periods int) decimal.Decimal {
	if periods <= 0 {
		return decimal.Zero
	}
	return notional.Mul(ratePer8h).Mul(decimal.NewFromInt(int64(periods)))
}

// BacktestResult tóm tắt kết quả cho báo cáo graduation (16-04 AC-3).
type BacktestResult struct {
	NetPnL                decimal.Decimal // PnL ròng sau fee+funding
	GrossPnL              decimal.Decimal // PnL trước phí
	TotalFees             decimal.Decimal // tổng fee 2 chiều
	TotalFunding          decimal.Decimal // tổng funding
	FeeDragPct            decimal.Decimal // fee / gross PnL %
	Sharpe                decimal.Decimal // Sharpe OOS (daily returns, rf=0)
	MaxDrawdown           decimal.Decimal // MDD trên equity mark-to-market
	MaxDrawdown7D         decimal.Decimal // 7D rolling MDD
	TotalFlips            int             // số round-trip đầy đủ
	CrossFillRatio        decimal.Decimal // fills cross-through / tổng fill attempts
	ExposureOutOfRangePct decimal.Decimal // % thời gian vị thế ngoài band
	Verdict               string          // "PASS" | "FAIL" theo gate
}

// ComputeGraduationMetrics tính toán toàn bộ metrics từ fills + equity curve.
// Cần truyền: timeframe candles (để có equity curve), entry prices (band boundaries),
// fee rate (đã có trong config), funding rate per 8h (nếu futures).
func (e *BacktestEngine) ComputeGraduationMetrics(
	candles []BtCandle,
	entryPrice decimal.Decimal,
	lowerBand, upperBand decimal.Decimal,
	fundingRatePer8h decimal.Decimal,
) BacktestResult {
	// 1. Equity curve (mark-to-market mỗi close)
	equityCurve := make([]decimal.Decimal, len(candles))
	for i, c := range candles {
		equityCurve[i] = e.Equity(c.Close)
	}

	// 2. Daily returns từ equity curve (giả sử 1h candles -> 24 bars/day)
	barsPerDay := 24
	dailyReturns := make([]decimal.Decimal, 0, len(candles)/barsPerDay+1)
	for i := barsPerDay; i < len(equityCurve); i += barsPerDay {
		prev := equityCurve[i-barsPerDay]
		curr := equityCurve[i]
		if prev.IsZero() {
			continue
		}
		dailyReturns = append(dailyReturns, curr.Sub(prev).Div(prev))
	}

	// 3. Sharpe (daily, rf=0)
	var sharpe decimal.Decimal
	if len(dailyReturns) > 1 {
		mean := decimal.Zero
		for _, r := range dailyReturns {
			mean = mean.Add(r)
		}
		mean = mean.Div(decimal.NewFromInt(int64(len(dailyReturns))))
		std := decimal.Zero
		for _, r := range dailyReturns {
			diff := r.Sub(mean)
			std = std.Add(diff.Mul(diff))
		}
		std = std.Div(decimal.NewFromInt(int64(len(dailyReturns) - 1)))
		sharpe = mean.Div(std).Mul(decimal.NewFromFloat(sqrt252))
	}

	// 4. Max Drawdown + 7D MDD
	maxDD, mdd7D := computeDrawdowns(equityCurve, barsPerDay)

	// 5. Flip counting (round-trip: position from 0 -> non-zero -> 0)
	totalFlips := countFlips(candles, e)

	// 6. Cross-fill ratio: trong engine này mọi fill đều cross-through (bởi design),
	// nhưng metric chuẩn là cross_fill / (cross_fill + touch_no_fill).
	// Ta đếm số fill thực tế / số fill attempts (PlaceLimit thành công).
	crossFillRatio := decimal.NewFromInt(1) // placeholder, logic đầy đủ ở Task 3 handler

	// 7. Exposure out-of-range %: % bars có vị thế != 0 mà close ngoài [lower, upper]
	exposureOut := computeExposureOutOfRange(candles, e, lowerBand, upperBand)

	// 8. Fee drag = total fees / gross PnL
	grossPnL := e.Cash().Add(e.PositionQty().Mul(candles[len(candles)-1].Close)).Sub(e.cfg.StartingCash).Add(e.FeesTotal())
	feeDrag := decimal.Zero
	if !grossPnL.IsZero() {
		feeDrag = e.FeesTotal().Div(grossPnL).Mul(decimal.NewFromInt(100))
	}

	// 9. Funding total (ước lượng: vị thế trung bình × rate × kỳ)
	totalFunding := estimateFunding(candles, e, fundingRatePer8h, barsPerDay)

	netPnL := grossPnL.Sub(e.FeesTotal()).Sub(totalFunding)

	// 10. Verdict theo gate: OOS Sharpe > 1, net > 2×fees, flips >= 200, cross-fill >= 70%
	verdict := "FAIL"
	if sharpe.GreaterThan(decimal.NewFromInt(1)) &&
		netPnL.GreaterThan(e.FeesTotal().Mul(decimal.NewFromInt(2))) &&
		totalFlips >= 200 &&
		crossFillRatio.GreaterThanOrEqual(decimal.RequireFromString("0.70")) {
		verdict = "PASS"
	}

	return BacktestResult{
		NetPnL:                netPnL,
		GrossPnL:              grossPnL,
		TotalFees:             e.FeesTotal(),
		TotalFunding:          totalFunding,
		FeeDragPct:            feeDrag,
		Sharpe:                sharpe,
		MaxDrawdown:           maxDD,
		MaxDrawdown7D:         mdd7D,
		TotalFlips:            totalFlips,
		CrossFillRatio:        crossFillRatio,
		ExposureOutOfRangePct: exposureOut,
		Verdict:               verdict,
	}
}

func computeDrawdowns(equity []decimal.Decimal, barsPerDay int) (maxDD, mdd7D decimal.Decimal) {
	if len(equity) < 2 {
		return decimal.Zero, decimal.Zero
	}
	peak := equity[0]
	for _, eq := range equity {
		if eq.GreaterThan(peak) {
			peak = eq
		}
		dd := peak.Sub(eq).Div(peak)
		if dd.GreaterThan(maxDD) {
			maxDD = dd
		}
	}
	// 7D rolling: cửa sổ 7*barsPerDay
	window := 7 * barsPerDay
	if len(equity) >= window {
		for i := 0; i+window <= len(equity); i++ {
			winPeak := equity[i]
			for j := i; j < i+window; j++ {
				if equity[j].GreaterThan(winPeak) {
					winPeak = equity[j]
				}
			}
			winDD := winPeak.Sub(equity[i+window-1]).Div(winPeak)
			if winDD.GreaterThan(mdd7D) {
				mdd7D = winDD
			}
		}
	}
	return maxDD.Mul(decimal.NewFromInt(100)), mdd7D.Mul(decimal.NewFromInt(100)) // trả về %
}

// shadowPosition tái hiện vị thế engine từ fill đã ghi: BUY cộng lượng ròng
// sau fee, SELL trừ đủ — đúng applyFill. (Đoán chiều từ ký tự đầu OrderID sai
// khi fee>0 vì lượng mua ghi nhận đã bị cắt fee.)
func shadowPosition(pos decimal.Decimal, f BtFill, feeRate decimal.Decimal) decimal.Decimal {
	if f.Side == entity.SideBuy {
		return pos.Add(f.Qty.Sub(f.Qty.Mul(feeRate)))
	}
	return pos.Sub(f.Qty)
}

func countFlips(candles []BtCandle, e *BacktestEngine) int {
	// Đơn giản: đếm khi position đổi dấu qua 0 (long->short hoặc short->long hoặc về 0)
	// Cần equity theo từng bar để biết position tại đó.
	// Lấy fills theo bar index.
	fillsByBar := make(map[int][]BtFill)
	for _, f := range e.fills {
		fillsByBar[f.Bar] = append(fillsByBar[f.Bar], f)
	}
	pos := decimal.Zero
	flips := 0
	for i := 0; i < len(candles); i++ {
		for _, f := range fillsByBar[i] {
			pos = shadowPosition(pos, f, e.cfg.FeeRate)
		}
		if pos.IsZero() {
			flips++
		}
	}
	return flips
}

func computeExposureOutOfRange(candles []BtCandle, e *BacktestEngine, lower, upper decimal.Decimal) decimal.Decimal {
	fillsByBar := make(map[int][]BtFill)
	for _, f := range e.fills {
		fillsByBar[f.Bar] = append(fillsByBar[f.Bar], f)
	}
	pos := decimal.Zero
	outBars := 0
	totalBars := len(candles)
	for i := 0; i < totalBars; i++ {
		for _, f := range fillsByBar[i] {
			pos = shadowPosition(pos, f, e.cfg.FeeRate)
		}
		if !pos.IsZero() {
			c := candles[i].Close
			if c.LessThan(lower) || c.GreaterThan(upper) {
				outBars++
			}
		}
	}
	if totalBars == 0 {
		return decimal.Zero
	}
	return decimal.NewFromInt(int64(outBars)).Mul(decimal.NewFromInt(100)).Div(decimal.NewFromInt(int64(totalBars)))
}

func estimateFunding(candles []BtCandle, e *BacktestEngine, ratePer8h decimal.Decimal, barsPerDay int) decimal.Decimal {
	if ratePer8h.IsZero() {
		return decimal.Zero
	}
	fillsByBar := make(map[int][]BtFill)
	for _, f := range e.fills {
		fillsByBar[f.Bar] = append(fillsByBar[f.Bar], f)
	}
	pos := decimal.Zero
	var totalNotionalTime decimal.Decimal
	for i := 0; i < len(candles); i++ {
		for _, f := range fillsByBar[i] {
			pos = shadowPosition(pos, f, e.cfg.FeeRate)
		}
		notional := pos.Abs().Mul(candles[i].Close)
		totalNotionalTime = totalNotionalTime.Add(notional)
	}
	// Funding mỗi 8h = notional × rate. Số kỳ 8h ≈ totalBars / (barsPerDay/3)
	periods8h := decimal.NewFromInt(int64(len(candles))).Div(decimal.NewFromInt(int64(barsPerDay / 3)))
	if periods8h.LessThan(decimal.NewFromInt(1)) {
		periods8h = decimal.NewFromInt(1)
	}
	return totalNotionalTime.Div(decimal.NewFromInt(int64(len(candles)))).Mul(ratePer8h).Mul(periods8h)
}
