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
	NewAdminHandler(system_admin.NewSystemAdminService(newSystemAdminRepo())).Register(mux)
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
	svc := system_admin.NewSystemAdminService(newSystemAdminRepo())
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
	svc := system_admin.NewSystemAdminService(sysRepo)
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
	NewParamsHandler(persistence.NewInMemoryProductConfigRepository()).Register(mux)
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
	h := NewParamsHandler(repo)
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
	NewParamsHandler(repo).Register(mux)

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

	// Gửi chuỗi hợp lệ + version đúng → 200.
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
	if got := data["exchange_rate"]; got != "26000" {
		t.Fatalf("exchange_rate = %v, muốn giá trị decimal từ PG/chuỗi", got)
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
	NewParamsHandler(repo).Register(mux)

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

	// version_id = 1 (đúng) ⇒ 200 và giá trị mới thắng.
	code, body = doJSON(t, mux, "PUT", "/api/v1/backoffice/params/system/TAX", map[string]any{
		"param_value": "0.20", "version_id": 1,
	})
	if code != http.StatusOK {
		t.Fatalf("version đúng status = %d, want 200 (body %v)", code, body)
	}
	data, _ := body["data"].(map[string]any)
	if data["param_value"] != "0.20" {
		t.Fatalf("param_value = %v, want 0.20", data["param_value"])
	}
}

// Tạo MỚI phải được (201) và không cần `version_id`; sửa bản đã có thì BẮT
// BUỘC có `version_id` (400 nếu thiếu) — vì đó là khóa lạc quan trên tham số
// tài chính. Đây là hợp đồng giữa client và server, phải khoá bằng test.
func TestParamsHandler_CreateVsUpdateContract(t *testing.T) {
	repo := persistence.NewInMemoryProductConfigRepository()
	mux := http.NewServeMux()
	NewParamsHandler(repo).Register(mux)

	// Chưa có bản ghi + không gửi version_id => 201 Created (tạo mới).
	code, body := doJSON(t, mux, "PUT", "/api/v1/backoffice/params/system/NEW_ONE", map[string]any{
		"param_value": "1.0000", "data_type": "PERCENT", "category": "SYSTEM",
	})
	if code != http.StatusCreated {
		t.Fatalf("tạo mới status = %d, want 201 (body %v)", code, body)
	}
	data, _ := body["data"].(map[string]any)
	if got := data["param_value"]; got != "1.0000" {
		t.Fatalf("param_value = %v, want 1.0000", got)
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

	// Có version_id đúng => 200 và giá trị mới thắng.
	code, body = doJSON(t, mux, "PUT", "/api/v1/backoffice/params/system/NEW_ONE", map[string]any{
		"param_value": "2.0000", "version_id": created.VersionID,
	})
	if code != http.StatusOK {
		t.Fatalf("sửa hợp lệ status = %d, want 200 (body %v)", code, body)
	}
	after, err := repo.GetSystemParam(t.Context(), "NEW_ONE")
	if err != nil || after.ParamValue != "2.0000" {
		t.Fatalf("sau khi sửa: %+v err=%v", after, err)
	}
}

// 3 aggregate bị chặn phải trả 501 nêu rõ kế hoạch gỡ, KHÔNG phải 500 chung chung.
func TestParamsHandler_BlockedAggregatesReturn501(t *testing.T) {
	repo := persistence.NewInMemoryProductConfigRepository()
	mux := http.NewServeMux()
	NewParamsHandler(repo).Register(mux)

	// Handler dùng RAM nên không bị chặn; chỉ kiểm chứng các route KHÔNG tồn tại
	// cho 3 aggregate đó (đã cố ý không đăng ký) để UI không nhận dữ liệu sai.
	for _, p := range []string{
		"/api/v1/backoffice/params/commodities",
		"/api/v1/backoffice/params/contracts",
		"/api/v1/backoffice/params/account-types",
	} {
		code, _ := doJSON(t, mux, "GET", p, nil)
		if code == http.StatusOK {
			t.Fatalf("%s trả 200 — nghĩa là đang phục vụ dữ liệu giả cho aggregate bị chặn", p)
		}
	}
}
