package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
)

// ordersTestMux dung mux voi OrdersHandler tren RAM.
func ordersTestMux() *http.ServeMux {
	mux := http.NewServeMux()
	NewOrdersHandler(inmemory.NewInMemoryOrderRepository()).Register(mux)
	return mux
}

func decodeOrderEnvelope(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var env map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("response is not JSON envelope: %v body=%q", err, rec.Body.String())
	}
	for _, k := range []string{"code", "message", "data", "timestamp"} {
		if _, ok := env[k]; !ok {
			t.Fatalf("envelope missing key %q: %v", k, env)
		}
	}
	return env
}

// TestOrdersHandler_TraversalBlocked ghim: traversal trong path bi chan,
// khong bao gio tra 200 kem du lieu.
func TestOrdersHandler_TraversalBlocked(t *testing.T) {
	mux := ordersTestMux()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/backoffice/broker-orders/..", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code == http.StatusOK {
		t.Fatalf("traversal must never return 200")
	}
}

// TestOrdersHandler_CRUDRoundTrip ghim vong doi tao → doc → duyet → loc.
func TestOrdersHandler_CRUDRoundTrip(t *testing.T) {
	mux := ordersTestMux()
	body := `{"sub_account_no":"ORD24-1","customer_id":"C1","side":"BUY",` +
		`"order_type":"LO","contract_code":"VN30F2601","quantity":5,` +
		`"price":"1500.0000","maker_id":"maker1"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/backoffice/broker-orders", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", rec.Code, rec.Body.String())
	}
	env := decodeOrderEnvelope(t, rec)
	data, _ := env["data"].(map[string]any)
	orderID, _ := data["order_id"].(string)
	if orderID == "" {
		t.Fatalf("missing order_id in %v", env)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/backoffice/broker-orders/"+orderID, nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("get status=%d body=%s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodPut,
		"/api/v1/backoffice/broker-orders/"+orderID+"/status",
		strings.NewReader(`{"status":"APPROVED","checker_id":"checker1"}`))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("approve status=%d body=%s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet,
		"/api/v1/backoffice/broker-orders?sub_account_no=ORD24-1&limit=10&offset=0", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", rec.Code, rec.Body.String())
	}
	env = decodeOrderEnvelope(t, rec)
	if _, ok := env["meta"]; !ok {
		t.Fatalf("list envelope missing meta: %v", env)
	}
}

// TestOrdersHandler_InvalidSide ghim side sai → 400 envelope.
func TestOrdersHandler_InvalidSide(t *testing.T) {
	mux := ordersTestMux()
	body := `{"sub_account_no":"ORD24-1","side":"HOLD","order_type":"LO",` +
		`"contract_code":"VN30F2601","quantity":1,"price":"1.0000","maker_id":"m1"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/backoffice/broker-orders", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// TestOrdersHandler_SoDBlockedOnSelfApprove — UAT-002 hồi quy.
//
// Trước đây SoD chỉ có ở UI (nút bị disable), API vẫn trả 200 khi
// checker_id == maker_id. Ca này ghim lớp phòng thủ thứ hai ở server, và ghim
// luôn nguyên tắc "từ chối thì không để lại side-effect".
func TestOrdersHandler_SoDBlockedOnSelfApprove(t *testing.T) {
	mux := ordersTestMux()
	body := `{"sub_account_no":"ORD24-SOD","customer_id":"C1","side":"BUY",` +
		`"order_type":"LO","contract_code":"VN30F2601","quantity":5,` +
		`"price":"1500.0000","maker_id":"maker_self"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/backoffice/broker-orders", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", rec.Code, rec.Body.String())
	}
	env := decodeOrderEnvelope(t, rec)
	data, _ := env["data"].(map[string]any)
	orderID, _ := data["order_id"].(string)

	put := func(status, checker string) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(http.MethodPut,
			"/api/v1/backoffice/broker-orders/"+orderID+"/status",
			strings.NewReader(`{"status":"`+status+`","checker_id":"`+checker+`"}`))
		r.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, r)
		return rec
	}

	// checker == maker ⇒ 422 và lệnh giữ nguyên PENDING.
	if rec := put("APPROVED", "maker_self"); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("self-approve must be 422, got %d body=%s", rec.Code, rec.Body.String())
	}
	req = httptest.NewRequest(http.MethodGet, "/api/v1/backoffice/broker-orders/"+orderID, nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	env = decodeOrderEnvelope(t, rec)
	data, _ = env["data"].(map[string]any)
	if got, _ := data["status"].(string); got != "PENDING" {
		t.Fatalf("status changed despite SoD rejection: %q, want PENDING", got)
	}

	// checker khác maker ⇒ vẫn duyệt được bình thường.
	if rec := put("APPROVED", "checker_other"); rec.Code != http.StatusOK {
		t.Fatalf("normal approve must pass, got %d body=%s", rec.Code, rec.Body.String())
	}
}
