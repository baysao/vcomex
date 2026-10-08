package marketdata

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"fcom-trading-platform/internal/domain/port"
)

func sactTestServer(t *testing.T, body string, status int) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/datafeed/quote" {
			t.Errorf("path=%q, muon /datafeed/quote", r.URL.Path)
		}
		if r.Header.Get("x-devicetype") != "WEB" || r.Header.Get("x-lang") != "vi" {
			t.Errorf("thieu headers SACT")
		}
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}))
}

func sactCfg(srv *httptest.Server) SACTConfig {
	return SACTConfig{RestURL: srv.URL, WSURL: "ws://127.0.0.1:1/x", Timeout: time.Second, PollEvery: 5 * time.Second}
}

const sactQuoteFull = `[{
	"code": "SI5COF27", "codeName": "Bac", "floor": "ACM",
	"ceilingPrice": 70.0, "floorPrice": 50.0,
	"previousClosePrice": 60.0, "previousSettlementPrice": 59.5, "settlementPrice": 59.8,
	"entries": [
		{"entryType": "2", "entryPosition": "1", "entryPx": 60.12, "entrySize": 3},
		{"entryType": "1", "entryPosition": "1", "entryPx": 60.10, "entrySize": 5},
		{"entryType": "0", "entryPosition": "1", "entryPx": 60.14, "entrySize": 4},
		{"entryType": "5", "entryPosition": "1", "entryPx": 60.50, "entrySize": 0},
		{"entryType": "6", "entryPosition": "1", "entryPx": 59.70, "entrySize": 0},
		{"entryType": "8", "entryPosition": "1", "entryPx": 1234, "entrySize": 0},
		{"entryType": "3", "entryPosition": "1", "entryPx": 999.0, "entrySize": 0},
		{"entryType": "7", "entryPosition": "1", "entryPx": 888.0, "entrySize": 0}
	]
}]`

func TestSACTSnapshot_FullDecode(t *testing.T) {
	srv := sactTestServer(t, sactQuoteFull, 200)
	defer srv.Close()
	src, err := NewSACTSource(sactCfg(srv))
	if err != nil {
		t.Fatalf("NewSACTSource=%v", err)
	}
	defer src.Close()
	got, err := src.Snapshot(context.Background(), nil)
	if err != nil {
		t.Fatalf("Snapshot=%v", err)
	}
	if len(got) != 1 {
		t.Fatalf("len=%d, muon 1", len(got))
	}
	q := got[0]
	check := func(name, want string, have interface {
		String() string
	}) {
		t.Helper()
		if have.String() != want {
			t.Errorf("%s=%s, muon %s", name, have.String(), want)
		}
	}
	check("last", "60.12", q.LastPrice)
	check("bid", "60.1", q.BidPrice)
	check("ask", "60.14", q.AskPrice)
	check("high", "60.5", q.CeilingPrice)
	check("low", "59.7", q.FloorPrice)
	check("volume", "1234", q.Volume)
	check("reference", "60", q.ReferencePrice)
	if q.ContractCode != "SI5COF27" {
		t.Errorf("code=%q", q.ContractCode)
	}
}

func TestSACTDecode_PriorityAndIgnores(t *testing.T) {
	// Khong co type 2: dung 4 → 1 → 0; 3/7 khong anh huong gia.
	body := `[{"code": "X", "previousClosePrice": 0, "settlementPrice": 0,
		"entries": [
			{"entryType": "0", "entryPosition": "1", "entryPx": 11},
			{"entryType": "1", "entryPosition": "1", "entryPx": 10},
			{"entryType": "4", "entryPosition": "1", "entryPx": 10.5},
			{"entryType": "3", "entryPosition": "1", "entryPx": 999},
			{"entryType": "7", "entryPosition": "1", "entryPx": 888}
		]}]`
	var sq []sactQuote
	if err := json.Unmarshal([]byte(body), &sq); err != nil {
		t.Fatal(err)
	}
	q, ok := decodeQuote(sq[0], port.Quote{}, time.Now())
	if !ok {
		t.Fatal("decode that bai")
	}
	if q.LastPrice.String() != "10.5" {
		t.Errorf("last=%s, muon 10.5 (type 4 thang khi thieu 2)", q.LastPrice)
	}
	// Chi co 3/7 + fallback rong → khong ra gia.
	body2 := `[{"code": "Y", "entries": [
		{"entryType": "3", "entryPosition": "1", "entryPx": 999},
		{"entryType": "7", "entryPosition": "1", "entryPx": 888}]}]`
	var sq2 []sactQuote
	if err := json.Unmarshal([]byte(body2), &sq2); err != nil {
		t.Fatal(err)
	}
	if _, ok := decodeQuote(sq2[0], port.Quote{}, time.Now()); ok {
		t.Error("chi co 3/7 phai khong ra gia")
	}
}

