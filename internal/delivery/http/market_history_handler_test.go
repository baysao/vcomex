package http

// Test của 07-24 cho market_history_handler: envelope §1.3 + Bearer + 400/404/
// 502 + DTO nến. Fake provider scripted, không mạng.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/infrastructure/marketdata"
	"fcom-trading-platform/internal/infrastructure/persistence"
	"fcom-trading-platform/internal/infrastructure/security"
)

// fakeHistoryProvider scripted cho test handler.
type fakeHistoryProvider struct {
	candles []marketdata.Candle
	err     error
	gotTo   int64
}

func (f *fakeHistoryProvider) History(_ context.Context, _, _ string, _ int) ([]marketdata.Candle, error) {
	return f.candles, f.err
}

func (f *fakeHistoryProvider) HistoryPage(_ context.Context, _, _ string, to int64, _ int) ([]marketdata.Candle, error) {
	f.gotTo = to
	return f.candles, f.err
}

func candleOf(t int64, o, h, l, c, v string) marketdata.Candle {
	return marketdata.Candle{
		Time:   t,
		Open:   decimal.RequireFromString(o),
		High:   decimal.RequireFromString(h),
		Low:    decimal.RequireFromString(l),
		Close:  decimal.RequireFromString(c),
		Volume: decimal.RequireFromString(v),
	}
}

func newHistoryTestRig(t *testing.T, provider *fakeHistoryProvider) (*http.ServeMux, string) {
	t.Helper()
	issuer, err := security.NewTokenIssuer("history-test-secret-du-manh-01")
	if err != nil {
		t.Fatalf("NewTokenIssuer error: %v", err)
	}
	h := NewMarketHistoryHandler(provider, issuer)
	mux := http.NewServeMux()
	h.Register(mux)
	token, _, err := issuer.Issue("U-TEST-1001", InvestorRoleClaim, time.Hour)
	if err != nil {
		t.Fatalf("Issue error: %v", err)
	}
	return mux, token
}

func doHistoryGet(t *testing.T, mux *http.ServeMux, path, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("GET", path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	return rr
}

const historyBase = "/api/v1/trading/market/history?symbol=SI5COF27&resolution=15m"

func TestHistoryHandler_NoToken401(t *testing.T) {
	mux, _ := newHistoryTestRig(t, &fakeHistoryProvider{})
	rr := doHistoryGet(t, mux, historyBase, "")
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("khong token = %d, want 401", rr.Code)
	}
}

func TestHistoryHandler_BadRequests400(t *testing.T) {
	mux, token := newHistoryTestRig(t, &fakeHistoryProvider{})
	for path, want := range map[string]string{
		"/api/v1/trading/market/history?resolution=15m":                    "thieu symbol",
		"/api/v1/trading/market/history?symbol=X&resolution=90m":           "resolution la",
		"/api/v1/trading/market/history?symbol=X&resolution=15m&limit=abc": "limit sai",
		"/api/v1/trading/market/history?symbol=X&resolution=15m&to=abc":    "to sai",
		"/api/v1/trading/market/history?symbol=X&resolution=15m&to=-5":     "to am",
	} {
		rr := doHistoryGet(t, mux, path, token)
		if rr.Code != http.StatusBadRequest {
			t.Errorf("%s: = %d, want 400 (%s)", path, rr.Code, want)
		}
		if !strings.Contains(rr.Body.String(), "ERR_MARKET_003") {
			t.Errorf("%s: thieu ERR_MARKET_003: %s", path, rr.Body.String())
		}
	}
}

func TestHistoryHandler_OKEnvelopeAndDTO(t *testing.T) {
	mux, token := newHistoryTestRig(t, &fakeHistoryProvider{candles: []marketdata.Candle{
		candleOf(1784690220, "60.17", "60.17", "60.17", "60.17", "1"),
		candleOf(1784690400, "60.20", "60.24", "60.20", "60.205", "3"),
	}})
	rr := doHistoryGet(t, mux, historyBase, token)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	var env struct {
		Code string `json:"code"`
		Data []struct {
			Time   int64  `json:"time"`
			Open   string `json:"open"`
			High   string `json:"high"`
			Low    string `json:"low"`
			Close  string `json:"close"`
			Volume string `json:"volume"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if env.Code != "SUCCESS" {
		t.Errorf("code=%q, muon SUCCESS", env.Code)
	}
	if len(env.Data) != 2 || env.Data[0].Time != 1784690220 {
		t.Fatalf("data=%+v", env.Data)
	}
	// Gia la string (so JSON tho thi sai quy uoc).
	if env.Data[1].Close != "60.205" || env.Data[1].Volume != "3" {
		t.Errorf("DTO sai: %+v", env.Data[1])
	}
	if strings.Contains(rr.Body.String(), `"close":60.205`) {
		t.Error("close ra so JSON tho — phai la string decimal")
	}
}

func TestHistoryHandler_Miss404AndUpstream502(t *testing.T) {
	mux404, token404 := newHistoryTestRig(t, &fakeHistoryProvider{err: persistence.ErrQuoteNotFound})
	rr := doHistoryGet(t, mux404, historyBase, token404)
	if rr.Code != http.StatusNotFound {
		t.Errorf("miss = %d, want 404", rr.Code)
	}
	mux502, token502 := newHistoryTestRig(t, &fakeHistoryProvider{err: errors.New("sact history: boom")})
	rr = doHistoryGet(t, mux502, historyBase, token502)
	if rr.Code != http.StatusBadGateway {
		t.Errorf("upstream hong = %d, want 502", rr.Code)
	}
	if !strings.Contains(rr.Body.String(), "ERR_MARKET_004") {
		t.Errorf("thieu ERR_MARKET_004: %s", rr.Body.String())
	}
}

func TestHistoryHandler_ToCursorPassthrough(t *testing.T) {
	fp := &fakeHistoryProvider{}
	mux, token := newHistoryTestRig(t, fp)
	rr := doHistoryGet(t, mux, historyBase+"&to=1789948799", token)
	if rr.Code != http.StatusOK {
		t.Fatalf("to hop le = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	if fp.gotTo != 1789948799 {
		t.Errorf("provider nhan to=%d, muon 1789948799", fp.gotTo)
	}
	fp2 := &fakeHistoryProvider{}
	mux2, token2 := newHistoryTestRig(t, fp2)
	rr = doHistoryGet(t, mux2, historyBase, token2)
	if rr.Code != http.StatusOK {
		t.Fatalf("thieu to = %d, want 200", rr.Code)
	}
	if fp2.gotTo != 0 {
		t.Errorf("thieu to phai truyen 0 (now), duoc %d", fp2.gotTo)
	}
}
