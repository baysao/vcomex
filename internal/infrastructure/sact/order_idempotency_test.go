package sact

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"fcom-trading-platform/internal/domain/port"
)

// TestSACTOrder_CodeAlwaysSent chứng minh AC-3 (nửa đầu): kể cả req.Code rỗng,
// step-4 vẫn mang code (sinh tự động), để retry/timeout có khóa idempotency.
func TestSACTOrder_CodeAlwaysSent(t *testing.T) {
	a, srv := newOrderTestServer(t)
	var gotCode string
	srv.handlers["/trade/accounts/ACC-1/orders/create"] = func(w http.ResponseWriter, r *http.Request) {
		body := make([]byte, r.ContentLength)
		_, _ = r.Body.Read(body)
		gotCode = string(body)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"orderid":"O-1","status":"PENDING","side":"BUY","quantity":1,"price":"72500"}`))
	}
	req := orderTestReq()
	req.Code = ""
	if _, err := a.PlaceOrder(context.Background(), "tok", "ACC-1", req); err != nil {
		t.Fatalf("PlaceOrder: %v", err)
	}
	if !strings.Contains(gotCode, `"code":"F`) {
		t.Fatalf("step-4 phải mang code sinh tự động, body=%s", gotCode)
	}
}

// TestSACTOrder_DuplicateCodeAdoptsStored chứng minh retry cùng code không gửi
// lại: lần 2 trả đúng kết quả lần 1, step-4 chỉ hit 1 lần.
func TestSACTOrder_DuplicateCodeAdoptsStored(t *testing.T) {
	a, srv := newOrderTestServer(t)
	var creates int64
	srv.handlers["/trade/accounts/ACC-1/orders/create"] = func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt64(&creates, 1)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"orderid":"O-9","status":"PENDING","side":"BUY","quantity":1,"price":"72500"}`))
	}
	req := orderTestReq()
	req.Code = "F-TEST-DUP-01"
	r1, err := a.PlaceOrder(context.Background(), "tok", "ACC-1", req)
	if err != nil {
		t.Fatalf("lần 1: %v", err)
	}
	r2, err := a.PlaceOrder(context.Background(), "tok", "ACC-1", req)
	if err != nil {
		t.Fatalf("lần 2 (retry cùng code) phải adopt, nhận %v", err)
	}
	if r2.OrderId != r1.OrderId || r2.Price != r1.Price {
		t.Fatalf("retry phải trả đúng kết quả cũ: %+v vs %+v", r1, r2)
	}
	if got := atomic.LoadInt64(&creates); got != 1 {
		t.Fatalf("step-4 chỉ được hit 1 lần, đã %d", got)
	}
}

// TestSACTOrder_TransportDropIsUnknown chứng minh AC-3 (nửa sau — chaos):
// server cắt kết nối đột ngột ở step-4 ⇒ UNKNOWN (không failed); retry cùng
// code ⇒ UNKNOWN tiếp, KHÔNG gửi lại (đúng 1 send ⇒ không bao giờ double).
func TestSACTOrder_TransportDropIsUnknown(t *testing.T) {
	a, srv := newOrderTestServer(t)
	var creates int64
	srv.handlers["/trade/accounts/ACC-1/orders/create"] = func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt64(&creates, 1)
		hj, ok := w.(http.Hijacker)
		if !ok {
			t.Error("test server không hijack được")
			return
		}
		conn, _, _ := hj.Hijack()
		conn.Close() // cắt đột ngột: client thấy EOF/reset
	}
	req := orderTestReq()
	req.Code = "F-TEST-CHAOS-01"
	_, err := a.PlaceOrder(context.Background(), "tok", "ACC-1", req)
	if !errors.Is(err, port.ErrSACTUnknownOutcome) {
		t.Fatalf("drop phải UNKNOWN, nhận %v", err)
	}
	_, err = a.PlaceOrder(context.Background(), "tok", "ACC-1", req)
	if !errors.Is(err, port.ErrSACTUnknownOutcome) {
		t.Fatalf("retry cùng code phải UNKNOWN (không resend), nhận %v", err)
	}
	if got := atomic.LoadInt64(&creates); got != 1 {
		t.Fatalf("chỉ 1 send duy nhất, đã %d", got)
	}
}

// TestSACTOrder_RejectReplaysSameError: reject xác định ở step-4 được chốt;
// retry cùng code trả đúng lỗi cũ, không nã venue thêm lần nào.
func TestSACTOrder_RejectReplaysSameError(t *testing.T) {
	a, srv := newOrderTestServer(t)
	var creates int64
	srv.handlers["/trade/accounts/ACC-1/orders/create"] = func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt64(&creates, 1)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"s":"error","ec":400,"em":"Khối lượng không hợp lệ"}`))
	}
	req := orderTestReq()
	req.Code = "F-TEST-REJ-01"
	_, err := a.PlaceOrder(context.Background(), "tok", "ACC-1", req)
	var se *port.SACTOrderError
	if !errors.As(err, &se) {
		t.Fatalf("lần 1 phải SACTOrderError, nhận %v", err)
	}
	_, err = a.PlaceOrder(context.Background(), "tok", "ACC-1", req)
	var se2 *port.SACTOrderError
	if !errors.As(err, &se2) || se2.EM != se.EM || se2.EC != se.EC {
		t.Fatalf("retry phải trả đúng lỗi cũ, nhận %v", err)
	}
	if got := atomic.LoadInt64(&creates); got != 1 {
		t.Fatalf("reject không được gửi lại, đã %d sends", got)
	}
}

// TestSACTOrder_DistinctCodesIndependent: 2 code khác nhau là 2 intent độc lập.
func TestSACTOrder_DistinctCodesIndependent(t *testing.T) {
	a, srv := newOrderTestServer(t)
	var creates int64
	srv.handlers["/trade/accounts/ACC-1/orders/create"] = func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt64(&creates, 1)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"orderid":"O-x","status":"PENDING","side":"BUY","quantity":1,"price":"72500"}`))
	}
	r1 := orderTestReq()
	r2 := orderTestReq()
	// Không set Code: adapter sinh 2 code khác nhau.
	if _, err := a.PlaceOrder(context.Background(), "tok", "ACC-1", r1); err != nil {
		t.Fatalf("lần 1: %v", err)
	}
	if _, err := a.PlaceOrder(context.Background(), "tok", "ACC-1", r2); err != nil {
		t.Fatalf("lần 2 code khác phải đi bình thường: %v", err)
	}
	if got := atomic.LoadInt64(&creates); got != 2 {
		t.Fatalf("2 intent khác nhau = 2 sends, đã %d", got)
	}
}
