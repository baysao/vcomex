package marketdata

import (
	"context"
	"sync"
	"time"

	"fcom-trading-platform/internal/delivery/ws"
	"fcom-trading-platform/internal/domain/port"
)

// Refresher gom giá từ PostgreSQL theo chu kỳ rồi phục vụ cho WebSocket.
//
// VÌ SAO CẦN TẦNG NÀY: `ws.tickProvider` có dạng hàm thuần `func(symbol) Tick`,
// không mang `context` và không trả lỗi. Adapter PG thì cần cả hai. Nên tầng giữa
// này nạp trước vào bộ nhớ, provider chỉ đọc RAM — không để mỗi connection (mỗi
// 100ms) đụng Postgres.
//
// ponytail: đây là POLL theo chu kỳ, chưa phải push từ sàn. Trần: độ trễ nhìn
// thấy tối đa bằng `Interval`; khi có QuickFIX Initiator thật thì chỉ thay nguồn
// trong `Refresh`, còn `Tick` giữ nguyên — không phải viết lại WS gateway.
//
// ponytail: cache thay thế toàn bộ trong một lần `Refresh`. Giá rỗng (mã chưa có
// dòng) thì `Prc` trả chuỗi rỗng, KHÔNG bịa giá — quyết định có đóng connection
// hay không thuộc về tầng trên.
type Refresher struct {
	repo   port.MarketQuotePort
	mu     sync.RWMutex
	quotes map[string]port.Quote
	// lastErr giữ lỗi đọc gần nhất để log mà không spam mỗi 2 giây.
	lastErr error
}

// New tạo Refresher cho một nguồn giá. Chưa nạp — gọi `Refresh` một lần trước khi
// dùng, nếu không thì `Tick` sẽ trả giá rỗng cho mọi mã.
func New(repo port.MarketQuotePort) *Refresher {
	return &Refresher{repo: repo, quotes: make(map[string]port.Quote)}
}

// Refresh nạp lại toàn bộ giá. Trả lỗi nhưng **không** xoá cache cũ: lần đọc lỗi
// không có nghĩa giá cũ hỏng, và xoá đi sẽ làm màn hình trắng rồi tự quay lại.
func (r *Refresher) Refresh(ctx context.Context) error {
	list, err := r.repo.ListQuotes(ctx)
	if err != nil {
		r.mu.Lock()
		r.lastErr = err
		r.mu.Unlock()
		return err
	}
	next := make(map[string]port.Quote, len(list))
	for _, q := range list {
		next[q.ContractCode] = q
	}
	r.mu.Lock()
	r.quotes = next
	r.lastErr = nil
	r.mu.Unlock()
	return nil
}

// LastError trả lỗi đọc gần nhất (nil nếu lần gần nhất thành công).
func (r *Refresher) LastError() error {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.lastErr
}

// Tick trả một `ws.Tick` cho mã đó. Mã không có giá ⇒ `Prc` là chuỗi rỗng.
func (r *Refresher) Tick(symbol string) ws.Tick {
	r.mu.RLock()
	q, ok := r.quotes[symbol]
	r.mu.RUnlock()

	tick := ws.Tick{Ts: time.Now().UnixMilli(), Sym: symbol}
	if !ok {
		return tick
	}
	// Giá là **chuỗi decimal**, không phải float — quy ước sẵn có của ws.Tick
	// (Rule #1 của repo).
	tick.Prc = q.LastPrice.String()
	return tick
}

// Has báo mã đã có giá trong cache hay chưa.
func (r *Refresher) Has(symbol string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.quotes[symbol]
	return ok
}

// Run nạp giá định kỳ cho tới khi `ctx` bị huỷ. `onErr` được gọi mỗi lần lỗi.
func (r *Refresher) Run(ctx context.Context, interval time.Duration, onErr func(error)) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := r.Refresh(ctx); err != nil && onErr != nil {
				onErr(err)
			}
		}
	}
}
