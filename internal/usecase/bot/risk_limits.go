package bot

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/shopspring/decimal"
)

// errDailyHalted là lỗi chặn entry khi daily guard halt (16-03 AC-2).
var errDailyHalted = errors.New("daily loss halt: entries blocked until next day")

// BotRiskLimits là 3 tầng cap cho bot (16-03 AC-1): toàn bot, theo symbol,
// và số lệnh mở. CheckIntent chạy TRƯỚC venue send — từ chối là chặn đứng,
// không có đường vòng.
type BotRiskLimits struct {
	// MaxBotNotional là notional tối đa toàn bot (quote).
	MaxBotNotional decimal.Decimal
	// MaxSymbolNotional là notional tối đa mỗi symbol.
	MaxSymbolNotional decimal.Decimal
	// MaxOpenOrders là số lệnh mở tối đa (mọi symbol cộng lại).
	MaxOpenOrders int
	// DailyLossPct là % lỗ ngày tối đa (ví dụ 5 = 5%), DailyLossGuard thực thi.
	DailyLossPct decimal.Decimal
}

// CheckIntent từ chối intent vượt bất kỳ tầng nào, kèm tầng vi phạm trong lỗi.
// Mọi lượng đều là notional quote hiện tại (bot + symbol đã gồm intent này).
func (l BotRiskLimits) CheckIntent(botNotional, symbolNotional decimal.Decimal, openOrders int) error {
	if l.MaxBotNotional.GreaterThan(decimal.Zero) && botNotional.GreaterThan(l.MaxBotNotional) {
		return fmt.Errorf("bot cap: notional %s vượt max %s", botNotional, l.MaxBotNotional)
	}
	if l.MaxSymbolNotional.GreaterThan(decimal.Zero) && symbolNotional.GreaterThan(l.MaxSymbolNotional) {
		return fmt.Errorf("symbol cap: notional %s vượt max %s", symbolNotional, l.MaxSymbolNotional)
	}
	if l.MaxOpenOrders > 0 && openOrders >= l.MaxOpenOrders {
		return fmt.Errorf("order cap: %d lệnh mở đạt max %d", openOrders, l.MaxOpenOrders)
	}
	return nil
}

// DailyLossGuard giữ halt lỗ-ngày (16-03 AC-2): chạm ngưỡng thì halt tới ngày
// mới, giữ legs (không flatten — flatten là việc kill-switch tay). Sticky
// trong ngày, ngày mới tự mở lại ở quan sát đầu tiên.
type DailyLossGuard struct {
	mu          sync.Mutex
	limitPct    decimal.Decimal
	day         string
	startEquity decimal.Decimal
	halted      bool
}

// NewDailyLossGuard khởi tạo guard với ngưỡng % (<=0 ⇒ mặc định 5).
func NewDailyLossGuard(limitPct decimal.Decimal) *DailyLossGuard {
	if limitPct.LessThanOrEqual(decimal.Zero) {
		limitPct = decimal.NewFromInt(5)
	}
	return &DailyLossGuard{limitPct: limitPct}
}

// Observe ghi nhận equity mark-to-market tại một thời điểm trong ngày date
// (YYYY-MM-DD). Ngày mới ⇒ reset halt + chốt equity đầu ngày. Equity 0/start 0
// ⇒ bỏ qua (tránh chia 0, không halt oan).
func (g *DailyLossGuard) Observe(date string, equity decimal.Decimal) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if date != g.day {
		g.day = date
		g.startEquity = equity
		g.halted = false
		return
	}
	if g.startEquity.LessThanOrEqual(decimal.Zero) || equity.GreaterThanOrEqual(g.startEquity) {
		return
	}
	lossPct := g.startEquity.Sub(equity).Div(g.startEquity).Mul(decimal.NewFromInt(100))
	if lossPct.GreaterThanOrEqual(g.limitPct) {
		g.halted = true
	}
}

// IsHalted cho biết có đang halt không.
func (g *DailyLossGuard) IsHalted() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.halted
}

// HaltedDay trả về ngày đang halt (rỗng nếu không halt) — cho log/alert.
func (g *DailyLossGuard) HaltedDay() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.halted {
		return ""
	}
	return g.day
}

// TodayKey chuẩn hóa thời gian thành khóa ngày YYYY-MM-DD (UTC).
func TodayKey(t time.Time) string {
	return t.UTC().Format("2006-01-02")
}
