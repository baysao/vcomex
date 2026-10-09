package marketdata

// Depth đa-level cho sổ lệnh (07-27): wire SACT có pos 1..20 thật (research
// §5) — ngừng discard. Consumer-owned như History (KHÔNG đụng port shapes,
// KHÔNG bảng mới: depth là ephemeral như Refresher cache).

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/shopspring/decimal"
)

// DepthLevel một mức giá: giá + size (lots). Decimal end-to-end (Rule #1).
type DepthLevel struct {
	Price decimal.Decimal
	Size  decimal.Decimal
}

// DepthBook sổ một mã tại một thời điểm. Bids sắp giảm dần, asks tăng dần.
type DepthBook struct {
	Symbol string
	Bids   []DepthLevel
	Asks   []DepthLevel
	At     time.Time
}

// DepthProvider phục vụ sổ lệnh đa-level.
type DepthProvider interface {
	Depth(ctx context.Context, symbol string, levels int) (DepthBook, error)
}

// ErrNoDepthData: chưa có WS data cho mã (REST quote chỉ có top-of-book).
// Caller ra 404 — KHÔNG bịa levels.
var ErrNoDepthData = fmt.Errorf("marketdata: chưa có dữ liệu depth (chờ WS)")

// NormalizeLevels: <=0 → 10 (mặc định SACT hay hiển thị); >20 → 20 (trần wire).
func NormalizeLevels(levels int) int {
	if levels <= 0 {
		return 10
	}
	if levels > 20 {
		return 20
	}
	return levels
}

// sortDepthBook sắp bids giảm / asks tăng + cắt theo levels.
func sortDepthBook(bids, asks []DepthLevel, levels int) ([]DepthLevel, []DepthLevel) {
	sort.Slice(bids, func(i, j int) bool { return bids[i].Price.GreaterThan(bids[j].Price) })
	sort.Slice(asks, func(i, j int) bool { return asks[i].Price.LessThan(asks[j].Price) })
	if len(bids) > levels {
		bids = bids[:levels]
	}
	if len(asks) > levels {
		asks = asks[:levels]
	}
	return bids, asks
}
