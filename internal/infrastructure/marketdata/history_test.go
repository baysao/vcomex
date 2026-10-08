package marketdata

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fcom-trading-platform/internal/infrastructure/persistence"
)

func TestParseResolution(t *testing.T) {
	for _, r := range WebResolutions {
		if _, err := ParseResolution(r); err != nil {
			t.Errorf("ParseResolution(%q)=%v, muon ok", r, err)
		}
	}
	for _, bad := range []string{"90m", "6h", "xyz", ""} {
		if _, err := ParseResolution(bad); err == nil {
			t.Errorf("ParseResolution(%q) phai loi", bad)
		} else if !strings.Contains(err.Error(), "1m|3m|5m|15m|30m|45m|1h|2h|3h|4h|1D|1W|1M") {
			t.Errorf("err=%v, muon kem valid list", err)
		}
	}
	if got, _ := ParseResolution("1D"); got != "D" {
		t.Errorf("1D→%q, muon D", got)
	}
}

func TestNormalizeLimit(t *testing.T) {
	if NormalizeLimit(0) != 200 || NormalizeLimit(-5) != 200 {
		t.Error("<=0 phai ve 200")
	}
	if NormalizeLimit(401) != 400 || NormalizeLimit(10000) != 400 {
		t.Error(">400 phai ve 400")
	}
	if NormalizeLimit(50) != 50 {
		t.Error("50 phai giu 50")
	}
}

const udfOK = `{"s":"ok","n":3,
	"t":[1784690220,1784690400,1784690400],
	"o":[60.17,60.2,60.21],"h":[60.17,60.24,60.25],"l":[60.17,60.2,60.2],
	"c":[60.17,60.205,60.22],"v":[1.0,3.0,2.0]}`

