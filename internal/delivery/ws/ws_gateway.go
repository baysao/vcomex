// Package ws cung cap WS Gateway (dev/load-test) tuong thich Clean Architecture:
// price stream voi auth X-User-ID, ping/pong keepalive, reconnect throttle (TC-WS-THR-01),
// cap so connection. Chi dung treen server dev/load-test (11-02); production wiring la UNIFY.
package ws

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"

	"fcom-trading-platform/internal/security"
)

// Tên header/query theo quy ước delivery/http có sẵn (X-User-ID...).
const (
	HeaderUserID = "X-User-ID"
	QuerySub     = "sub"
	QuerySymbol  = "symbol"
	// QuerySymbols là multi-symbol 07-41: `symbols=A,B,C` (trim, bỏ rỗng, cap
	// maxSymbolsPerConn). Vắng ⇒ fallback `symbol=`/default như cũ.
	QuerySymbols = "symbols"
	// QueryUser là đường dự phòng cho trình duyệt (07-14): `new WebSocket()`
	// không gửi được header tuỳ ý, nên client browser truyền danh tính qua
	// `?user=`. Đường này KHÔNG bỏ qua bước validate nào (xem ServeHTTP).
	QueryUser     = "user"
	defaultSymbol = "ZLEK25"
)

// Tick la mot message tren price stream. Prc luon la chuoi decimal (khong bao gio float).
type Tick struct {
	Ts  int64  `json:"ts"`
	Sym string `json:"symbol"`
	Prc string `json:"price"`
}

var tickCounter atomic.Int64

// maxSymbolsPerConn chặn abuse 1 conn xin hàng trăm mã (watch hiện ~13 mã).
const maxSymbolsPerConn = 20

// parseSymbols tách `symbols=A,B,C`; vắng thì về đường đơn `symbol=`/default
// như cũ (tương thích ngược tuyệt đối — tests 07-13 không sửa).
func parseSymbols(r *http.Request) []string {
	raw := strings.TrimSpace(r.URL.Query().Get(QuerySymbols))
	if raw == "" {
		symbol := r.URL.Query().Get(QuerySymbol)
		if symbol == "" {
			symbol = defaultSymbol
		}
		return []string{symbol}
	}
	var out []string
	for _, p := range strings.Split(raw, ",") {
		if s := strings.TrimSpace(p); s != "" {
			out = append(out, s)
			if len(out) >= maxSymbolsPerConn {
				break
			}
		}
	}
	if len(out) == 0 {
		return []string{defaultSymbol}
	}
	return out
}

// defaultPriceTick sinh gia theo buoc decimal (khong dung float): ref + k buoc 0.0100.
func defaultPriceTick(symbol string) Tick {
	n := tickCounter.Add(1)
	step := int64((n % 41) - 20) // -20..+20 buoc
	price := "1040.5000"
	if step != 0 {
		price = addDecimalSteps("1040.5000", step)
	}
	return Tick{Ts: time.Now().UnixMilli(), Sym: symbol, Prc: price}
}

// devPriceTick cho phep test/tich hop tao tick tùy biến ma khong tao dep moi.
type tickProvider func(symbol string) Tick

type Gateway struct {
	upgrader       websocket.Upgrader
	throttle       *ReconnectThrottle
	knownSubs      map[string]struct{}
	maxConns       int
	streamInterval time.Duration
	pingPeriod     time.Duration
	pongWait       time.Duration
	writeWait      time.Duration
	provider       tickProvider

	mu    sync.Mutex
	conns int
}

