package ws

import (
	"sync"
	"time"
)

// TC-WS-THR-01 (fcom-test-cases-v2.md): reconnect > 10 lan/giay tren cung identity
// -> HTTP 429 + chi dan Exponential Backoff (base 1s, factor 2, cap 60s).
//
// Goi y: muc tiêu chỉ số tài chính dùng decimal/string (never float), day chi la
// dem so lan handshake — khong lien quan den so du.

const (
	maxAttemptsPerSecond = 10
	throttleWindow       = time.Second
	backoffBase          = time.Second
	backoffFactor        = 2
	backoffCap           = 60 * time.Second
)

// ReconnectThrottle dem so lan reconnect cua moi identity trong cua so 1s (sliding window).
// Identity la X-User-ID (hoac dia chi HTTP thuc te khi khong co auth hop le).
type ReconnectThrottle struct {
	mu         sync.Mutex
	attempts   map[string][]time.Time // identity -> cac lan handshake gan nhat (window 1s)
	rejections map[string]int         // identity -> so lan bi tu choi lien tiep (backoff)
}

func NewReconnectThrottle() *ReconnectThrottle {
	return &ReconnectThrottle{
		attempts:   make(map[string][]time.Time),
		rejections: make(map[string]int),
	}
}

// Allow kiem tra xem identity co duoc phep handshake them khong.
// Tra ve (ok=false, retryAfter) khi vuot qua 10 lan/giay — retryAfter la thoi gian
// Exponential Backoff (base 1s, factor 2, cap 60s) de client cho truoc khi thu lai.
func (t *ReconnectThrottle) Allow(identity string) (ok bool, retryAfter time.Duration) {
	if identity == "" {
		// Khong the danh dau identity ro rang -> khong throttle de tranh chan nham
		return true, 0
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	now := time.Now()

	// Prune cac lan handshake cu hon window
	kept := t.attempts[identity][:0]
	for _, ts := range t.attempts[identity] {
		if now.Sub(ts) < throttleWindow {
			kept = append(kept, ts)
		}
	}
	t.attempts[identity] = kept

	// Ghi nhan lan handshake nay
	t.attempts[identity] = append(t.attempts[identity], now)

	if len(t.attempts[identity]) > maxAttemptsPerSecond {
		// Reject: Exponential Backoff dua tren so lan reject lien tiep
		n := t.rejections[identity]
		t.rejections[identity] = n + 1

		d := backoffBase
		for i := 0; i < n && d < backoffCap; i++ {
			d *= backoffFactor
		}
		if d > backoffCap {
			d = backoffCap
		}
		return false, d
	}

	// Thanh cong -> reset dem reject de backoff bat dau lai tu base
	t.rejections[identity] = 0
	return true, 0
}