func TestSACTHistory_MapsUDF(t *testing.T) {
	srv := httptest.NewServer(historyCheckHandler(t, udfOK, 200))
	defer srv.Close()
	src, err := NewSACTSource(SACTConfig{RestURL: srv.URL, WSURL: "ws://127.0.0.1:1/x", Timeout: time.Second, PollEvery: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer src.Close()
	got, err := src.History(context.Background(), "SI5COF27", "15m", 100)
	if err != nil {
		t.Fatalf("History=%v", err)
	}
	// Trung time (2 nến cùng 1784690400) → khử còn 2, giữ nến sau.
	if len(got) != 2 {
		t.Fatalf("len=%d, muon 2 sau khử trùng", len(got))
	}
	if got[0].Time != 1784690220 || got[1].Time != 1784690400 {
		t.Errorf("time=%d,%d — muon tang dan", got[0].Time, got[1].Time)
	}
	if got[1].Close.String() != "60.22" || got[1].Volume.String() != "2" {
		t.Errorf("nen sau: close=%s vol=%s", got[1].Close, got[1].Volume)
	}
	if got[0].Open.String() != "60.17" {
		t.Errorf("open=%s", got[0].Open)
	}
}

// historyCheckHandler: fake SACT /charts/history — assert path + params.
func historyCheckHandler(t *testing.T, body string, status int) http.Handler {
	t.Helper()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/charts/history" {
			t.Errorf("path=%q, muon /charts/history", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("symbol") == "" || q.Get("resolution") == "" || q.Get("limit") == "" {
			t.Errorf("thieu query symbol/resolution/limit: %q", r.URL.RawQuery)
		}
		// SACT bắt buộc `to` (unix giây, ~hiện tại) — thiếu là 400 thật.
		if q.Get("to") == "" {
			t.Errorf("thieu query to (SACT 400): %q", r.URL.RawQuery)
		}
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	})
}

func TestSACTHistory_UpstreamNotOK(t *testing.T) {
	for _, body := range []string{`{"s":"no_data"}`, `{"s":"error","errmsg":"x"}`, `{"s":"ok","n":0,"t":[],"o":[],"h":[],"l":[],"c":[],"v":[]}`} {
		srv := httptest.NewServer(historyCheckHandler(t, body, 200))
		src, _ := NewSACTSource(SACTConfig{RestURL: srv.URL, WSURL: "ws://127.0.0.1:1/x", Timeout: time.Second, PollEvery: 5 * time.Second})
		if _, err := src.History(context.Background(), "X", "15m", 10); err == nil {
			t.Errorf("body=%s: phai loi (handler ra 502), khong tra rong gia", body)
		}
		src.Close()
		srv.Close()
	}
}

func TestSACTHistory_BadResolution(t *testing.T) {
	src, _ := NewSACTSource(SACTConfig{RestURL: "https://x.invalid", WSURL: "wss://x.invalid/y", Timeout: time.Second, PollEvery: 5 * time.Second})
	defer src.Close()
	if _, err := src.History(context.Background(), "X", "90m", 10); err == nil {
		t.Error("resolution la phai loi truoc khi goi mang")
	}
}

func TestMockHistory_Deterministic(t *testing.T) {
	m := NewMockSource(MockConfig{})
	defer m.Close()
	ctx := context.Background()
	a, err := m.History(ctx, "SI5COF27", "15m", 50)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := m.History(ctx, "SI5COF27", "15m", 50)
	if len(a) != 50 || len(b) != 50 {
		t.Fatalf("len=%d/%d, muon 50", len(a), len(b))
	}
	for i := range a {
		// decimal.Decimal chứa big.Int pointer — so sánh == struct luôn
		// sai; so từng trường bằng Equal.
		if a[i].Time != b[i].Time ||
			!a[i].Open.Equal(b[i].Open) || !a[i].High.Equal(b[i].High) ||
			!a[i].Low.Equal(b[i].Low) || !a[i].Close.Equal(b[i].Close) ||
			!a[i].Volume.Equal(b[i].Volume) {
			t.Fatalf("nen %d khac nhau giua 2 lan goi — mat deterministic", i)
		}
		if i > 0 && a[i].Time <= a[i-1].Time {
			t.Fatalf("time khong tang dan tai %d", i)
		}
		if a[i].High.LessThan(a[i].Low) || a[i].High.LessThan(a[i].Open) || a[i].High.LessThan(a[i].Close) ||
			a[i].Low.GreaterThan(a[i].Open) || a[i].Low.GreaterThan(a[i].Close) {
			t.Fatalf("nen %d vo ly: %+v", i, a[i])
		}
		if !a[i].Volume.IsPositive() {
			t.Fatalf("nen %d volume phai duong", i)
		}
	}
	// Resolution khac → day khac (grid khac nhau).
	c, _ := m.History(ctx, "SI5COF27", "1h", 50)
	if a[49].Time == c[49].Time && a[49].Close.Equal(c[49].Close) {
		t.Error("resolution khac nhau phai cho day khac nhau")
	}
}

func TestMockHistory_MissAndBadResolution(t *testing.T) {
	m := NewMockSource(MockConfig{})
	defer m.Close()
	ctx := context.Background()
	if _, err := m.History(ctx, "NOPE26", "15m", 10); err != persistence.ErrQuoteNotFound {
		t.Errorf("ma la phai sentinel, duoc %v", err)
	}
	if _, err := m.History(ctx, "SI5COF27", "90m", 10); err == nil {
		t.Error("resolution la phai loi")
	}
}

func TestSortDedupeCandles(t *testing.T) {
	in := []Candle{{Time: 3}, {Time: 1}, {Time: 2}, {Time: 2}}
	got := sortDedupeCandles(in)
	if len(got) != 3 || got[0].Time != 1 || got[1].Time != 2 || got[2].Time != 3 {
		t.Errorf("got=%v", got)
	}
	if len(sortDedupeCandles(nil)) != 0 {
		t.Error("nil phai ve nil/rong")
	}
}
