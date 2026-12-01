package http

// Test của 07-13 cho market_handler: envelope §1.3 + kiểm Bearer + 404 mã thiếu.
// Fixture KHÔNG qua adapter (ghi thẳng struct, theo bài học 09-27).

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/persistence"
	"fcom-trading-platform/internal/infrastructure/security"
)

// fakeMarketQuoteStore là port giá trong bộ nhớ cho test.
type fakeMarketQuoteStore struct {
	quotes map[string]port.Quote
}

func (f *fakeMarketQuoteStore) Quote(_ context.Context, code string) (port.Quote, error) {
	q, ok := f.quotes[code]
	if !ok {
		return port.Quote{}, persistence.ErrQuoteNotFound
	}
	return q, nil
}

func (f *fakeMarketQuoteStore) ListQuotes(_ context.Context) ([]port.Quote, error) {
	out := make([]port.Quote, 0, len(f.quotes))
	for _, q := range f.quotes {
		out = append(out, q)
	}
	return out, nil
}

func newMarketTestRig(t *testing.T) (*http.ServeMux, string) {
	t.Helper()
	store := &fakeMarketQuoteStore{quotes: map[string]port.Quote{
		"ZLEK26": {
			ContractCode:    "ZLEK26",
			LastPrice:       decimal.RequireFromString("1040.5000"),
			BidPrice:        decimal.RequireFromString("1040.4000"),
			AskPrice:        decimal.RequireFromString("1040.6000"),
			Volume:          decimal.RequireFromString("12.0000"),
			CeilingPrice:    decimal.RequireFromString("1450.0000"),
			FloorPrice:      decimal.RequireFromString("650.0000"),
			ReferencePrice:  decimal.RequireFromString("1040.5000"),
			SettlementPrice: decimal.RequireFromString("1040.5000"),
		},
	}}
	issuer, err := security.NewTokenIssuer("market-test-secret-du-manh-01")
	if err != nil {
		t.Fatalf("NewTokenIssuer error: %v", err)
	}
	h := NewMarketHandler(store, issuer)
	mux := http.NewServeMux()
	h.Register(mux)

	token, _, err := issuer.Issue("U-TEST-1001", InvestorRoleClaim, time.Hour)
	if err != nil {
		t.Fatalf("Issue error: %v", err)
	}
	return mux, token
}

func doMarketGet(t *testing.T, mux *http.ServeMux, path, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("GET", path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	return rr
}

func TestMarketHandler_NoToken401(t *testing.T) {
	mux, _ := newMarketTestRig(t)
	for _, path := range []string{
		"/api/v1/trading/market/quotes",
		"/api/v1/trading/market/quotes/ZLEK26",
	} {
		rr := doMarketGet(t, mux, path, "")
		if rr.Code != http.StatusUnauthorized {
			t.Fatalf("GET %s không token = %d, want 401; body=%s", path, rr.Code, rr.Body.String())
		}
	}
}

func TestMarketHandler_BadToken401(t *testing.T) {
	mux, _ := newMarketTestRig(t)
	rr := doMarketGet(t, mux, "/api/v1/trading/market/quotes", "token-gia-mao")
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("token giả = %d, want 401; body=%s", rr.Code, rr.Body.String())
	}
}

func TestMarketHandler_GetQuoteEnvelopeAndValues(t *testing.T) {
	mux, token := newMarketTestRig(t)
	rr := doMarketGet(t, mux, "/api/v1/trading/market/quotes/ZLEK26", token)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}

	var raw map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &raw); err != nil {
		t.Fatalf("decode raw: %v", err)
	}
	// Envelope §1.3 cho response không phân trang: không có `meta`
	// (bài học 07-14 §4.4 — bắt `meta` là đỏ oan).
	for _, k := range []string{"code", "message", "data", "timestamp", "trace_id"} {
		if _, ok := raw[k]; !ok {
			t.Errorf("envelope thiếu khoá %q", k)
		}
	}

	var env struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode: %v", err)
	}
	// Giá là chuỗi decimal, đúng cột chuẩn D1.
	if env.Data["reference_price"] != "1040.5" {
		t.Fatalf("reference_price = %v, want 1040.5", env.Data["reference_price"])
	}
	if env.Data["ceiling_price"] != "1450" {
		t.Fatalf("ceiling_price = %v, want 1450", env.Data["ceiling_price"])
	}
	if env.Data["last_price"] != "1040.5" {
		t.Fatalf("last_price = %v, want 1040.5", env.Data["last_price"])
	}
}

func TestMarketHandler_UnknownCode404(t *testing.T) {
	mux, token := newMarketTestRig(t)
	rr := doMarketGet(t, mux, "/api/v1/trading/market/quotes/KHONG-CO", token)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("mã thiếu = %d, want 404 (không được trả giá 0); body=%s", rr.Code, rr.Body.String())
	}
	var e struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &e); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if e.Code != ErrCodeMarketNotFound {
		t.Fatalf("code = %q, want %q", e.Code, ErrCodeMarketNotFound)
	}
}

func TestMarketHandler_ListQuotesShape(t *testing.T) {
	mux, token := newMarketTestRig(t)
	rr := doMarketGet(t, mux, "/api/v1/trading/market/quotes", token)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	var env struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(env.Data) != 1 || env.Data[0]["contract_code"] != "ZLEK26" {
		t.Fatalf("list = %v, want đúng 1 dòng ZLEK26", env.Data)
	}
}

func TestMarketHandler_EmptyListIsArrayNotNull(t *testing.T) {
	issuer, err := security.NewTokenIssuer("market-test-secret-du-manh-01")
	if err != nil {
		t.Fatalf("NewTokenIssuer error: %v", err)
	}
	h := NewMarketHandler(&fakeMarketQuoteStore{quotes: map[string]port.Quote{}}, issuer)
	mux := http.NewServeMux()
	h.Register(mux)
	token, _, err := issuer.Issue("U-TEST-1001", InvestorRoleClaim, time.Hour)
	if err != nil {
		t.Fatalf("Issue error: %v", err)
	}

	rr := doMarketGet(t, mux, "/api/v1/trading/market/quotes", token)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	// Rỗng phải là `[]`, không phải null — client `.map` không vỡ.
	var env struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if env.Data == nil {
		t.Fatal("list rỗng phải là [], không phải null")
	}
}
