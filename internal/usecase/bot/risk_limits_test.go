package bot_test

import (
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/usecase/bot"
)

func riskLimits() bot.BotRiskLimits {
	return bot.BotRiskLimits{
		MaxBotNotional:    decimal.RequireFromString("10000"),
		MaxSymbolNotional: decimal.RequireFromString("6000"),
		MaxOpenOrders:     20,
		DailyLossPct:      decimal.RequireFromString("5"),
	}
}

// TestBotRiskLimits_Tiers chặn đúng từng tầng, kèm lý do tầng trong lỗi.
func TestBotRiskLimits_Tiers(t *testing.T) {
	lim := riskLimits()
	if err := lim.CheckIntent(d("5000"), d("3000"), 10); err != nil {
		t.Fatalf("trong hạn phải qua, nhận %v", err)
	}
	cases := []struct {
		name            string
		bot, sym        string
		open            int
		wantTierKeyword string
	}{
		{"vượt bot", "12000", "3000", 10, "bot cap"},
		{"vượt symbol", "5000", "7000", 10, "symbol cap"},
		{"đủ số lệnh", "5000", "3000", 20, "order cap"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := lim.CheckIntent(d(tc.bot), d(tc.sym), tc.open)
			if err == nil {
				t.Fatal("phải bị chặn")
			}
			if got := err.Error(); !strings.Contains(got, tc.wantTierKeyword) {
				t.Fatalf("lỗi phải nêu tầng %q, nhận %q", tc.wantTierKeyword, got)
			}
		})
	}
}

func TestDailyLossGuard_HaltUntilNextDay(t *testing.T) {
	// Lỗ chạm 5% ⇒ halt tới ngày mới; lãi hoặc ngày mới ⇒ mở; equity 0 không halt oan.
	g := bot.NewDailyLossGuard(d("5"))
	g.Observe("2026-10-12", d("10000"))
	if g.IsHalted() {
		t.Fatal("đầu ngày không halt")
	}
	g.Observe("2026-10-12", d("9800")) // -2%
	if g.IsHalted() {
		t.Fatal("chưa tới ngưỡng không halt")
	}
	g.Observe("2026-10-12", d("9400")) // -6%
	if !g.IsHalted() {
		t.Fatal("chạm ngưỡng phải halt")
	}
	if g.HaltedDay() != "2026-10-12" {
		t.Fatal("HaltedDay phải là hôm nay")
	}
	// Cùng ngày hồi lên vẫn halt (sticky).
	g.Observe("2026-10-12", d("9900"))
	if !g.IsHalted() {
		t.Fatal("halt sticky trong ngày")
	}
	// Ngày mới tự mở.
	g.Observe("2026-10-13", d("9900"))
	if g.IsHalted() {
		t.Fatal("ngày mới phải mở lại")
	}
	if g.HaltedDay() != "" {
		t.Fatal("HaltedDay phải rỗng khi không halt")
	}
}

func TestDailyLossGuard_ZeroEquityNoPanic(t *testing.T) {
	g := bot.NewDailyLossGuard(d("5"))
	g.Observe("2026-10-12", d("0"))
	g.Observe("2026-10-12", d("0"))
	if g.IsHalted() {
		t.Fatal("equity 0 không được halt oan")
	}
}
