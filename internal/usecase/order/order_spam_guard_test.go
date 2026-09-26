package order_test

// Unit tests cho OrderSpamGuard (FRD-03) — fcom-security-audit-spec-v2.md:
// "> 50 lệnh đặt/hủy liên tục trong 5 giây từ 1 tiểu khoản"
// → "Tạm ngừng quyền đặt lệnh 15 phút + cảnh báo Risk Team".

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/usecase/order"
)

// fakeClock — clock có thể advance để test thời gian ban/sliding window.
type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *fakeClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *fakeClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

const testSub = "045C100001-1"

// TestOrderSpamGuard_51stOrderInWindowBans — 50 lệnh OK, lệnh thứ 51 trong 5s → banned.
func TestOrderSpamGuard_51stOrderInWindowBans(t *testing.T) {
	g := order.NewOrderSpamGuard()

	for i := 0; i < 50; i++ {
		require.NoError(t, g.CheckAllowed(testSub), "lenh %d phai duoc phep", i+1)
		g.Record(testSub)
	}
	require.NoError(t, g.CheckAllowed(testSub), "lenh thu 50 van duoc phep")

	// Lệnh thứ 51 — vượt ngưỡng "> 50".
	g.Record(testSub)
	err := g.CheckAllowed(testSub)
	require.Error(t, err)
	assert.ErrorIs(t, err, order.ErrOrderSpam)
	assert.ErrorAs(t, err, new(*order.SpamBanError), "loi phai mang banUntil")

	var banErr *order.SpamBanError
	require.ErrorAs(t, err, &banErr)
	require.WithinDuration(t, time.Now().Add(15*time.Minute), banErr.BanUntil, 5*time.Second,
		"ban phai la 15 phut theo spec")
}

// TestOrderSpamGuard_PlaceAndCancelCountTogether — place + cancel cộng dồn vào cùng cửa sổ.
func TestOrderSpamGuard_PlaceAndCancelCountTogether(t *testing.T) {
	g := order.NewOrderSpamGuard()

	for i := 0; i < 25; i++ {
		g.Record(testSub) // "place"
	}
	for i := 0; i < 26; i++ {
		g.Record(testSub) // "cancel"
	}
	// 25 + 26 = 51 > 50 → banned.
	err := g.CheckAllowed(testSub)
	require.ErrorIs(t, err, order.ErrOrderSpam)
}

// TestOrderSpamGuard_BanExpiresAfter15Min — hết 15 phút, quyền tự động mở lại.
func TestOrderSpamGuard_BanExpiresAfter15Min(t *testing.T) {
	clk := &fakeClock{t: time.Now()}
	g := order.NewOrderSpamGuard(order.WithClock(clk.now))

	for i := 0; i < 51; i++ {
		g.Record(testSub)
	}
	require.ErrorIs(t, g.CheckAllowed(testSub), order.ErrOrderSpam)

	clk.advance(14 * time.Minute)
	require.ErrorIs(t, g.CheckAllowed(testSub), order.ErrOrderSpam,
		"con trong 15 phut van bi khoa")

	clk.advance(1*time.Minute + time.Second)
	require.NoError(t, g.CheckAllowed(testSub), "het han 15 phut phai mo lai")

	// Sau khi mở lại, lệnh mới hợp lệ và bắt đầu cửa sổ mới.
	g.Record(testSub)
	require.NoError(t, g.CheckAllowed(testSub))
}

// TestOrderSpamGuard_SlidingWindowDecays — cửa sổ 5s trượt: lệnh cũ hết hạn không tính.
func TestOrderSpamGuard_SlidingWindowDecays(t *testing.T) {
	clk := &fakeClock{t: time.Now()}
	g := order.NewOrderSpamGuard(order.WithClock(clk.now))

	for i := 0; i < 50; i++ {
		g.Record(testSub)
	}
	require.NoError(t, g.CheckAllowed(testSub), "50 lệnh chưa vượt ngưỡng")

	clk.advance(6 * time.Second) // toàn bộ cửa sổ hết hạn
	g.Record(testSub)            // cửa sổ mới: chỉ 1 lệnh
	require.NoError(t, g.CheckAllowed(testSub), "khong bi ban khi window troi qua")
}

// TestOrderSpamGuard_SubAccountsIndependent — cấm sub A không ảnh hưởng sub B.
func TestOrderSpamGuard_SubAccountsIndependent(t *testing.T) {
	g := order.NewOrderSpamGuard()

	for i := 0; i < 51; i++ {
		g.Record(testSub)
	}
	require.ErrorIs(t, g.CheckAllowed(testSub), order.ErrOrderSpam)

	other := "045C100002-1"
	require.NoError(t, g.CheckAllowed(other), "sub khac phai doc lap")
	g.Record(other)
	require.NoError(t, g.CheckAllowed(other))
}

// TestOrderSpamGuard_RiskAlertFires — vượt ngưỡng phát cảnh báo Risk (chỉ sub + count,
// không kèm PIN/secret).
func TestOrderSpamGuard_RiskAlertFires(t *testing.T) {
	var (
		mu      sync.Mutex
		alerts  = 0
		subSeen string
		count   int
	)
	g := order.NewOrderSpamGuard(order.WithAlert(func(sub string, c int) {
		mu.Lock()
		defer mu.Unlock()
		alerts++
		subSeen = sub
		count = c
	}))

	for i := 0; i < 51; i++ {
		g.Record(testSub)
	}
	mu.Lock()
	defer mu.Unlock()
	assert.Equal(t, 1, alerts, "canh bao chi phat 1 lan khi ban")
	assert.Equal(t, testSub, subSeen)
	assert.GreaterOrEqual(t, count, 51)
}

// TestOrderSpamGuard_ConcurrentNoRace — nhiều goroutine Record/CheckAllowed trên
// cùng sub: không panic, không race (chạy -race ở CI; local -count lặp).
func TestOrderSpamGuard_ConcurrentNoRace(t *testing.T) {
	g := order.NewOrderSpamGuard()

	var wg sync.WaitGroup
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			sub := fmt.Sprintf("045C1000%02d-1", worker%20+1)
			for j := 0; j < 200; j++ {
				if err := g.CheckAllowed(sub); err == nil {
					g.Record(sub)
				}
			}
		}(i)
	}
	wg.Wait()

	// Không goroutine nào bị panic — CheckAllowed vẫn trả đúng sentinel cho sub bị ban.
	err := g.CheckAllowed("045C1000011-1")
	if err != nil && !errors.Is(err, order.ErrOrderSpam) {
		t.Fatalf("unexpected error type: %v", err)
	}
}
