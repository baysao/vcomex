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

	var resp map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["success"] != true {
		t.Errorf("expected success true in response")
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

	// Attempt approval with SAME UserID 1001 (SoD Violation)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/backoffice/customers/"+cust.CustomerID+"/approve", bytes.NewReader([]byte(`{"note":"Approved"}`)))
	req.Header.Set("X-User-ID", "1001")
	req.Header.Set("X-User-Role", "ROLE_CHECKER")

	w := httptest.NewRecorder()
	handler.ApproveCustomer(w, req, cust.CustomerID)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected status 403 Forbidden for SoD violation, got %d", w.Code)
	}
}

func TestCustomerHandler_ApproveCustomer_InvalidIDRejected(t *testing.T) {
	handler, _ := setupTestCustomerHandler()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/backoffice/customers/bad/approve", bytes.NewReader([]byte(`{"note":"Approved"}`)))
	req.Header.Set("X-User-ID", "1001")
	req.Header.Set("X-User-Role", "ROLE_CHECKER")

	w := httptest.NewRecorder()
	// A03: id chứa ký tự ngoài whitelist / injection-ish → chặn ở cửa vào (400).
	handler.ApproveCustomer(w, req, "sub; DROP TABLE customers")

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
	w := httptest.NewRecorder()
	handler.GetCustomerDetail(w, req, "../../etc/passwd")

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400 for path-traversal id, got %d: %s", w.Code, w.Body.String())
	}
	if got := w.Header().Get("X-Frame-Options"); got != "DENY" {
		t.Errorf("expected security header DENY on error response, got %q", got)
	}
}
