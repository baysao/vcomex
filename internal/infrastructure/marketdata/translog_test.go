package marketdata

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNormalizeTranslogLimit(t *testing.T) {
	cases := []struct{ in, want int }{
		{0, 30}, {-5, 30}, {1, 1}, {30, 30}, {50, 50}, {51, 50}, {1000, 50},
	}
	for _, c := range cases {
		if got := NormalizeTranslogLimit(c.in); got != c.want {
			t.Errorf("NormalizeTranslogLimit(%d) = %d, muốn %d", c.in, got, c.want)
		}
	}
}

func TestDecodeTranslogRow_SideTheoDauChange(t *testing.T) {
	mk := func(px, chg string) sactTranslogRow {
		return sactTranslogRow{
			Px:     json.Number(px),
			Change: json.Number(chg),
			Size:   json.Number("2"),
		}
	}
	up, ok := decodeTranslogRow(mk("61.385", "0.785"))
	if !ok || up.Side != "up" {
		t.Errorf("change dương phải side=up, được %+v ok=%v", up, ok)
	}
	down, ok := decodeTranslogRow(mk("61.13", "-0.53"))
	if !ok || down.Side != "down" {
		t.Errorf("change âm phải side=down, được %+v ok=%v", down, ok)
	}
	flat, ok := decodeTranslogRow(mk("61.13", "0"))
	if !ok || flat.Side != "flat" {
		t.Errorf("change 0 phải side=flat, được %+v ok=%v", flat, ok)
	}
	if _, ok := decodeTranslogRow(mk("0", "0.5")); ok {
		t.Error("giá 0 phải bỏ row (ok=false), không bịa tick")
	}
	if _, ok := decodeTranslogRow(mk("", "0.5")); ok {
		t.Error("giá rỗng phải bỏ row (ok=false)")
	}
}

func TestSACTSourceTranslog_NewestFirst(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/datafeed/translog" {
			t.Errorf("path sai: %s", r.URL.Path)
		}
		if got := r.URL.Query().Get("code"); got != "SI5COF27" {
			t.Errorf("code sai: %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[
			{"unixTime": 1000, "entryPx": "61.13", "entrySize": "1", "entryChangeValue": "0.53"},
			{"unixTime": 2000, "entryPx": 61.385, "entrySize": 2, "entryChangeValue": 0.785},
			{"unixTime": 1500, "entryPx": "61.20", "entrySize": "3", "entryChangeValue": "0"},
			{"unixTime": 2500, "entryPx": "0", "entrySize": "9", "entryChangeValue": "1"},
			{"unixTime": 1791511507568, "entryPx": "60.56", "entrySize": "1", "entryChangeValue": "0.865"}
		]`))
	}))
	defer srv.Close()

	src, err := NewSACTSource(SACTConfig{RestURL: srv.URL, WSURL: "ws://127.0.0.1/x", Timeout: time.Second, PollEvery: 5 * time.Second})
	if err != nil {
		t.Fatalf("NewSACTSource: %v", err)
	}
	ticks, err := src.Translog(context.Background(), "SI5COF27", 10)
	if err != nil {
		t.Fatalf("Translog: %v", err)
	}
	// Row giá 0 bị bỏ → còn 4, newest-first theo unixTime (ms đã /1000).
	if len(ticks) != 4 {
		t.Fatalf("muốn 4 ticks (bỏ giá 0), được %d", len(ticks))
	}
	if ticks[0].Time != 1791511507 || ticks[1].Time != 2000 || ticks[2].Time != 1500 || ticks[3].Time != 1000 {
		t.Errorf("chưa newest-first (ms phải /1000): %+v", ticks)
	}
	if ticks[0].Side != "up" || ticks[1].Side != "up" || ticks[2].Side != "flat" || ticks[3].Side != "up" {
		t.Errorf("side sai: %+v", ticks)
	}
	if ticks[1].Price.String() != "61.385" {
		t.Errorf("giá số JSON phải decode đúng (không qua float): %s", ticks[1].Price)
	}
}

func TestSACTSourceTranslog_RongThiLoi(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	}))
	defer srv.Close()

	src, err := NewSACTSource(SACTConfig{RestURL: srv.URL, WSURL: "ws://127.0.0.1/x", Timeout: time.Second, PollEvery: 5 * time.Second})
	if err != nil {
		t.Fatalf("NewSACTSource: %v", err)
	}
	if _, err := src.Translog(context.Background(), "MAXA", 10); err == nil {
		t.Error("upstream rỗng phải lỗi (để handler ra 404), không trả rỗng giả")
	}
	if _, err := src.Translog(context.Background(), "  ", 10); err == nil {
		t.Error("thiếu code phải lỗi")
	}
}

// TestSACTSourceTranslog_Upstream500 — hồi quy lỗi user paste 2026-10-10:
// SACT trả HTTP 500 + object lỗi, code cũ decode thẳng vào mảng ⇒
// "cannot unmarshal object into Go value of type []marketdata.sactTranslogRow".
// Nay phải lỗi upstream giữ message gốc, không phải lỗi unmarshal.
func TestSACTSourceTranslog_Upstream500(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"s":"error","ec":500,"em":" nội bộ SACT "}`))
	}))
	defer srv.Close()

	src, err := NewSACTSource(SACTConfig{RestURL: srv.URL, WSURL: "ws://127.0.0.1/x", Timeout: time.Second, PollEvery: 5 * time.Second})
	if err != nil {
		t.Fatalf("NewSACTSource: %v", err)
	}
	_, err = src.Translog(context.Background(), "SI5COF27", 30)
	if err == nil {
		t.Fatalf("upstream 500 phải lỗi")
	}
	msg := err.Error()
	if strings.Contains(msg, "unmarshal") {
		t.Errorf("lỗi che nguyên nhân (unmarshal): %v", err)
	}
	if !strings.Contains(msg, "nội bộ SACT") {
		t.Errorf("mất message gốc SACT: %v", err)
	}
}
