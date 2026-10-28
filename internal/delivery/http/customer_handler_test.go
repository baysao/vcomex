package http

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/persistence"
	"fcom-trading-platform/internal/infrastructure/security"
	"fcom-trading-platform/internal/usecase/customer"
	"fcom-trading-platform/internal/usecase/param"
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

// setupTestCustomerLane wires CustomerHandler + ParamsHandler chung 1 mux
// với PCS thật (repo RAM) — cần cho test lane 9999/9998/9997 (09-53).
func setupTestCustomerLane() (*http.ServeMux, *CustomerHandler, *customer.CustomerService, *param.ProductConfigService) {
	mux, h, svc, pcs, _ := setupTestCustomerLaneWithRepo()
	return mux, h, svc, pcs
}

// setupTestCustomerLaneWithRepo giống setupTestCustomerLane nhưng trả kèm
// pcRepo — test 09-57 seed account_types (AC-5: handler kiểm tra account_type_id).
func setupTestCustomerLaneWithRepo() (*http.ServeMux, *CustomerHandler, *customer.CustomerService, *param.ProductConfigService, *persistence.InMemoryProductConfigRepository) {
	repo := inmemory.NewInMemoryCustomerRepository()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	guard := security.NewRBACGuard(nil)
	svc := customer.NewCustomerService(repo, subRepo, guard, &customer.MockEventPublisher{}, &customer.MockMXVClient{})
	handler := NewCustomerHandler(svc)

	pcRepo := persistence.NewInMemoryProductConfigRepository()
	pcs := param.NewProductConfigService(pcRepo, guard)
	pcs.SetCustomerRepository(repo)
	pcs.SetMXVSubmitter(svc) // 09-68: lane DC01 — checker approve → push MXV
	handler.SetApprovalService(pcs)

	mux := http.NewServeMux()
	handler.Register(mux)
	paramsHandler := NewParamsHandler(pcRepo, guard, pcs)
	paramsHandler.Register(mux)
	return mux, handler, svc, pcs, pcRepo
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

func TestCustomerHandler_NextCustomerCode_Success(t *testing.T) {
	mux, _, _, _ := setupTestCustomerLane()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/backoffice/customers/next-code", nil)
	req.Header.Set("X-User-ID", "1001")
	req.Header.Set("X-User-Role", "ROLE_MAKER")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", w.Code, w.Body.String())
	}
	resp := decodeCustomerEnvelope(t, w)
	data, _ := resp["data"].(map[string]interface{})
	code, _ := data["customer_code"].(string)
	if !strings.HasPrefix(code, "KH") {
		t.Errorf("expected customer_code starts with KH, got %q", code)
	}
}

func TestCustomerHandler_NextCustodyAccount_Success(t *testing.T) {
	mux, _, _, _ := setupTestCustomerLane()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/backoffice/customers/next-custody-account", nil)
	req.Header.Set("X-User-ID", "1001")
	req.Header.Set("X-User-Role", "ROLE_MAKER")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", w.Code, w.Body.String())
	}
	resp := decodeCustomerEnvelope(t, w)
	data, _ := resp["data"].(map[string]interface{})
	code, _ := data["custody_account"].(string)
	if !strings.HasPrefix(code, "TK") {
		t.Errorf("expected custody_account starts with TK, got %q", code)
	}
}

// AC-2: các validate 400 (age, email, PIN).
func TestCustomerHandler_CreateCustomer_ValidationErrors(t *testing.T) {
	handler, _ := setupTestCustomerHandler()

	dob := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	minorDOB := time.Date(2015, 1, 1, 0, 0, 0, 0, time.UTC)

	valid := func(mutate func(*customer.CreateCustomerRequest)) customer.CreateCustomerRequest {
		req := customer.CreateCustomerRequest{
			CustomerCode: "KHVAL001",
			FullName:     "Valid Person",
			Gender:       "NAM",
			DOB:          &dob,
			CustomerType: entity.CustomerTypeIndividual,
			IDType:       "CCCD",
			IDNumber:     "001095000099",
			Email:        "val@example.com",
			Actor:        security.Actor{UserID: "1001", Role: "ROLE_MAKER"},
		}
		if mutate != nil {
			mutate(&req)
		}
		return req
	}

	cases := []struct {
		name    string
		req     customer.CreateCustomerRequest
		errCode string
	}{
		{"tuổi < 18", valid(func(r *customer.CreateCustomerRequest) {
			r.DOB = &minorDOB
			r.CustomerCode = "KHM001"
			r.IDNumber = "001095111111"
		}), "ERR_CUST_001"},
		{"email sai định dạng", valid(func(r *customer.CreateCustomerRequest) {
			r.Email = "not-an-email"
			r.CustomerCode = "KHE001"
			r.IDNumber = "001095222222"
		}), "ERR_CUST_001"},
		{"CallPIN không 6 chữ số", valid(func(r *customer.CreateCustomerRequest) {
			r.IsCallTrading = true
			r.CallPIN = "12"
			r.CustomerCode = "KHP001"
			r.IDNumber = "001095333333"
		}), "ERR_CUST_001"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			body, _ := json.Marshal(c.req)
			req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
			req.Header.Set("X-User-ID", "1001")
			req.Header.Set("X-User-Role", "ROLE_MAKER")
			w := httptest.NewRecorder()
			handler.CreateCustomer(w, req)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
			}
			resp := decodeCustomerEnvelope(t, w)
			if resp["code"] != c.errCode {
				t.Errorf("expected code %s, got %v", c.errCode, resp["code"])
			}
		})
	}
}