// NewGateway tao WS Gateway cho dev/load-test server.
// knownSubs la danh sach sub-account hop le (sub khong nam trong day -> 403).
func NewGateway(maxConns int, throttle *ReconnectThrottle, knownSubs []string) *Gateway {
	subs := make(map[string]struct{}, len(knownSubs))
	for _, s := range knownSubs {
		subs[s] = struct{}{}
	}
	return &Gateway{
		upgrader: websocket.Upgrader{
			// Dev mode: chap nhan moi origin (khong co TLS/CSRF that o day).
			CheckOrigin: func(*http.Request) bool { return true },
		},
		throttle:       throttle,
		knownSubs:      subs,
		maxConns:       maxConns,
		streamInterval: 100 * time.Millisecond,
		pingPeriod:     30 * time.Second,
		pongWait:       60 * time.Second,
		writeWait:      10 * time.Second,
		provider:       defaultPriceTick,
	}
}

// SetStreamInterval cau hinh tan suat phát price stream (test dung gia tri nho).
func (g *Gateway) SetStreamInterval(d time.Duration) { g.streamInterval = d }

// SetProvider cam nguon gia that cho price stream (07-12).
//
// Mac dinh van la `defaultPriceTick` (gia bien) de test/load-test chay duoc; chi khi
// server that co Postgres thi `main.go` moi cam `refresher.Tick`. Day la "nuon gia"
// mot chieu: gateway khong tu doc DB, no chi hoi provider theo tung symbol.
func (g *Gateway) SetProvider(p tickProvider) {
	if p == nil {
		return
	}
	g.provider = p
}

// SetKeepAlive cau hinh ping/pong keepalive (test dung gia tri nho de kiem tra nhanh).
func (g *Gateway) SetKeepAlive(pingPeriod, pongWait time.Duration) {
	g.pingPeriod = pingPeriod
	g.pongWait = pongWait
}

// SetWriteWait cau hinh write deadline cho moi write (test dung gia tri nho).
func (g *Gateway) SetWriteWait(d time.Duration) { g.writeWait = d }

// Count tra ve so connection dang hoat dong (cho test goroutine-leak).
func (g *Gateway) Count() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.conns
}

// ServeHTTP xu ly handshake WS: auth -> sub ton tai -> throttle -> cap -> upgrade.
func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// 1) Auth: thieu X-User-ID -> 401; dinh danh sai format (A03/A07) -> 401.
	// 07-14: trình duyệt `new WebSocket()` không gửi được header tuỳ ý nên cho
	// phép lấy danh tính từ query `?user=` làm dự phòng. Cả hai đường đều qua
	// `security.ValidateID` như cũ — không có đường nào bỏ validate, và throttle
	// (bước 3) vẫn tính trên cùng `userID` đã validate nên TC-WS-THR-01 giữ nguyên.
	userID := strings.TrimSpace(r.Header.Get(HeaderUserID))
	if userID == "" {
		userID = strings.TrimSpace(r.URL.Query().Get(QueryUser))
	}
	if userID == "" {
		http.Error(w, "missing X-User-ID", http.StatusUnauthorized)
		return
	}
	if err := security.ValidateID(userID); err != nil {
		http.Error(w, "invalid X-User-ID", http.StatusUnauthorized)
		return
	}

	// 2) Sub-account phai ton tai -> 403; dinh danh sai format -> 400
	sub := strings.TrimSpace(r.URL.Query().Get(QuerySub))
	if sub == "" {
		http.Error(w, fmt.Sprintf("sub-account %q not found", sub), http.StatusForbidden)
		return
	}
	if err := security.ValidateID(sub); err != nil {
		http.Error(w, "invalid sub format", http.StatusBadRequest)
		return
	}
	if _, ok := g.knownSubs[sub]; !ok {
		http.Error(w, fmt.Sprintf("sub-account %q not found", sub), http.StatusForbidden)
		return
	}

	// 3) Reconnect throttle: > 10 lan/giay -> 429 + backoff (TC-WS-THR-01)
	if ok, retryAfter := g.throttle.Allow(userID); !ok {
		w.Header().Set("Retry-After", fmt.Sprintf("%d", int(retryAfter.Seconds())))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"error":          "too many reconnect attempts; apply exponential backoff",
			"retry_after_ms": retryAfter.Milliseconds(),
		})
		return
	}

	// 4) Cap connection -> 503
	g.mu.Lock()
	if g.conns >= g.maxConns {
		g.mu.Unlock()
		http.Error(w, "max websocket connections reached", http.StatusServiceUnavailable)
		return
	}
	g.conns++
	g.mu.Unlock()

	// 5) Upgrade
	symbols := parseSymbols(r)
	conn, err := g.upgrader.Upgrade(w, r, nil)
	if err != nil {
		g.mu.Lock()
		g.conns--
		g.mu.Unlock()
		return
	}

	// 6) Stream + keepalive
	go g.writePump(conn, symbols)
	g.readPump(conn)
}