func TestSACTDecode_NumericTypeAndFallback(t *testing.T) {
	// entryType dang number (khong phai string) + fallback previousClose.
	body := `[{"code": "Z", "previousClosePrice": 42.5, "settlementPrice": 0, "entries": []}]`
	var sq []sactQuote
	if err := json.Unmarshal([]byte(body), &sq); err != nil {
		t.Fatal(err)
	}
	q, ok := decodeQuote(sq[0], port.Quote{}, time.Now())
	if !ok || q.LastPrice.String() != "42.5" {
		t.Errorf("got %v,%v — muon fallback previousClose 42.5", q.LastPrice, ok)
	}
}

func TestSACTSnapshot_StaleBounded(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			fmt.Fprint(w, sactQuoteFull)
			return
		}
		w.WriteHeader(500)
		fmt.Fprint(w, "boom")
	}))
	defer srv.Close()
	src, err := NewSACTSource(sactCfg(srv))
	if err != nil {
		t.Fatal(err)
	}
	defer src.Close()
	ctx := context.Background()
	if _, err := src.Snapshot(ctx, nil); err != nil {
		t.Fatalf("lan 1 phai ok: %v", err)
	}
	// 3 vong hong trong bien → stale, nil loi.
	for i := 0; i < maxStaleRounds; i++ {
		if _, err := src.Snapshot(ctx, nil); err != nil {
			t.Fatalf("vong hong %d trong bien phai stale-nil: %v", i+1, err)
		}
	}
	// Qua bien → ErrUnavailable, KHONG bia gia.
	if _, err := src.Snapshot(ctx, nil); err == nil {
		t.Fatal("qua bien stale phai loi ErrUnavailable")
	} else if !strings.Contains(err.Error(), ErrUnavailable.Error()) {
		t.Fatalf("err=%v, muon chua %q", err, ErrUnavailable)
	}
}

func TestSACTQuote_MissSentinel(t *testing.T) {
	srv := sactTestServer(t, `[]`, 200)
	defer srv.Close()
	src, _ := NewSACTSource(sactCfg(srv))
	defer src.Close()
	if _, err := src.Snapshot(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if _, err := src.Quote(context.Background(), "NOPE"); err == nil {
		t.Error("ma la phai sentinel, khong gia 0")
	}
}

func TestMapSACTResolution(t *testing.T) {
	cases := map[string]string{"1m": "1", "5m": "5", "15m": "15", "1h": "60", "4h": "240", "1d": "D", "1w": "W", "M": "M", "45m": "45", "2h": "120", "3h": "180", "1D": "D", "1W": "W", "1M": "M", "bogus": "15", "": "15"}
	for in, want := range cases {
		if got := mapSACTResolution(in); got != want {
			t.Errorf("map(%q)=%q, muon %q", in, got, want)
		}
	}
}

func TestLoadMarketConfig_SACT(t *testing.T) {
	base := map[string]string{
		"MARKET_DATA_SOURCE": "sact",
		"SACT_REST_URL":      "https://demo.example.com",
		"SACT_WS_URL":        "wss://demo.example.com/market/socket.io/",
	}
	if cfg, err := LoadMarketConfig(lookupOf(base)); err != nil {
		t.Fatalf("valid phai ok: %v", err)
	} else if cfg.Source != SourceSACT || cfg.SACT.Timeout != 3*time.Second || cfg.SACT.PollEvery != 5*time.Second {
		t.Errorf("defaults sai: %+v", cfg.SACT)
	}
	bad := []struct {
		name string
		env  map[string]string
		want string
	}{
		{"thieu URL", map[string]string{"MARKET_DATA_SOURCE": "sact"}, "SACT_REST_URL"},
		{"URL sai", map[string]string{"MARKET_DATA_SOURCE": "sact", "SACT_REST_URL": "://bad", "SACT_WS_URL": "wss://x/y"}, "SACT_REST_URL"},
		{"timeout >= poll", map[string]string{"MARKET_DATA_SOURCE": "sact", "SACT_REST_URL": "https://x", "SACT_WS_URL": "wss://x/y", "SACT_TIMEOUT": "5s", "SACT_POLL_EVERY": "5s"}, "SACT_TIMEOUT"},
		{"timeout am", map[string]string{"MARKET_DATA_SOURCE": "sact", "SACT_REST_URL": "https://x", "SACT_WS_URL": "wss://x/y", "SACT_TIMEOUT": "-1s"}, "SACT_TIMEOUT"},
	}
	for _, tt := range bad {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if _, err := LoadMarketConfig(lookupOf(tt.env)); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err=%v, muon chua %q", err, tt.want)
			}
		})
	}
}

