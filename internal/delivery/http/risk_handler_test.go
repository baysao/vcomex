package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/usecase/risk"
)

func newRiskTestMux() *http.ServeMux {
	mux := http.NewServeMux()
	NewRiskHandler(risk.NewRiskService(inmemory.NewInMemoryRiskRepository(), nil)).Register(mux)
	return mux
}

// riskDo gọi route với vai trò tự chọn — cần để kiểm tra 403 với MAKER.
func riskDo(t *testing.T, mux *http.ServeMux, method, path string, body any, role string) (int, map[string]any) {
	t.Helper()
	var rdr *bytes.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		rdr = bytes.NewReader(raw)
	} else {
		rdr = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, rdr)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", "risk-1")
	req.Header.Set("X-User-Role", role)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	var out map[string]any
	if rr.Body.Len() > 0 {
		if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
			return rr.Code, map[string]any{"_raw": rr.Body.String()}
		}
	}
	return rr.Code, out
}

func riskDoAdmin(t *testing.T, mux *http.ServeMux, method, path string, body any) (int, map[string]any) {
	t.Helper()
	return riskDo(t, mux, method, path, body, string(entity.UserRoleAdmin))
}

const riskBase = "/api/v1/backoffice/risk"

// ── envelope + phân quyền ─────────────────────────────────────────────────────

// AC: mọi route trả envelope §1.3 đủ khoá, và MAKER bị chặn 403 (bug 09-26:
// service so với "ROLE_ADMIN" trong khi token phát "ADMIN" ⇒ 403 với token
// thật nhưng xanh với test tự dựng).
func TestRiskHandler_EnvelopeAndRoleGate(t *testing.T) {
	mux := newRiskTestMux()

	code, body := riskDoAdmin(t, mux, "GET", riskBase+"/account-status", nil)
	if code != http.StatusOK {
		t.Fatalf("GET account-status = %d, want 200 (%s)", code, bodyString(body))
	}
	envelopeOK(t, body)

	code, body = riskDoAdmin(t, mux, "GET", riskBase+"/margin-violations", nil)
	if code != http.StatusOK {
		t.Fatalf("GET margin-violations = %d, want 200 (%s)", code, bodyString(body))
	}
	envelopeOK(t, body)

	// Token thật (`ADMIN`) phải đi qua — đây là hợp đồng bị dính bug.
	for _, role := range []string{entity.UserRoleAdmin, entity.UserRoleRiskManager} {
		if c, b := riskDo(t, mux, "GET", riskBase+"/account-status", nil, role); c != http.StatusOK {
			t.Errorf("vai trò %q bị chặn oan: %d (%s)", role, c, bodyString(b))
		}
	}
	// MAKER không được xem số dư / tỷ lệ ký quỹ.
	for _, path := range []string{
		riskBase + "/account-status",
		riskBase + "/account-status/0001-01",
		riskBase + "/margin-violations",
		riskBase + "/margin-violations/vio-1",
		riskBase + "/violations/vio-1/pending-cancels",
		riskBase + "/violations/vio-1/force-closures",
	} {
		c, b := riskDo(t, mux, "GET", path, nil, entity.UserRoleMaker)
		if c != http.StatusForbidden {
			t.Errorf("MAKER đọc %s = %d, want 403 (%s)", path, c, bodyString(b))
			continue
		}
		envelopeOK(t, b)
	}

	// Ghi cũng phải chặn.
	c, b := riskDo(t, mux, "PUT", riskBase+"/violations/vio-1/pending-cancels/c1/status",
		map[string]string{"status": "CANCELLED"}, entity.UserRoleMaker)
	if c != http.StatusForbidden {
		t.Errorf("MAKER ghi trạng thái = %d, want 403 (%s)", c, bodyString(b))
	}
}

// ── vòng tròn tạo → đọc ───────────────────────────────────────────────────────

