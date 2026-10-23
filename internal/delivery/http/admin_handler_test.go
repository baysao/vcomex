package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/persistence"
	"fcom-trading-platform/internal/infrastructure/security"
	"fcom-trading-platform/internal/usecase/system_admin"
)

func adminRoleHeader(h http.Header) {
	h.Set("X-User-ID", "admin-1")
	h.Set("X-User-Role", string(entity.UserRoleAdmin))
}

// newSystemAdminRepo tạo oracle RAM cho SystemAdminRepository.
func newSystemAdminRepo() port.SystemAdminRepository {
	return inmemory.NewInMemorySystemAdminRepository()
}

func newAdminTestMux() *http.ServeMux {
	mux := http.NewServeMux()
	NewAdminHandler(system_admin.NewSystemAdminService(newSystemAdminRepo(), nil)).Register(mux)
	return mux
}

func decOf(s string) decimal.Decimal { return decimal.RequireFromString(s) }

// doJSON gọi 1 route và trả status + body đã giải mã.
func doJSON(t *testing.T, mux *http.ServeMux, method, path string, body any) (int, map[string]any) {
	t.Helper()
	code, out := doJSONAs(t, mux, method, path, body, "admin-1")
	return code, out
}

// doJSONAs như doJSON nhưng chỉ định người gọi — cần khi kiểm tra SoD
// (maker ≠ checker), vì service chặn khi hai userID bằng nhau.
func doJSONAs(t *testing.T, mux *http.ServeMux, method, path string, body any, userID string) (int, map[string]any) {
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
	req.Header.Set("X-User-ID", userID)
	req.Header.Set("X-User-Role", string(entity.UserRoleAdmin))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	var out map[string]any
	if rr.Body.Len() > 0 {
		if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
			// Không phải JSON (lỗi ràng buộc route chẳng hạn) — vẫn trả về để
			// test assert status.
			return rr.Code, map[string]any{"_raw": rr.Body.String()}
		}
	}
	return rr.Code, out
}

// bodyString render body đã decode để đọc trong thông báo lỗi.
func bodyString(m map[string]any) string {
	b, err := json.Marshal(m)
	if err != nil {
		return "<unmarshal lỗi>"
	}
	return string(b)
}

// envelopeOK khẳng định response có đủ khoá envelope §1.3.
func envelopeOK(t *testing.T, body map[string]any) {
	t.Helper()
	for _, k := range []string{"code", "message", "data", "timestamp", "trace_id"} {
		if _, has := body[k]; !has {
			t.Fatalf("thiếu khoá envelope %q trong %v", k, body)
		}
	}
}

// ── Branches ─────────────────────────────────────────────────────────────────

func TestAdminHandler_CreateAndApproveBranch(t *testing.T) {
	mux := newAdminTestMux()

	code, body := doJSON(t, mux, "GET", "/api/v1/backoffice/admin/branches", nil)
	if code != http.StatusOK {
		t.Fatalf("GET branches status = %d, want 200", code)
	}
	envelopeOK(t, body)

	code, body = doJSON(t, mux, "POST", "/api/v1/backoffice/admin/branches", map[string]string{
		"branch_code": "HNI", "branch_name": "Chi nhánh Hà Nội",
		"address": "Số 1 Lý Thường Kiệt", "phone": "02439334455", "email": "hni@fcom.vn",
	})
	if code != http.StatusCreated {
		t.Fatalf("POST branches status = %d, want 201 (body %v)", code, body)
	}
	envelopeOK(t, body)
	data, _ := body["data"].(map[string]any)
	// Maker KHÔNG được tự duyệt ⇒ trạng thái đầu phải chờ duyệt.
	if got := data["status"]; got != string(entity.BranchStatusPending) {
		t.Fatalf("status sau khi tạo = %v, want %s (SoD: maker không được tự duyệt)", got, entity.BranchStatusPending)
	}
	id, _ := data["id"].(string)
	if id == "" {
		t.Fatalf("thiếu id trong response tạo: %v", data)
	}

	// List phải thấy vừa tạo (đọc lại được, không phải RAM tạm).
	code, body = doJSON(t, mux, "GET", "/api/v1/backoffice/admin/branches", nil)
	if code != http.StatusOK {
		t.Fatalf("GET branches sau khi tạo = %d", code)
	}
	list, _ := body["data"].([]any)
	if len(list) != 1 {
		t.Fatalf("len branches = %d, want 1", len(list))
	}

	// Duyệt — phải là USER KHÁC maker (SoD). Maker ở đây là `admin-1` nên
	// checker dùng `admin-2`.
	code, body = doJSONAs(t, mux, "POST", "/api/v1/backoffice/admin/branches/"+id+"/approve", nil, "admin-2")
	if code != http.StatusOK {
		t.Fatalf("approve status = %d, want 200; body=%s", code, bodyString(body))
	}
	code, body = doJSON(t, mux, "GET", "/api/v1/backoffice/admin/branches", nil)
	list, _ = body["data"].([]any)
	if len(list) != 1 {
		t.Fatalf("len branches = %d sau approve, want 1", len(list))
	}
	first, _ := list[0].(map[string]any)
	if got := first["status"]; got != string(entity.BranchStatusActive) {
		t.Fatalf("status sau approve = %v, want %s", got, entity.BranchStatusActive)
	}
}

