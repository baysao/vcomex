package ws

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testSub   = "045C000123-1"
	otherSub  = "045C100001-1"
	knownUser = "U-TEST-1001"
)

var decimalPriceRe = regexp.MustCompile(`^\d+(\.\d+)?$`)

func newTestGateway(maxConns int) (*Gateway, *ReconnectThrottle) {
	throttle := NewReconnectThrottle()
	g := NewGateway(maxConns, throttle, []string{testSub, otherSub})
	g.SetStreamInterval(10 * time.Millisecond)
	g.SetKeepAlive(100*time.Millisecond, 500*time.Millisecond)
	g.SetWriteWait(200 * time.Millisecond)
	return g, throttle
}

func dialWS(t *testing.T, srv *httptest.Server, userID, sub string) (*websocket.Conn, *http.Response, error) {
	t.Helper()
	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws?sub=" + sub + "&symbol=ZLEK26"
	h := http.Header{}
	if userID != "" {
		h.Set(HeaderUserID, userID)
	}
	return websocket.DefaultDialer.Dial(url, h)
}

// keepReading doc message tu client de trigger ping handler tu dong (pong) —
// gia lap client dung: phai doc thi keepalive moi chay.
func keepReading(conn *websocket.Conn) {
	go func() {
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()
}

// AC-2: connect thieu auth -> HTTP 401
func TestWS_Handshake_MissingAuth_401(t *testing.T) {
	g, _ := newTestGateway(1000)
	srv := httptest.NewServer(g)
	defer srv.Close()

	_, resp, err := dialWS(t, srv, "", testSub)
	require.Error(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

// AC-2: connect sub khong ton tai -> HTTP 403
func TestWS_Handshake_UnknownSub_403(t *testing.T) {
	g, _ := newTestGateway(1000)
	srv := httptest.NewServer(g)
	defer srv.Close()

	_, resp, err := dialWS(t, srv, knownUser, "NOT-EXIST-SUB")
	require.Error(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)
}

// AC-2: price stream nhan duoc message hop le (decimal string, khong float)
func TestWS_PriceStream_ValidTick(t *testing.T) {
	g, _ := newTestGateway(1000)
	srv := httptest.NewServer(g)
	defer srv.Close()

	conn, resp, err := dialWS(t, srv, knownUser, testSub)
	require.NoError(t, err)
	require.NotNil(t, resp)
	defer conn.Close()

	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	var tick Tick
	require.NoError(t, conn.ReadJSON(&tick))
	assert.True(t, tick.Ts > 0, "ts phai > 0")
	assert.Equal(t, "ZLEK26", tick.Sym)
	assert.Regexp(t, decimalPriceRe, tick.Prc, "price phai la decimal string")
}

// AC-3: reconnect > 10 lan/giay cung identity -> HTTP 429 + Retry-After + backoff
func TestWS_Throttle_HTTP429(t *testing.T) {
	g, throttle := newTestGateway(1000)

	// Seed 11 lan handshake trong cung giay de buoc reject (Throttle la middleware rieng)
	for i := 0; i < maxAttemptsPerSecond+1; i++ {
		ok, _ := throttle.Allow(knownUser)
		if !ok {
			break
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/ws?sub="+testSub+"&symbol=ZLEK26", nil)
	req.Header.Set(HeaderUserID, knownUser)
	rec := httptest.NewRecorder()
	g.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusTooManyRequests, rec.Code)
	assert.NotEqual(t, "", rec.Header().Get("Retry-After"))

	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	retryMS, ok := body["retry_after_ms"].(float64)
	require.True(t, ok)
	assert.True(t, retryMS >= 1000, "backoff base phai >= 1s, got %v", retryMS)
}

// AC-3: real-dial — 10 connect thanh cong, lan thu 11 (cung giay) bi tu choi
func TestWS_Throttle_RealDial_11thRejected(t *testing.T) {
	g, _ := newTestGateway(1000)
	g.SetStreamInterval(50 * time.Millisecond)
	srv := httptest.NewServer(g)
	defer srv.Close()

	conns := make([]*websocket.Conn, 0, maxAttemptsPerSecond)
	for i := 0; i < maxAttemptsPerSecond; i++ {
		conn, resp, err := dialWS(t, srv, knownUser, testSub)
		require.NoErrorf(t, err, "lan thu %d phai upgrade OK", i+1)
		require.Equal(t, http.StatusSwitchingProtocols, resp.StatusCode)
		conns = append(conns, conn)
	}

	// Lan thu 11 trong cung giay -> 429 (dial fail)
	_, resp, err := dialWS(t, srv, knownUser, testSub)
	require.Error(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, http.StatusTooManyRequests, resp.StatusCode)

	for _, c := range conns {
		_ = c.Close()
	}
}

// AC-2: ping/pong keepalive giu connection song qua nhieu chu ky ping
func TestWS_KeepAlive_PingPong(t *testing.T) {
	g, _ := newTestGateway(1000)
	srv := httptest.NewServer(g)
	defer srv.Close()

	conn, _, err := dialWS(t, srv, knownUser, testSub)
	require.NoError(t, err)
	defer conn.Close()

	// Client gorilla mac dinh tu dong tra loi Pong khi nhan Ping tu server.
	// Doi qua nhieu chu ky ping roi doc message -> connection van song.
	time.Sleep(350 * time.Millisecond) // > 3 * pingPeriod(100ms)

	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	got := 0
	for got < 2 {
		var tick Tick
		if err := conn.ReadJSON(&tick); err != nil {
			t.Fatalf("connection khong con song sau keepalive: %v", err)
		}
		assert.Regexp(t, decimalPriceRe, tick.Prc)
		got++
	}
	assert.Equal(t, 2, got)
}

// Cap connections: vuot max -> 503; sau khi dong, connect moi OK
func TestWS_MaxConnections_Cap(t *testing.T) {
	g, _ := newTestGateway(2)
	srv := httptest.NewServer(g)
	defer srv.Close()

	c1, _, err := dialWS(t, srv, knownUser, testSub)
	require.NoError(t, err)
	keepReading(c1)
	c2, _, err := dialWS(t, srv, "U-TEST-1002", testSub)
	require.NoError(t, err)
	keepReading(c2)

	require.Eventually(t, func() bool { return g.Count() == 2 }, time.Second, 10*time.Millisecond)

	_, resp, err := dialWS(t, srv, "U-TEST-1003", otherSub)
	require.Error(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)

	_ = c1.Close()
	_ = c2.Close()

	require.Eventually(t, func() bool { return g.Count() == 0 }, 2*time.Second, 10*time.Millisecond)

	// Cap da giai phong -> connect lai OK
	conn, resp, err := dialWS(t, srv, "U-TEST-1004", otherSub)
	require.NoError(t, err)
	require.Equal(t, http.StatusSwitchingProtocols, resp.StatusCode)
	keepReading(conn)
	_ = conn.Close()
}

// Khong goroutine leak: sau khi dong het connection, Count ve 0 va khong race
func TestWS_ConcurrentConnections_NoLeak(t *testing.T) {
	g, _ := newTestGateway(500)
	srv := httptest.NewServer(g)
	defer srv.Close()

	const n = 50
	var wg sync.WaitGroup
	conns := make([]*websocket.Conn, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			conn, _, err := dialWS(t, srv, fmt.Sprintf("U-CONC-%03d", idx), testSub)
			if err != nil {
				return
			}
			keepReading(conn)
			conns[idx] = conn
		}(i)
	}
	wg.Wait()

	require.Eventually(t, func() bool { return g.Count() == n }, 3*time.Second, 20*time.Millisecond)

	for _, c := range conns {
		if c != nil {
			_ = c.Close()
		}
	}
	require.Eventually(t, func() bool { return g.Count() == 0 }, 3*time.Second, 20*time.Millisecond)
}

// 07-41 AC-1: multi-symbol batch — 1 conn, mỗi kỳ 1 tick cho từng mã.
func TestWS_MultiSymbol_BatchTicks(t *testing.T) {
	g, _ := newTestGateway(1000)
	g.SetProvider(func(symbol string) Tick {
		return Tick{Sym: symbol, Prc: "60.3400"}
	})
	srv := httptest.NewServer(g)
	defer srv.Close()

	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws?sub=" + testSub + "&symbols=AAA,BBB,CCC"
	h := http.Header{}
	h.Set(HeaderUserID, knownUser)
	conn, _, err := websocket.DefaultDialer.Dial(url, h)
	require.NoError(t, err)
	defer conn.Close()

	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	got := map[string]string{}
	for i := 0; i < 3; i++ {
		var tick Tick
		require.NoError(t, conn.ReadJSON(&tick))
		assert.True(t, tick.Ts > 0)
		assert.Regexp(t, decimalPriceRe, tick.Prc)
		got[tick.Sym] = tick.Prc
	}
	assert.Equal(t, map[string]string{"AAA": "60.3400", "BBB": "60.3400", "CCC": "60.3400"}, got)
}

// 07-41 AC-1: mã lạ → price rỗng (giữ giá cũ phía client, không bịa).
func TestWS_MultiSymbol_UnknownSymbol_EmptyPrice(t *testing.T) {
	g, _ := newTestGateway(1000)
	g.SetProvider(func(symbol string) Tick { return Tick{} })
	srv := httptest.NewServer(g)
	defer srv.Close()

	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws?sub=" + testSub + "&symbols=KNOWN,NOPE"
	h := http.Header{}
	h.Set(HeaderUserID, knownUser)
	conn, _, err := websocket.DefaultDialer.Dial(url, h)
	require.NoError(t, err)
	defer conn.Close()

	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	for i := 0; i < 2; i++ {
		var tick Tick
		require.NoError(t, conn.ReadJSON(&tick))
		assert.Equal(t, "", tick.Prc)
	}
}

// 07-41 SCOPE LIMITS: cap 20 mã/conn.
func TestWS_MultiSymbol_Cap20(t *testing.T) {
	g, _ := newTestGateway(1000)
	g.SetProvider(func(symbol string) Tick { return Tick{Prc: "1.0000"} })
	srv := httptest.NewServer(g)
	defer srv.Close()

	var sb strings.Builder
	for i := 0; i < 21; i++ {
		if i > 0 {
			sb.WriteString(",")
		}
		sb.WriteString(fmt.Sprintf("M%02d", i))
	}
	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws?sub=" + testSub + "&symbols=" + sb.String()
	h := http.Header{}
	h.Set(HeaderUserID, knownUser)
	conn, _, err := websocket.DefaultDialer.Dial(url, h)
	require.NoError(t, err)
	defer conn.Close()

	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	seen := map[string]bool{}
	for i := 0; i < 40; i++ {
		var tick Tick
		require.NoError(t, conn.ReadJSON(&tick))
		seen[tick.Sym] = true
	}
	assert.Len(t, seen, 20)
	assert.False(t, seen["M20"], "mã thứ 21 phải bị cắt")
}
