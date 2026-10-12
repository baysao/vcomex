package bot_test

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/usecase/bot"
)

func btCandle(low, high, close, vol string) bot.BtCandle {
	return bot.BtCandle{
		Time: time.Now(), Open: decimal.RequireFromString(close),
		High: decimal.RequireFromString(high), Low: decimal.RequireFromString(low),
		Close: decimal.RequireFromString(close), Volume: decimal.RequireFromString(vol),
	}
}

func btCfg() bot.BacktestConfig {
	return bot.BacktestConfig{
		FeeRate:          decimal.RequireFromString("0.001"),
		SlippageFraction: decimal.Zero,
		MaxParticipation: decimal.NewFromInt(1),
		StartingCash:     decimal.NewFromInt(1000),
	}
}

// TestBacktest_ReferenceFlip khóa flip chuẩn research Part 2B §6 (tính chính
// xác, không làm tròn giữa chừng): net ≈ +1.4916 (research ghi +1.39 do làm
// tròn 1.6932 ở giữa — xem comment).
func TestBacktest_ReferenceFlip(t *testing.T) {
	eng, err := bot.NewBacktestEngine(btCfg())
	if err != nil {
		t.Fatalf("NewBacktestEngine: %v", err)
	}
	buyQty := decimal.NewFromInt(100).Div(decimal.NewFromInt(59))
	if err := eng.PlaceLimit("B1", entity.SideBuy, decimal.NewFromInt(59), buyQty); err != nil {
		t.Fatalf("PlaceLimit buy: %v", err)
	}
	eng.Run([]bot.BtCandle{btCandle("58.9", "60.5", "60", "1000")})
	if len(eng.Fills()) != 1 {
		t.Fatalf("buy phải fill 1 chunk, nhận %d", len(eng.Fills()))
	}

	if err := eng.PlaceLimit("S1", entity.SideSell, decimal.NewFromInt(60), eng.PositionQty()); err != nil {
		t.Fatalf("PlaceLimit sell: %v", err)
	}
	eng.Run([]bot.BtCandle{btCandle("59.5", "60.1", "60", "1000")})
	if len(eng.Fills()) != 2 {
		t.Fatalf("phải 2 fills tổng, nhận %d", len(eng.Fills()))
	}
	if !eng.PositionQty().IsZero() {
		t.Fatalf("xong flip vị thế phải về 0, nhận %s", eng.PositionQty())
	}
	net := eng.Equity(decimal.NewFromInt(60)).Sub(decimal.NewFromInt(1000))
	if net.LessThan(decimal.RequireFromString("1.44")) || net.GreaterThan(decimal.RequireFromString("1.54")) {
		t.Fatalf("net phải ≈ +1.49, nhận %s", net.StringFixed(4))
	}
	fees := eng.FeesTotal()
	if fees.LessThan(decimal.RequireFromString("0.19")) || fees.GreaterThan(decimal.RequireFromString("0.21")) {
		t.Fatalf("fee 2 chiều phải ≈ 0.20, nhận %s", fees.StringFixed(4))
	}
}

// TestBacktest_TouchDoesNotFill: chạm đúng giá (low == limit buy) KHÔNG fill —
// chống lạc quan touch-rule.
func TestBacktest_TouchDoesNotFill(t *testing.T) {
	eng, err := bot.NewBacktestEngine(btCfg())
	if err != nil {
		t.Fatalf("NewBacktestEngine: %v", err)
	}
	if err := eng.PlaceLimit("B1", entity.SideBuy, decimal.NewFromInt(59), decimal.NewFromInt(1)); err != nil {
		t.Fatalf("PlaceLimit: %v", err)
	}
	eng.Run([]bot.BtCandle{btCandle("59.0", "60.5", "60", "1000")})
	if len(eng.Fills()) != 0 {
		t.Fatal("chạm đúng 59.0 không được fill (phải xuyên qua)")
	}
	if err := eng.PlaceLimit("S1", entity.SideSell, decimal.NewFromInt(60), decimal.NewFromInt(1)); err != nil {
		t.Fatalf("PlaceLimit: %v", err)
	}
	eng.Run([]bot.BtCandle{btCandle("59.5", "60.0", "60", "1000")})
	if len(eng.Fills()) != 0 {
		t.Fatal("high chạm đúng 60.0 không được fill")
	}
}