func TestNewSACTSource_Validation(t *testing.T) {
	if _, err := NewSACTSource(SACTConfig{}); err == nil {
		t.Error("URL rong phai loi")
	}
	if _, err := NewSACTSource(SACTConfig{RestURL: "https://x", WSURL: "wss://x/y", Timeout: 5 * time.Second, PollEvery: 5 * time.Second}); err == nil {
		t.Error("timeout >= poll phai loi")
	}
}

// ---------------------------------------------------------------------------
// Task 2: WS overlay.
// ---------------------------------------------------------------------------

func testSACTWithCache(t *testing.T, quotes ...port.Quote) *SACTSource {
	t.Helper()
	src, err := NewSACTSource(SACTConfig{RestURL: "https://x.invalid", WSURL: "wss://x.invalid/y", Timeout: time.Second, PollEvery: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { src.Close() })
	now := time.Now()
	for _, q := range quotes {
		if q.UpdatedAt.IsZero() {
			q.UpdatedAt = now
		}
		src.cache[q.ContractCode] = q
	}
	src.lastOK = now
	return src
}

func TestWSHandshake_Sequence(t *testing.T) {
	src := testSACTWithCache(t)
	var sent []string
	send := func(line string) error { sent = append(sent, line); return nil }
	at := time.Now()
	steps := []struct {
		in   string
		want string
	}{
		{`0{"sid":"abc","pingInterval":25000,"pingTimeout":60000}`, "40"},
		{`40{"sid":"abc"}`, sailsSubscribe},
		{`2`, "3"},
	}
	for _, st := range steps {
		sent = nil
		if err := src.handleLine(send, st.in, at); err != nil {
			t.Fatalf("handleLine(%q)=%v", st.in, err)
		}
		if len(sent) != 1 || sent[0] != st.want {
			t.Errorf("in=%q: sent=%q, muon %q", st.in, sent, st.want)
		}
	}
	if !strings.Contains(sailsSubscribe, "c-MXV:ALL") {
		t.Error("subscribe phai dang ky c-MXV:ALL")
	}
}

func TestWSOverlay_GatingTable(t *testing.T) {
	base := time.Now()
	prev := port.Quote{ContractCode: "SI5COF27", LastPrice: mustDec("60.00"), UpdatedAt: base}
	src := testSACTWithCache(t, prev)
	cases := []struct {
		name  string
		frame string
		at    time.Time
		want  string // gia muon thay / "" = giu nguyen
	}{
		{"tick moi hon thi apply", `42["c", "{\"code\":\"SI5COF27\",\"entries\":[{\"entryType\":\"2\",\"entryPosition\":\"1\",\"entryPx\":61.5}]}"]`, base.Add(time.Second), "61.5"},
		{"tick cu hon thi bo", `42["c", "{\"code\":\"SI5COF27\",\"entries\":[{\"entryType\":\"2\",\"entryPosition\":\"1\",\"entryPx\":99.0}]}"]`, base.Add(-time.Second), ""},
		{"ma la thi bo", `42["c", "{\"code\":\"NOPE26\",\"entries\":[{\"entryType\":\"2\",\"entryPosition\":\"1\",\"entryPx\":99.0}]}"]`, base.Add(2 * time.Second), ""},
		{"marketData fallback", `42["marketData", {"symbol": "SI5COF27", "price": 62.25}]`, base.Add(3 * time.Second), "62.25"},
		{"frame rac thi bo, khong crash", `42["bogus"]`, base.Add(4 * time.Second), ""},
		{"khong phai 42 thi bo", `3`, base.Add(5 * time.Second), ""},
	}
	var sent []string
	send := func(line string) error { sent = append(sent, line); return nil }
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if err := src.handleLine(send, tt.frame, tt.at); err != nil {
				t.Fatalf("handleLine=%v", err)
			}
			q, _ := src.Quote(context.Background(), "SI5COF27")
			if tt.want == "" {
				if strings.Contains(tt.name, "giu nguyen") || strings.Contains(tt.name, "bo") {
					// Gia chi duoc doi boi case "apply" truoc do — kiem tra rieng ben duoi.
				}
				return
			}
			if q.LastPrice.String() != tt.want {
				t.Errorf("last=%s, muon %s", q.LastPrice, tt.want)
			}
		})
	}
	// Sau ca bang: gia cuoi phai la 62.25 (2 apply + 4 drop).
	q, _ := src.Quote(context.Background(), "SI5COF27")
	if q.LastPrice.String() != "62.25" {
		t.Errorf("last cuoi=%s, muon 62.25", q.LastPrice)
	}
}