// AC-2: tạo 2 lần cùng CustomerCode → 409.
func TestCustomerHandler_CreateCustomer_DuplicateCode_409(t *testing.T) {
	mux, _, svc, _ := setupTestCustomerLane()
	dob := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	ctx := httptest.NewRequest(http.MethodGet, "/", nil).Context()
	if _, err := svc.CreateCustomer(ctx, customer.CreateCustomerRequest{
		CustomerCode: "KHDUP01", FullName: "Dup One", DOB: &dob,
		CustomerType: entity.CustomerTypeIndividual, IDType: "CCCD",
		IDNumber: "001095444444", Email: "dup1@example.com",
		Actor: security.Actor{UserID: "1001", Role: "ROLE_MAKER"},
	}); err != nil {
		t.Fatalf("seed customer: %v", err)
	}

	body, _ := json.Marshal(customer.CreateCustomerRequest{
		CustomerCode: "KHDUP01", FullName: "Dup Two", DOB: &dob,
		CustomerType: entity.CustomerTypeIndividual, IDType: "CCCD",
		IDNumber: "001095555555", Email: "dup2@example.com",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/backoffice/customers", bytes.NewReader(body))
	req.Header.Set("X-User-ID", "1001")
	req.Header.Set("X-User-Role", "ROLE_MAKER")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d: %s", w.Code, w.Body.String())
	}
	resp := decodeCustomerEnvelope(t, w)
	if resp["code"] != "ERR_CUST_004" {
		t.Errorf("expected ERR_CUST_004, got %v", resp["code"])
	}
}

// AC-3: tạo với submit_gd=true → row PENDING_KYC + GD 9999 PENDING trên queue.
func TestCustomerHandler_CreateCustomer_SubmitGD_9999(t *testing.T) {
	mux, _, _, _ := setupTestCustomerLane()
	dob := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	body, _ := json.Marshal(customer.CreateCustomerRequest{
		CustomerCode: "KHSUB01", FullName: "Submit GD", DOB: &dob,
		CustomerType: entity.CustomerTypeIndividual, IDType: "CCCD",
		IDNumber: "001095666666", Email: "sub01@example.com",
		SubmitGD: true,
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/backoffice/customers", bytes.NewReader(body))
	req.Header.Set("X-User-ID", "1001")
	req.Header.Set("X-User-Role", "ROLE_MAKER")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	resp := decodeCustomerEnvelope(t, w)
	data, _ := resp["data"].(map[string]interface{})
	if data["trans_code"] != "9999" {
		t.Errorf("expected returned data to be approval tx with trans_code 9999, got %v", resp["data"])
	}

	// queue có đúng 1 GD CUSTOMER 9999 PENDING.
	q := httptest.NewRequest(http.MethodGet, "/api/v1/backoffice/params/approvals?status=PENDING", nil)
	q.Header.Set("X-User-ID", "2001")
	q.Header.Set("X-User-Role", "ROLE_CHECKER")
	qw := httptest.NewRecorder()
	mux.ServeHTTP(qw, q)
	if qw.Code != http.StatusOK {
		t.Fatalf("queue 200 expected, got %d: %s", qw.Code, qw.Body.String())
	}
	var qResp map[string]interface{}
	if err := json.Unmarshal(qw.Body.Bytes(), &qResp); err != nil {
		t.Fatal(err)
	}
	list, _ := qResp["data"].([]interface{})
	found := false
	for _, it := range list {
		m := it.(map[string]interface{})
		if m["entity_type"] == "CUSTOMER" && m["trans_code"] == "9999" && m["status"] == "PENDING" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected 1 PENDING CUSTOMER/9999 on approval queue, got %v", qResp["data"])
	}
}

// AC-4: PUT ?submit_gd=true → GD 9998, customers chưa đổi.
func TestCustomerHandler_UpdateCustomer_SubmitGD_9998(t *testing.T) {
	mux, _, svc, _ := setupTestCustomerLane()
	dob := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	ctx := httptest.NewRequest(http.MethodGet, "/", nil).Context()
	cust, err := svc.CreateCustomer(ctx, customer.CreateCustomerRequest{
		CustomerCode: "KHUPD01", FullName: "Update Old", DOB: &dob,
		CustomerType: entity.CustomerTypeIndividual, IDType: "CCCD",
		IDNumber: "001095777777", Email: "upd01@example.com",
		Actor: security.Actor{UserID: "1001", Role: "ROLE_MAKER"},
	})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}

	updated := *cust
	updated.FullName = "Update New"
	body, _ := json.Marshal(updated)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/backoffice/customers/"+cust.CustomerID+"?submit_gd=true", bytes.NewReader(body))
	req.Header.Set("X-User-ID", "1001")
	req.Header.Set("X-User-Role", "ROLE_MAKER")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 tx, got %d: %s", w.Code, w.Body.String())
	}
	resp := decodeCustomerEnvelope(t, w)
	data, _ := resp["data"].(map[string]interface{})
	if data["trans_code"] != "9998" {
		t.Errorf("expected tx trans_code 9998, got %v", data["trans_code"])
	}

	// row chưa đổi (full-replace giữ tên cũ).
	d2, err := svc.GetCustomerDetail(ctx, cust.CustomerID)
	if err != nil {
		t.Fatal(err)
	}
	if d2.Customer.FullName != "Update Old" {
		t.Errorf("expected name unchanged until Checker approves, got %q", d2.Customer.FullName)
	}
}

// 09-56 AC-4: PUT chỉ gửi trường nghiệp vụ (không status/customer_code/maker_id)
// phải lưu được và GIỮ cột hệ thống — handler merge từ bản ghi hiện tại vì
// repo.Update là full-replace 35 cột.
func TestCustomerHandler_UpdateCustomer_ChiGuiTruongNghiepVu(t *testing.T) {
	mux, _, svc, _ := setupTestCustomerLane()
	dob := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	ctx := httptest.NewRequest(http.MethodGet, "/", nil).Context()
	cust, err := svc.CreateCustomer(ctx, customer.CreateCustomerRequest{
		CustomerCode: "KHUPDPART", FullName: "Partial Old", DOB: &dob,
		CustomerType: entity.CustomerTypeIndividual, IDType: "CCCD",
		IDNumber: "001095888888", Email: "partial@example.com",
		Actor: security.Actor{UserID: "1001", Role: "ROLE_MAKER"},
	})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}

	// Body đúng shape form 29 trường nhưng KHÔNG có status/customer_code/maker_id.
	body, _ := json.Marshal(map[string]any{
		"full_name":       "Partial New",
		"customer_type":   "INDIVIDUAL",
		"id_type":         "CCCD",
		"id_number":       "001095888888",
		"email":           "partial@example.com",
		"dob":             "1990-01-01T00:00:00Z",
		"gender":          "OTHER",
		"resident_status": "DOMESTIC",
		"phone_number2":   "0912345678",
		"province":        "SG",
	})
	req := httptest.NewRequest(http.MethodPut, "/api/v1/backoffice/customers/"+cust.CustomerID, bytes.NewReader(body))
	req.Header.Set("X-User-ID", "1001")
	req.Header.Set("X-User-Role", "ROLE_MAKER")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	d2, err := svc.GetCustomerDetail(ctx, cust.CustomerID)
	if err != nil {
		t.Fatal(err)
	}
	if d2.Customer.FullName != "Partial New" {
		t.Errorf("full_name phải được ghi, nhận %q", d2.Customer.FullName)
	}
	if d2.Customer.PhoneNumber2 != "0912345678" || d2.Customer.Province != "SG" {
		t.Errorf("trường mới (phone_number2/province) phải được ghi, nhận %q/%q",
			d2.Customer.PhoneNumber2, d2.Customer.Province)
	}
	if d2.Customer.CustomerCode != "KHUPDPART" {
		t.Errorf("customer_code phải giữ nguyên, nhận %q", d2.Customer.CustomerCode)
	}
	if d2.Customer.Status != cust.Status {
		t.Errorf("status phải giữ nguyên %q, nhận %q", cust.Status, d2.Customer.Status)
	}
	if d2.Customer.MakerID != cust.MakerID {
		t.Errorf("maker_id phải giữ nguyên %v, nhận %v", cust.MakerID, d2.Customer.MakerID)
	}
}

// AC-4: DELETE → GD 9997, row unchanged.
func TestCustomerHandler_DeleteCustomer_SubmitGD_9997(t *testing.T) {
	mux, _, svc, _ := setupTestCustomerLane()
	dob := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	ctx := httptest.NewRequest(http.MethodGet, "/", nil).Context()
	cust, err := svc.CreateCustomer(ctx, customer.CreateCustomerRequest{
		CustomerCode: "KHDEL01", FullName: "Delete Me", DOB: &dob,
		CustomerType: entity.CustomerTypeIndividual, IDType: "CCCD",
		IDNumber: "001095888888", Email: "del01@example.com",
		Actor: security.Actor{UserID: "1001", Role: "ROLE_MAKER"},
	})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/backoffice/customers/"+cust.CustomerID, nil)
	req.Header.Set("X-User-ID", "1001")
	req.Header.Set("X-User-Role", "ROLE_MAKER")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 tx, got %d: %s", w.Code, w.Body.String())
	}
	resp := decodeCustomerEnvelope(t, w)
	data, _ := resp["data"].(map[string]interface{})
	if data["trans_code"] != "9997" {
		t.Errorf("expected tx trans_code 9997, got %v", data["trans_code"])
	}

	// row chưa đổi.
	d, err := svc.GetCustomerDetail(ctx, cust.CustomerID)
	if err != nil {
		t.Fatal(err)
	}
	if d.Customer.Status != string(entity.CustomerStatusPendingKYC) {
		t.Errorf("expected row unchanged PENDING_KYC until Checker, got %q", d.Customer.Status)
	}
}

// AC-6: Checker approve 9999 → customers ACTIVE.
func TestCustomerHandler_Lane_Approve9999_Active(t *testing.T) {
	mux, _, _, _ := setupTestCustomerLane()
	dob := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	body, _ := json.Marshal(customer.CreateCustomerRequest{
		CustomerCode: "KHACT01", FullName: "Active On Approve", DOB: &dob,
		CustomerType: entity.CustomerTypeIndividual, IDType: "CCCD",
		IDNumber: "001095999991", Email: "act01@example.com",
		SubmitGD: true,
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/backoffice/customers", bytes.NewReader(body))
	req.Header.Set("X-User-ID", "1001")
	req.Header.Set("X-User-Role", "ROLE_MAKER")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("submit 201, got %d: %s", w.Code, w.Body.String())
	}
	var created map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	custData, _ := created["data"].(map[string]interface{})
	custID, _ := custData["entity_id"].(string)
	if custID == "" {
		// tx payload dùng entity_id.
		t.Fatalf("expected entity_id in tx data, got %v", created["data"])
	}

	// Checker 2001 duyệt.
	apprBody := `{"action":"APPROVED","note":"ok"}`
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/backoffice/params/approvals/"+mustTxID(t, w)+"/approve", bytes.NewReader([]byte(apprBody)))
	req2.Header.Set("X-User-ID", "2001")
	req2.Header.Set("X-User-Role", "ROLE_CHECKER")
	w2 := httptest.NewRecorder()
	mux.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("approve expected 200, got %d: %s", w2.Code, w2.Body.String())
	}

	// row ACTIVE.
	// svc không trả qua handler ở đây — GET detail qua mux.
	g := httptest.NewRequest(http.MethodGet, "/api/v1/backoffice/customers/"+custID, nil)
	g.Header.Set("X-User-ID", "1001")
	g.Header.Set("X-User-Role", "ROLE_MAKER")
	gw := httptest.NewRecorder()
	mux.ServeHTTP(gw, g)
	if gw.Code != http.StatusOK {
		t.Fatalf("get detail 200, got %d: %s", gw.Code, gw.Body.String())
	}
	var dResp map[string]interface{}
	if err := json.Unmarshal(gw.Body.Bytes(), &dResp); err != nil {
		t.Fatal(err)
	}
	dData, _ := dResp["data"].(map[string]interface{})
	custObj, _ := dData["customer"].(map[string]interface{})
	if custObj["status"] != string(entity.CustomerStatusActive) {
		t.Errorf("expected status ACTIVE after Checker approve, got %v", custObj["status"])
	}
}