func TestAdminHandler_CreateBranchRejectsBadInput(t *testing.T) {
	mux := newAdminTestMux()

	cases := []struct {
		name string
		body map[string]string
	}{
		{"thiếu branch_code", map[string]string{"branch_name": "X"}},
		{"branch_code sai ký tự", map[string]string{"branch_code": "a/b", "branch_name": "X"}},
		{"thiếu branch_name", map[string]string{"branch_code": "HNI"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, body := doJSON(t, mux, "POST", "/api/v1/backoffice/admin/branches", tc.body)
			if code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (body %v)", code, body)
			}
			if got, _ := body["code"].(string); got != ErrCodeAdminValidation {
				t.Fatalf("error code = %q, want %q", got, ErrCodeAdminValidation)
			}
		})
	}
}

// SoD: maker không được tự duyệt hồ sơ của mình (EC-4 Phase 14 / AC maker≠checker).
func TestAdminHandler_MakerCannotSelfApprove(t *testing.T) {
	mux := newAdminTestMux()
	_, body := doJSON(t, mux, "POST", "/api/v1/backoffice/admin/branches", map[string]string{
		"branch_code": "DN", "branch_name": "Chi nhánh Đà Nẵng",
	})
	data, _ := body["data"].(map[string]any)
	id, _ := data["id"].(string)

	// Cùng userId (admin-1) vừa tạo → phải bị chặn.
	req := httptest.NewRequest("POST", "/api/v1/backoffice/admin/branches/"+id+"/approve", nil)
	req.Header.Set("X-User-ID", "admin-1") // maker
	req.Header.Set("X-User-Role", string(entity.UserRoleAdmin))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("maker tự duyệt status = %d, want 403; body=%s", rr.Code, rr.Body.String())
	}
}

