package http

// Test của 07-28 cho market_translog_handler: envelope §1.3 + Bearer +
// 400/404/502 + DTO decimal-string + side + clamp limit. Fake provider
// scripted, không mạng.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/infrastructure/marketdata"
	"fcom-trading-platform/internal/infrastructure/security"
)

// fakeTranslogProvider scripted cho test handler.
type fakeTranslogProvider struct {
	ticks  []marketdata.TradeTick
	err    error
	gotLim int // limit provider nhận được (chốt clamp ở edge)
}

func (f *fakeTranslogProvider) Translog(_ context.Context, _ string, limit int) ([]marketdata.TradeTick, error) {
	f.gotLim = limit
	return f.ticks, f.err
}

func newTranslogTestRig(t *testing.T, provider *fakeTranslogProvider) (*http.ServeMux, string) {
	t.Helper()
	issuer, err := security.NewTokenIssuer("translog-test-secret-du-manh-01")
	if err != nil {
		t.Fatalf("NewTokenIssuer error: %v", err)
	}
	h := NewMarketTranslogHandler(provider, issuer)
	mux := http.NewServeMux()
	h.Register(mux)
	token, _, err := issuer.Issue("U-TEST-1001", InvestorRoleClaim, time.Hour)
	if err != nil {
		t.Fatalf("Issue error: %v", err)
	}
	return mux, token
}

func doTranslogGet(t *testing.T, mux *http.ServeMux, path, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("GET", path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	return rr
}

const translogBase = "/api/v1/trading/market/translog?code=SI5COF27"

func TestTranslogHandler_NoToken401(t *testing.T) {
	mux, _ := newTranslogTestRig(t, &fakeTranslogProvider{})
	rr := doTranslogGet(t, mux, translogBase, "")
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("khong token = %d, want 401", rr.Code)
	}
}

func TestTranslogHandler_BadRequests400(t *testing.T) {
	mux, token := newTranslogTestRig(t, &fakeTranslogProvider{})
	for _, path := range []string{
		"/api/v1/trading/market/translog",
		"/api/v1/trading/market/translog?code=X&limit=abc",
	} {
		rr := doTranslogGet(t, mux, path, token)
		if rr.Code != http.StatusBadRequest {
			t.Errorf("%s: = %d, want 400", path, rr.Code)
		}
		if !strings.Contains(rr.Body.String(), "ERR_MARKET_006") {
			t.Errorf("%s: thieu ERR_MARKET_006: %s", path, rr.Body.String())
		}
	}
}

func TestTranslogHandler_OKEnvelopeDTOAndSide(t *testing.T) {
	provider := &fakeTranslogProvider{ticks: []marketdata.TradeTick{
		{Time: 2000, Price: decimal.RequireFromString("61.385"), Change: decimal.RequireFromString("0.785"), Size: decimal.RequireFromString("2"), Side: "up"},
		{Time: 1000, Price: decimal.RequireFromString("61.13"), Change: decimal.RequireFromString("-0.53"), Size: decimal.RequireFromString("1"), Side: "down"},
	}}
	mux, token := newTranslogTestRig(t, provider)
	rr := doTranslogGet(t, mux, translogBase+"&limit=30", token)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	var env struct {
		Code string `json:"code"`
		Data []struct {
			Time   int64  `json:"time"`
			Price  string `json:"price"`
			Change string `json:"change"`
			Size   string `json:"size"`
			Side   string `json:"side"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if env.Code != "SUCCESS" {
		t.Errorf("code=%q, muon SUCCESS", env.Code)
	}
	if len(env.Data) != 2 {
		t.Fatalf("muon 2 ticks, được %d", len(env.Data))
	}
	// Giá/change/size là chuỗi decimal, KHÔNG phải số JSON thô.
	if env.Data[0].Price != "61.385" || env.Data[0].Change != "0.785" || env.Data[0].Size != "2" || env.Data[0].Side != "up" {
		t.Errorf("tick[0] sai: %+v", env.Data[0])
	}
	if env.Data[1].Side != "down" {
		t.Errorf("tick[1] side sai: %+v", env.Data[1])
	}
	if strings.Contains(rr.Body.String(), `"price":61.385`) {
		t.Error("price ra số JSON thô — phải là string decimal")
	}
	if provider.gotLim != 30 {
		t.Errorf("provider nhan limit=%d, muon 30", provider.gotLim)
	}
}

func TestTranslogHandler_Miss404AndUpstream502(t *testing.T) {
	// Sentinel bọc %w vẫn phải ra 404 (handler dùng errors.Is).
	wrapped := fmt.Errorf("sact translog: %w", marketdata.ErrNoTranslogData)
	mux404, token404 := newTranslogTestRig(t, &fakeTranslogProvider{err: wrapped})
	rr := doTranslogGet(t, mux404, translogBase, token404)
	if rr.Code != http.StatusNotFound {
		t.Errorf("mã lạ/upstream rỗng = %d, want 404", rr.Code)
	}
	if !strings.Contains(rr.Body.String(), "ERR_MARKET_002") {
		t.Errorf("thieu ERR_MARKET_002: %s", rr.Body.String())
	}
	mux502, token502 := newTranslogTestRig(t, &fakeTranslogProvider{err: errors.New("sact translog: boom")})
	rr = doTranslogGet(t, mux502, translogBase, token502)
	if rr.Code != http.StatusBadGateway {
		t.Errorf("upstream hong = %d, want 502", rr.Code)
	}
	if !strings.Contains(rr.Body.String(), "ERR_MARKET_004") {
		t.Errorf("thieu ERR_MARKET_004: %s", rr.Body.String())
	}
}