// AC-6: Checker reject 9999 → REJECTED.
func TestCustomerHandler_Lane_Reject9999_Rejected(t *testing.T) {
	mux, _, _, _ := setupTestCustomerLane()
	dob := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	body, _ := json.Marshal(customer.CreateCustomerRequest{
		CustomerCode: "KHREJ01", FullName: "Reject On Lane", DOB: &dob,
		CustomerType: entity.CustomerTypeIndividual, IDType: "CCCD",
		IDNumber: "001095999992", Email: "rej01@example.com",
		SubmitGD: true,
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/backoffice/customers", bytes.NewReader(body))
	req.Header.Set("X-User-ID", "1001")
	req.Header.Set("X-User-Role", "ROLE_MAKER")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("submit 201, got %d: %s", w.Code, w.Body.String())
	}
	var created map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	custData, _ := created["data"].(map[string]interface{})
	custID, _ := custData["entity_id"].(string)
	if custID == "" {
		t.Fatalf("expected entity_id, got %v", created["data"])
	}

	rejBody := `{"action":"REJECTED","reason":"thiếu CCCD"}`
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/backoffice/params/approvals/"+mustTxID(t, w)+"/reject", bytes.NewReader([]byte(rejBody)))
	req2.Header.Set("X-User-ID", "2001")
	req2.Header.Set("X-User-Role", "ROLE_CHECKER")
	w2 := httptest.NewRecorder()
	mux.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("reject expected 200, got %d: %s", w2.Code, w2.Body.String())
	}

	g := httptest.NewRequest(http.MethodGet, "/api/v1/backoffice/customers/"+custID, nil)
	g.Header.Set("X-User-ID", "1001")
	g.Header.Set("X-User-Role", "ROLE_MAKER")
	gw := httptest.NewRecorder()
	mux.ServeHTTP(gw, g)
	var dResp map[string]interface{}
	if err := json.Unmarshal(gw.Body.Bytes(), &dResp); err != nil {
		t.Fatal(err)
	}
	dData, _ := dResp["data"].(map[string]interface{})
	custObj, _ := dData["customer"].(map[string]interface{})
	if custObj["status"] != string(entity.CustomerStatusRejected) {
		t.Errorf("expected REJECTED after Checker reject, got %v", custObj["status"])
	}
}

// AC-5: submit lần 2 khi còn GD PENDING → 409 (ensureNoPending).
func TestCustomerHandler_Lane_DuplicatePending_409(t *testing.T) {
	mux, _, _, _ := setupTestCustomerLane()
	dob := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	mk := func(code, idNum string) *bytes.Reader {
		b, _ := json.Marshal(customer.CreateCustomerRequest{
			CustomerCode: code, FullName: "Dup Pending", DOB: &dob,
			CustomerType: entity.CustomerTypeIndividual, IDType: "CCCD",
			IDNumber: idNum, Email: code + "@example.com", SubmitGD: true,
		})
		return bytes.NewReader(b)
	}
	// tạo lần 1 submit_gd → 201 tx.
	req1 := httptest.NewRequest(http.MethodPost, "/api/v1/backoffice/customers", mk("KHPDUP1", "001095121212"))
	req1.Header.Set("X-User-ID", "1001")
	req1.Header.Set("X-User-Role", "ROLE_MAKER")
	w1 := httptest.NewRecorder()
	mux.ServeHTTP(w1, req1)
	if w1.Code != http.StatusCreated {
		t.Fatalf("first submit 201, got %d: %s", w1.Code, w1.Body.String())
	}
	var created map[string]interface{}
	_ = json.Unmarshal(w1.Body.Bytes(), &created)
	custData, _ := created["data"].(map[string]interface{})
	custID, _ := custData["entity_id"].(string)

	// DELETE lần 2 → 409 (còn 1 GD PENDING trên cùng KH).
	req2 := httptest.NewRequest(http.MethodDelete, "/api/v1/backoffice/customers/"+custID, nil)
	req2.Header.Set("X-User-ID", "1001")
	req2.Header.Set("X-User-Role", "ROLE_MAKER")
	w2 := httptest.NewRecorder()
	mux.ServeHTTP(w2, req2)
	if w2.Code != http.StatusConflict {
		t.Fatalf("expected 409 for duplicate pending, got %d: %s", w2.Code, w2.Body.String())
	}
}

// mustTxID lấy id (json tag `id`) từ response envelope của lần submit đầu tiên.
func mustTxID(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	data, _ := resp["data"].(map[string]interface{})
	id, _ := data["id"].(string)
	if id == "" {
		t.Fatalf("expected id in submit response, got %v", resp["data"])
	}
	return id
}

// --- 09-54: sub-entity CRUD + upload + detail 9 arrays ------------------------

// seedCustomerForSub tạo KH tối giản cho các test sub-entity 09-54.
func seedCustomerForSub(t *testing.T, svc *customer.CustomerService, code, idNum string) *entity.Customer {
	t.Helper()
	dob := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	cust, err := svc.CreateCustomer(httptest.NewRequest(http.MethodPost, "/", nil).Context(), customer.CreateCustomerRequest{
		CustomerCode: code,
		FullName:     "Sub Entity Test",
		DOB:          &dob,
		CustomerType: entity.CustomerTypeIndividual,
		IDType:       "CCCD",
		IDNumber:     idNum,
		Email:        code + "@example.com",
		Actor:        security.Actor{UserID: "1001", Role: "ROLE_MAKER"},
	})
	if err != nil {
		t.Fatalf("seed customer %s: %v", code, err)
	}
	return cust
}

// actorHeaders gắn identity Maker cho request qua handler.
func actorHeaders(req *http.Request) *http.Request {
	req.Header.Set("X-User-ID", "1001")
	req.Header.Set("X-User-Role", "ROLE_MAKER")
	return req
}

// AC-1: chữ ký CRUD + version-guard 409 + soft-delete ẩn khỏi list.
func TestCustomerHandler_SignatureCRUD_VersionGuard(t *testing.T) {
	handler, svc := setupTestCustomerHandler()
	cust := seedCustomerForSub(t, svc, "KHSIG01", "001095888001")
	mux := setupTestCustomerMux(handler)
	base := "/api/v1/backoffice/customers/" + cust.CustomerID + "/signatures"

	// POST → 201.
	add := actorHeaders(httptest.NewRequest(http.MethodPost, base,
		strings.NewReader(`{"image_url":"/uploads/sig1.png"}`)))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, add)
	if w.Code != http.StatusCreated {
		t.Fatalf("add signature: got %d, want 201: %s", w.Code, w.Body.String())
	}

	// GET qua detail → có 1 signature, version_id=1.
	g := actorHeaders(httptest.NewRequest(http.MethodGet, "/api/v1/backoffice/customers/"+cust.CustomerID, nil))
	gw := httptest.NewRecorder()
	mux.ServeHTTP(gw, g)
	env := decodeCustomerEnvelope(t, gw)
	data, _ := env["data"].(map[string]interface{})
	sigs, _ := data["signatures"].([]interface{})
	if len(sigs) != 1 {
		t.Fatalf("detail signatures: got %d, want 1", len(sigs))
	}
	sig0, _ := sigs[0].(map[string]interface{})
	sigID := int64(sig0["id"].(float64))
	if int64(sig0["version_id"].(float64)) != 1 {
		t.Fatalf("version_id after add: got %v, want 1", sig0["version_id"])
	}

	// PUT version lệch (99) → 409.
	bad := actorHeaders(httptest.NewRequest(http.MethodPut,
		base+"/"+strconv.FormatInt(sigID, 10),
		strings.NewReader(`{"image_url":"/uploads/sig2.png","version_id":99}`)))
	bw := httptest.NewRecorder()
	mux.ServeHTTP(bw, bad)
	if bw.Code != http.StatusConflict {
		t.Fatalf("update stale version: got %d, want 409: %s", bw.Code, bw.Body.String())
	}

	// PUT version đúng (1) → 200, version bump lên 2.
	ok := actorHeaders(httptest.NewRequest(http.MethodPut,
		base+"/"+strconv.FormatInt(sigID, 10),
		strings.NewReader(`{"image_url":"/uploads/sig2.png","version_id":1}`)))
	ow := httptest.NewRecorder()
	mux.ServeHTTP(ow, ok)
	if ow.Code != http.StatusOK {
		t.Fatalf("update ok: got %d, want 200: %s", ow.Code, ow.Body.String())
	}

	// DELETE → 200 soft-delete; detail → 0 signatures.
	del := actorHeaders(httptest.NewRequest(http.MethodDelete,
		base+"/"+strconv.FormatInt(sigID, 10), nil))
	dw := httptest.NewRecorder()
	mux.ServeHTTP(dw, del)
	if dw.Code != http.StatusOK {
		t.Fatalf("delete: got %d, want 200: %s", dw.Code, dw.Body.String())
	}
	gw2 := httptest.NewRecorder()
	mux.ServeHTTP(gw2, actorHeaders(httptest.NewRequest(http.MethodGet, "/api/v1/backoffice/customers/"+cust.CustomerID, nil)))
	env2 := decodeCustomerEnvelope(t, gw2)
	data2, _ := env2["data"].(map[string]interface{})
	if sigs2, _ := data2["signatures"].([]interface{}); len(sigs2) != 0 {
		t.Fatalf("after soft-delete signatures must be empty, got %d", len(sigs2))
	}
}