// Không phải Admin thì không đụng được vào nhánh ghi.
func TestAdminHandler_NonAdminForbidden(t *testing.T) {
	svc := system_admin.NewSystemAdminService(newSystemAdminRepo(), nil)
	mux := http.NewServeMux()
	NewAdminHandler(svc).Register(mux)

	req := httptest.NewRequest("POST", "/api/v1/backoffice/admin/branches",
		bytes.NewReader([]byte(`{"branch_code":"X","branch_name":"Y"}`)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", "user-9")
	req.Header.Set("X-User-Role", string(entity.UserRoleMaker))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusForbidden {
		t.Fatalf("vai trò không phải Admin: tạo chi nhánh status = %d, want 403", rr.Code)
	}
}

// ── Calendar / templates / sessions ──────────────────────────────────────────

func TestAdminHandler_CalendarAndTemplateAndSessions(t *testing.T) {
	mux := newAdminTestMux()

	// Calendar: PUT theo ngày trên path.
	code, body := doJSON(t, mux, "PUT", "/api/v1/backoffice/admin/calendar/2026-01-15", map[string]any{
		"is_holiday": true, "holiday_name": "Nghỉ Tết",
		"market_hours": []map[string]any{
			{"exchange_code": "CBOT", "open_time": "07:00", "close_time": "17:00", "is_open": false},
		},
	})
	if code != http.StatusOK {
		t.Fatalf("PUT calendar status = %d, want 200 (body %v)", code, body)
	}
	envelopeOK(t, body)

	code, body = doJSON(t, mux, "GET", "/api/v1/backoffice/admin/calendar", nil)
	if code != http.StatusOK {
		t.Fatalf("GET calendar = %d", code)
	}
	cals, _ := body["data"].([]any)
	if len(cals) != 1 {
		t.Fatalf("len calendar = %d, want 1", len(cals))
	}

	// Ngày sai định dạng phải 400 (adapter RAM vốn chấp nhận mọi chuỗi).
	code, body = doJSON(t, mux, "PUT", "/api/v1/backoffice/admin/calendar/15-01-2026", map[string]any{})
	if code != http.StatusBadRequest {
		t.Fatalf("ngày sai định dạng status = %d, want 400 (body %v)", code, body)
	}

	// Template.
	code, body = doJSON(t, mux, "POST", "/api/v1/backoffice/admin/templates", map[string]any{
		"template_code": "WELCOME_SMS", "template_name": "Chào mừng",
		"channel": "SMS", "content": "Xin chào {{name}}",
	})
	if code != http.StatusCreated {
		t.Fatalf("POST template = %d, want 201 (body %v)", code, body)
	}
	code, body = doJSON(t, mux, "GET", "/api/v1/backoffice/admin/templates", nil)
	tplList, _ := body["data"].([]any)
	if len(tplList) != 1 {
		t.Fatalf("len templates = %d, want 1", len(tplList))
	}

	// Channel sai → 400.
	code, _ = doJSON(t, mux, "POST", "/api/v1/backoffice/admin/templates", map[string]any{
		"template_code": "BAD", "channel": "FAX", "content": "x",
	})
	if code != http.StatusBadRequest {
		t.Fatalf("channel sai status = %d, want 400", code)
	}
}

// KillSession + KillUserSessions: đường GHI mà bài học 09-24-FIX nói phải bấm
// tay — gate trước đây không thấy.
func TestAdminHandler_KillSessionPaths(t *testing.T) {
	sysRepo := newSystemAdminRepo()
	svc := system_admin.NewSystemAdminService(sysRepo, nil)
	mux := http.NewServeMux()
	NewAdminHandler(svc).Register(mux)
	ctx := t.Context()

	// 2 phiên ACTIVE của user-77.
	for _, sid := range []string{"s1", "s2"} {
		err := sysRepo.SaveSession(ctx, &entity.SystemSession{
			ID: "sys-" + sid, SessionID: sid, UserID: "user-77", UserRole: "NORMAL",
			IPAddress: "127.0.0.1", UserAgent: "test",
			LoginAt: time.Now(), LastActivityAt: time.Now(),
			Status: entity.SessionStatusActive,
		})
		if err != nil {
			t.Fatalf("seed session %s: %v", sid, err)
		}
	}

	// Route hình dạng 3-segment tới đúng handler kill-user (không bị `{id}/kill` nuốt).
	code, body := doJSON(t, mux, "POST", "/api/v1/backoffice/admin/sessions/user/user-77/kill", nil)
	if code != http.StatusOK {
		t.Fatalf("kill-user status = %d, want 200 (body %v)", code, body)
	}
	// AC-5: hiệu lực kết thúc — mọi phiên ACTIVE của user-77 phải sang KILLED.
	list, err := sysRepo.ListSessions(ctx, string(entity.SessionStatusActive))
	if err != nil {
		t.Fatalf("ListSessions: %v", err)
	}
	for _, s := range list {
		if s.UserID == "user-77" {
			t.Fatalf("phiên %s vẫn ACTIVE sau kill-user", s.SessionID)
		}
	}
	got, err := sysRepo.GetSessionByID(ctx, "s1")
	if err != nil {
		t.Fatalf("GetSessionByID: %v", err)
	}
	if got.Status != entity.SessionStatusKilled {
		t.Fatalf("s1 status = %s, want KILLED", got.Status)
	}
	if got.KilledBy == nil || *got.KilledBy != "admin-1" {
		t.Fatalf("killed_by phải là admin-1, got %v", got.KilledBy)
	}
	if got.KilledAt == nil {
		t.Fatalf("killed_at phải được set")
	}
}

// ── Params handler ────────────────────────────────────────────────────────────

func newParamsMux() *http.ServeMux {
	mux := http.NewServeMux()
	NewParamsHandler(persistence.NewInMemoryProductConfigRepository(), security.NewRBACGuard(nil), nil).Register(mux)
	return mux
}

func TestParamsHandler_ListAndGetSystemParams(t *testing.T) {
	mux := newParamsMux()
	repo := persistence.NewInMemoryProductConfigRepository()
	ctx := t.Context()
	if err := repo.SaveSystemParam(ctx, &entity.SystemParameter{
		ParamKey: "FEE_RATE", ParamValue: "0.0100", DataType: "PERCENT",
		Category: "SYSTEM", MakerID: "m1",
	}); err != nil {
		t.Fatalf("seed: %v", err)
	}

	// Handler dùng instance riêng nên seed lại vào đúng instance của handler.
	mux = http.NewServeMux()
	h := NewParamsHandler(repo, security.NewRBACGuard(nil), nil)
	h.Register(mux)

	code, body := doJSON(t, mux, "GET", "/api/v1/backoffice/params/system", nil)
	if code != http.StatusOK {
		t.Fatalf("GET params/system = %d", code)
	}
	envelopeOK(t, body)
	list, _ := body["data"].([]any)
	if len(list) != 1 {
		t.Fatalf("len system params = %d, want 1", len(list))
	}

	code, body = doJSON(t, mux, "GET", "/api/v1/backoffice/params/system/FEE_RATE", nil)
	if code != http.StatusOK {
		t.Fatalf("GET params/system/FEE_RATE = %d (body %v)", code, body)
	}
	data, _ := body["data"].(map[string]any)
	if data["param_value"] != "0.0100" {
		t.Fatalf("param_value = %v, want 0.0100", data["param_value"])
	}

	// Khoá không có → 404.
	code, body = doJSON(t, mux, "GET", "/api/v1/backoffice/params/system/NOPE", nil)
	if code != http.StatusNotFound {
		t.Fatalf("khoá thiếu status = %d, want 404 (body %v)", code, body)
	}
	if got, _ := body["code"].(string); got != ErrCodeParamsNotFound {
		t.Fatalf("error code = %q, want %q", got, ErrCodeParamsNotFound)
	}
}

// Tiền vào là CHUỖI; số JSON thô phải bị chặn (Rule #1).
func TestParamsHandler_SaveFXRateRejectsNonStringMoney(t *testing.T) {
	repo := persistence.NewInMemoryProductConfigRepository()
	ctx := t.Context()
	if err := repo.SaveFXRate(ctx, &entity.CurrencyExchangeRate{
		CurrencyCode: "USD", ExchangeRate: decOf("25400.0000"),
		BuyRate: decOf("25350.0000"), SellRate: decOf("25450.0000"),
		EffectiveDate: time.Now(), Status: "ACTIVE", MakerID: "m1",
	}); err != nil {
		t.Fatalf("seed fx: %v", err)
	}
	mux := http.NewServeMux()
	NewParamsHandler(repo, security.NewRBACGuard(nil), nil).Register(mux)

	// Gửi số JSON thô (không phải chuỗi) → struct decode lỗi → 400.
	req := httptest.NewRequest("PUT", "/api/v1/backoffice/params/currency/USD",
		bytes.NewReader([]byte(`{"exchange_rate": 25400.0000}`)))
	req.Header.Set("Content-Type", "application/json")
	adminRoleHeader(req.Header)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("tiền dạng số thô status = %d, want 400 (body %s)", rr.Code, rr.Body.String())
	}

	// Gửi chuỗi hợp lệ + version đúng → 200 (tạo GD 9998 chờ duyệt).
	cur, err := repo.GetFXRate(ctx, "USD")
	if err != nil {
		t.Fatalf("GetFXRate: %v", err)
	}
	code, body := doJSON(t, mux, "PUT", "/api/v1/backoffice/params/currency/USD", map[string]any{
		"exchange_rate": "26000.0000", "version_id": cur.VersionID,
	})
	if code != http.StatusOK {
		t.Fatalf("tiền dạng chuỗi hợp lệ status = %d, want 200 (body %v)", code, body)
	}
	data, _ := body["data"].(map[string]any)
	txID, _ := data["id"].(string)
	if txID == "" {
		t.Fatalf("want approval transaction id, got empty")
	}
	// Duyệt giao dịch bởi người khác (checker-1) để cập nhật vào repo.
	appCode, _ := doJSONAs(t, mux, "POST", "/api/v1/backoffice/params/approvals/"+txID+"/approve", nil, "checker-1")
	if appCode != http.StatusOK {
		t.Fatalf("approve status = %d, want 200", appCode)
	}
	afterFX, err := repo.GetFXRate(ctx, "USD")
	if err != nil {
		t.Fatalf("GetFXRate after approve: %v", err)
	}
	if got := afterFX.ExchangeRate.String(); got != "26000" {
		t.Fatalf("exchange_rate = %v, muốn 26000", got)
	}

	// Thiếu `version_id` ⇒ 400 rõ ràng, KHÔNG phải 409 khó hiểu do khoá lạc quan.
	code, body = doJSON(t, mux, "PUT", "/api/v1/backoffice/params/currency/USD", map[string]any{
		"exchange_rate": "27000.0000",
	})
	if code != http.StatusBadRequest {
		t.Fatalf("thiếu version_id status = %d, want 400 (body %v)", code, body)
	}
	if got, _ := body["code"].(string); got != ErrCodeParamsValidation {
		t.Fatalf("error code = %q, want %q", got, ErrCodeParamsValidation)
	}
}

// Optimistic lock phải trả 409, KHÔNG ghi đè dữ liệu (AC-4).
func TestParamsHandler_StaleVersionConflicts(t *testing.T) {
	repo := persistence.NewInMemoryProductConfigRepository()
	ctx := t.Context()
	p := &entity.SystemParameter{
		ParamKey: "TAX", ParamValue: "0.10", DataType: "PERCENT",
		Category: "TAX", MakerID: "m1",
	}
	if err := repo.SaveSystemParam(ctx, p); err != nil {
		t.Fatalf("seed: %v", err)
	}
	mux := http.NewServeMux()
	NewParamsHandler(repo, security.NewRBACGuard(nil), nil).Register(mux)

	// version_id = 99 (stale) ⇒ 409.
	code, body := doJSON(t, mux, "PUT", "/api/v1/backoffice/params/system/TAX", map[string]any{
		"param_value": "0.20", "version_id": 99,
	})
	if code != http.StatusConflict {
		t.Fatalf("version lệch status = %d, want 409 (body %v)", code, body)
	}
	// Dữ liệu cũ phải còn nguyên.
	after, err := repo.GetSystemParam(ctx, "TAX")
	if err != nil {
		t.Fatalf("GetSystemParam: %v", err)
	}
	if after.ParamValue != "0.10" {
		t.Fatalf("sau 409 dữ liệu bị ghi đè: %q, want 0.10", after.ParamValue)
	}

	// version_id = 1 (đúng) ⇒ 200 và sinh GD 9998 PENDING. Sau khi checker duyệt thì giá trị mới thắng.
	code, body = doJSON(t, mux, "PUT", "/api/v1/backoffice/params/system/TAX", map[string]any{
		"param_value": "0.20", "version_id": 1,
	})
	if code != http.StatusOK {
		t.Fatalf("version đúng status = %d, want 200 (body %v)", code, body)
	}
	data, _ := body["data"].(map[string]any)
	txID, _ := data["id"].(string)
	if data["trans_code"] != "9998" || data["status"] != "PENDING" {
		t.Fatalf("approval tx = %v, want 9998 PENDING", data)
	}
	code, _ = doJSONAs(t, mux, "POST", "/api/v1/backoffice/params/approvals/"+txID+"/approve", nil, "checker-1")
	if code != http.StatusOK {
		t.Fatalf("checker approve status = %d, want 200", code)
	}
	after, err = repo.GetSystemParam(ctx, "TAX")
	if err != nil || after.ParamValue != "0.20" {
		t.Fatalf("sau duyệt: %+v err=%v, want 0.20", after, err)
	}
}

// Tạo MỚI phải được (201) và không cần `version_id`; sửa bản đã có thì BẮT
// BUỘC có `version_id` (400 nếu thiếu) — vì đó là khóa lạc quan trên tham số
// tài chính. Đây là hợp đồng giữa client và server, phải khoá bằng test.
func TestParamsHandler_CreateVsUpdateContract(t *testing.T) {
	repo := persistence.NewInMemoryProductConfigRepository()
	mux := http.NewServeMux()
	NewParamsHandler(repo, security.NewRBACGuard(nil), nil).Register(mux)

	// Chưa có bản ghi + không gửi version_id => 201 Created (tạo mới GD 9999).
	code, body := doJSON(t, mux, "PUT", "/api/v1/backoffice/params/system/NEW_ONE", map[string]any{
		"param_value": "1.0000", "data_type": "PERCENT", "category": "SYSTEM",
	})
	if code != http.StatusCreated {
		t.Fatalf("tạo mới status = %d, want 201 (body %v)", code, body)
	}
	data, _ := body["data"].(map[string]any)
	txID, _ := data["id"].(string)
	if got := data["trans_code"]; got != "9999" {
		t.Fatalf("trans_code = %v, want 9999", got)
	}
	// Duyệt tạo mới GD 9999
	code, _ = doJSONAs(t, mux, "POST", "/api/v1/backoffice/params/approvals/"+txID+"/approve", nil, "checker-1")
	if code != http.StatusOK {
		t.Fatalf("checker approve 9999 status = %d, want 200", code)
	}
	// Dòng mới phải có version_id = 1.
	created, err := repo.GetSystemParam(t.Context(), "NEW_ONE")
	if err != nil {
		t.Fatalf("GetSystemParam sau khi tạo: %v", err)
	}
	if created.VersionID != 1 {
		t.Fatalf("dòng mới version_id = %d, want 1", created.VersionID)
	}

	// Giờ đã tồn tại: thiếu version_id => 400 (ghi mù bị chặn).
	code, body = doJSON(t, mux, "PUT", "/api/v1/backoffice/params/system/NEW_ONE", map[string]any{
		"param_value": "2.0000",
	})
	if code != http.StatusBadRequest {
		t.Fatalf("sửa mà thiếu version_id status = %d, want 400 (body %v)", code, body)
	}

	// Có version_id đúng => 200 (GD 9998) và sau khi duyệt giá trị mới thắng.
	code, body = doJSON(t, mux, "PUT", "/api/v1/backoffice/params/system/NEW_ONE", map[string]any{
		"param_value": "2.0000", "version_id": created.VersionID,
	})
	if code != http.StatusOK {
		t.Fatalf("sửa hợp lệ status = %d, want 200 (body %v)", code, body)
	}
	editData, _ := body["data"].(map[string]any)
	editTxID, _ := editData["id"].(string)
	code, _ = doJSONAs(t, mux, "POST", "/api/v1/backoffice/params/approvals/"+editTxID+"/approve", nil, "checker-1")
	if code != http.StatusOK {
		t.Fatalf("checker approve 9998 status = %d, want 200", code)
	}
	after, err := repo.GetSystemParam(t.Context(), "NEW_ONE")
	if err != nil || after.ParamValue != "2.0000" {
		t.Fatalf("sau khi sửa: %+v err=%v", after, err)
	}
}

// 3 aggregate đã gỡ blocker ở 09-27: route phải tồn tại và trả dữ liệu THẬT
// (RAM oracle ở unit test, PostgreSQL ở `postgres` package + browser).
//
// Test trước đây (`..._BlockedAggregatesReturn501`) khẳng định điều NGƯỢC lại:
// route **không** được đăng ký. Nay nghịch đảo thành kiểm chứng route có, để
// ai đó xoá nhầm route sẽ bị bắt ngay.
func TestParamsHandler_UnblockedAggregatesHaveRealRoutes(t *testing.T) {
	repo := persistence.NewInMemoryProductConfigRepository()
	mux := http.NewServeMux()
	NewParamsHandler(repo, security.NewRBACGuard(nil), nil).Register(mux)

	// Ghi trước để route trả dữ liệu thật, không phải mảng rỗng — trả 200 với
	// `[]` rỗng vẫn đúng nhưng không chứng minh được đường đọc chạy tới dữ liệu.
	ctx := t.Context()
	if err := repo.SaveCommodity(ctx, &entity.CommodityConfig{
		ID: "C1", CommodityCode: "C1", CommodityName: "Vàng", CommodityGroup: "METALS",
		Exchange: "SGT", CountryCode: "SG", MinTickStep: decOf("0.01000"),
		MarginOriginalCurrency: decOf("1800.0000"), ContractSize: "1000",
		ContractUnit: "Gram", Lot: 1, MinQty: 1, PriceQuoteUnit: decOf("1.0000"),
		CurrencyCode: "USD", CommodityFee: decOf("1.5000"), Status: "ACTIVE",
		PriceLimitType: "ABSOLUTE", PriceLimitValue: decOf("2500.0000"),
		TradingHours: "09:00-17:00", MakerID: "m1",
	}); err != nil {
		t.Fatalf("seed commodity: %v", err)
	}
	if err := repo.SaveAccountType(ctx, &entity.AccountTypeConfig{
		ID: "AT1", AccountTypeCode: "AT1", AccountTypeName: "Loại test",
		AccountCategory: "MARGIN_M", Nature: "NORMAL_N",
		MaintenanceMarginPct: decOf("80.00"), CallMarginPct: decOf("70.00"),
		ForceClosePct: decOf("50.00"), ApplicableSubtype: "STANDARD",
		Status: "ACTIVE", MakerID: "m1",
	}); err != nil {
		t.Fatalf("seed account type: %v", err)
	}

	for _, tc := range []struct {
		path string
		want int
	}{
		{"/api/v1/backoffice/params/commodities", 1},
		{"/api/v1/backoffice/params/commodities/C1", -1},
		{"/api/v1/backoffice/params/account-types", 1},
		{"/api/v1/backoffice/params/account-types/AT1", -1},
	} {
		code, body := doJSON(t, mux, "GET", tc.path, nil)
		if code != http.StatusOK {
			t.Errorf("GET %s = %d, want 200 (%v)", tc.path, code, body)
			continue
		}
		envelopeOK(t, body)
		if tc.want < 0 {
			continue
		}
		items, _ := body["data"].([]any)
		if len(items) != tc.want {
			t.Errorf("GET %s trả %d dòng, cần %d (%v)", tc.path, len(items), tc.want, body)
		}
	}

	// `contracts` không seed (FK `commodity_code` → `commodities` cần hàng cha
	// trước) — kiểm chỉ route tồn tại và trả mảng rỗng, không phải 404.
	code, body := doJSON(t, mux, "GET", "/api/v1/backoffice/params/contracts", nil)
	if code != http.StatusOK {
		t.Errorf("GET contracts = %d, want 200 (%v)", code, body)
	}
	if items, _ := body["data"].([]any); len(items) != 0 {
		t.Errorf("contracts chưa seed mà ra %d dòng", len(items))
	}
}

// AC-1 của 09-47: `PUT` account-types là SUBMIT lane — KHÔNG ghi bảng. Tạo
// mới submit GD 9999 (201), sửa submit GD 9998 (200), version lệch ⇒ 409, và
// ngưỡng ký quỹ là **chuỗi** (Rule #1) + thứ tự ngưỡng bị chặn ở biên.
func TestParamsHandler_AccountTypeWriteContract(t *testing.T) {
	repo := persistence.NewInMemoryProductConfigRepository()
	mux := http.NewServeMux()
	NewParamsHandler(repo, security.NewRBACGuard(nil), nil).Register(mux)
	const path = "/api/v1/backoffice/params/account-types/AT27"
	ctx := t.Context()

	// Tạo mới (không version_id) ⇒ 201 với GD 9999 PENDING.
	code, body := doJSON(t, mux, "PUT", path, map[string]any{
		"account_type_name":      "Ky quy 09-47",
		"maintenance_margin_pct": "80",
		"call_margin_pct":        "70",
		"force_close_pct":        "50",
	})
	if code != http.StatusCreated {
		t.Fatalf("submit tao moi = %d, want 201 (%v)", code, body)
	}
	envelopeOK(t, body)
	tx, _ := body["data"].(map[string]any)
	if got, _ := tx["trans_code"].(string); got != "9999" {
		t.Fatalf("trans_code = %q, want 9999", got)
	}
	if got, _ := tx["status"].(string); got != "PENDING" {
		t.Fatalf("status = %q, want PENDING", got)
	}
	if got, _ := tx["maker_id"].(string); got != "admin-1" {
		t.Fatalf("maker_id = %q, want admin-1 (actor)", got)
	}
	// BẢNG chưa đổi — dòng chỉ sống trong approval_transactions.
	if _, err := repo.GetAccountType(ctx, "AT27"); err == nil {
		t.Fatalf("submit KHÔNG được ghi bảng account_types")
	}

	// Version lệch trên dòng CHƯA TỒN TẠI ⇒ không phải 409 (chưa có gì để lệch):
	// isNew ⇒ D8 chặn trùng PENDING cho cùng mã ⇒ 400.
	code, body = doJSON(t, mux, "PUT", path, map[string]any{
		"account_type_name":      "Ky quy 09-47",
		"maintenance_margin_pct": "85",
		"call_margin_pct":        "70",
		"force_close_pct":        "50",
		"version_id":             99,
	})
	if code != http.StatusBadRequest {
		t.Errorf("trung PENDING dong moi = %d, want 400 D8 (%v)", code, body)
	}

	// Version đúng (dòng chưa có ⇒ submit lần nữa vẫn isNew) — D8 chặn trùng
	// PENDING cho cùng mã ⇒ 400. Kiểm điều đó trước khi đi tiếp.
	code, body = doJSON(t, mux, "PUT", path, map[string]any{
		"account_type_name":      "Ky quy 09-47",
		"maintenance_margin_pct": "82",
		"call_margin_pct":        "70",
		"force_close_pct":        "50",
	})
	if code != http.StatusBadRequest {
		t.Errorf("submit trung PENDING = %d, want 400 D8 (%v)", code, body)
	}

	// Thứ tự ngưỡng sai ⇒ 400 ở biên (trước cả D8).
	code, body = doJSON(t, mux, "PUT", path, map[string]any{
		"maintenance_margin_pct": "60", "call_margin_pct": "70",
		"force_close_pct": "50",
	})
	if code != http.StatusBadRequest {
		t.Errorf("thu tu nguong sai = %d, want 400 (%v)", code, body)
	}

	// Số dạng float JSON ⇒ 400 (Rule #1).
	code, _ = doJSON(t, mux, "PUT", path, map[string]any{
		"maintenance_margin_pct": 80.5,
	})
	if code != http.StatusBadRequest {
		t.Errorf("float JSON = %d, want 400 (Rule #1)", code)
	}

	// % không nguyên ⇒ 400 (D6).
	code, body = doJSON(t, mux, "PUT", path, map[string]any{
		"maintenance_margin_pct": "80.5", "call_margin_pct": "70",
		"force_close_pct": "50",
	})
	if code != http.StatusBadRequest {
		t.Errorf("phan le %% = %d, want 400 D6 (%v)", code, body)
	}

	// Cặp tính chất/loại sai (D4) ⇒ 400: COMPLIANCE chỉ cho MARGIN_M.
	code, body = doJSON(t, mux, "PUT", path, map[string]any{
		"account_type_name": "Ky quy 09-47", "account_category": "TRADING_T",
		"nature": "COMPLIANCE",
	})
	if code != http.StatusBadRequest {
		t.Errorf("cap D4 sai = %d, want 400 (%v)", code, body)
	}

	// Rổ không tồn tại (AC-4) ⇒ 400.
	code, body = doJSON(t, mux, "PUT", path, map[string]any{
		"account_type_name": "Ky quy 09-47", "margin_basket_id": "KHONGCO",
	})
	if code != http.StatusBadRequest {
		t.Errorf("ro khong ton tai = %d, want 400 (%v)", code, body)
	}

	// Duyệt GD 9999 đầu tiên bằng checker KHÁC maker ⇒ 200, bảng mới ghi.
	pending, err := repo.ListPendingApprovalTransactions(ctx)
	if err != nil || len(pending) != 1 {
		t.Fatalf("can 1 GD PENDING, co %d err=%v", len(pending), err)
	}
	code, body = doJSONAs(t, mux, "POST",
		"/api/v1/backoffice/params/approvals/"+pending[0].ID+"/approve", nil, "checker-1")
	if code != http.StatusOK {
		t.Fatalf("duyet = %d, want 200 (%v)", code, body)
	}
	final, err := repo.GetAccountType(ctx, "AT27")
	if err != nil {
		t.Fatalf("duyet xong phai co dong AT27: %v", err)
	}
	if final.MaintenanceMarginPct.String() != "80" {
		t.Errorf("nguong sau duyet = %s, want 80", final.MaintenanceMarginPct)
	}
	if final.Status != "ACTIVE" || final.CheckerID != "checker-1" {
		t.Errorf("sau duyet: status=%s checker=%s", final.Status, final.CheckerID)
	}

	// Giờ dòng đã có version 1 ⇒ submit sửa 9998 với version lệch vẫn 409.
	code, body = doJSON(t, mux, "PUT", path, map[string]any{
		"account_type_name":      "Ky quy 09-47 v2",
		"maintenance_margin_pct": "85",
		"call_margin_pct":        "70",
		"force_close_pct":        "50",
		"version_id":             99,
	})
	if code != http.StatusConflict {
		t.Errorf("version lech sau duyet = %d, want 409 (%v)", code, body)
	}
}