// TestBacktest_PartialByVolume: volume chỉ đủ nửa lệnh ⇒ partial, nến sau fill nốt.
func TestBacktest_PartialByVolume(t *testing.T) {
	eng, err := bot.NewBacktestEngine(btCfg())
	if err != nil {
		t.Fatalf("NewBacktestEngine: %v", err)
	}
	if err := eng.PlaceLimit("B1", entity.SideBuy, decimal.NewFromInt(59), decimal.NewFromInt(2)); err != nil {
		t.Fatalf("PlaceLimit: %v", err)
	}
	eng.Run([]bot.BtCandle{btCandle("58.0", "60.0", "59", "1")})
	if len(eng.Fills()) != 1 {
		t.Fatalf("phải 1 partial, nhận %d", len(eng.Fills()))
	}
	if !eng.Fills()[0].Qty.Equal(decimal.NewFromInt(1)) {
		t.Fatalf("partial phải đúng volume 1, nhận %s", eng.Fills()[0].Qty)
	}
	eng.Run([]bot.BtCandle{btCandle("58.0", "60.0", "59", "100")})
	if len(eng.Fills()) != 2 {
		t.Fatalf("nến sau phải fill nốt, tổng nhận %d", len(eng.Fills()))
	}
}

// TestBacktest_SlippageRequiresPenetration: slippage 0.1% ⇒ xuyên 59
// xuống dưới 58.941 mới fill.
func TestBacktest_SlippageRequiresPenetration(t *testing.T) {
	cfg := btCfg()
	cfg.SlippageFraction = decimal.RequireFromString("0.001")
	eng, err := bot.NewBacktestEngine(cfg)
	if err != nil {
		t.Fatalf("NewBacktestEngine: %v", err)
	}
	if err := eng.PlaceLimit("B1", entity.SideBuy, decimal.NewFromInt(59), decimal.NewFromInt(1)); err != nil {
		t.Fatalf("PlaceLimit: %v", err)
	}
	eng.Run([]bot.BtCandle{btCandle("58.95", "60.0", "59", "100")})
	if len(eng.Fills()) != 0 {
		t.Fatal("xuyên chưa đủ slippage không được fill")
	}
	eng.Run([]bot.BtCandle{btCandle("58.90", "60.0", "59", "100")})
	if len(eng.Fills()) != 1 {
		t.Fatal("xuyên qua 58.941 phải fill")
	}
}

// TestBacktest_GraduationMetricsSmoke khóa đường báo cáo AC-3 chạy hết không
// panic trên 1 flip: net khớp reference, flips=1 ⇒ verdict FAIL (<200).
func TestBacktest_GraduationMetricsSmoke(t *testing.T) {
	eng, err := bot.NewBacktestEngine(btCfg())
	if err != nil {
		t.Fatalf("NewBacktestEngine: %v", err)
	}
	buyQty := decimal.NewFromInt(100).Div(decimal.NewFromInt(59))
	if err := eng.PlaceLimit("B1", entity.SideBuy, decimal.NewFromInt(59), buyQty); err != nil {
		t.Fatalf("PlaceLimit buy: %v", err)
	}
	bars := []bot.BtCandle{
		btCandle("58.9", "60.5", "60", "1000"),
		btCandle("59.5", "60.1", "60", "1000"),
	}
	eng.Run(bars[:1])
	if err := eng.PlaceLimit("S1", entity.SideSell, decimal.NewFromInt(60), eng.PositionQty()); err != nil {
		t.Fatalf("PlaceLimit sell: %v", err)
	}
	eng.Run(bars[1:])

	res := eng.ComputeGraduationMetrics(bars,
		decimal.NewFromInt(59), decimal.NewFromInt(55), decimal.NewFromInt(65),
		decimal.Zero)
	if res.Verdict != "FAIL" {
		t.Fatalf("1 flip phải FAIL gate 200-flip, nhận %q", res.Verdict)
	}
	if res.TotalFlips != 1 {
		t.Fatalf("phải đếm 1 flip, nhận %d", res.TotalFlips)
	}
	if res.NetPnL.LessThan(decimal.RequireFromString("1.44")) ||
		res.NetPnL.GreaterThan(decimal.RequireFromString("1.54")) {
		t.Fatalf("net phải ≈ +1.49, nhận %s", res.NetPnL.StringFixed(4))
	}
	if !res.TotalFunding.IsZero() {
		t.Fatalf("funding 0 phải 0, nhận %s", res.TotalFunding)
	}
	if res.FeeDragPct.LessThanOrEqual(decimal.Zero) {
		t.Fatalf("fee drag phải > 0, nhận %s", res.FeeDragPct)
	}
	if !res.ExposureOutOfRangePct.IsZero() {
		t.Fatalf("close trong band phải 0%% ngoài, nhận %s", res.ExposureOutOfRangePct)
	}
}

// TestFundingCost: 10000 × 0.0001 × 3 kỳ = 3.0.
func TestFundingCost(t *testing.T) {
	got := bot.FundingCost(decimal.NewFromInt(10000), decimal.RequireFromString("0.0001"), 3)
	if !got.Equal(decimal.NewFromInt(3)) {
		t.Fatalf("funding phải 3.0, nhận %s", got)
	}
	if !bot.FundingCost(decimal.NewFromInt(10000), decimal.RequireFromString("0.0001"), 0).IsZero() {
		t.Fatal("0 kỳ phải 0")
	}
}