// AC-2: SMS/Email — template_code bắt buộc (400), CRUD + soft-delete.
func TestCustomerHandler_SMSEmailRegCRUD_Validation(t *testing.T) {
	handler, svc := setupTestCustomerHandler()
	cust := seedCustomerForSub(t, svc, "KHSMS01", "001095888002")
	mux := setupTestCustomerMux(handler)
	base := "/api/v1/backoffice/customers/" + cust.CustomerID + "/sms-email-regs"

	// Thiếu template_code → 400.
	bad := actorHeaders(httptest.NewRequest(http.MethodPost, base,
		strings.NewReader(`{"channel":"SMS"}`)))
	bw := httptest.NewRecorder()
	mux.ServeHTTP(bw, bad)
	if bw.Code != http.StatusBadRequest {
		t.Fatalf("missing template_code: got %d, want 400: %s", bw.Code, bw.Body.String())
	}

	// Thêm hợp lệ → 201 (D4: template_code SMS_THONG_BAO).
	ok := actorHeaders(httptest.NewRequest(http.MethodPost, base,
		strings.NewReader(`{"template_code":"SMS_THONG_BAO","template_name":"Thông báo SMS","channel":"SMS","period":"Thang","has_fee":true}`)))
	ow := httptest.NewRecorder()
	mux.ServeHTTP(ow, ok)
	if ow.Code != http.StatusCreated {
		t.Fatalf("add sms reg: got %d, want 201: %s", ow.Code, ow.Body.String())
	}

	// Detail → 1 reg.
	gw := httptest.NewRecorder()
	mux.ServeHTTP(gw, actorHeaders(httptest.NewRequest(http.MethodGet, "/api/v1/backoffice/customers/"+cust.CustomerID, nil)))
	env := decodeCustomerEnvelope(t, gw)
	data, _ := env["data"].(map[string]interface{})
	regs, _ := data["sms_email_regs"].([]interface{})
	if len(regs) != 1 {
		t.Fatalf("detail sms_email_regs: got %d, want 1", len(regs))
	}
	reg0, _ := regs[0].(map[string]interface{})
	regID := int64(reg0["id"].(float64))

	// DELETE → 200; detail → 0.
	del := actorHeaders(httptest.NewRequest(http.MethodDelete,
		base+"/"+strconv.FormatInt(regID, 10), nil))
	dw := httptest.NewRecorder()
	mux.ServeHTTP(dw, del)
	if dw.Code != http.StatusOK {
		t.Fatalf("delete sms reg: got %d, want 200: %s", dw.Code, dw.Body.String())
	}
	gw2 := httptest.NewRecorder()
	mux.ServeHTTP(gw2, actorHeaders(httptest.NewRequest(http.MethodGet, "/api/v1/backoffice/customers/"+cust.CustomerID, nil)))
	env2 := decodeCustomerEnvelope(t, gw2)
	data2, _ := env2["data"].(map[string]interface{})
	if regs2, _ := data2["sms_email_regs"].([]interface{}); len(regs2) != 0 {
		t.Fatalf("after soft-delete sms regs must be empty, got %d", len(regs2))
	}
}

// AC-3: bank-account PUT/DELETE (D3 hard-delete, không version_id).
func TestCustomerHandler_BankAccount_UpdateDelete(t *testing.T) {
	handler, svc := setupTestCustomerHandler()
	cust := seedCustomerForSub(t, svc, "KHBNK01", "001095888003")
	ctx := httptest.NewRequest(http.MethodPost, "/", nil).Context()
	bank := &entity.CustomerBankAccount{
		CustomerID: cust.CustomerID, AccountNumber: "0012345678",
		AccountHolder: "Sub Entity Test", BankCode: "VCB", BankName: "Vietcombank",
	}
	if err := svc.AddBankAccount(ctx, security.Actor{UserID: "1001", Role: "ROLE_MAKER"}, bank); err != nil {
		t.Fatalf("seed bank: %v", err)
	}
	mux := setupTestCustomerMux(handler)
	base := "/api/v1/backoffice/customers/" + cust.CustomerID +
		"/bank-accounts/" + strconv.FormatInt(bank.ID, 10)

	// PUT đổi BankName → 200.
	put := actorHeaders(httptest.NewRequest(http.MethodPut, base,
		strings.NewReader(`{"account_number":"0012345678","account_holder":"Sub Entity Test","bank_code":"VCB","bank_name":"BIDV","is_default":true}`)))
	pw := httptest.NewRecorder()
	mux.ServeHTTP(pw, put)
	if pw.Code != http.StatusOK {
		t.Fatalf("update bank: got %d, want 200: %s", pw.Code, pw.Body.String())
	}

	// DELETE → 200; detail bank_accounts rỗng.
	del := actorHeaders(httptest.NewRequest(http.MethodDelete, base, nil))
	dw := httptest.NewRecorder()
	mux.ServeHTTP(dw, del)
	if dw.Code != http.StatusOK {
		t.Fatalf("delete bank: got %d, want 200: %s", dw.Code, dw.Body.String())
	}
	gw := httptest.NewRecorder()
	mux.ServeHTTP(gw, actorHeaders(httptest.NewRequest(http.MethodGet, "/api/v1/backoffice/customers/"+cust.CustomerID, nil)))
	env := decodeCustomerEnvelope(t, gw)
	data, _ := env["data"].(map[string]interface{})
	if banks, _ := data["bank_accounts"].([]interface{}); len(banks) != 0 {
		t.Fatalf("after hard-delete bank_accounts must be empty, got %d", len(banks))
	}
}

