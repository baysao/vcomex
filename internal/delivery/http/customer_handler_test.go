package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/security"
	"fcom-trading-platform/internal/usecase/customer"
)

func setupTestCustomerHandler() (*CustomerHandler, *customer.CustomerService) {
	repo := inmemory.NewInMemoryCustomerRepository()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	guard := security.NewRBACGuard(nil)
	pub := &customer.MockEventPublisher{}
	mxv := &customer.MockMXVClient{}

	svc := customer.NewCustomerService(repo, subRepo, guard, pub, mxv)
	handler := NewCustomerHandler(svc)
	return handler, svc
}

func setupTestCustomerMux(handler *CustomerHandler) *http.ServeMux {
	mux := http.NewServeMux()
	handler.Register(mux)
	return mux
}

func decodeCustomerEnvelope(t *testing.T, w *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("response is not JSON: %v: %s", err, w.Body.String())
	}
	for _, k := range []string{"code", "message", "data", "timestamp", "trace_id"} {
		if _, ok := resp[k]; !ok {
			t.Fatalf("envelope missing key %q: %s", k, w.Body.String())
		}
	}
	return resp
}

func TestCustomerHandler_CreateCustomer(t *testing.T) {
	handler, _ := setupTestCustomerHandler()

	dob := time.Date(1995, 3, 10, 0, 0, 0, 0, time.UTC)
	bodyPayload := customer.CreateCustomerRequest{
		CustomerCode: "KH100200",
		FullName:     "Tran Van B",
		Gender:       "NAM",
		DOB:          &dob,
		CustomerType: entity.CustomerTypeIndividual,
		IDType:       "CCCD",
		IDNumber:     "001095123456",
		Email:        "tranvanb@example.com",
		PhoneNumber:  "0987654321",
	}

	bodyBytes, _ := json.Marshal(bodyPayload)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/backoffice/customers", bytes.NewReader(bodyBytes))
	req.Header.Set("X-User-ID", "1001")
	req.Header.Set("X-User-Role", "ROLE_MAKER")

	w := httptest.NewRecorder()
	handler.CreateCustomer(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status 201 Created, got %d: %s", w.Code, w.Body.String())
	}

	resp := decodeCustomerEnvelope(t, w)
	if resp["code"] != "SUCCESS" {
		t.Errorf("expected envelope code SUCCESS, got %v", resp["code"])
	}
	data, _ := resp["data"].(map[string]interface{})
	if data["customer_id"] == nil || data["customer_id"] == "" {
		t.Errorf("expected created customer with id in data, got %v", resp["data"])
	}
}

func TestCustomerHandler_ApproveCustomer_SoD_Violation(t *testing.T) {
	handler, svc := setupTestCustomerHandler()
	dob := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)

	// Create customer with Maker ID 1001
	cust, err := svc.CreateCustomer(httptest.NewRequest(http.MethodPost, "/", nil).Context(), customer.CreateCustomerRequest{
		CustomerCode: "KH100300",
		FullName:     "Le Van C",
		DOB:          &dob,
		CustomerType: entity.CustomerTypeIndividual,
		IDType:       "CCCD",
		IDNumber:     "001095999999",
		Email:        "levanc@example.com",
		Actor:        security.Actor{UserID: "1001", Role: "ROLE_MAKER"},
	})
	if err != nil {
		t.Fatalf("failed to create customer: %v", err)
	}

	// Attempt approval with SAME UserID 1001 (SoD Violation) through the mux.
	mux := setupTestCustomerMux(handler)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/backoffice/customers/"+cust.CustomerID+"/approve", bytes.NewReader([]byte(`{"note":"Approved"}`)))
	req.Header.Set("X-User-ID", "1001")
	req.Header.Set("X-User-Role", "ROLE_CHECKER")

	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected status 403 Forbidden for SoD violation, got %d: %s", w.Code, w.Body.String())
	}
	resp := decodeCustomerEnvelope(t, w)
	if resp["code"] != "ERR_CUST_003" {
		t.Errorf("expected envelope code ERR_CUST_003, got %v", resp["code"])
	}
}

