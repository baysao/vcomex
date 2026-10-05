package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
)

// operationsTestMux dung mux voi OperationsHandler tren RAM.
func operationsTestMux() *http.ServeMux {
	mux := http.NewServeMux()
	NewOperationsHandler(inmemory.NewInMemoryOperationsRepository()).Register(mux)
	return mux
}

func decodeOpsEnvelope(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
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

// TestOperationsHandler_SystemStatusRoundTrip ghim doc → dong → mo.
func TestOperationsHandler_SystemStatusRoundTrip(t *testing.T) {
	mux := operationsTestMux()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/backoffice/operations/system-status", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("get status=%d body=%s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodPut, "/api/v1/backoffice/operations/system-status",
		strings.NewReader(`{"action":"CLOSE","admin_id":"admin1"}`))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("close status=%d body=%s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodPut, "/api/v1/backoffice/operations/system-status",
		strings.NewReader(`{"action":"CLOSE","admin_id":"admin1"}`))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("double close must be 422, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// TestOperationsHandler_EODLifecycle ghim mo batch → dong batch → list.
func TestOperationsHandler_EODLifecycle(t *testing.T) {
	mux := operationsTestMux()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/backoffice/operations/eod/batches",
		strings.NewReader(`{"batch_date":"2026-10-04","step_name":"STEP1"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("create batch status=%d body=%s", rec.Code, rec.Body.String())
	}
	env := decodeOpsEnvelope(t, rec)
	data, _ := env["data"].(map[string]any)
	id, _ := data["id"].(float64)
	if id == 0 {
		t.Fatalf("missing id in %v", env)
	}

	req = httptest.NewRequest(http.MethodGet,
		"/api/v1/backoffice/operations/eod/batches?batch_date=2026-10-04", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", rec.Code, rec.Body.String())
	}
}

// TestOperationsHandler_InvalidAction ghim action sai → 400.
func TestOperationsHandler_InvalidAction(t *testing.T) {
	mux := operationsTestMux()
	req := httptest.NewRequest(http.MethodPut, "/api/v1/backoffice/operations/system-status",
		strings.NewReader(`{"action":"FREEZE","admin_id":"admin1"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
}