// AC-4: authorized-person PUT (6 field mới) + version-guard 409 + DELETE.
func TestCustomerHandler_AuthorizedPerson_UpdateDelete_VersionGuard(t *testing.T) {
	handler, svc := setupTestCustomerHandler()
	cust := seedCustomerForSub(t, svc, "KHAUTH01", "001095888004")
	ctx := httptest.NewRequest(http.MethodPost, "/", nil).Context()
	auth := &entity.AuthorizedPerson{
		CustomerID: cust.CustomerID, IDNumber: "001095000999",
		FullName: "Nguyen Van B", Relationship: "Vo",
	}
	if err := svc.AddAuthorizedPerson(ctx, security.Actor{UserID: "1001", Role: "ROLE_MAKER"}, auth); err != nil {
		t.Fatalf("seed auth person: %v", err)
	}
	mux := setupTestCustomerMux(handler)
	base := "/api/v1/backoffice/customers/" + cust.CustomerID +
		"/authorized-persons/" + strconv.FormatInt(auth.ID, 10)

	// Version lệch → 409.
	bad := actorHeaders(httptest.NewRequest(http.MethodPut, base,
		strings.NewReader(`{"id_number":"001095000999","full_name":"Nguyen Van B","relationship":"Vo","phone_number":"0901000001","version_id":99}`)))
	bw := httptest.NewRecorder()
	mux.ServeHTTP(bw, bad)
	if bw.Code != http.StatusConflict {
		t.Fatalf("update auth stale version: got %d, want 409: %s", bw.Code, bw.Body.String())
	}

	// PUT 6 field mới (version=1 nếu entity trả về; Add set version 1) → 200.
	ok := actorHeaders(httptest.NewRequest(http.MethodPut, base,
		strings.NewReader(`{"id_number":"001095000999","full_name":"Nguyen Van B","relationship":"Vo","phone_number":"0901000001","address":"Ha Noi","id_issue_place":"CA Cau Giay","version_id":1}`)))
	ow := httptest.NewRecorder()
	mux.ServeHTTP(ow, ok)
	if ow.Code != http.StatusOK {
		t.Fatalf("update auth ok: got %d, want 200: %s", ow.Code, ow.Body.String())
	}

	// DELETE → 200; detail auth_persons rỗng.
	del := actorHeaders(httptest.NewRequest(http.MethodDelete, base, nil))
	dw := httptest.NewRecorder()
	mux.ServeHTTP(dw, del)
	if dw.Code != http.StatusOK {
		t.Fatalf("delete auth: got %d, want 200: %s", dw.Code, dw.Body.String())
	}
	gw := httptest.NewRecorder()
	mux.ServeHTTP(gw, actorHeaders(httptest.NewRequest(http.MethodGet, "/api/v1/backoffice/customers/"+cust.CustomerID, nil)))
	env := decodeCustomerEnvelope(t, gw)
	data, _ := env["data"].(map[string]interface{})
	if auths, _ := data["auth_persons"].([]interface{}); len(auths) != 0 {
		t.Fatalf("after hard-delete auth_persons must be empty, got %d", len(auths))
	}
}

// AC-3: expiry_date phải sau effective_date — client block, server reject 400.
func TestAuthorizedPerson_ExpiryAfterEffective(t *testing.T) {
	handler, svc := setupTestCustomerHandler()
	cust := seedCustomerForSub(t, svc, "KHEXP01", "001095888010")
	mux := setupTestCustomerMux(handler)
	base := "/api/v1/backoffice/customers/" + cust.CustomerID + "/authorized-persons"

	// POST với expiry < effective → 400.
	bad := actorHeaders(httptest.NewRequest(http.MethodPost, base,
		strings.NewReader(`{"id_number":"001095000910","full_name":"Expiry Bad","effective_date":"2025-01-01T00:00:00Z","expiry_date":"2024-12-31T00:00:00Z"}`)))
	bw := httptest.NewRecorder()
	mux.ServeHTTP(bw, bad)
	if bw.Code != http.StatusBadRequest {
		t.Fatalf("add expiry < effective: got %d, want 400: %s", bw.Code, bw.Body.String())
	}
	if !strings.Contains(bw.Body.String(), "expiry_date") {
		t.Fatalf("400 body must mention expiry_date: %s", bw.Body.String())
	}

	// POST với expiry = effective → 400 (phải SAU, không bằng).
	eq := actorHeaders(httptest.NewRequest(http.MethodPost, base,
		strings.NewReader(`{"id_number":"001095000911","full_name":"Expiry Eq","effective_date":"2025-01-01T00:00:00Z","expiry_date":"2025-01-01T00:00:00Z"}`)))
	ew := httptest.NewRecorder()
	mux.ServeHTTP(ew, eq)
	if ew.Code != http.StatusBadRequest {
		t.Fatalf("add expiry = effective: got %d, want 400: %s", ew.Code, ew.Body.String())
	}

	// POST với expiry > effective → 201.
	ok := actorHeaders(httptest.NewRequest(http.MethodPost, base,
		strings.NewReader(`{"id_number":"001095000912","full_name":"Expiry Ok","effective_date":"2025-01-01T00:00:00Z","expiry_date":"2025-06-30T00:00:00Z"}`)))
	ow := httptest.NewRecorder()
	mux.ServeHTTP(ow, ok)
	if ow.Code != http.StatusCreated {
		t.Fatalf("add expiry > effective: got %d, want 201: %s", ow.Code, ow.Body.String())
	}
}

// AC-2: GET /customers/lookup-by-id-number/{idNumber} — 200 với 6 field hoặc 404.
func TestAuthorizedPerson_LookupByIDNumber(t *testing.T) {
	handler, svc := setupTestCustomerHandler()
	// Seed KH để lookup match (Create luôn PENDING_KYC → Approve để ACTIVE).
	// Không SubmitToMXV: mock MXV sẽ ghi đè CustomerCode bằng MXV-*.
	cust := seedCustomerForSub(t, svc, "KHLOOK01", "001095888020")
	checker := security.Actor{UserID: "1002", Role: "ROLE_CHECKER"}
	if err := svc.ApproveCustomer(httptest.NewRequest(http.MethodPost, "/", nil).Context(), cust.CustomerID, checker, "OK"); err != nil {
		t.Fatalf("approve customer for ACTIVE: %v", err)
	}
	mux := setupTestCustomerMux(handler)

	// Lookup id_number tồn tại + ACTIVE → 200 với customer_code_ref.
	ok := actorHeaders(httptest.NewRequest(http.MethodGet,
		"/api/v1/backoffice/customers/lookup-by-id-number?id_number=001095888020", nil))
	ow := httptest.NewRecorder()
	mux.ServeHTTP(ow, ok)
	if ow.Code != http.StatusOK {
		t.Fatalf("lookup hit: got %d, want 200: %s", ow.Code, ow.Body.String())
	}
	env := decodeCustomerEnvelope(t, ow)
	data, _ := env["data"].(map[string]interface{})
	if data["customer_code_ref"] != "KHLOOK01" {
		t.Fatalf("customer_code_ref: got %v, want KHLOOK01", data["customer_code_ref"])
	}
	if data["full_name"] != "Sub Entity Test" {
		t.Fatalf("full_name: got %v", data["full_name"])
	}

	// Lookup id_number không tồn tại → 404.
	miss := actorHeaders(httptest.NewRequest(http.MethodGet,
		"/api/v1/backoffice/customers/lookup-by-id-number?id_number=000000000000", nil))
	mw := httptest.NewRecorder()
	mux.ServeHTTP(mw, miss)
	if mw.Code != http.StatusNotFound {
		t.Fatalf("lookup miss: got %d, want 404: %s", mw.Code, mw.Body.String())
	}
}

// AC-5: online-service + commodity-registrations PUT/DELETE.
func TestCustomerHandler_OnlineServiceAndCommodity_UpdateDelete(t *testing.T) {
	handler, svc := setupTestCustomerHandler()
	cust := seedCustomerForSub(t, svc, "KHSVC01", "001095888005")
	ctx := httptest.NewRequest(http.MethodPost, "/", nil).Context()
	actor := security.Actor{UserID: "1001", Role: "ROLE_MAKER"}
	osvc := &entity.OnlineService{
		CustomerID: cust.CustomerID, ServiceType: "TRADING",
		AuthMethod: "OTP", Status: "ACTIVE",
	}
	if err := svc.RegisterOnlineService(ctx, actor, osvc); err != nil {
		t.Fatalf("seed online service: %v", err)
	}
	creg := &entity.CommodityRegistration{
		CustomerID: cust.CustomerID, CommodityGroup: "KIM_LOAI", CommodityCode: "ZCE",
	}
	if err := svc.RegisterCommodity(ctx, actor, creg); err != nil {
		t.Fatalf("seed commodity: %v", err)
	}
	mux := setupTestCustomerMux(handler)
	base := "/api/v1/backoffice/customers/" + cust.CustomerID

	// Online service PUT AuthMethod PIN → 200; DELETE → 200.
	osPut := actorHeaders(httptest.NewRequest(http.MethodPut,
		base+"/online-services/"+strconv.FormatInt(osvc.ID, 10),
		strings.NewReader(`{"service_type":"TRADING","auth_method":"PIN","status":"ACTIVE"}`)))
	opw := httptest.NewRecorder()
	mux.ServeHTTP(opw, osPut)
	if opw.Code != http.StatusOK {
		t.Fatalf("update online service: got %d, want 200: %s", opw.Code, opw.Body.String())
	}
	osDel := actorHeaders(httptest.NewRequest(http.MethodDelete,
		base+"/online-services/"+strconv.FormatInt(osvc.ID, 10), nil))
	odw := httptest.NewRecorder()
	mux.ServeHTTP(odw, osDel)
	if odw.Code != http.StatusOK {
		t.Fatalf("delete online service: got %d, want 200: %s", odw.Code, odw.Body.String())
	}

	// Commodity PUT group NONG_SAN → 200; DELETE → 200.
	cPut := actorHeaders(httptest.NewRequest(http.MethodPut,
		base+"/commodity-registrations/"+strconv.FormatInt(creg.ID, 10),
		strings.NewReader(`{"commodity_group":"NONG_SAN","commodity_code":"CLE"}`)))
	cpw := httptest.NewRecorder()
	mux.ServeHTTP(cpw, cPut)
	if cpw.Code != http.StatusOK {
		t.Fatalf("update commodity: got %d, want 200: %s", cpw.Code, cpw.Body.String())
	}
	cDel := actorHeaders(httptest.NewRequest(http.MethodDelete,
		base+"/commodity-registrations/"+strconv.FormatInt(creg.ID, 10), nil))
	cdw := httptest.NewRecorder()
	mux.ServeHTTP(cdw, cDel)
	if cdw.Code != http.StatusOK {
		t.Fatalf("delete commodity: got %d, want 200: %s", cdw.Code, cdw.Body.String())
	}

	// Detail → cả 2 array rỗng.
	gw := httptest.NewRecorder()
	mux.ServeHTTP(gw, actorHeaders(httptest.NewRequest(http.MethodGet, base, nil)))
	env := decodeCustomerEnvelope(t, gw)
	data, _ := env["data"].(map[string]interface{})
	if svcs, _ := data["services"].([]interface{}); len(svcs) != 0 {
		t.Fatalf("services after delete: got %d, want 0", len(svcs))
	}
	if regs, _ := data["commodities"].([]interface{}); len(regs) != 0 {
		t.Fatalf("commodities after delete: got %d, want 0", len(regs))
	}
}

