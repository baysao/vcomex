package port

import (
	"context"

	"github.com/shopspring/decimal"
)

// PriceFeedPort cung cấp giá thị trường hiện tại (LTP — Last Traded Price) theo hợp đồng.
// Tick giá thị trường dùng chung port.PriceTick (khai báo ở risk_port.go, nguồn FIX 35=X);
// bản in-memory dùng cho test/sandbox ship kèm (pattern Phase 11).
type PriceFeedPort interface {
	// LastPrice trả về LTP gần nhất của hợp đồng; lỗi khi hợp đồng chưa có giá.
	LastPrice(ctx context.Context, contractCode string) (decimal.Decimal, error)
}