func TestCustomerHandler_ApproveCustomer_InvalidIDRejected(t *testing.T) {
	handler, _ := setupTestCustomerHandler()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/backoffice/customers/x/approve", bytes.NewReader([]byte(`{"note":"Approved"}`)))
	req.Header.Set("X-User-ID", "1001")
	req.Header.Set("X-User-Role", "ROLE_CHECKER")
	// A03: id chứa ký tự ngoài whitelist / injection-ish → chặn ở cửa vào (400).
	req.SetPathValue("id", "sub; DROP TABLE customers")

	w := httptest.NewRecorder()
	handler.ApproveCustomer(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400 for invalid id, got %d: %s", w.Code, w.Body.String())
	}
	if got := w.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("expected security header nosniff on error response, got %q", got)
	}
}

func TestCustomerHandler_GetCustomerDetail_PathTraversalIDRejected(t *testing.T) {
	handler, _ := setupTestCustomerHandler()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/backoffice/customers/x", nil)
	req.SetPathValue("id", "../../etc/passwd")
	w := httptest.NewRecorder()
	handler.GetCustomerDetail(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400 for path-traversal id, got %d: %s", w.Code, w.Body.String())
	}
	if got := w.Header().Get("X-Frame-Options"); got != "DENY" {
		t.Errorf("expected security header DENY on error response, got %q", got)
	}
}

func TestCustomerHandler_ListCustomers_PagedEnvelope(t *testing.T) {
	handler, svc := setupTestCustomerHandler()
	ctx := httptest.NewRequest(http.MethodGet, "/", nil).Context()
	dob := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	for i, code := range []string{"KHLIST01", "KHLIST02"} {
		_, err := svc.CreateCustomer(ctx, customer.CreateCustomerRequest{
			CustomerCode: code,
			FullName:     "List Proof",
			DOB:          &dob,
			CustomerType: entity.CustomerTypeIndividual,
			IDType:       "CCCD",
			IDNumber:     "00109500001" + string(rune('0'+i)),
			Email:        code + "@example.com",
			Actor:        security.Actor{UserID: "1001", Role: "ROLE_MAKER"},
		})
		if err != nil {
			t.Fatalf("failed to create customer: %v", err)
		}
	}

	mux := setupTestCustomerMux(handler)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/backoffice/customers?limit=10&offset=0", nil)
	req.Header.Set("X-User-ID", "1001")
	req.Header.Set("X-User-Role", "ROLE_MAKER")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", w.Code, w.Body.String())
	}
	resp := decodeCustomerEnvelope(t, w)
	meta, _ := resp["meta"].(map[string]interface{})
	if meta == nil || meta["total_records"] == nil {
		t.Fatalf("expected meta.total_records in paged envelope: %s", w.Body.String())
	}
}

func TestCustomerHandler_AddDocument_Created(t *testing.T) {
	handler, svc := setupTestCustomerHandler()
	dob := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	cust, err := svc.CreateCustomer(httptest.NewRequest(http.MethodPost, "/", nil).Context(), customer.CreateCustomerRequest{
		CustomerCode: "KHDOC01",
		FullName:     "Doc Proof",
		DOB:          &dob,
		CustomerType: entity.CustomerTypeIndividual,
		IDType:       "CCCD",
		IDNumber:     "001095777001",
		Email:        "khdoc01@example.com",
		Actor:        security.Actor{UserID: "1001", Role: "ROLE_MAKER"},
	})
	if err != nil {
		t.Fatalf("failed to create customer: %v", err)
	}

	mux := setupTestCustomerMux(handler)
	body := `{"doc_type":"CCCD","doc_number":"001095777001","issue_place":"HN","file_path":"/docs/cccd.pdf"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/backoffice/customers/"+cust.CustomerID+"/documents", bytes.NewReader([]byte(body)))
	req.Header.Set("X-User-ID", "1001")
	req.Header.Set("X-User-Role", "ROLE_MAKER")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s", w.Code, w.Body.String())
	}
	decodeCustomerEnvelope(t, w)
}