// AC-6: multipart upload happy path (image/png → 201 + serve 200).
func TestCustomerHandler_UploadDocument_Multipart(t *testing.T) {
	handler, svc := setupTestCustomerHandler()
	cust := seedCustomerForSub(t, svc, "KHUPL01", "001095888006")
	mux := setupTestCustomerMux(handler)

	// Tách thư mục upload khỏi repo (D7: 10MB, image/*).
	t.Setenv("FCUSTOMER_UPLOAD_DIR", t.TempDir())

	// Happy path: PNG 1x1.
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("file", "cccd_front.png")
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := fw.Write([]byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}); err != nil {
		t.Fatalf("write png bytes: %v", err)
	}
	if err := mw.WriteField("doc_type", "CCCD_FRONT"); err != nil {
		t.Fatalf("write doc_type: %v", err)
	}
	mw.Close()

	up := actorHeaders(httptest.NewRequest(http.MethodPost,
		"/api/v1/backoffice/customers/"+cust.CustomerID+"/documents/upload", &buf))
	up.Header.Set("Content-Type", mw.FormDataContentType())
	uw := httptest.NewRecorder()
	mux.ServeHTTP(uw, up)
	if uw.Code != http.StatusCreated {
		t.Fatalf("upload: got %d, want 201: %s", uw.Code, uw.Body.String())
	}
	env := decodeCustomerEnvelope(t, uw)
	data, _ := env["data"].(map[string]interface{})
	docID := int64(data["document_id"].(float64))
	serveURL, _ := data["url"].(string)
	if !strings.Contains(serveURL, strconv.FormatInt(docID, 10)) {
		t.Fatalf("serve url mismatch: %v", serveURL)
	}

	// Serve → 200 + Content-Type image/png.
	srv := actorHeaders(httptest.NewRequest(http.MethodGet,
		"/api/v1/backoffice/customers/"+cust.CustomerID+"/documents/"+strconv.FormatInt(docID, 10)+"/file", nil))
	sw := httptest.NewRecorder()
	mux.ServeHTTP(sw, srv)
	if sw.Code != http.StatusOK {
		t.Fatalf("serve file: got %d, want 200: %s", sw.Code, sw.Body.String())
	}
	if ct := sw.Header().Get("Content-Type"); ct != "image/png" {
		t.Fatalf("serve content-type: got %q, want image/png", ct)
	}

	// Reject: text/plain → 400.
	var buf2 bytes.Buffer
	mw2 := multipart.NewWriter(&buf2)
	fw2, _ := mw2.CreateFormFile("file", "note.txt")
	fw2.Write([]byte("plain text"))
	mw2.WriteField("doc_type", "OTHER")
	mw2.Close()
	bad := actorHeaders(httptest.NewRequest(http.MethodPost,
		"/api/v1/backoffice/customers/"+cust.CustomerID+"/documents/upload", &buf2))
	bad.Header.Set("Content-Type", mw2.FormDataContentType())
	bw := httptest.NewRecorder()
	mux.ServeHTTP(bw, bad)
	if bw.Code != http.StatusBadRequest {
		t.Fatalf("non-image upload: got %d, want 400: %s", bw.Code, bw.Body.String())
	}
}

// AC-7: detail trả đủ 9 arrays (customer, documents, bank, auth, services, commodities, signatures, sms_email_regs + sub_accounts nếu có).
func TestCustomerHandler_GetCustomerDetail_AllArrays(t *testing.T) {
	handler, svc := setupTestCustomerHandler()
	cust := seedCustomerForSub(t, svc, "KHFULL01", "001095888007")
	ctx := httptest.NewRequest(http.MethodPost, "/", nil).Context()
	actor := security.Actor{UserID: "1001", Role: "ROLE_MAKER"}
	svc.AddBankAccount(ctx, actor, &entity.CustomerBankAccount{
		CustomerID: cust.CustomerID, AccountNumber: "0011112222", AccountHolder: "Full",
		BankCode: "VCB", BankName: "Vietcombank",
	})
	svc.AddAuthorizedPerson(ctx, actor, &entity.AuthorizedPerson{
		CustomerID: cust.CustomerID, IDNumber: "001095111222", FullName: "Person C", Relationship: "Anh",
	})
	svc.RegisterOnlineService(ctx, actor, &entity.OnlineService{
		CustomerID: cust.CustomerID, ServiceType: "TRADING", AuthMethod: "OTP", Status: "ACTIVE",
	})
	svc.RegisterCommodity(ctx, actor, &entity.CommodityRegistration{
		CustomerID: cust.CustomerID, CommodityGroup: "KIM_LOAI", CommodityCode: "ZCE",
	})
	svc.AddSignature(ctx, actor, &entity.CustomerSignature{
		CustomerID: cust.CustomerID, ImageURL: "/uploads/full-sig.png",
	})
	svc.AddSMSEmailReg(ctx, actor, &entity.CustomerSMSEmailReg{
		CustomerID: cust.CustomerID, TemplateCode: "SMS_THONG_BAO",
		TemplateName: "Thông báo", Channel: "SMS", Period: "Thang",
	})

	mux := setupTestCustomerMux(handler)
	gw := httptest.NewRecorder()
	mux.ServeHTTP(gw, actorHeaders(httptest.NewRequest(http.MethodGet,
		"/api/v1/backoffice/customers/"+cust.CustomerID, nil)))
	env := decodeCustomerEnvelope(t, gw)
	data, _ := env["data"].(map[string]interface{})
	for _, key := range []string{"customer", "documents", "bank_accounts", "auth_persons",
		"services", "commodities", "signatures", "sms_email_regs", "sub_accounts"} {
		if _, ok := data[key]; !ok {
			t.Fatalf("detail missing key %q", key)
		}
	}
	// Non-empty cho các array vừa seed.
	for _, key := range []string{"bank_accounts", "auth_persons", "services", "commodities", "signatures", "sms_email_regs"} {
		arr, _ := data[key].([]interface{})
		if len(arr) != 1 {
			t.Fatalf("detail %s: got %d items, want 1", key, len(arr))
		}
	}
	// customer object đầy đủ code + status.
	c, _ := data["customer"].(map[string]interface{})
	if c["customer_code"] != "KHFULL01" {
		t.Fatalf("detail customer_code: got %v", c["customer_code"])
	}
}

// --- 09-57: SubAccount CRUD (AC-2/3/4/5) --------------------------------------

// seedAccountTypeForSub ghi 1 account_type vào pcRepo RAM — AC-5: handler
// từ chối account_type_id không có thật, nên test tạo phải seed trước.
func seedAccountTypeForSub(t *testing.T, pcRepo *persistence.InMemoryProductConfigRepository, id string) {
	t.Helper()
	if err := pcRepo.SaveAccountType(httptest.NewRequest(http.MethodGet, "/", nil).Context(), &entity.AccountTypeConfig{
		ID:              id,
		AccountTypeCode: id,
		AccountTypeName: "Loại hình " + id,
		Status:          "ACTIVE",
	}); err != nil {
		t.Fatalf("seed account type %s: %v", id, err)
	}
}