// writePump gui price tick theo streamInterval va ping theo pingPeriod.
// Multi-symbol 07-41: mỗi kỳ gửi 1 tick cho TỪNG mã (cùng shape Tick, decimal
// string như đường đơn). Ket thuc khi write loi -> dong conn + giam counter.
func (g *Gateway) writePump(conn *websocket.Conn, symbols []string) {
	streamTicker := time.NewTicker(g.streamInterval)
	pingTicker := time.NewTicker(g.pingPeriod)
	defer func() {
		streamTicker.Stop()
		pingTicker.Stop()
		_ = conn.Close()
		// Khong decrement conns o day: readPump la "owner" duy nhat (tránh double decrement).
	}()

	// Tick dau tien gui NGAY sau upgrade: de "latency message" (tick -> client) do duoc
	// tuc thoi (AC-4: latency message p95-p99 < 50ms) thay vi phai cho het chu ky stream.
	sendTick := func() bool {
		for _, symbol := range symbols {
			tick := g.provider(symbol)
			tick.Sym = symbol
			tick.Ts = time.Now().UnixMilli()
			_ = conn.SetWriteDeadline(time.Now().Add(g.writeWait))
			if conn.WriteJSON(tick) != nil {
				return false
			}
		}
		return true
	}
	if !sendTick() {
		return
	}

	for {
		select {
		case <-streamTicker.C:
			if !sendTick() {
				return
			}
		case <-pingTicker.C:
			_ = conn.SetWriteDeadline(time.Now().Add(g.writeWait))
			if err := conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(g.writeWait)); err != nil {
				return
			}
		}
	}
}

// readPump doc message tu client, gia han deadline khi nhan Pong (keepalive).
func (g *Gateway) readPump(conn *websocket.Conn) {
	defer func() {
		_ = conn.Close()
		g.mu.Lock()
		g.conns--
		g.mu.Unlock()
	}()

	conn.SetReadLimit(4096)
	_ = conn.SetReadDeadline(time.Now().Add(g.pongWait))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(g.pongWait))
	})
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			return
		}
	}
}

// addDecimalSteps cong truoc step*0.0100 vao gia dang chuoi decimal (chi integer math).
func addDecimalSteps(base string, step int64) string {
	// base dang "1040.5000" -> parse phan thap phan 4 chu so
	dot := strings.IndexByte(base, '.')
	if dot < 0 {
		return base
	}
	wholeStr, fracStr := base[:dot], base[dot+1:]
	if len(fracStr) != 4 {
		fracStr = fracStr + strings.Repeat("0", 4-len(fracStr))
	}
	var intPart int64
	for _, c := range wholeStr {
		intPart = intPart*10 + int64(c-'0')
	}
	var fracPart int64
	for _, c := range fracStr {
		fracPart = fracPart*10 + int64(c-'0')
	}

	delta := step * 100 // moi buoc 0.0100 = 100/10000
	total := intPart*10000 + fracPart + delta
	if total < 0 {
		total = 0
	}
	w := total / 10000
	f := total % 10000
	if w > 999999999 {
		w = 999999999
	}
	return fmt.Sprintf("%d.%04d", w, f)
}
