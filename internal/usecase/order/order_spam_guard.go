package order

// OrderSpamGuard implement FRD-03 (fcom-security-audit-spec-v2.md):
//
//	"> 50 lệnh đặt/hủy liên tục trong 5 giây từ 1 tiểu khoản"
//	→ "Tạm ngừng quyền đặt lệnh của tiểu khoản 15 phút + cảnh báo Risk Team"
//
// Thread-safe (mutex). In-memory per process — persist thật (DB/Redis) là UNIFY note.
// Không log PIN/token (Rule #6); event cảnh báo chỉ mang subAccountID + count.

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// Threshold FRD-03 (lấy nguyên từ spec, không "tối ưu" nguồng).
const (
	spamThreshold   = 50               // > 50 lệnh trong window → ban
	spamWindow      = 5 * time.Second  // cửa sổ trượt
	spamBanDuration = 15 * time.Minute // thời gian tạm khóa
)

// ErrOrderSpam là sentinel error FRD-03: tiểu khoản bị tạm khóa quyền đặt lệnh
// do order spamming / wash trading. Delivery map sang HTTP 429 (ly do SPAM_ORDER).
var ErrOrderSpam = errors.New("order spam detected: order placement suspended")

// SpamBanError mang thông tin banUntil để delivery trả về HTTP 429.
type SpamBanError struct {
	BanUntil time.Time
}

func (e *SpamBanError) Error() string {
	return fmt.Sprintf("%s (until %s)", ErrOrderSpam, e.BanUntil.Format(time.RFC3339))
}

// Unwrap để errors.Is(err, ErrOrderSpam) hoạt động.
func (e *SpamBanError) Unwrap() error { return ErrOrderSpam }

// OrderSpamGuardOption cấu hình guard (clock/ngưỡng injectable để test).
type OrderSpamGuardOption func(*OrderSpamGuard)

// WithClock inject clock (fake time trong test / later real).
func WithClock(now func() time.Time) OrderSpamGuardOption {
	return func(g *OrderSpamGuard) { g.now = now }
}

// WithThreshold override ngưỡng (mặc định 50 — spec).
func WithThreshold(n int) OrderSpamGuardOption {
	return func(g *OrderSpamGuard) { g.threshold = n }
}

// WithWindow override cửa sổ 5s (spec).
func WithWindow(d time.Duration) OrderSpamGuardOption {
	return func(g *OrderSpamGuard) { g.window = d }
}

// WithBan override thời gian ban 15 phút (spec).
func WithBan(d time.Duration) OrderSpamGuardOption {
	return func(g *OrderSpamGuard) { g.ban = d }
}

// WithAlert đăng ký callback cảnh báo Risk Team (chỉ subAccountID + count,
// KHÔNG bao giờ kèm PIN/token/secret).
func WithAlert(fn func(subAccountID string, count int)) OrderSpamGuardOption {
	return func(g *OrderSpamGuard) { g.onAlert = fn }
}

// OrderSpamGuard — sliding window 5s per sub_account; vượt ngưỡng → ban 15 phút.
type OrderSpamGuard struct {
	mu        sync.Mutex
	threshold int
	window    time.Duration
	ban       time.Duration
	now       func() time.Time
	windows   map[string][]time.Time // sub_account → timestamps trong window (cửa sổ trượt)
	banned    map[string]time.Time   // sub_account → banUntil
	onAlert   func(subAccountID string, count int)
}

// NewOrderSpamGuard tạo guard với giá trị FRD-03 mặc định (50 lệnh / 5s / 15 phút).
func NewOrderSpamGuard(opts ...OrderSpamGuardOption) *OrderSpamGuard {
	g := &OrderSpamGuard{
		threshold: spamThreshold,
		window:    spamWindow,
		ban:       spamBanDuration,
		now:       time.Now,
		windows:   make(map[string][]time.Time),
		banned:    make(map[string]time.Time),
	}
	for _, o := range opts {
		o(g)
	}
	return g
}

// CheckAllowed trả nil nếu tiểu khoản còn quyền đặt lệnh;
// trả *SpamBanError (wrap ErrOrderSpam) nếu đang bị tạm khóa do spam.
func (g *OrderSpamGuard) CheckAllowed(subAccountID string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	now := g.now()
	if until, banned := g.banned[subAccountID]; banned {
		if now.Before(until) {
			return &SpamBanError{BanUntil: until}
		}
		// Hết hạn → tự động mở lại quyền đặt lệnh.
		delete(g.banned, subAccountID)
	}
	return nil
}

// Record đếm 1 lệnh đặt/hủy vào cửa sổ trượt của tiểu khoản (cả place và cancel
// đều đếm — spec: "> 50 lệnh đặt/hủy liên tục"). Vượt ngưỡng → ban + cảnh báo Risk.
func (g *OrderSpamGuard) Record(subAccountID string) {
	g.mu.Lock()
	defer g.mu.Unlock()

	now := g.now()
	cutoff := now.Add(-g.window)
	kept := make([]time.Time, 0, len(g.windows[subAccountID])+1)
	for _, t := range g.windows[subAccountID] {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	kept = append(kept, now)
	g.windows[subAccountID] = kept

	// > 50 trong 5s → lệnh thứ 51 kích hoạt ban.
	if len(kept) > g.threshold {
		banUntil := now.Add(g.ban)
		g.banned[subAccountID] = banUntil
		g.windows[subAccountID] = nil // reset cửa sổ khi ban
		if g.onAlert != nil {
			g.onAlert(subAccountID, len(kept))
		}
	}
}
