package http

// Test của 07-27 cho market_depth_handler: envelope §1.3 + Bearer + 400/404/
// 502 + DTO decimal-string + clamp levels. Fake provider scripted, không mạng.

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

// fakeDepthProvider scripted cho test handler.
type fakeDepthProvider struct {
	book   marketdata.DepthBook
	err    error
	gotLvl int // levels provider nhận được (chốt clamp ở edge)
}

func (f *fakeDepthProvider) Depth(_ context.Context, _ string, levels int) (marketdata.DepthBook, error) {
	f.gotLvl = levels
	return f.book, f.err
}

func newDepthTestRig(t *testing.T, provider *fakeDepthProvider) (*http.ServeMux, string) {
	t.Helper()
	issuer, err := security.NewTokenIssuer("depth-test-secret-du-manh-01")
	if err != nil {
		t.Fatalf("NewTokenIssuer error: %v", err)
	}
	h := NewMarketDepthHandler(provider, issuer)
	mux := http.NewServeMux()
	h.Register(mux)
	token, _, err := issuer.Issue("U-TEST-1001", InvestorRoleClaim, time.Hour)
	if err != nil {
		t.Fatalf("Issue error: %v", err)
	}
	return mux, token
}

func doDepthGet(t *testing.T, mux *http.ServeMux, path, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("GET", path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	return rr
}

const depthBase = "/api/v1/trading/market/depth?symbol=SI5COF27"

func TestDepthHandler_NoToken401(t *testing.T) {
	mux, _ := newDepthTestRig(t, &fakeDepthProvider{})
	rr := doDepthGet(t, mux, depthBase, "")
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("khong token = %d, want 401", rr.Code)
	}
}

func TestDepthHandler_BadRequests400(t *testing.T) {
	mux, token := newDepthTestRig(t, &fakeDepthProvider{})
	for _, path := range []string{
		"/api/v1/trading/market/depth",
		"/api/v1/trading/market/depth?symbol=X&levels=abc",
	} {
		rr := doDepthGet(t, mux, path, token)
		if rr.Code != http.StatusBadRequest {
			t.Errorf("%s: = %d, want 400", path, rr.Code)
		}
		if !strings.Contains(rr.Body.String(), "ERR_MARKET_005") {
			t.Errorf("%s: thieu ERR_MARKET_005: %s", path, rr.Body.String())
		}
	}
}

func TestDepthHandler_OKEnvelopeDTOAndSpreadMid(t *testing.T) {
	provider := &fakeDepthProvider{book: marketdata.DepthBook{
		Symbol: "SI5COF27",
		Bids: []marketdata.DepthLevel{
			{Price: decimal.RequireFromString("59.4"), Size: decimal.RequireFromString("11")},
			{Price: decimal.RequireFromString("59.3"), Size: decimal.RequireFromString("7")},
		},
		Asks: []marketdata.DepthLevel{
			{Price: decimal.RequireFromString("59.5"), Size: decimal.RequireFromString("9")},
		},
		At: time.Now(),
	}}
	mux, token := newDepthTestRig(t, provider)
	rr := doDepthGet(t, mux, depthBase+"&levels=2", token)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	var env struct {
		Code string `json:"code"`
		Data struct {
			Symbol string `json:"symbol"`
			Bids   []struct {
				Price string `json:"price"`
				Size  string `json:"size"`
			} `json:"bids"`
			Asks []struct {
				Price string `json:"price"`
				Size  string `json:"size"`
			} `json:"asks"`
			Spread string `json:"spread"`
			Mid    string `json:"mid"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if env.Code != "SUCCESS" {
		t.Errorf("code=%q, muon SUCCESS", env.Code)
	}
	if env.Data.Symbol != "SI5COF27" || len(env.Data.Bids) != 2 || len(env.Data.Asks) != 1 {
		t.Fatalf("data sai: %+v", env.Data)
	}
	// Giá/size là chuỗi decimal, KHÔNG phải số JSON thô.
	if env.Data.Bids[0].Price != "59.4" || env.Data.Bids[0].Size != "11" {
		t.Errorf("DTO bids[0] sai: %+v", env.Data.Bids[0])
	}
	if strings.Contains(rr.Body.String(), `"price":59.4`) {
		t.Error("price ra số JSON thô — phải là string decimal")
	}
	// Spread = ask1-bid1 = 0.1; mid = (59.4+59.5)/2 = 59.45.
	if env.Data.Spread != "0.1" || env.Data.Mid != "59.45" {
		t.Errorf("spread=%q mid=%q, muon 0.1 / 59.45", env.Data.Spread, env.Data.Mid)
	}
	// levels query được đẩy xuống provider (clamp do provider NormalizeLevels).
	if provider.gotLvl != 2 {
		t.Errorf("provider nhan levels=%d, muon 2", provider.gotLvl)
	}
}

func TestDepthHandler_Miss404AndUpstream502(t *testing.T) {
	mux404, token404 := newDepthTestRig(t, &fakeDepthProvider{err: marketdata.ErrNoDepthData})
	rr := doDepthGet(t, mux404, depthBase, token404)
	if rr.Code != http.StatusNotFound {
		t.Errorf("chua co WS data = %d, want 404", rr.Code)
	}
	if !strings.Contains(rr.Body.String(), "ERR_MARKET_002") {
		t.Errorf("thieu ERR_MARKET_002: %s", rr.Body.String())
	}
	muxNF, tokenNF := newDepthTestRig(t, &fakeDepthProvider{err: persistence.ErrQuoteNotFound})
	rr = doDepthGet(t, muxNF, depthBase, tokenNF)
	if rr.Code != http.StatusNotFound {
		t.Errorf("mã lạ = %d, want 404", rr.Code)
	}
	mux502, token502 := newDepthTestRig(t, &fakeDepthProvider{err: errors.New("sact depth: boom")})
	rr = doDepthGet(t, mux502, depthBase, token502)
	if rr.Code != http.StatusBadGateway {
		t.Errorf("upstream hong = %d, want 502", rr.Code)
	}
	if !strings.Contains(rr.Body.String(), "ERR_MARKET_004") {
		t.Errorf("thieu ERR_MARKET_004: %s", rr.Body.String())
	}
}
