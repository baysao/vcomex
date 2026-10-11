package http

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

	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/security"
)

// fakeSACTOrderPort là adapter giả: ghi lại có được gọi không, trả canned.
type fakeSACTOrderPort struct {
	called   bool
	lastReq  port.PlaceOrderRequest
	lastAcct string
	resp     *port.PlaceOrderResponse
	err      error
}

func (f *fakeSACTOrderPort) PlaceOrder(_ context.Context, _, accountID string, req port.PlaceOrderRequest) (*port.PlaceOrderResponse, error) {
	f.called = true
	f.lastReq = req
	f.lastAcct = accountID
	if f.err != nil {
		return nil, f.err
	}
	return f.resp, nil
}

func (f *fakeSACTOrderPort) CancelOrder(context.Context, string, string, string, string, string, string) error {
	return nil
}

// fakeSACTAuthForOrder giả auth: refresh + balance theo kịch bản.
type fakeSACTAuthForOrder struct {
	refreshed  bool
	newTokens  *port.SACTTokens
	refreshErr error
	power      decimal.Decimal
	powerOK    bool
}

func (f *fakeSACTAuthForOrder) Login(context.Context, string, string) (*port.SACTTokens, *port.SACTUserInfo, error) {
	return nil, nil, errors.New("không dùng ở handler này")
}

func (f *fakeSACTAuthForOrder) Refresh(_ context.Context, _, _ string) (*port.SACTTokens, error) {
	f.refreshed = true
	if f.refreshErr != nil {
		return nil, f.refreshErr
	}
	return f.newTokens, nil
}

func (f *fakeSACTAuthForOrder) TradeAccountID(_ context.Context, _, _ string) string { return "" }

func (f *fakeSACTAuthForOrder) AssetBalance(_ context.Context, _, _, _ string) (decimal.Decimal, bool) {
	return f.power, f.powerOK
}

// fakeCredStore giả persist token SACT.
type fakeCredStore struct {
	creds     *port.SACTCredentials
	getErr    error
	saved     bool
	savedUser int64
}

func (f *fakeCredStore) GetSACTCredentialsByUserID(_ context.Context, _ int64) (*port.SACTCredentials, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	return f.creds, nil
}

func (f *fakeCredStore) SaveSACTTokens(_ context.Context, userID int64, _, _ string, _ time.Time) error {
	f.saved = true
	f.savedUser = userID
	return nil
}

func newSACTOrderTestHandler(t *testing.T, own port.InvestorOwnershipPort, auth port.SACTAuthPort, ord port.SACTOrderPort, store SACTOrderCredentialStore) (*SACTOrderHandler, string) {
	t.Helper()
	issuer, err := security.NewTokenIssuer("sact-order-test-secret-02")
	if err != nil {
		t.Fatalf("NewTokenIssuer: %v", err)
	}
	h := NewSACTOrderHandler(ord, own, auth, issuer, store)
	tokenA := issueToken(t, issuer, "9", InvestorRoleClaim)
	return h, tokenA
}

func doSACTOrderReq(h *SACTOrderHandler, token, body string) *httptest.ResponseRecorder {
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest("POST", "/api/v1/trading/sact/orders", nil)
	} else {
		r = httptest.NewRequest("POST", "/api/v1/trading/sact/orders", strings.NewReader(body))
	}
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.PlaceOrder(rec, r)
	return rec
}

func validSACTCreds() *port.SACTCredentials {
	return &port.SACTCredentials{
		Username:     "045C9975791",
		AccessToken:  "tok-live",
		RefreshToken: "ref-live",
		ExpiresAt:    time.Now().Add(2 * time.Hour),
		AccountID:    "ACC-1",
	}
}

func baseOwn() *fakeOwnership {
	return &fakeOwnership{recs: map[string]*port.InvestorOwnershipRecord{
		"045C100001-1": {UserID: 9, CustomerID: "CUST-A", IsCallTrading: false},
	}}
}

func baseAuth() *fakeSACTAuthForOrder {
	return &fakeSACTAuthForOrder{power: decimal.NewFromInt(100000000), powerOK: true}
}

func baseOrderPort() *fakeSACTOrderPort {
	return &fakeSACTOrderPort{resp: &port.PlaceOrderResponse{
		OrderId: "SACT-1", Status: "PENDING", Side: "BUY", Quantity: 1, Price: "72500",
	}}
}

const validLimitBody = `{"sub_account_no":"045C100001-1","symbol":"ZLEK25","side":"BUY","type":"LIMIT","qty":1,"limit_price":"72500","time_in_force":"DAY"}`

