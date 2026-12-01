package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
)

// cashTestMux dựng mux với CashHandler trên RAM.
func cashTestMux() *http.ServeMux {
	mux := http.NewServeMux()
	NewCashHandler(inmemory.NewInMemoryCashRepository()).Register(mux)
	return mux
}

func decodeEnvelope(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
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

// TestCashHandler_TraversalBlocked ghim: "../" trong path bị chặn 400 (ValidateID
// whitelist), không bao giờ chạm repo.
func TestCashHandler_TraversalBlocked(t *testing.T) {
	mux := cashTestMux()
	for _, path := range []string{
		"/api/v1/backoffice/cash/balances/..%2F..%2Fetc",
		"/api/v1/backoffice/cash/balances/045C100001-1%2F..",
	} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		// Go ServeMux có thể redirect ../ đã decode (301) hoặc handler trả 400 —
		// cả hai đều KHÔNG phải 200 chứa dữ liệu.
		if rec.Code == http.StatusOK {
			t.Fatalf("traversal path %q must not return 200", path)
		}
	}
	// Ký tự traversal thô trong segment cũng phải 400 envelope.
	// "/.." bị net/http clean thành redirect 307 trước khi tới handler —
	// vẫn an toàn (không bao giờ 200 + dữ liệu). Chỉ ghim điều đó.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/backoffice/cash/balances/..", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code == http.StatusOK {
		t.Fatalf("traversal must never return 200")
	}
	// Ký tự traversal không clean được (nằm giữa segment) phải 400 envelope.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/backoffice/cash/balances/..%2Fetc", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("encoded traversal: want 400 got %d body=%q", rec.Code, rec.Body.String())
	}
	env := decodeEnvelope(t, rec)
	if env["code"] != ErrCodeCashValidation {
		t.Fatalf("want code %q got %v", ErrCodeCashValidation, env["code"])
	}
}

// TestCashHandler_CreateAndList đi hết vòng POST -> GET -> GET list -> PUT
// status trên RAM, ghim envelope và tiền 4 chữ số.
func TestCashHandler_CreateAndList(t *testing.T) {
	mux := cashTestMux()

	// POST thiếu maker_id → 400.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/backoffice/cash/transactions",
		strings.NewReader(`{"sub_account_no":"045C100001-1","trans_code":"DT01","amount":"1000000.0000"}`))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing maker_id: want 400 got %d", rec.Code)
	}

	// POST amount float/exponent → 400 (Rule #1 ở biên).
	req = httptest.NewRequest(http.MethodPost, "/api/v1/backoffice/cash/transactions",
		strings.NewReader(`{"sub_account_no":"045C100001-1","trans_code":"DT01","amount":"1e6","maker_id":"M1"}`))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("exponent amount: want 400 got %d", rec.Code)
	}

	// POST hợp lệ → 201, amount ra 4 chữ số.
	req = httptest.NewRequest(http.MethodPost, "/api/v1/backoffice/cash/transactions",
		strings.NewReader(`{"sub_account_no":"045C100001-1","trans_code":"DT01","amount":"5000000.1234","maker_id":"M1"}`))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("want 201 got %d body=%q", rec.Code, rec.Body.String())
	}
	env := decodeEnvelope(t, rec)
	data := env["data"].(map[string]any)
	if data["amount"] != "5000000.1234" {
		t.Fatalf("want 4-digit amount, got %v", data["amount"])
	}
	if _, ok := env["meta"]; ok {
		t.Fatalf("non-paged response must not carry meta")
	}

	// GET list có lọc → 200 + meta.total_records.
	req = httptest.NewRequest(http.MethodGet,
		"/api/v1/backoffice/cash/transactions?sub_account_no=045C100001-1&status=PENDING&page=1&limit=20", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("list: want 200 got %d", rec.Code)
	}
	env = decodeEnvelope(t, rec)
	meta, ok := env["meta"].(map[string]any)
	if !ok {
		t.Fatalf("paged response must carry meta: %v", env)
	}
	if int(meta["total_records"].(float64)) != 1 {
		t.Fatalf("want total_records=1 got %v", meta)
	}

	// PUT status sai enum → 400.
	req = httptest.NewRequest(http.MethodPut, "/api/v1/backoffice/cash/transactions/1/status",
		strings.NewReader(`{"status":"BOGUS","checker_id":"C1"}`))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bogus status: want 400 got %d", rec.Code)
	}

	// GET id không tồn tại → 404 envelope.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/backoffice/cash/transactions/999999", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing tx: want 404 got %d", rec.Code)
	}
	env = decodeEnvelope(t, rec)
	if env["code"] != ErrCodeCashNotFound {
		t.Fatalf("want code %q got %v", ErrCodeCashNotFound, env["code"])
	}
}

// TestCashHandler_BalanceAndCost ghim zero-default + upsert giá vốn.
func TestCashHandler_BalanceAndCost(t *testing.T) {
	mux := cashTestMux()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/backoffice/cash/balances/SUB-NEW-1", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("balance: want 200 got %d", rec.Code)
	}
	env := decodeEnvelope(t, rec)
	if env["data"].(map[string]any)["tvkd_balance"] != "0.0000" {
		t.Fatalf("zero-default must be 0.0000: %v", env["data"])
	}

	req = httptest.NewRequest(http.MethodPut, "/api/v1/backoffice/cash/position-cost/SUB-NEW-1/ZLEK26",
		strings.NewReader(`{"long_qty":10,"avg_long_cost":"1040.5000","avg_short_cost":"0.0000","version_id":1}`))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("put cost: want 200 got %d body=%q", rec.Code, rec.Body.String())
	}
	env = decodeEnvelope(t, rec)
	if env["data"].(map[string]any)["avg_long_cost"] != "1040.5000" {
		t.Fatalf("cost must keep 4 digits: %v", env["data"])
	}
}