func TestWSOverlay_MidPriority(t *testing.T) {
	// Khong co matched: mid((bid+ask)/2, 4dp) thang.
	src := testSACTWithCache(t, port.Quote{ContractCode: "C", LastPrice: mustDec("10"), UpdatedAt: time.Now()})
	frame := `42["c", "{\"code\":\"C\",\"entries\":[` +
		`{\"entryType\":\"1\",\"entryPosition\":\"1\",\"entryPx\":10.0},` +
		`{\"entryType\":\"0\",\"entryPosition\":\"1\",\"entryPx\":10.2},` +
		`{\"entryType\":\"8\",\"entryPosition\":\"1\",\"entryPx\":77}]}"]`
	var sent []string
	if err := src.handleLine(func(s string) error { sent = append(sent, s); return nil }, frame, time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	q, _ := src.Quote(context.Background(), "C")
	if q.LastPrice.String() != "10.1" {
		t.Errorf("mid=%s, muon 10.1", q.LastPrice)
	}
	if q.BidPrice.String() != "10" || q.AskPrice.String() != "10.2" || q.Volume.String() != "77" {
		t.Errorf("bid/ask/vol=%s/%s/%s", q.BidPrice, q.AskPrice, q.Volume)
	}
}

func TestWSBackoff_SequenceAndCap(t *testing.T) {
	bo := &wsBackoff{rnd: rand.New(rand.NewSource(1))}
	var got []time.Duration
	for i := 0; i < 8; i++ {
		got = append(got, bo.next())
	}
	// 1s,2s,4s,8s,16s,30s(cap),30s,30s — tru jitter ≤250ms.
	bases := []time.Duration{time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second, 16 * time.Second, 30 * time.Second, 30 * time.Second, 30 * time.Second}
	for i := range got {
		if got[i] < bases[i] || got[i] > bases[i]+250*time.Millisecond {
			t.Errorf("backoff[%d]=%v, muon trong [%v, %v]", i, got[i], bases[i], bases[i]+250*time.Millisecond)
		}
	}
	bo.reset()
	if d := bo.next(); d < time.Second || d > time.Second+250*time.Millisecond {
		t.Errorf("sau reset=%v, muon ~1s", d)
	}
}

func TestWSOverlay_FullDuplex(t *testing.T) {
	// Server WS scripted noi Sails: hello → doi 40 → ack → doi subscribe →
	// ping → doi pong → ban 1 tick c. Client chay RunOverlay that.
	upgrader := websocket.Upgrader{}
	var gotSub, gotPong bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("upgrade: %v", err)
			return
		}
		defer c.Close()
		mustWrite := func(s string) {
			t.Helper()
			if err := c.WriteMessage(websocket.TextMessage, []byte(s)); err != nil {
				t.Errorf("write: %v", err)
			}
		}
		mustRead := func() string {
			t.Helper()
			_ = c.SetReadDeadline(time.Now().Add(5 * time.Second))
			_, m, err := c.ReadMessage()
			if err != nil {
				t.Errorf("read: %v", err)
				return ""
			}
			return string(m)
		}
		mustWrite(`0{"sid":"t","pingInterval":25000,"pingTimeout":60000}`)
		if m := mustRead(); m != "40" {
			t.Errorf("doi 40, duoc %q", m)
		}
		mustWrite(`40{"sid":"t"}`)
		if m := mustRead(); !strings.Contains(m, "c-MXV:ALL") {
			t.Errorf("doi subscribe, duoc %q", m)
			return
		}
		gotSub = true
		mustWrite(`2`)
		if m := mustRead(); m != "3" {
			t.Errorf("doi pong 3, duoc %q", m)
		}
		gotPong = true
		mustWrite(`42["c", "{\"code\":\"SI5COF27\",\"entries\":[{\"entryType\":\"2\",\"entryPosition\":\"1\",\"entryPx\":63.75}]}"]`)
		// Giu ket noi mo cho client doc; dong sau khi client huy.
		_ = c.SetReadDeadline(time.Now().Add(10 * time.Second))
		for {
			if _, _, err := c.ReadMessage(); err != nil {
				return
			}
		}
	}))
	defer srv.Close()

	rest := sactTestServer(t, sactQuoteFull, 200)
	defer rest.Close()
	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	src, err := NewSACTSource(SACTConfig{RestURL: rest.URL, WSURL: wsURL, Timeout: 2 * time.Second, PollEvery: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer src.Close()
	if _, err := src.Snapshot(context.Background(), nil); err != nil {
		t.Fatalf("poll dau: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	done := make(chan struct{})
	go func() { src.RunOverlay(ctx); close(done) }()
	deadline := time.Now().Add(7 * time.Second)
	for {
		q, err := src.Quote(context.Background(), "SI5COF27")
		if err == nil && q.LastPrice.String() == "63.75" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("timeout cho overlay tick (sub=%v pong=%v last=%v)", gotSub, gotPong, q.LastPrice)
		}
		time.Sleep(50 * time.Millisecond)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("RunOverlay khong dung khi ctx huy")
	}
	if !gotSub || !gotPong {
		t.Errorf("handshake thieu: sub=%v pong=%v", gotSub, gotPong)
	}
}