// AC-1: LIMIT BUY đủ sức mua → 200 + order_id, adapter nhận đúng tham số.
func TestSACTOrderHandler_AC1_LimitBuy(t *testing.T) {
	ord := baseOrderPort()
	h, tokenA := newSACTOrderTestHandler(t, baseOwn(), baseAuth(), ord, &fakeCredStore{creds: validSACTCreds()})
	rec := doSACTOrderReq(h, tokenA, validLimitBody)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, cần 200 (%s)", rec.Code, rec.Body.String())
	}
	var env struct {
		Data sactOrderResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("response không phải JSON: %v", err)
	}
	if env.Data.OrderId != "SACT-1" {
		t.Errorf("order_id = %q, cần SACT-1", env.Data.OrderId)
	}
	if !ord.called || ord.lastAcct != "ACC-1" || ord.lastReq.Instrument != "ZLEK25" ||
		ord.lastReq.Side != "BUY" || ord.lastReq.Type != "LIMIT" || ord.lastReq.TimeType != "T" ||
		ord.lastReq.Username != "045C9975791" {
		t.Errorf("adapter không nhận đúng tham số: %+v acct=%q", ord.lastReq, ord.lastAcct)
	}
	if strings.Contains(rec.Body.String(), "tok-live") {
		t.Errorf("response lộ access_token SACT")
	}
}