// TestCustomerHandler_SubAccountCRUD bao phủ vòng đời tiểu khoản qua HTTP:
// tạo (server sinh số hiệu + version 1), tạo thứ 2, chặn loại hình không có
// thật, cập nhật theo version-guard (409 khi lệch), xóa mềm (CLOSED).
func TestCustomerHandler_SubAccountCRUD(t *testing.T) {
	mux, _, svc, _, pcRepo := setupTestCustomerLaneWithRepo()
	seedAccountTypeForSub(t, pcRepo, "ACC01")
	cust := seedCustomerForSub(t, svc, "KHSUB01", "001095889001")
	base := "/api/v1/backoffice/customers/" + cust.CustomerID + "/sub-accounts"
	ctx := httptest.NewRequest(http.MethodGet, "/", nil).Context()

	// AC-2: POST hợp lệ → 201, sinh sub_account_no={code}-1 + account_number
	// = customer_code server-side, version_id=1, 11 cột mới round-trip.
	createBody := `{
		"account_type_id": "ACC01",
		"sub_account_type": "STANDARD",
		"account_type": "MARGIN",
		"account_sub_type": "NORMAL",
		"sub_account_name": "TK tao 1",
		"mxv_account_type_id": "MXV01",
		"margin_group": "MG1",
		"limit_group": "LG1",
		"safe_ratio": "0.35",
		"warning_ratio": "0.30",
		"liquidation_ratio": "0.25",
		"mxv_safe_ratio": "0.40",
		"mxv_warning_ratio": "0.38",
		"mxv_liquidation_ratio": "0.30"
	}`
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, actorHeaders(httptest.NewRequest(http.MethodPost, base, strings.NewReader(createBody))))
	if w.Code != http.StatusCreated {
		t.Fatalf("create sub-account: got %d, want 201: %s", w.Code, w.Body.String())
	}
	env := decodeCustomerEnvelope(t, w)
	created, _ := env["data"].(map[string]interface{})
	if created["sub_account_no"] != "KHSUB01-1" {
		t.Fatalf("sub_account_no: got %v, want KHSUB01-1", created["sub_account_no"])
	}
	if created["account_number"] != "KHSUB01" {
		t.Fatalf("account_number: got %v, want KHSUB01", created["account_number"])
	}
	if created["version_id"] != float64(1) {
		t.Fatalf("version_id: got %v, want 1", created["version_id"])
	}

	// AC-3: tạo thứ 2 → hậu tố -2 (N = số tiểu khoản hiện có + 1).
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, actorHeaders(httptest.NewRequest(http.MethodPost, base,
		strings.NewReader(`{"account_type_id":"ACC01","sub_account_type":"NANO"}`))))
	if w.Code != http.StatusCreated {
		t.Fatalf("create 2nd sub-account: got %d: %s", w.Code, w.Body.String())
	}
	env = decodeCustomerEnvelope(t, w)
	if no, _ := env["data"].(map[string]interface{})["sub_account_no"].(string); no != "KHSUB01-2" {
		t.Fatalf("2nd sub_account_no: got %v, want KHSUB01-2", env["data"])
	}

	// AC-5: account_type_id không tồn tại → 400 ERR_CUST_001.
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, actorHeaders(httptest.NewRequest(http.MethodPost, base,
		strings.NewReader(`{"account_type_id":"KHONGCOTAIKHOAN","sub_account_type":"STANDARD"}`))))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("unknown account_type_id: got %d, want 400", w.Code)
	}
	if env = decodeCustomerEnvelope(t, w); env["code"] != ErrCodeCustomerValidation {
		t.Fatalf("unknown account_type_id code: got %v, want %s", env["code"], ErrCodeCustomerValidation)
	}

	// AC-5: account_type_id rỗng → 400 (required).
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, actorHeaders(httptest.NewRequest(http.MethodPost, base,
		strings.NewReader(`{"sub_account_type":"STANDARD"}`))))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("empty account_type_id: got %d, want 400: %s", w.Code, w.Body.String())
	}
	if env = decodeCustomerEnvelope(t, w); env["code"] != ErrCodeCustomerValidation {
		t.Fatalf("empty account_type_id code: got %v, want %s", env["code"], ErrCodeCustomerValidation)
	}

	// AC-4: PUT version sai (1, đã lưu là 1 nhưng body gửi 0) → 409 ERR_CUST_004.
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, actorHeaders(httptest.NewRequest(http.MethodPut,
		base+"/KHSUB01-1",
		strings.NewReader(`{"sub_account_type":"STANDARD","account_type_id":"ACC01","version_id":0}`))))
	if w.Code != http.StatusConflict {
		t.Fatalf("put stale version: got %d, want 409: %s", w.Code, w.Body.String())
	}
	if env = decodeCustomerEnvelope(t, w); env["code"] != ErrCodeCustomerConflict {
		t.Fatalf("put stale version code: got %v, want %s", env["code"], ErrCodeCustomerConflict)
	}

	// AC-4: PUT version đúng (1) → 200, version_id nhảy lên 2, đổi tên.
	// PUT là full-replace (RAM copy struct, PG ghi toàn cột) — body gửi đủ
	// row đang có + version_id, đúng cách modal Sửa phía web sẽ gửi.
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, actorHeaders(httptest.NewRequest(http.MethodPut,
		base+"/KHSUB01-1",
		strings.NewReader(`{
			"sub_account_type":"STANDARD","account_type_id":"ACC01",
			"account_type":"MARGIN","account_sub_type":"NORMAL",
			"sub_account_name":"TK doi ten","status":"ACTIVE",
			"mxv_account_type_id":"MXV01",
			"mxv_safe_ratio":"0.40","mxv_warning_ratio":"0.38","mxv_liquidation_ratio":"0.30",
			"safe_ratio":"0.35","warning_ratio":"0.30","liquidation_ratio":"0.25",
			"margin_group":"MG1","limit_group":"LG1",
			"version_id":1
		}`))))
	if w.Code != http.StatusOK {
		t.Fatalf("put ok version: got %d: %s", w.Code, w.Body.String())
	}
	env = decodeCustomerEnvelope(t, w)
	updated, _ := env["data"].(map[string]interface{})
	if updated["version_id"] != float64(2) {
		t.Fatalf("after put version_id: got %v, want 2", updated["version_id"])
	}

	// Detail round-trip: 11 cột mới + status ACTIVE còn nguyên sau PUT.
	detail, err := svc.GetCustomerDetail(ctx, cust.CustomerID)
	if err != nil {
		t.Fatalf("detail: %v", err)
	}
	var got *entity.SubAccount
	for _, sa := range detail.SubAccounts {
		if sa.SubAccountNo == "KHSUB01-1" {
			got = sa
		}
	}
	if got == nil {
		t.Fatalf("detail missing KHSUB01-1")
	}
	if got.SubAccountName == nil || *got.SubAccountName != "TK doi ten" {
		t.Fatalf("sub_account_name round-trip: got %v", got.SubAccountName)
	}
	if got.MXVAccountTypeID == nil || *got.MXVAccountTypeID != "MXV01" {
		t.Fatalf("mxv_account_type_id round-trip: got %v", got.MXVAccountTypeID)
	}
	if got.SafeRatio == nil || !got.SafeRatio.Equal(mustDec(t, "0.35")) {
		t.Fatalf("safe_ratio round-trip: got %v", got.SafeRatio)
	}
	if got.Status != "ACTIVE" || got.VersionID != 2 {
		t.Fatalf("status/version after put: %s/%d", got.Status, got.VersionID)
	}

	// AC-7: DELETE → 200; detail thấy CLOSED (không xóa cứng).
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, actorHeaders(httptest.NewRequest(http.MethodDelete, base+"/KHSUB01-1", nil)))
	if w.Code != http.StatusOK {
		t.Fatalf("delete: got %d: %s", w.Code, w.Body.String())
	}
	detail, err = svc.GetCustomerDetail(ctx, cust.CustomerID)
	if err != nil {
		t.Fatalf("detail after delete: %v", err)
	}
	for _, sa := range detail.SubAccounts {
		if sa.SubAccountNo == "KHSUB01-1" && sa.Status != "CLOSED" {
			t.Fatalf("deleted sub-account status: got %s, want CLOSED", sa.Status)
		}
	}
}

