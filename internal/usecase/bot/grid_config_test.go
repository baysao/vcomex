package bot_test

import (
	"testing"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/usecase/bot"
)

func d(s string) decimal.Decimal { return decimal.RequireFromString(s) }

// TestGridConfig_FeeFloorNumbers khóa số research Part 2B §1.2:
// range 18% (55→65), f=0.1% (10bps), s=2.5bps/side.
func TestGridConfig_FeeFloorNumbers(t *testing.T) {
	base := bot.GridConfig{Lower: d("55"), Upper: d("65"), Capital: d("1000"),
		FeeBps: d("10"), SlippageBps: d("2.5"), TargetBps: d("10"), MinNotional: d("5")}

	c10 := base
	c10.N = 10
	if err := c10.Validate(); err != nil {
		t.Fatalf("N=10 phải đạt, nhận %v", err)
	}
	net10 := c10.NetPerFlipBps()
	if net10.LessThan(d("150")) || net10.GreaterThan(d("160")) {
		t.Fatalf("N=10 net ≈ +157bps theo công thức, nhận %s", net10.StringFixed(2))
	}

	c30 := base
	c30.N = 30
	if err := c30.Validate(); err != nil {
		t.Fatalf("N=30 phải đạt (mỏng), nhận %v", err)
	}

	c60 := base
	c60.N = 60
	if err := c60.Validate(); err == nil {
		t.Fatalf("N=60 net ~+5bps < target 10bps phải bị từ chối, net=%s", c60.NetPerFlipBps().StringFixed(2))
	}

	narrow := bot.GridConfig{Lower: d("57"), Upper: d("63"), N: 50, Capital: d("1000"),
		FeeBps: d("10"), SlippageBps: d("2.5"), TargetBps: d("10"), MinNotional: d("5")}
	if err := narrow.Validate(); err == nil {
		t.Fatal("range 10% N=50 bleed chắc chắn phải bị từ chối")
	}
}

// TestGridConfig_MinNotional khóa dust-reject: 1000/100 = $10, min 25 ⇒ từ chối.
func TestGridConfig_MinNotional(t *testing.T) {
	c := bot.GridConfig{Lower: d("55"), Upper: d("65"), N: 100, Capital: d("1000"),
		FeeBps: d("10"), SlippageBps: d("2.5"), TargetBps: d("0"), MinNotional: d("25")}
	if err := c.Validate(); err == nil {
		t.Fatal("$10/level dưới min $25 phải bị từ chối")
	}
}

// TestGridConfig_BandFromATR khóa band math: mid 60, ATR 1.5, k=2 ⇒ [57,63].
func TestGridConfig_BandFromATR(t *testing.T) {
	lo, hi, err := bot.BandFromATR(d("60"), d("1.5"), 2)
	if err != nil {
		t.Fatalf("BandFromATR: %v", err)
	}
	if !lo.Equal(d("57")) || !hi.Equal(d("63")) {
		t.Fatalf("band phải [57,63], nhận [%s,%s]", lo, hi)
	}
	if _, _, err := bot.BandFromATR(d("60"), d("0"), 2); err == nil {
		t.Fatal("ATR=0 phải lỗi")
	}
	if _, _, err := bot.BandFromATR(d("60"), d("1.5"), 0); err == nil {
		t.Fatal("k=0 phải lỗi")
	}
}

// TestSuggestMaxN khóa gợi ý: 18% range → N trong khoảng hợp lý, không bleed.
func TestSuggestMaxN(t *testing.T) {
	n := bot.SuggestMaxN(d("55"), d("65"), d("1000"), d("10"), d("2.5"), d("10"), d("5"))
	if n < 10 || n > 60 {
		t.Fatalf("max N phải trong [10,60] cho case này, nhận %d", n)
	}
	// Vốn 40, min 25: N=2 cho 20 < 25 ⇒ fail ngay, N lớn hơn càng fail ⇒ 0.
	if n := bot.SuggestMaxN(d("59"), d("61"), d("40"), d("10"), d("2.5"), d("10"), d("25")); n != 0 {
		t.Fatalf("vốn quá nhỏ phải 0, nhận %d", n)
	}
}