func TestRiskHandler_CreateAndReadViolation(t *testing.T) {
	mux := newRiskTestMux()

	code, body := riskDoAdmin(t, mux, "POST", riskBase+"/margin-violations", map[string]any{
		"sub_account_id":        "00010001-01",
		"violation_type":        "MXV_CALL_MARGIN",
		"af_ratio_at_violation": "78.25",
	})
	if code != http.StatusCreated {
		t.Fatalf("POST margin-violations = %d, want 201 (%s)", code, bodyString(body))
	}
	envelopeOK(t, body)
	id, _ := body["data"].(map[string]any)["id"].(string)
	if id == "" {
		t.Fatalf("201 phải trả id để đọc lại: %s", bodyString(body))
	}

	code, body = riskDoAdmin(t, mux, "GET", riskBase+"/margin-violations", nil)
	if code != http.StatusOK {
		t.Fatalf("GET list = %d", code)
	}
	items, _ := body["data"].([]any)
	if len(items) != 1 {
		t.Fatalf("danh sách có %d phiếu, cần 1 (%s)", len(items), bodyString(body))
	}

	// Lọc theo trạng thái: service gán PENDING nên phải lọc trúng.
	code, body = riskDoAdmin(t, mux, "GET", riskBase+"/margin-violations?status=PENDING", nil)
	if code != http.StatusOK {
		t.Fatalf("GET lọc = %d", code)
	}
	if items, _ := body["data"].([]any); len(items) != 1 {
		t.Errorf("lọc PENDING ra %d phiếu, cần 1", len(items))
	}
	code, body = riskDoAdmin(t, mux, "GET", riskBase+"/margin-violations?status=RESOLVED", nil)
	if code != http.StatusOK {
		t.Fatalf("GET lọc RESOLVED = %d", code)
	}
	if items, _ := body["data"].([]any); len(items) != 0 {
		t.Errorf("lọc RESOLVED ra %d phiếu, cần 0", len(items))
	}

	code, body = riskDoAdmin(t, mux, "GET", riskBase+"/margin-violations/"+id, nil)
	if code != http.StatusOK {
		t.Fatalf("GET by id = %d, want 200 (%s)", code, bodyString(body))
	}
	// Rule #1: tỷ lệ phải là chuỗi decimal, không phải float JSON.
	if raw := body["data"].(map[string]any)["af_ratio_at_violation"]; raw != "78.25" {
		t.Errorf("af_ratio_at_violation = %v (%T), cần chuỗi \"78.25\"", raw, raw)
	}

	// Không tồn tại → 404 + envelope.
	code, body = riskDoAdmin(t, mux, "GET", riskBase+"/margin-violations/khong-co", nil)
	if code != http.StatusNotFound {
		t.Errorf("GET id không tồn tại = %d, want 404 (%s)", code, bodyString(body))
	}
	envelopeOK(t, body)
}

// ── validate ở biên ───────────────────────────────────────────────────────────

func TestRiskHandler_BoundaryValidation(t *testing.T) {
	mux := newRiskTestMux()

	cases := []struct {
		name string
		body map[string]any
	}{
		{"thiếu sub_account_id", map[string]any{"violation_type": "MXV_CALL_MARGIN", "af_ratio_at_violation": "78"}},
		{"violation_type lạ", map[string]any{"sub_account_id": "0001-01", "violation_type": "KHONG_CO", "af_ratio_at_violation": "78"}},
		{"tỷ lệ dạng float JSON", map[string]any{"sub_account_id": "0001-01", "violation_type": "MXV_CALL_MARGIN", "af_ratio_at_violation": 78.5}},
		{"tỷ lệ không phải số", map[string]any{"sub_account_id": "0001-01", "violation_type": "MXV_CALL_MARGIN", "af_ratio_at_violation": "abc"}},
	}
	for _, tc := range cases {
		code, body := riskDoAdmin(t, mux, "POST", riskBase+"/margin-violations", tc.body)
		if code != http.StatusBadRequest {
			t.Errorf("%s: = %d, want 400 (%s)", tc.name, code, bodyString(body))
			continue
		}
		envelopeOK(t, body)
	}

	// Trạng thái hạng mục ngoài CHECK phải bị chặn ở biên.
	for _, path := range []string{
		riskBase + "/violations/vio-1/pending-cancels/c1/status",
		riskBase + "/violations/vio-1/force-closures/p1/status",
	} {
		code, body := riskDoAdmin(t, mux, "PUT", path, map[string]string{"status": "BAO_NHEM"})
		if code != http.StatusBadRequest {
			t.Errorf("PUT %s status sai = %d, want 400 (%s)", path, code, bodyString(body))
		}
	}
}

// ── hạng mục con ──────────────────────────────────────────────────────────────

func TestRiskHandler_PendingCancelsAndForceClosures(t *testing.T) {
	mux := newRiskTestMux()

	// Hai route đọc hạng mục phải trả 200 với danh sách rỗng (chưa có dữ liệu)
	// chứ không phải 404 — repo trả slice rỗng, đó là hợp lệ.
	for _, path := range []string{
		riskBase + "/violations/vio-1/pending-cancels",
		riskBase + "/violations/vio-1/force-closures",
	} {
		code, body := riskDoAdmin(t, mux, "GET", path, nil)
		if code != http.StatusOK {
			t.Errorf("GET %s = %d, want 200 (%s)", path, code, bodyString(body))
			continue
		}
		if items, ok := body["data"].([]any); !ok || len(items) != 0 {
			t.Errorf("GET %s phải trả mảng rỗng, nhận %s", path, bodyString(body))
		}
	}

	// Cập nhật trạng thái trên id không tồn tại → 404 (service trả sentinel not-found).
	code, body := riskDoAdmin(t, mux, "PUT", riskBase+"/violations/vio-1/pending-cancels/khong-co/status",
		map[string]string{"status": "CANCELLED"})
	if code != http.StatusNotFound {
		t.Errorf("PUT hạng mục không tồn tại = %d, want 404 (%s)", code, bodyString(body))
	}
	envelopeOK(t, body)
}