// AC-2: MARKET SELL → 200, không cần limit_price.
func TestSACTOrderHandler_AC2_MarketSell(t *testing.T) {
	ord := baseOrderPort()
	ord.resp = &port.PlaceOrderResponse{OrderId: "SACT-2", Status: "FILLED", Side: "SELL", Quantity: 2}
	h, tokenA := newSACTOrderTestHandler(t, baseOwn(), baseAuth(), ord,
		&fakeCredStore{creds: validSACTCreds()})
	rec := doSACTOrderReq(h, tokenA, `{"sub_account_no":"045C100001-1","symbol":"ZLEK25","side":"SELL","type":"MARKET","qty":2}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, cần 200 (%s)", rec.Code, rec.Body.String())
	}
	if !ord.called || ord.lastReq.Type != "MARKET" || !ord.lastReq.LimitPrice.IsZero() {
		t.Errorf("adapter sai: %+v", ord.lastReq)
	}
}

// AC-3: buying power không đủ → 400 ERR_TRADE_009, KHÔNG gọi adapter.
func TestSACTOrderHandler_AC3_BuyingPower(t *testing.T) {
	ord := baseOrderPort()
	auth := baseAuth()
	auth.power = decimal.NewFromInt(1000) // notional 72500 > 1000
	h, tokenA := newSACTOrderTestHandler(t, baseOwn(), auth, ord, &fakeCredStore{creds: validSACTCreds()})
	rec := doSACTOrderReq(h, tokenA, validLimitBody)
	if rec.Code != http.StatusBadRequest || envelopeCode(t, rec) != ErrCodeTradeInsufficientFunds {
		t.Errorf("got (%d,%s), cần (400,%s)", rec.Code, envelopeCode(t, rec), ErrCodeTradeInsufficientFunds)
	}
	if ord.called {
		t.Errorf("adapter bị gọi dù thiếu sức mua")
	}
}

// AC-4: đầu vào sai → 400 validation, KHÔNG gọi adapter.
func TestSACTOrderHandler_AC4_Invalid(t *testing.T) {
	cases := map[string]string{
		"LIMIT thiếu giá":   `{"sub_account_no":"045C100001-1","symbol":"ZLEK25","side":"BUY","type":"LIMIT","qty":1}`,
		"qty bằng 0":        `{"sub_account_no":"045C100001-1","symbol":"ZLEK25","side":"BUY","type":"LIMIT","qty":0,"limit_price":"72500"}`,
		"MARKET kèm giá":    `{"sub_account_no":"045C100001-1","symbol":"ZLEK25","side":"SELL","type":"MARKET","qty":1,"limit_price":"72500"}`,
		"thiếu sub":         `{"symbol":"ZLEK25","side":"BUY","type":"LIMIT","qty":1,"limit_price":"72500"}`,
		"giá không phải số": `{"sub_account_no":"045C100001-1","symbol":"ZLEK25","side":"BUY","type":"LIMIT","qty":1,"limit_price":"abc"}`,
	}
	for name, body := range cases {
		ord := baseOrderPort()
		h, tokenA := newSACTOrderTestHandler(t, baseOwn(), baseAuth(), ord, &fakeCredStore{creds: validSACTCreds()})
		rec := doSACTOrderReq(h, tokenA, body)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, cần 400 (%s)", name, rec.Code, rec.Body.String())
		}
		if code := envelopeCode(t, rec); code != ErrCodeTradeValidation && code != ErrCodeTradeForbidden {
			t.Errorf("%s: code = %q (validation hoặc guard)", name, code)
		}
		if ord.called {
			t.Errorf("%s: adapter bị gọi dù đầu vào sai", name)
		}
	}
}

// AC-5: SACT từ chối nghiệp vụ → 400 ERR_TRADE_010 giữ `em`; gateway 5xx → 502.
func TestSACTOrderHandler_AC5_SACTError(t *testing.T) {
	t.Run("nghiệp vụ", func(t *testing.T) {
		ord := baseOrderPort()
		ord.err = &port.SACTOrderError{EC: 400, EM: "Khối lượng không hợp lệ"}
		h, tokenA := newSACTOrderTestHandler(t, baseOwn(), baseAuth(), ord, &fakeCredStore{creds: validSACTCreds()})
		rec := doSACTOrderReq(h, tokenA, validLimitBody)
		if rec.Code != http.StatusBadRequest || envelopeCode(t, rec) != ErrCodeTradeSACTRejected {
			t.Fatalf("got (%d,%s), cần (400,%s)", rec.Code, envelopeCode(t, rec), ErrCodeTradeSACTRejected)
		}
		if !strings.Contains(rec.Body.String(), "Khối lượng không hợp lệ") {
			t.Errorf("mất message gốc SACT: %s", rec.Body.String())
		}
	})
	t.Run("gateway 5xx", func(t *testing.T) {
		ord := baseOrderPort()
		ord.err = &port.SACTOrderError{EC: 502, EM: "SACT Gateway error (502): bad gateway"}
		h, tokenA := newSACTOrderTestHandler(t, baseOwn(), baseAuth(), ord, &fakeCredStore{creds: validSACTCreds()})
		rec := doSACTOrderReq(h, tokenA, validLimitBody)
		if rec.Code != http.StatusBadGateway {
			t.Errorf("status = %d, cần 502", rec.Code)
		}
	})
	t.Run("rớt mạng", func(t *testing.T) {
		ord := baseOrderPort()
		ord.err = errors.New("connection reset")
		h, tokenA := newSACTOrderTestHandler(t, baseOwn(), baseAuth(), ord, &fakeCredStore{creds: validSACTCreds()})
		rec := doSACTOrderReq(h, tokenA, validLimitBody)
		if rec.Code != http.StatusBadGateway {
			t.Errorf("status = %d, cần 502", rec.Code)
		}
	})
}

// Token hết hạn → refresh + persist rồi đặt lệnh 200; chưa login SACT → 401.
func TestSACTOrderHandler_RefreshVaChuaLogin(t *testing.T) {
	t.Run("hết hạn thì refresh", func(t *testing.T) {
		ord := baseOrderPort()
		auth := baseAuth()
		auth.newTokens = &port.SACTTokens{AccessToken: "tok-moi", RefreshToken: "ref-moi", ExpiresAt: time.Now().Add(time.Hour)}
		creds := validSACTCreds()
		creds.ExpiresAt = time.Now().Add(-time.Minute)
		store := &fakeCredStore{creds: creds}
		h, tokenA := newSACTOrderTestHandler(t, baseOwn(), auth, ord, store)
		rec := doSACTOrderReq(h, tokenA, validLimitBody)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, cần 200 (%s)", rec.Code, rec.Body.String())
		}
		if !auth.refreshed {
			t.Errorf("không gọi Refresh dù token hết hạn")
		}
		if !store.saved || store.savedUser != 9 {
			t.Errorf("không persist token mới (saved=%v user=%d)", store.saved, store.savedUser)
		}
	})
	t.Run("refresh thất bại thì 401", func(t *testing.T) {
		ord := baseOrderPort()
		auth := baseAuth()
		auth.refreshErr = &port.SACTAuthError{EM: "refresh hết hạn"}
		creds := validSACTCreds()
		creds.ExpiresAt = time.Now().Add(-time.Minute)
		h, tokenA := newSACTOrderTestHandler(t, baseOwn(), auth, ord, &fakeCredStore{creds: creds})
		rec := doSACTOrderReq(h, tokenA, validLimitBody)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, cần 401", rec.Code)
		}
		if ord.called {
			t.Errorf("adapter bị gọi dù refresh thất bại")
		}
	})
	t.Run("chưa login SACT thì 401", func(t *testing.T) {
		ord := baseOrderPort()
		h, tokenA := newSACTOrderTestHandler(t, baseOwn(), baseAuth(), ord,
			&fakeCredStore{getErr: port.ErrSACTCredentialsNotFound})
		rec := doSACTOrderReq(h, tokenA, validLimitBody)
		if rec.Code != http.StatusUnauthorized || envelopeCode(t, rec) != ErrCodeTradeUnauthorized {
			t.Errorf("got (%d,%s), cần (401,%s)", rec.Code, envelopeCode(t, rec), ErrCodeTradeUnauthorized)
		}
		if ord.called {
			t.Errorf("adapter bị gọi dù chưa login SACT")
		}
	})
	t.Run("tiểu khoản người khác thì 403", func(t *testing.T) {
		ord := baseOrderPort()
		own := &fakeOwnership{recs: map[string]*port.InvestorOwnershipRecord{
			"045C200002-1": {UserID: 77, CustomerID: "CUST-B", IsCallTrading: false},
		}}
		h, tokenA := newSACTOrderTestHandler(t, own, baseAuth(), ord, &fakeCredStore{creds: validSACTCreds()})
		rec := doSACTOrderReq(h, tokenA, `{"sub_account_no":"045C200002-1","symbol":"ZLEK25","side":"BUY","type":"LIMIT","qty":1,"limit_price":"72500"}`)
		if rec.Code != http.StatusForbidden || envelopeCode(t, rec) != ErrCodeTradeForbidden {
			t.Errorf("got (%d,%s), cần (403,%s)", rec.Code, envelopeCode(t, rec), ErrCodeTradeForbidden)
		}
		if ord.called {
			t.Errorf("adapter bị gọi dù sai chủ")
		}
	})
}