// mustDec parse decimal từ string cho assert round-trip (panic-free: Fatal).
func mustDec(t *testing.T, s string) decimal.Decimal {
	t.Helper()
	d, err := decimal.NewFromString(s)
	if err != nil {
		t.Fatalf("parse decimal %q: %v", s, err)
	}
	return d
}

// --- 09-68: lane DC01 — Submit MXV sinh GD chờ duyệt (HDSD §2.3.2) -------------

// seedPendingKYC tạo KH PENDING_KYC trực tiếp qua svc (không qua GD 9999).
func seedPendingKYC(t *testing.T, svc *customer.CustomerService, code, idNum string) *entity.Customer {
	t.Helper()
	dob := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	ctx := httptest.NewRequest(http.MethodGet, "/", nil).Context()
	cust, err := svc.CreateCustomer(ctx, customer.CreateCustomerRequest{
		CustomerCode: code, FullName: "DC01 Seed", DOB: &dob,
		CustomerType: entity.CustomerTypeIndividual, IDType: "CCCD",
		IDNumber: idNum, Email: code + "@example.com",
		Actor: security.Actor{UserID: "1001", Role: "ROLE_MAKER"},
	})
	if err != nil {
		t.Fatalf("seed customer: %v", err)
	}
	return cust
}

// AC-1: Submit MXV → sinh GD DC01 PENDING, customer vẫn PENDING_KYC.
func TestCustomerHandler_SubmitToMXV_SinhDC01Pending(t *testing.T) {
	mux, _, svc, _ := setupTestCustomerLane()
	cust := seedPendingKYC(t, svc, "KHDC01A", "001095888001")

	req := httptest.NewRequest(http.MethodPost, "/api/v1/backoffice/customers/"+cust.CustomerID+"/submit", nil)
	req.Header.Set("X-User-ID", "1001")
	req.Header.Set("X-User-Role", "ROLE_MAKER")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("submit expected 201, got %d: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	data, _ := resp["data"].(map[string]interface{})
	if data["trans_code"] != "DC01" {
		t.Errorf("trans_code: got %v, want DC01", data["trans_code"])
	}
	if data["entity_type"] != "SUB_ACCOUNT" {
		t.Errorf("entity_type: got %v, want SUB_ACCOUNT", data["entity_type"])
	}
	if data["status"] != "PENDING" {
		t.Errorf("status: got %v, want PENDING", data["status"])
	}

	// customer vẫn PENDING_KYC (chưa push MXV).
	detail, err := svc.GetCustomerDetail(httptest.NewRequest(http.MethodGet, "/", nil).Context(), cust.CustomerID)
	if err != nil {
		t.Fatal(err)
	}
	if detail.Customer.Status != string(entity.CustomerStatusPendingKYC) {
		t.Errorf("customer status: got %s, want PENDING_KYC", detail.Customer.Status)
	}
}

// AC-5: ensureNoPending — chỉ 1 DC01 PENDING/sub_account, submit lần 2 → 409.
func TestCustomerHandler_SubmitToMXV_EnsureNoPending409(t *testing.T) {
	mux, _, svc, _ := setupTestCustomerLane()
	cust := seedPendingKYC(t, svc, "KHDC01B", "001095888002")

	req := httptest.NewRequest(http.MethodPost, "/api/v1/backoffice/customers/"+cust.CustomerID+"/submit", nil)
	req.Header.Set("X-User-ID", "1001")
	req.Header.Set("X-User-Role", "ROLE_MAKER")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("first submit expected 201, got %d: %s", w.Code, w.Body.String())
	}

	// submit lần 2 → 409.
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/backoffice/customers/"+cust.CustomerID+"/submit", nil)
	req2.Header.Set("X-User-ID", "1001")
	req2.Header.Set("X-User-Role", "ROLE_MAKER")
	w2 := httptest.NewRecorder()
	mux.ServeHTTP(w2, req2)
	if w2.Code != http.StatusConflict {
		t.Fatalf("second submit expected 409, got %d: %s", w2.Code, w2.Body.String())
	}
}

// AC-3: Checker approve DC01 → push MXV thật (MockMXVClient trả "MXV-{id}").
func TestCustomerHandler_ApproveDC01_PushMXV(t *testing.T) {
	mux, _, svc, _ := setupTestCustomerLane()
	cust := seedPendingKYC(t, svc, "KHDC01C", "001095888003")

	// Maker submit DC01.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/backoffice/customers/"+cust.CustomerID+"/submit", nil)
	req.Header.Set("X-User-ID", "1001")
	req.Header.Set("X-User-Role", "ROLE_MAKER")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("submit expected 201, got %d: %s", w.Code, w.Body.String())
	}
	txID := mustTxID(t, w)

	// Checker approve qua params/approvals.
	apprBody := `{"action":"APPROVED","note":"ok"}`
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/backoffice/params/approvals/"+txID+"/approve", bytes.NewReader([]byte(apprBody)))
	req2.Header.Set("X-User-ID", "2001")
	req2.Header.Set("X-User-Role", "ROLE_CHECKER")
	w2 := httptest.NewRecorder()
	mux.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("approve expected 200, got %d: %s", w2.Code, w2.Body.String())
	}

	// customer.CustomerCode đã đổi sang "MXV-{id}" (MockMXVClient).
	detail, err := svc.GetCustomerDetail(httptest.NewRequest(http.MethodGet, "/", nil).Context(), cust.CustomerID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(detail.Customer.CustomerCode, "MXV-") {
		t.Errorf("customer_code after approve: got %s, want MXV-*", detail.Customer.CustomerCode)
	}
}

// AC-2: SoD — Maker tự duyệt DC01 → 403.
func TestCustomerHandler_ApproveDC01_SoD_MakerCannotSelfApprove(t *testing.T) {
	mux, _, svc, _ := setupTestCustomerLane()
	cust := seedPendingKYC(t, svc, "KHDC01D", "001095888004")

	req := httptest.NewRequest(http.MethodPost, "/api/v1/backoffice/customers/"+cust.CustomerID+"/submit", nil)
	req.Header.Set("X-User-ID", "1001")
	req.Header.Set("X-User-Role", "ROLE_MAKER")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("submit expected 201, got %d: %s", w.Code, w.Body.String())
	}
	txID := mustTxID(t, w)

	// Cùng user 1001 (Maker) tự approve → 403 SoD.
	apprBody := `{"action":"APPROVED","note":"self"}`
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/backoffice/params/approvals/"+txID+"/approve", bytes.NewReader([]byte(apprBody)))
	req2.Header.Set("X-User-ID", "1001")
	req2.Header.Set("X-User-Role", "ROLE_MAKER")
	w2 := httptest.NewRecorder()
	mux.ServeHTTP(w2, req2)
	if w2.Code != http.StatusForbidden {
		t.Fatalf("self-approve expected 403, got %d: %s", w2.Code, w2.Body.String())
	}
}

// AC-4: Reject DC01 → flip REJECTED, không push MXV.
func TestCustomerHandler_RejectDC01_FlipRejected(t *testing.T) {
	mux, _, svc, _ := setupTestCustomerLane()
	cust := seedPendingKYC(t, svc, "KHDC01E", "001095888005")

	req := httptest.NewRequest(http.MethodPost, "/api/v1/backoffice/customers/"+cust.CustomerID+"/submit", nil)
	req.Header.Set("X-User-ID", "1001")
	req.Header.Set("X-User-Role", "ROLE_MAKER")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("submit expected 201, got %d: %s", w.Code, w.Body.String())
	}
	txID := mustTxID(t, w)

	// Checker reject.
	rejBody := `{"action":"REJECTED","reason":"thiếu giấy tờ"}`
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/backoffice/params/approvals/"+txID+"/reject", bytes.NewReader([]byte(rejBody)))
	req2.Header.Set("X-User-ID", "2001")
	req2.Header.Set("X-User-Role", "ROLE_CHECKER")
	w2 := httptest.NewRecorder()
	mux.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("reject expected 200, got %d: %s", w2.Code, w2.Body.String())
	}

	// customer vẫn PENDING_KYC (không push, không revert).
	detail, err := svc.GetCustomerDetail(httptest.NewRequest(http.MethodGet, "/", nil).Context(), cust.CustomerID)
	if err != nil {
		t.Fatal(err)
	}
	if detail.Customer.Status != string(entity.CustomerStatusPendingKYC) {
		t.Errorf("customer status after reject: got %s, want PENDING_KYC", detail.Customer.Status)
	}
	if strings.HasPrefix(detail.Customer.CustomerCode, "MXV-") {
		t.Errorf("customer_code should NOT change after reject, got %s", detail.Customer.CustomerCode)
	}
}
