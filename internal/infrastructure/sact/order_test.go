package sact

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/port"
)

// orderStep ghi lại request từng bước để assert mapping.
type orderStep struct {
	path     string
	auth     string
	username string
	device   string
}

type orderServer struct {
	t     *testing.T
	steps []orderStep
	// handler thay thế cho từng path (nil ⇒ 200 `{}`).
	handlers map[string]http.HandlerFunc
}

func (s *orderServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.steps = append(s.steps, orderStep{
		path:     r.URL.Path,
		auth:     r.Header.Get("Authorization"),
		username: r.Header.Get("x-username"),
		device:   r.Header.Get("x-devicetype"),
	})
	if h, ok := s.handlers[r.URL.Path]; ok {
		h(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{}`))
}

func newOrderTestServer(t *testing.T) (*SACTOrderAdapter, *orderServer) {
	t.Helper()
	srv := &orderServer{t: t, handlers: map[string]http.HandlerFunc{}}
	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)
	a, err := NewSACTOrderAdapter(SACTOrderConfig{BaseURL: ts.URL, Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("NewSACTOrderAdapter: %v", err)
	}
	return a, srv
}

func orderTestReq() port.PlaceOrderRequest {
	return port.PlaceOrderRequest{
		Username:   "045C9975791",
		Instrument: "ZLEK25",
		Side:       "BUY",
		Type:       "LIMIT",
		Qty:        1,
		LimitPrice: decimal.NewFromInt(72500),
		TimeType:   "T",
	}
}

// TestSACTOrder_PlaceSuccess — 4 bước đúng thứ tự, header chuẩn, response map.
func TestSACTOrder_PlaceSuccess(t *testing.T) {
	a, srv := newOrderTestServer(t)
	srv.handlers["/trade/accounts/ACC-1/orders/create"] = func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"orderid":"O-1","status":"PENDING","side":"BUY","quantity":1,"price":"72500"}`))
	}
	resp, err := a.PlaceOrder(context.Background(), "tok", "ACC-1", orderTestReq())
	if err != nil {
		t.Fatalf("PlaceOrder: %v", err)
	}
	if resp.OrderId != "O-1" || resp.Status != "PENDING" || resp.Price != "72500" {
		t.Errorf("response map sai: %+v", resp)
	}
	want := []string{"/trade/orders/precheck", "/trade/twofactorauth/init", "/trade/calculation/ordamt", "/trade/accounts/ACC-1/orders/create"}
	if len(srv.steps) != 4 {
		t.Fatalf("số bước = %d, cần 4", len(srv.steps))
	}
	for i, p := range want {
		if srv.steps[i].path != p {
			t.Errorf("bước %d = %q, cần %q", i, srv.steps[i].path, p)
		}
		st := srv.steps[i]
		if st.auth != "Bearer tok" || st.username != "045C9975791" || st.device != "WEB" {
			t.Errorf("bước %d header sai: %+v", i, st)
		}
	}
}

// TestSACTOrder_HTTP200Error — SACT trả 200 + s="error" ở precheck ⇒ lỗi giữ em.
func TestSACTOrder_HTTP200Error(t *testing.T) {
	a, srv := newOrderTestServer(t)
	srv.handlers["/trade/orders/precheck"] = func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"s":"error","ec":400,"em":"Khối lượng không hợp lệ"}`))
	}
	_, err := a.PlaceOrder(context.Background(), "tok", "ACC-1", orderTestReq())
	var se *port.SACTOrderError
	if !errors.As(err, &se) {
		t.Fatalf("err = %v, cần *port.SACTOrderError", err)
	}
	if se.EM != "Khối lượng không hợp lệ" {
		t.Errorf("em = %q (mất message gốc)", se.EM)
	}
	if len(srv.steps) != 1 {
		t.Errorf("phải dừng ngay ở precheck, đã đi %d bước", len(srv.steps))
	}
}

// TestSACTOrder_HTTP500 — gateway 5xx ⇒ SACTOrderError EC=500 (handler map 502).
func TestSACTOrder_HTTP500(t *testing.T) {
	a, srv := newOrderTestServer(t)
	srv.handlers["/trade/calculation/ordamt"] = func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		w.Write([]byte(`<html>bad gateway</html>`))
	}
	_, err := a.PlaceOrder(context.Background(), "tok", "ACC-1", orderTestReq())
	var se *port.SACTOrderError
	if !errors.As(err, &se) || se.EC != http.StatusBadGateway {
		t.Fatalf("err = %v, cần EC=502", err)
	}
}

// TestSACTOrder_Timeout — server treo ⇒ lỗi hạ tầng (không phải SACTOrderError).
func TestSACTOrder_Timeout(t *testing.T) {
	srv := &orderServer{handlers: map[string]http.HandlerFunc{
		"/trade/orders/precheck": func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-r.Context().Done():
			case <-time.After(1 * time.Second):
			}
		},
	}}
	ts := httptest.NewServer(srv)
	defer ts.Close()
	a, err := NewSACTOrderAdapter(SACTOrderConfig{BaseURL: ts.URL, Timeout: 300 * time.Millisecond})
	if err != nil {
		t.Fatalf("NewSACTOrderAdapter: %v", err)
	}
	_, err = a.PlaceOrder(context.Background(), "tok", "ACC-1", orderTestReq())
	if err == nil {
		t.Fatalf("cần lỗi timeout")
	}
	var se *port.SACTOrderError
	if errors.As(err, &se) {
		t.Errorf("timeout phải là lỗi hạ tầng, không phải SACTOrderError: %v", err)
	}
}

// TestSACTOrder_Cancel — path + payload cancel.
func TestSACTOrder_Cancel(t *testing.T) {
	a, srv := newOrderTestServer(t)
	if err := a.CancelOrder(context.Background(), "tok", "ACC-1", "045C9975791", "O-1", "BUY", "ZLEK25"); err != nil {
		t.Fatalf("CancelOrder: %v", err)
	}
	if len(srv.steps) != 1 || srv.steps[0].path != "/trade/accounts/ACC-1/orders/cancel" {
		t.Errorf("steps = %+v", srv.steps)
	}
	if srv.steps[0].username != "045C9975791" {
		t.Errorf("x-username = %q", srv.steps[0].username)
	}
	if !strings.HasPrefix(srv.steps[0].auth, "Bearer ") {
		t.Errorf("thiếu Authorization: %+v", srv.steps[0])
	}
}
