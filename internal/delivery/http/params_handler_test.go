package http

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/persistence"
)

// 09-34: tham số hệ thống KHÔNG còn maker-checker (gỡ route
// approve, cột `status` trong DB, gố nùt Duyệt trên UI). Test chạy
// hoàn toàn trên adapter RAM (`InMemoryProductConfigRepository`) nên KHÔNG
// cần DB — logic nám đặt. Ràng buộc schema (cột `status`)
// được phủ bềi `product_config_repo_pg_test.go` (parity test, cần Postgres).
//
// Ba tên helper ở đây cố Ý KHÁC `admin_handler_test.go` (`doJSON`/`doJSONAs`):
// hai file cùng package `http`, trùng tên sẽ không build được.

func newParamsTestMux() *http.ServeMux {
	mux := http.NewServeMux()
	NewParamsHandler(persistence.NewInMemoryProductConfigRepository()).Register(mux)
	return mux
}

// paramsCall gọi một route với actor chỉ định (ID + vai trò). Body nil = không
// body — đúng cách UI gọi approve (route đã bị gứ ở 09-34).
func paramsCall(t *testing.T, mux *http.ServeMux, method, path string, body any, userID, role string) (int, http.Header, map[string]any) {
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
	if userID != "" {
		req.Header.Set("X-User-ID", userID)
	}
	if role != "" {
		req.Header.Set("X-User-Role", role)
	}
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	out := map[string]any{}
	if rr.Body.Len() > 0 {
		_ = json.Unmarshal(rr.Body.Bytes(), &out)
	}
	return rr.Code, rr.Header(), out
}

// ── 09-34: tham số hệ thống KHÔNG còn maker-checker ────────────────────────────
//
// Tạo/sửa = ghi thẳng giá trị đang hiệu lực; xoá = xoá vật lý (vẫn có khoá lạc
// quan `version_id`). Route `POST /system/{key}/approve` đã bị gỡ ⇒ 404.

const paramsSysPath = "/api/v1/backoffice/params/system/"

// TestSystemParam_CreateIsLiveImmediately: tạo mới trả 201, giá trị hiệu lực
// ngay, payload KHÔNG còn khoá `status`, maker = người vừa ghi.
func TestSystemParam_CreateIsLiveImmediately(t *testing.T) {
	mux := newParamsTestMux()

	code, _, body := paramsCall(t, mux, "PUT", paramsSysPath+"ZTST_LIVE",
		map[string]any{"param_value": "1", "description": "test"}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusCreated {
		t.Fatalf("PUT tạo mới status = %d, want 201 (body %v)", code, body)
	}
	envelopeOK(t, body)
	data, _ := body["data"].(map[string]any)
	if got := data["param_value"]; got != "1" {
		t.Fatalf("param_value = %v, want 1", got)
	}
	if _, ok := data["status"]; ok {
		t.Fatalf("payload không được còn khoá `status` (đã gỡ maker-checker): %v", data)
	}
	if got := data["maker_id"]; got != "maker-1" {
		t.Fatalf("maker_id = %v, want maker-1 (người vừa ghi)", got)
	}
}

// Sửa = hiệu lực ngay, không còn "chờ duyệt".
func TestSystemParam_EditIsLiveImmediately(t *testing.T) {
	mux := newParamsTestMux()
	_, _, created := paramsCall(t, mux, "PUT", paramsSysPath+"ZTST_LIVE",
		map[string]any{"param_value": "1"}, "maker-1", entity.UserRoleMaker)
	createdData, _ := created["data"].(map[string]any)
	version, _ := createdData["version_id"].(float64)

	code, _, body := paramsCall(t, mux, "PUT", paramsSysPath+"ZTST_LIVE",
		map[string]any{"param_value": "2", "version_id": version}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusOK {
		t.Fatalf("sửa status = %d, want 200 (body %v)", code, body)
	}
	data, _ := body["data"].(map[string]any)
	if got := data["param_value"]; got != "2" {
		t.Fatalf("param_value sau sửa = %v, want 2", got)
	}
	if _, ok := data["status"]; ok {
		t.Fatalf("payload không được còn khoá `status`: %v", data)
	}
}

// Xoá = xoá vật lý ngay: dòng biến mất, GET 404, list không còn dòng.
func TestSystemParam_DeleteRemovesRowImmediately(t *testing.T) {
	mux := newParamsTestMux()
	_, _, created := paramsCall(t, mux, "PUT", paramsSysPath+"ZTST_DEL",
		map[string]any{"param_value": "1"}, "maker-1", entity.UserRoleMaker)
	createdData, _ := created["data"].(map[string]any)
	version, _ := createdData["version_id"].(float64)
	if version == 0 {
		t.Fatalf("thiếu version_id sau tạo: %v", createdData)
	}

	code, _, body := paramsCall(t, mux, "DELETE", paramsSysPath+"ZTST_DEL",
		map[string]any{"version_id": version}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusOK {
		t.Fatalf("DELETE status = %d, want 200 (body %v)", code, body)
	}
	envelopeOK(t, body)

	// GET ⇒ 404 (dòng thật sự biến mất, không phải "chờ duyệt xoá").
	code, _, body = paramsCall(t, mux, "GET", paramsSysPath+"ZTST_DEL", nil,
		"admin-1", entity.UserRoleAdmin)
	if code != http.StatusNotFound {
		t.Fatalf("GET sau xoá = %d, want 404 (body %v)", code, body)
	}
	if got, _ := body["code"].(string); got != ErrCodeParamsNotFound {
		t.Fatalf("error code = %q, want %q", got, ErrCodeParamsNotFound)
	}

	// List không còn dòng.
	_, _, list := paramsCall(t, mux, "GET", "/api/v1/backoffice/params/system", nil,
		"admin-1", entity.UserRoleAdmin)
	rows, _ := list["data"].([]any)
	for _, row := range rows {
		m, _ := row.(map[string]any)
		if m["param_key"] == "ZTST_DEL" {
			t.Fatalf("dòng đã xoá vẫn còn trong list: %v", m)
		}
	}
}

// Khoá lạc quan của đường xoá: thiếu version 400 · sai version 409 · mã thiếu 404.
func TestSystemParam_DeleteValidation(t *testing.T) {
	mux := newParamsTestMux()
	_, _, created := paramsCall(t, mux, "PUT", paramsSysPath+"ZTST_DELV",
		map[string]any{"param_value": "1"}, "maker-1", entity.UserRoleMaker)
	createdData, _ := created["data"].(map[string]any)
	version, _ := createdData["version_id"].(float64)

	// Thiếu version_id ⇒ 400.
	code, _, body := paramsCall(t, mux, "DELETE", paramsSysPath+"ZTST_DELV",
		map[string]any{}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusBadRequest {
		t.Fatalf("DELETE thiếu version = %d, want 400 (body %v)", code, body)
	}
	if got, _ := body["code"].(string); got != ErrCodeParamsValidation {
		t.Fatalf("error code = %q, want %q", got, ErrCodeParamsValidation)
	}

	// Sai version ⇒ 409, dòng còn nguyên.
	code, _, body = paramsCall(t, mux, "DELETE", paramsSysPath+"ZTST_DELV",
		map[string]any{"version_id": version + 99}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusConflict {
		t.Fatalf("DELETE sai version = %d, want 409 (body %v)", code, body)
	}
	if got, _ := body["code"].(string); got != ErrCodeParamsConflict {
		t.Fatalf("error code = %q, want %q", got, ErrCodeParamsConflict)
	}
	if code, _, b := paramsCall(t, mux, "GET", paramsSysPath+"ZTST_DELV", nil,
		"admin-1", entity.UserRoleAdmin); code != http.StatusOK {
		t.Fatalf("dòng phải còn sau 409, GET = %d (body %v)", code, b)
	}

	// Mã không tồn tại ⇒ 404.
	code, _, body = paramsCall(t, mux, "DELETE", paramsSysPath+"ZTST_KHONG_CO",
		map[string]any{"version_id": 1}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusNotFound {
		t.Fatalf("DELETE mã thiếu = %d, want 404 (body %v)", code, body)
	}
}

// CSV export: 3 cột (không còn cột trạng thái), BOM UTF-8, tiêu đề tiếng Việt.
func TestSystemParam_ExportCSV(t *testing.T) {
	mux := newParamsTestMux()
	paramsCall(t, mux, "PUT", paramsSysPath+"ZTST_CSV",
		map[string]any{"param_value": "1", "description": "mô tả test"}, "maker-1", entity.UserRoleMaker)

	req := httptest.NewRequest("GET", paramsSysPath+"export", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("export status = %d, want 200 (body %s)", rr.Code, rr.Body.String())
	}
	if ct := rr.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/csv") {
		t.Fatalf("Content-Type = %q, want text/csv…", ct)
	}
	if cd := rr.Header().Get("Content-Disposition"); !strings.Contains(cd, "tham-so-he-thong.csv") {
		t.Fatalf("Content-Disposition = %q, want filename tham-so-he-thong.csv", cd)
	}
	raw := rr.Body.Bytes()
	if len(raw) < 3 || raw[0] != 0xEF || raw[1] != 0xBB || raw[2] != 0xBF {
		t.Fatalf("CSV thiếu BOM UTF-8 (3 byte đầu = % x)", raw[:min(3, len(raw))])
	}
	text := string(raw[3:])
	if !strings.Contains(text, "Mã tham số,Giá trị,Mô tả") {
		t.Fatalf("CSV thiếu tiêu đề 3 cột: %q", text)
	}
	if strings.Contains(text, "Trạng thái") {
		t.Fatalf("CSV không được còn cột trạng thái (đã gỡ maker-checker): %q", text)
	}
	if !strings.Contains(text, "ZTST_CSV,1,mô tả test") {
		t.Fatalf("CSV thiếu dòng dữ liệu: %q", text)
	}
}

// Route duyệt đã bị gỡ ⇒ POST /system/{key}/approve trả 404.
func TestSystemParam_ApproveRouteRemoved(t *testing.T) {
	mux := newParamsTestMux()
	code, _, body := paramsCall(t, mux, "POST", paramsSysPath+"ZTST_LIVE/approve",
		nil, "checker-1", entity.UserRoleChecker)
	if code != http.StatusNotFound {
		t.Fatalf("POST /approve status = %d, want 404 (route đã gỡ) (body %v)", code, body)
	}
}

// ── 09-33: tỷ giá quy đổi — CRUD đủ + validation biên ─────────────────────────
//
// Tất cả chạy trên adapter RAM (`newParamsTestMux`) nên KHÔNG cần DB.

const paramsFXPath = "/api/v1/backoffice/params/currency/"

// fxCreateBody là body tạo mới hợp lệ (3 tỷ giá dạng chuỗi decimal).
func fxCreateBody() map[string]any {
	return map[string]any{
		"exchange_rate": "25400.0000",
		"buy_rate":      "25350.0000",
		"sell_rate":     "25450.0000",
	}
}

// AC-6: tạo mới thiếu 1 trong 3 tỷ giá ⇒ 400, KHÔNG tạo dòng 0.0000.
func TestFXRate_CreateRequiresThreeRates(t *testing.T) {
	mux := newParamsTestMux()
	for _, missing := range []string{"exchange_rate", "buy_rate", "sell_rate"} {
		body := fxCreateBody()
		delete(body, missing)
		code, _, resp := paramsCall(t, mux, "PUT", paramsFXPath+"ZTSTREQ1", body,
			"maker-1", entity.UserRoleMaker)
		if code != http.StatusBadRequest {
			t.Fatalf("thiếu %s: status = %d, want 400 (body %v)", missing, code, resp)
		}
		if got, _ := resp["code"].(string); got != ErrCodeParamsValidation {
			t.Fatalf("error code = %q, want %q", got, ErrCodeParamsValidation)
		}
	}
	// Không dòng nào được tạo.
	code, _, list := paramsCall(t, mux, "GET", "/api/v1/backoffice/params/currency", nil,
		"admin-1", entity.UserRoleAdmin)
	if code != http.StatusOK {
		t.Fatalf("list status = %d, want 200 (body %v)", code, list)
	}
	if rows, _ := list["data"].([]any); len(rows) != 0 {
		t.Fatalf("phải KHÔNG tạo dòng nào, thực tế có %d dòng", len(rows))
	}
}

// AC-6: tỷ giá 0 / âm / không phải số ⇒ 400; số hợp lệ ⇒ 201.
func TestFXRate_RejectsNonPositiveAndMalformedRate(t *testing.T) {
	mux := newParamsTestMux()
	cases := []struct {
		name string
		rate string
	}{
		{"bằng 0", "0"},
		{"âm", "-1"},
		{"không phải số", "abc"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := fxCreateBody()
			body["exchange_rate"] = tc.rate
			code, _, resp := paramsCall(t, mux, "PUT", paramsFXPath+"ZTSTBAD1", body,
				"maker-1", entity.UserRoleMaker)
			if code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (body %v)", code, resp)
			}
		})
	}
	// Giá trị hợp lệ ⇒ 201.
	code, _, resp := paramsCall(t, mux, "PUT", paramsFXPath+"ZTSTOK1", fxCreateBody(),
		"maker-1", entity.UserRoleMaker)
	if code != http.StatusCreated {
		t.Fatalf("tạo hợp lệ: status = %d, want 201 (body %v)", code, resp)
	}
}

// AC-6: mã nguyên tệ > 10 ký tự ⇒ 400 (cột VARCHAR(10), không được thành 500).
func TestFXRate_RejectsLongCurrencyCode(t *testing.T) {
	mux := newParamsTestMux()
	code, _, resp := paramsCall(t, mux, "PUT", paramsFXPath+"ABCDEFGHIJK", fxCreateBody(),
		"maker-1", entity.UserRoleMaker)
	if code != http.StatusBadRequest {
		t.Fatalf("mã 11 ký tự: status = %d, want 400 (body %v)", code, resp)
	}
	if got, _ := resp["code"].(string); got != ErrCodeParamsValidation {
		t.Fatalf("error code = %q, want %q", got, ErrCodeParamsValidation)
	}
}

// AC-4 (backend): xoá ⇒ dòng biến mất thật, GET ⇒ 404, list không còn dòng.
func TestFXRate_DeleteRemovesRow(t *testing.T) {
	mux := newParamsTestMux()
	_, _, created := paramsCall(t, mux, "PUT", paramsFXPath+"ZTSTDEL1", fxCreateBody(),
		"maker-1", entity.UserRoleMaker)
	createdData, _ := created["data"].(map[string]any)
	version, _ := createdData["version_id"].(float64)
	if version == 0 {
		t.Fatalf("thiếu version_id sau tạo: %v", created)
	}

	code, _, resp := paramsCall(t, mux, "DELETE", paramsFXPath+"ZTSTDEL1",
		map[string]any{"version_id": version}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusOK {
		t.Fatalf("DELETE status = %d, want 200 (body %v)", code, resp)
	}
	envelopeOK(t, resp)

	// GET ⇒ 404.
	code, _, body := paramsCall(t, mux, "GET", paramsFXPath+"ZTSTDEL1", nil,
		"admin-1", entity.UserRoleAdmin)
	if code != http.StatusNotFound {
		t.Fatalf("GET sau xoá = %d, want 404 (body %v)", code, body)
	}
	if got, _ := body["code"].(string); got != ErrCodeParamsNotFound {
		t.Fatalf("error code = %q, want %q", got, ErrCodeParamsNotFound)
	}

	// List không còn dòng.
	_, _, list := paramsCall(t, mux, "GET", "/api/v1/backoffice/params/currency", nil,
		"admin-1", entity.UserRoleAdmin)
	if rows, _ := list["data"].([]any); len(rows) != 0 {
		t.Fatalf("list vẫn còn %d dòng sau khi xoá", len(rows))
	}
}

// AC-6: DELETE thiếu version ⇒ 400; sai version ⇒ 409; mã không tồn tại ⇒ 404.
func TestFXRate_DeleteValidation(t *testing.T) {
	mux := newParamsTestMux()
	_, _, created := paramsCall(t, mux, "PUT", paramsFXPath+"ZTSTV1", fxCreateBody(),
		"maker-1", entity.UserRoleMaker)
	createdData, _ := created["data"].(map[string]any)
	version, _ := createdData["version_id"].(float64)

	// Thiếu version_id ⇒ 400.
	code, _, body := paramsCall(t, mux, "DELETE", paramsFXPath+"ZTSTV1",
		map[string]any{}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusBadRequest {
		t.Fatalf("DELETE thiếu version = %d, want 400 (body %v)", code, body)
	}

	// Sai version ⇒ 409, dòng còn nguyên.
	code, _, body = paramsCall(t, mux, "DELETE", paramsFXPath+"ZTSTV1",
		map[string]any{"version_id": version + 99}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusConflict {
		t.Fatalf("DELETE sai version = %d, want 409 (body %v)", code, body)
	}
	if got, _ := body["code"].(string); got != ErrCodeParamsConflict {
		t.Fatalf("error code = %q, want %q", got, ErrCodeParamsConflict)
	}
	if code, _, b := paramsCall(t, mux, "GET", paramsFXPath+"ZTSTV1", nil,
		"admin-1", entity.UserRoleAdmin); code != http.StatusOK {
		t.Fatalf("dòng phải còn sau 409, GET = %d (body %v)", code, b)
	}

	// Mã không tồn tại ⇒ 404.
	code, _, body = paramsCall(t, mux, "DELETE", paramsFXPath+"ZTSTNX1",
		map[string]any{"version_id": 1}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusNotFound {
		t.Fatalf("DELETE mã thiếu = %d, want 404 (body %v)", code, body)
	}
}

// AC-5: kết xuất CSV — BOM UTF-8, tiêu đề tiếng Việt, tỷ giá nguyên bản.
func TestFXRate_ExportCSV(t *testing.T) {
	mux := newParamsTestMux()
	paramsCall(t, mux, "PUT", paramsFXPath+"ZTSTCSV1", fxCreateBody(),
		"maker-1", entity.UserRoleMaker)

	req := httptest.NewRequest("GET", paramsFXPath+"export", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("export status = %d, want 200 (body %s)", rr.Code, rr.Body.String())
	}
	if ct := rr.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/csv") {
		t.Fatalf("Content-Type = %q, want text/csv…", ct)
	}
	if cd := rr.Header().Get("Content-Disposition"); !strings.Contains(cd, "ty-gia-nguyen-te.csv") {
		t.Fatalf("Content-Disposition = %q, want filename ty-gia-nguyen-te.csv", cd)
	}
	raw := rr.Body.Bytes()
	if len(raw) < 3 || raw[0] != 0xEF || raw[1] != 0xBB || raw[2] != 0xBF {
		t.Fatalf("CSV thiếu BOM UTF-8 (3 byte đầu = % x)", raw[:min(3, len(raw))])
	}
	text := string(raw[3:])
	if !strings.Contains(text, "Nguyên tệ,Tỷ giá quy đổi,Tỷ giá mua,Tỷ giá bán,Trạng thái") {
		t.Fatalf("CSV thiếu tiêu đề cột: %q", text)
	}
	if !strings.Contains(text, "ZTSTCSV1,25400.0000,25350.0000,25450.0000,Đang áp dụng") {
		t.Fatalf("CSV thiếu dòng dữ liệu: %q", text)
	}
}

// ── 09-36: Thành viên kinh doanh / môi giới (HDSD 2.2.7) ───────────────────────
//
// Khoá nghiệp vụ = Mã thành viên (`member_code`, số). Tất cả chạy trên adapter
// RAM (`newParamsTestMux`) nên KHÔNG cần DB.

const paramsMemberPath = "/api/v1/backoffice/params/members/"

// memberCreateBody là body tạo mới hợp lệ.
func memberCreateBody() map[string]any {
	return map[string]any{
		"member_type":  "TRADING_MEMBER",
		"company_name": "Cty Test",
		"address":      "123 Đường",
		"phone":        "0901234567",
		"website":      "https://x.vn",
		"status":       "ACTIVE",
	}
}

// AC-2/AC-5: tạo mới ⇒ 201, mã số giữ nguyên chuỗi, maker = actor (KHÔNG phải
// giá trị client gửi lên trong body).
func TestTradingMember_CreateIsValidAndDefaults(t *testing.T) {
	mux := newParamsTestMux()
	body := memberCreateBody()
	body["maker_id"] = "client-gia-mao" // client tự khai maker ⇒ phải bị bỏ qua
	code, _, resp := paramsCall(t, mux, "PUT", paramsMemberPath+"990001", body,
		"maker-1", entity.UserRoleMaker)
	if code != http.StatusCreated {
		t.Fatalf("tạo thành viên: status = %d, want 201 (body %v)", code, resp)
	}
	data, _ := resp["data"].(map[string]any)
	if got, _ := data["member_code"].(string); got != "990001" {
		t.Fatalf("member_code = %q, want 990001", got)
	}
	if got, _ := data["id"].(string); got != "990001" {
		t.Fatalf("id = %q, want 990001 (id mirror member_code)", got)
	}
	if got, _ := data["status"].(string); got != "ACTIVE" {
		t.Fatalf("status = %q, want ACTIVE", got)
	}
	if got, _ := data["maker_id"].(string); got != "maker-1" {
		t.Fatalf("maker_id = %q, want maker-1 (actor, KHÔNG phải client)", got)
	}
	if got, _ := data["version_id"].(float64); got != 1 {
		t.Fatalf("version_id = %v, want 1", got)
	}
}

// AC-2: Mã trùng ⇒ client chặn; API thì PUT lại mã cũ là SỬA (cần version_id).
func TestTradingMember_MemberTypeAndStatusAccepted(t *testing.T) {
	mux := newParamsTestMux()
	body := memberCreateBody()
	body["member_type"] = "BROKERAGE_MEMBER"
	body["status"] = "PAUSED"
	code, _, resp := paramsCall(t, mux, "PUT", paramsMemberPath+"990002", body,
		"maker-1", entity.UserRoleMaker)
	if code != http.StatusCreated {
		t.Fatalf("status = %d, want 201 (body %v)", code, resp)
	}
	data, _ := resp["data"].(map[string]any)
	if got, _ := data["member_type"].(string); got != "BROKERAGE_MEMBER" {
		t.Fatalf("member_type = %q, want BROKERAGE_MEMBER", got)
	}
	if got, _ := data["status"].(string); got != "PAUSED" {
		t.Fatalf("status = %q, want PAUSED", got)
	}
}

// AC-5: mọi input sai ⇒ 400 với đúng mã lỗi `ERR_PARAMS_001` (không phải 500).
func TestTradingMember_RejectsInvalidPayload(t *testing.T) {
	long4000 := strings.Repeat("a", 4001)
	cases := []struct {
		name string
		code string
		body map[string]any
	}{
		{"mã không phải số", "abc", memberCreateBody()},
		{"mã 21 số", "123456789012345678901", memberCreateBody()},
		{"loại sai", "990003", map[string]any{"member_type": "XYZ", "company_name": "C"}},
		{"trạng thái sai", "990004", map[string]any{"company_name": "C", "status": "XYZ"}},
		{"thiếu tên công ty", "990005", map[string]any{"member_type": "TRADING_MEMBER"}},
		{"tên công ty quá dài", "990006", map[string]any{"company_name": long4000}},
		{"địa chỉ quá dài", "990007", map[string]any{"company_name": "C", "address": long4000}},
		{"điện thoại không phải số", "990008", map[string]any{"company_name": "C", "phone": "abc"}},
		{"điện thoại quá dài", "990009", map[string]any{"company_name": "C", "phone": strings.Repeat("1", 51)}},
		{"website quá dài", "990010", map[string]any{"company_name": "C", "website": strings.Repeat("w", 256)}},
		{"body lệch mã", "990011", map[string]any{"member_code": "999999", "company_name": "C"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mux := newParamsTestMux()
			code, _, resp := paramsCall(t, mux, "PUT", paramsMemberPath+tc.code, tc.body,
				"maker-1", entity.UserRoleMaker)
			if code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (body %v)", code, resp)
			}
			if got, _ := resp["code"].(string); got != ErrCodeParamsValidation {
				t.Fatalf("error code = %q, want %q", got, ErrCodeParamsValidation)
			}
			// Không được tạo dòng nào.
			_, _, list := paramsCall(t, mux, "GET", "/api/v1/backoffice/params/members", nil,
				"admin-1", entity.UserRoleAdmin)
			if rows, _ := list["data"].([]any); len(rows) != 0 {
				t.Fatalf("phải KHÔNG tạo dòng nào, thực tế có %d dòng", len(rows))
			}
		})
	}
}

// AC-3: sửa cần version_id (thiếu ⇒ 400, sai ⇒ 409, đúng ⇒ 200 + version tăng).
func TestTradingMember_EditRequiresVersion(t *testing.T) {
	mux := newParamsTestMux()
	_, _, created := paramsCall(t, mux, "PUT", paramsMemberPath+"990020", memberCreateBody(),
		"maker-1", entity.UserRoleMaker)
	data, _ := created["data"].(map[string]any)
	version, _ := data["version_id"].(float64)

	body := memberCreateBody()
	body["company_name"] = "Cty Test 2"

	// Thiếu version_id ⇒ 400.
	code, _, resp := paramsCall(t, mux, "PUT", paramsMemberPath+"990020", body,
		"maker-1", entity.UserRoleMaker)
	if code != http.StatusBadRequest {
		t.Fatalf("sửa thiếu version: status = %d, want 400 (body %v)", code, resp)
	}

	// Sai version ⇒ 409.
	body["version_id"] = 99
	code, _, resp = paramsCall(t, mux, "PUT", paramsMemberPath+"990020", body,
		"maker-1", entity.UserRoleMaker)
	if code != http.StatusConflict {
		t.Fatalf("sửa sai version: status = %d, want 409 (body %v)", code, resp)
	}
	if got, _ := resp["code"].(string); got != ErrCodeParamsConflict {
		t.Fatalf("error code = %q, want %q", got, ErrCodeParamsConflict)
	}

	// Đúng version ⇒ 200 + version tăng 1.
	body["version_id"] = version
	code, _, resp = paramsCall(t, mux, "PUT", paramsMemberPath+"990020", body,
		"maker-1", entity.UserRoleMaker)
	if code != http.StatusOK {
		t.Fatalf("sửa đúng version: status = %d, want 200 (body %v)", code, resp)
	}
	data, _ = resp["data"].(map[string]any)
	if got, _ := data["company_name"].(string); got != "Cty Test 2" {
		t.Fatalf("company_name = %q, want Cty Test 2", got)
	}
	if got, _ := data["version_id"].(float64); got != version+1 {
		t.Fatalf("version_id = %v, want %v", got, version+1)
	}
}

// AC-3: xoá thật (version-guard) ⇒ dòng biến mất, GET ⇒ 404.
func TestTradingMember_DeleteRemovesRow(t *testing.T) {
	mux := newParamsTestMux()
	_, _, created := paramsCall(t, mux, "PUT", paramsMemberPath+"990030", memberCreateBody(),
		"maker-1", entity.UserRoleMaker)
	data, _ := created["data"].(map[string]any)
	version, _ := data["version_id"].(float64)

	// Thiếu version_id ⇒ 400.
	code, _, resp := paramsCall(t, mux, "DELETE", paramsMemberPath+"990030", nil,
		"maker-1", entity.UserRoleMaker)
	if code != http.StatusBadRequest {
		t.Fatalf("xoá thiếu version: status = %d, want 400 (body %v)", code, resp)
	}

	// Sai version ⇒ 409.
	code, _, resp = paramsCall(t, mux, "DELETE", paramsMemberPath+"990030", map[string]any{"version_id": 99},
		"maker-1", entity.UserRoleMaker)
	if code != http.StatusConflict {
		t.Fatalf("xoá sai version: status = %d, want 409 (body %v)", code, resp)
	}

	// Đúng version ⇒ 200 + dòng gone.
	code, _, resp = paramsCall(t, mux, "DELETE", paramsMemberPath+"990030", map[string]any{"version_id": version},
		"maker-1", entity.UserRoleMaker)
	if code != http.StatusOK {
		t.Fatalf("xoá đúng version: status = %d, want 200 (body %v)", code, resp)
	}
	code, _, resp = paramsCall(t, mux, "GET", paramsMemberPath+"990030", nil,
		"admin-1", entity.UserRoleAdmin)
	if code != http.StatusNotFound {
		t.Fatalf("GET sau xoá: status = %d, want 404 (body %v)", code, resp)
	}
	// Mã không tồn tại ⇒ 404.
	code, _, resp = paramsCall(t, mux, "DELETE", paramsMemberPath+"990031", map[string]any{"version_id": 1},
		"maker-1", entity.UserRoleMaker)
	if code != http.StatusNotFound {
		t.Fatalf("xoá mã lạ: status = %d, want 404 (body %v)", code, resp)
	}
}

// AC-4: kết xuất CSV - BOM UTF-8, header 7 cột, nhãn tiếng Việt.
func TestTradingMember_ExportCSV(t *testing.T) {
	mux := newParamsTestMux()
	paramsCall(t, mux, "PUT", paramsMemberPath+"990040", memberCreateBody(),
		"maker-1", entity.UserRoleMaker)

	req := httptest.NewRequest("GET", paramsMemberPath+"export", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("export status = %d, want 200 (body %s)", rr.Code, rr.Body.String())
	}
	if ct := rr.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/csv") {
		t.Fatalf("Content-Type = %q, want text/csv", ct)
	}
	if cd := rr.Header().Get("Content-Disposition"); !strings.Contains(cd, "thanh-vien-kinh-doanh.csv") {
		t.Fatalf("Content-Disposition = %q, want filename thanh-vien-kinh-doanh.csv", cd)
	}
	raw := rr.Body.Bytes()
	if len(raw) < 3 || raw[0] != 0xEF || raw[1] != 0xBB || raw[2] != 0xBF {
		t.Fatalf("CSV thiếu BOM UTF-8 (3 byte đầu = % x)", raw[:min(3, len(raw))])
	}
	text := string(raw[3:])
	if !strings.Contains(text, "Mã,Thành viên,Tên công ty,Địa chỉ,Số điện thoại,Website,Trạng thái") {
		t.Fatalf("CSV thiếu tiêu đề 7 cột: %q", text)
	}
	if !strings.Contains(text, "990040,Thành viên kinh doanh,Cty Test,123 Đường,0901234567,https://x.vn,Đang hoạt động") {
		t.Fatalf("CSV thiếu dòng dữ liệu: %q", text)
	}
}

// AC-4: `/members/export` phải thắng wildcard `/members/{code}` (không phải 404).
func TestTradingMember_ExportRouteIsNotTreatedAsID(t *testing.T) {
	mux := newParamsTestMux()
	code, _, resp := paramsCall(t, mux, "GET", paramsMemberPath+"export", nil,
		"admin-1", entity.UserRoleAdmin)
	if code != http.StatusOK {
		t.Fatalf("GET /members/export: status = %d, want 200 (body %v)", code, resp)
	}
}

// ── 09-38: Hàng hóa (commodities) ─────────────────────────────────────────────

// newParamsTestMuxWithRepo trả kèm repo RAM để test seed được dữ liệu phụ
// (ví dụ tỷ giá quy đổi — server cần nó để tính `margin_vnd`).
func newParamsTestMuxWithRepo() (*http.ServeMux, *persistence.InMemoryProductConfigRepository) {
	repo := persistence.NewInMemoryProductConfigRepository()
	mux := http.NewServeMux()
	NewParamsHandler(repo).Register(mux)
	return mux, repo
}

// commodityValidBody là body hợp lệ (20 field theo đặc tả).
func commodityValidBody() map[string]any {
	return map[string]any{
		"commodity_name":           "Dầu đậu tương",
		"commodity_group":          "AGRICULTURE",
		"exchange":                 "CBOT",
		"country_code":             "VN",
		"min_tick_step":            "0.0001",
		"contract_size":            "5000 giạ/Lot",
		"contract_unit":            "Ton",
		"lot":                      1,
		"min_qty":                  1,
		"price_quote_desc":         "Cent/giạ",
		"price_quote_unit":         "1.0000",
		"expiration_months":        "3,6,9,12",
		"margin_original_currency": "100.0000",
		"margin_vnd":               "1.0000",
		"currency_code":            "USD",
		"commodity_fee":            "0.5000",
		"status":                   "ACTIVE",
		"price_limit_type":         "ABSOLUTE",
		"price_limit_value":        "500",
		"trading_hours":            "08:30-15:00;16:00-17:00",
		"notes":                    "ghi chú",
	}
}

// seedUSDfxRate seed tỷ giá USD (cần cho `margin_vnd` do server tính).
func seedUSDfxRate(t *testing.T, repo *persistence.InMemoryProductConfigRepository) {
	t.Helper()
	rate := &entity.CurrencyExchangeRate{
		CurrencyCode: "USD",
		ExchangeRate: decimal.RequireFromString("25450.0000"),
		BuyRate:      decimal.RequireFromString("25350.0000"),
		SellRate:     decimal.RequireFromString("25450.0000"),
		Status:       "ACTIVE",
	}
	if err := repo.SaveFXRate(context.Background(), rate); err != nil {
		t.Fatalf("seed tỷ giá USD: %v", err)
	}
}

// AC-2: mọi field sai ⇒ 400 với đúng mã `ERR_PARAMS_001`; body hợp lệ ⇒ 201.
func TestCommodity_CreateValidatesAllFields(t *testing.T) {
	cases := []struct {
		name string
		mut  func(map[string]any)
	}{
		{"thiếu tên", func(b map[string]any) { delete(b, "commodity_name") }},
		{"thiếu nhóm", func(b map[string]any) { delete(b, "commodity_group") }},
		{"thiếu sở giao dịch", func(b map[string]any) { delete(b, "exchange") }},
		{"nhóm sai", func(b map[string]any) { b["commodity_group"] = "XYZ" }},
		{"sở giao dịch sai", func(b map[string]any) { b["exchange"] = "HOSE" }},
		{"tiền tệ sai", func(b map[string]any) { b["currency_code"] = "EUR" }},
		{"trạng thái sai", func(b map[string]any) { b["status"] = "XYZ" }},
		{"bước giá không phải số", func(b map[string]any) { b["min_tick_step"] = "abc" }},
		{"bước giá âm", func(b map[string]any) { b["min_tick_step"] = "-1" }},
		{"đơn vị yết giá không phải số", func(b map[string]any) { b["price_quote_unit"] = "x" }},
		{"ký quỹ không phải số", func(b map[string]any) { b["margin_original_currency"] = "abc" }},
		{"lô bằng 0", func(b map[string]any) { b["lot"] = 0 }},
		{"KL tối thiểu âm", func(b map[string]any) { b["min_qty"] = -1 }},
		{"biên độ tuyệt đối là số thập phân", func(b map[string]any) { b["price_limit_value"] = "500.5" }},
		{"biên độ tương đối quá 1 chữ số thập phân", func(b map[string]any) {
			b["price_limit_type"] = "RELATIVE"
			b["price_limit_value"] = "0.05"
		}},
		{"biên độ tương đối bằng 0", func(b map[string]any) {
			b["price_limit_type"] = "RELATIVE"
			b["price_limit_value"] = "0"
		}},
		{"tháng đến hạn sai", func(b map[string]any) { b["expiration_months"] = "3,13" }},
		{"giờ giao dịch sai", func(b map[string]any) { b["trading_hours"] = "8:30" }},
		{"ghi chú quá 4000", func(b map[string]any) { b["notes"] = strings.Repeat("x", 4001) }},
		{"mã quốc gia quá 10", func(b map[string]any) { b["country_code"] = "VN-HANOI-XX" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mux, repo := newParamsTestMuxWithRepo()
			seedUSDfxRate(t, repo)
			body := commodityValidBody()
			tc.mut(body)
			code, _, resp := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/commodities/ZTSTC38", body,
				"maker-1", entity.UserRoleMaker)
			if code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (body %v)", code, resp)
			}
			if got, _ := resp["code"].(string); got != ErrCodeParamsValidation {
				t.Fatalf("error code = %q, want %q", got, ErrCodeParamsValidation)
			}
		})
	}

	// Body hợp lệ ⇒ 201.
	mux, repo := newParamsTestMuxWithRepo()
	seedUSDfxRate(t, repo)
	code, _, resp := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/commodities/ZTSTOK38", commodityValidBody(),
		"maker-1", entity.UserRoleMaker)
	if code != http.StatusCreated {
		t.Fatalf("tạo hợp lệ: status = %d, want 201 (body %v)", code, resp)
	}
}

// AC-3: `margin_vnd` do SERVER tính (giá trị client gửi bị bỏ qua) + maker = actor.
func TestCommodity_MarginVNDComputedServerSide(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	seedUSDfxRate(t, repo)
	body := commodityValidBody()
	body["margin_vnd"] = "1.0000" // client gửi sai ⇒ phải bị bỏ qua
	code, _, resp := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/commodities/ZTSTM3838", body,
		"maker-1", entity.UserRoleMaker)
	if code != http.StatusCreated {
		t.Fatalf("status = %d, want 201 (body %v)", code, resp)
	}
	data, _ := resp["data"].(map[string]any)
	// 100.0000 × 25450.0000 = 2545000.0000
	if got, _ := data["margin_vnd"].(string); got != "2545000" {
		t.Fatalf("margin_vnd = %q, want 2545000 (server tính 100 × 25450, không lấy giá trị client)", got)
	}
	if got, _ := data["maker_id"].(string); got != "maker-1" {
		t.Fatalf("maker_id = %q, want maker-1 (actor)", got)
	}
}

// AC-1: xoá version-guard (400/409/404/200).
func TestCommodity_DeleteValidation(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	seedUSDfxRate(t, repo)
	_, _, created := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/commodities/ZTSTD3838",
		commodityValidBody(), "maker-1", entity.UserRoleMaker)
	data, _ := created["data"].(map[string]any)
	version, _ := data["version_id"].(float64)

	// Thiếu version_id ⇒ 400.
	code, _, resp := paramsCall(t, mux, "DELETE", "/api/v1/backoffice/params/commodities/ZTSTD3838", nil,
		"maker-1", entity.UserRoleMaker)
	if code != http.StatusBadRequest {
		t.Fatalf("xoá thiếu version: status = %d, want 400 (body %v)", code, resp)
	}
	// Sai version ⇒ 409.
	code, _, resp = paramsCall(t, mux, "DELETE", "/api/v1/backoffice/params/commodities/ZTSTD3838",
		map[string]any{"version_id": 99}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusConflict {
		t.Fatalf("xoá sai version: status = %d, want 409 (body %v)", code, resp)
	}
	if got, _ := resp["code"].(string); got != ErrCodeParamsConflict {
		t.Fatalf("error code = %q, want %q", got, ErrCodeParamsConflict)
	}
	// Mã không có ⇒ 404.
	code, _, resp = paramsCall(t, mux, "DELETE", "/api/v1/backoffice/params/commodities/ZTSTNOPE38",
		map[string]any{"version_id": 1}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusNotFound {
		t.Fatalf("xoá mã lạ: status = %d, want 404 (body %v)", code, resp)
	}
	// Đúng version ⇒ 200 + dòng mất.
	code, _, resp = paramsCall(t, mux, "DELETE", "/api/v1/backoffice/params/commodities/ZTSTD3838",
		map[string]any{"version_id": version}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusOK {
		t.Fatalf("xoá đúng version: status = %d, want 200 (body %v)", code, resp)
	}
	_, _, list := paramsCall(t, mux, "GET", "/api/v1/backoffice/params/commodities", nil,
		"admin-1", entity.UserRoleAdmin)
	if rows, _ := list["data"].([]any); len(rows) != 0 {
		t.Fatalf("sau xoá phải còn 0 dòng, thực tế %d", len(rows))
	}
}

// AC-1: xoá mã dev seed ⇒ 409 + dòng CÒN nguyên vẹn (market watch + WS giá đọc nó).
func TestCommodity_DeleteRejectsDevSeed(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	seedUSDfxRate(t, repo)
	seed := &entity.CommodityConfig{
		CommodityCode: "ZLE", CommodityName: "Dầu đậu tương", CommodityGroup: "AGRICULTURE",
		Exchange: "CBOT", MinTickStep: decimal.RequireFromString("0.00001"),
		PriceQuoteUnit: decimal.RequireFromString("1.0000"), CurrencyCode: "USD",
		MarginOriginalCurrency: decimal.RequireFromString("12.0000"), Status: "ACTIVE",
	}
	if err := repo.SaveCommodity(context.Background(), seed); err != nil {
		t.Fatalf("seed dòng dev: %v", err)
	}
	code, _, resp := paramsCall(t, mux, "DELETE", "/api/v1/backoffice/params/commodities/ZLE",
		map[string]any{"version_id": 1}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusConflict {
		t.Fatalf("xoá mã dev seed: status = %d, want 409 (body %v)", code, resp)
	}
	if _, err := repo.GetCommodity(context.Background(), "ZLE"); err != nil {
		t.Fatalf("dòng dev seed phải còn nguyên: %v", err)
	}
}

// AC-1: export CSV — BOM + header 22 cột (20 field + cột trạng thái/giá trị).

// ── 09-39: Hợp đồng (contracts) ──────────────────────────────────────────────

// contractValidBody là body hợp lệ (mã HĐ "ZTSK25" = ZTS + K(5) + 25).
func contractValidBody() map[string]any {
	return map[string]any{
		"commodity_code":   "ZTS",
		"contract_name":    "Dau dau tuong thang 5/2025",
		"last_trading_day": "2025-05-20",
		"first_notice_day": "2025-05-10",
		"expiry_month":     5,
		"expiry_year":      2025,
		"floor_price":      "650.0000",
		"ceiling_price":    "1450.0000",
		"reference_price":  "1040.5000",
		"settlement_price": "1040.5000",
		"status":           "PENDING_TRADING",
	}
}

// seedContractCommodity seed hàng hóa (bước giá 0.5 ⇒ giá HĐ phải là bội số).
func seedContractCommodity(t *testing.T, repo *persistence.InMemoryProductConfigRepository, code string) {
	t.Helper()
	comm := &entity.CommodityConfig{
		CommodityCode: code, CommodityName: "HH test", CommodityGroup: "AGRICULTURE",
		Exchange: "CBOT", MinTickStep: decimal.RequireFromString("0.5"),
		PriceQuoteUnit: decimal.RequireFromString("1.0000"), CurrencyCode: "USD",
		MarginOriginalCurrency: decimal.RequireFromString("100.0000"), Status: "ACTIVE",
		Lot: 1, MinQty: 1,
	}
	if err := repo.SaveCommodity(context.Background(), comm); err != nil {
		t.Fatalf("seed hàng hóa %s: %v", code, err)
	}
}

// AC-2: mã HĐ / ngày / giá / bước giá / trạng thái sai ⇒ 400 ERR_PARAMS_001.
func TestContract_ValidatesCodeAndPrices(t *testing.T) {
	cases := []struct {
		name string
		code string
		mut  func(map[string]any)
	}{
		{"mã HĐ thiếu ký tự", "ZTSK2", nil},
		{"ký tự tháng sai", "ZTSAK25", nil},
		{"mã HĐ không bắt đầu bằng mã HH", "ZXXK25", nil},
		{"tháng đến hạn lệch ký tự trong mã", "ZTSK25", func(b map[string]any) { b["expiry_month"] = 6 }},
		{"năm đến hạn lệch 2 số cuối mã", "ZTSK25", func(b map[string]any) { b["expiry_year"] = 2026 }},
		{"tháng đến hạn ngoài 1..12", "ZTSK25", func(b map[string]any) { b["expiry_month"] = 13 }},
		{"năm đến hạn < 2000", "ZTSK25", func(b map[string]any) { b["expiry_year"] = 1999 }},
		{"hàng hóa không tồn tại", "ZTSK25", func(b map[string]any) { b["commodity_code"] = "ZZZ" }},
		{"thiếu tên hợp đồng", "ZTSK25", func(b map[string]any) { b["contract_name"] = "" }},
		{"thiếu ngày giao dịch cuối cùng", "ZTSK25", func(b map[string]any) { b["last_trading_day"] = "" }},
		{"ngày GDCC <= ngày thông báo", "ZTSK25", func(b map[string]any) { b["first_notice_day"] = "2025-05-25" }},
		{"giá sàn > giá trần", "ZTSK25", func(b map[string]any) { b["floor_price"] = "1500.0000" }},
		{"giá tham chiếu ngoài [sàn, trần]", "ZTSK25", func(b map[string]any) { b["reference_price"] = "2000.0000" }},
		{"giá không là bội số bước giá", "ZTSK25", func(b map[string]any) { b["floor_price"] = "650.2500" }},
		{"giá sàn bằng 0", "ZTSK25", func(b map[string]any) { b["floor_price"] = "0.0000" }},
		{"giá trần không phải số", "ZTSK25", func(b map[string]any) { b["ceiling_price"] = "abc" }},
		{"giá vượt 4 chữ số thập phân", "ZTSK25", func(b map[string]any) { b["settlement_price"] = "1040.50000" }},
		{"trạng thái sai", "ZTSK25", func(b map[string]any) { b["status"] = "XYZ" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mux, repo := newParamsTestMuxWithRepo()
			seedContractCommodity(t, repo, "ZTS")
			body := contractValidBody()
			if tc.mut != nil {
				tc.mut(body)
			}
			code, _, resp := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/contracts/"+tc.code, body,
				"maker-1", entity.UserRoleMaker)
			if code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (body %v)", code, resp)
			}
			if got, _ := resp["code"].(string); got != ErrCodeParamsValidation {
				t.Fatalf("error code = %q, want %q", got, ErrCodeParamsValidation)
			}
		})
	}

	// Body hợp lệ ⇒ 201 + `maker_id` = actor + `status` mặc định PENDING_TRADING.
	mux, repo := newParamsTestMuxWithRepo()
	seedContractCommodity(t, repo, "ZTS")
	code, _, resp := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/contracts/ZTSK25",
		contractValidBody(), "maker-1", entity.UserRoleMaker)
	if code != http.StatusCreated {
		t.Fatalf("tạo hợp đồng hợp lệ: status = %d, want 201 (body %v)", code, resp)
	}
	data, _ := resp["data"].(map[string]any)
	if got, _ := data["maker_id"].(string); got != "maker-1" {
		t.Fatalf("maker_id = %q, want maker-1 (actor)", got)
	}
	if got, _ := data["status"].(string); got != "PENDING_TRADING" {
		t.Fatalf("status = %q, want PENDING_TRADING", got)
	}
}

// AC-2: `status` mặc định PENDING_TRADING khi client không gửi (AC-3).
func TestContract_StatusDefaultPendingTrading(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	seedContractCommodity(t, repo, "ZTS")
	body := contractValidBody()
	delete(body, "status")
	code, _, resp := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/contracts/ZTSK25", body,
		"maker-1", entity.UserRoleMaker)
	if code != http.StatusCreated {
		t.Fatalf("status = %d, want 201 (body %v)", code, resp)
	}
	data, _ := resp["data"].(map[string]any)
	if got, _ := data["status"].(string); got != "PENDING_TRADING" {
		t.Fatalf("status = %q, want PENDING_TRADING (mặc định)", got)
	}
}

// AC-1: xoá version-guard (400/409/404/200).
func TestContract_DeleteValidation(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	seedContractCommodity(t, repo, "ZTS")
	_, _, created := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/contracts/ZTSK25",
		contractValidBody(), "maker-1", entity.UserRoleMaker)
	data, _ := created["data"].(map[string]any)
	version, _ := data["version_id"].(float64)

	// Thiếu version_id ⇒ 400.
	code, _, resp := paramsCall(t, mux, "DELETE", "/api/v1/backoffice/params/contracts/ZTSK25", nil,
		"maker-1", entity.UserRoleMaker)
	if code != http.StatusBadRequest {
		t.Fatalf("xoá thiếu version: status = %d, want 400 (body %v)", code, resp)
	}
	// Sai version ⇒ 409.
	code, _, resp = paramsCall(t, mux, "DELETE", "/api/v1/backoffice/params/contracts/ZTSK25",
		map[string]any{"version_id": 99}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusConflict {
		t.Fatalf("xoá sai version: status = %d, want 409 (body %v)", code, resp)
	}
	if got, _ := resp["code"].(string); got != ErrCodeParamsConflict {
		t.Fatalf("error code = %q, want %q", got, ErrCodeParamsConflict)
	}
	// Mã không có ⇒ 404.
	code, _, resp = paramsCall(t, mux, "DELETE", "/api/v1/backoffice/params/contracts/ZTSNOPE",
		map[string]any{"version_id": 1}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusNotFound {
		t.Fatalf("xoá mã lạ: status = %d, want 404 (body %v)", code, resp)
	}
	// Đúng version ⇒ 200 + dòng mất.
	code, _, resp = paramsCall(t, mux, "DELETE", "/api/v1/backoffice/params/contracts/ZTSK25",
		map[string]any{"version_id": version}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusOK {
		t.Fatalf("xoá đúng version: status = %d, want 200 (body %v)", code, resp)
	}
}

// AC-1: xoá mã dev seed `ZLEK25` ⇒ 409 + dòng CÒN nguyên vẹn.
func TestContract_DeleteRejectsDevSeed(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	seed := &entity.ContractConfig{
		ContractCode: devSeedContractCode, CommodityCode: "ZLE", ContractName: "HD dev",
		Status: "TRADING", ExpiryMonth: 5, ExpiryYear: 2025,
		FloorPrice:      decimal.RequireFromString("650.0000"),
		CeilingPrice:    decimal.RequireFromString("1450.0000"),
		SettlementPrice: decimal.RequireFromString("1040.5000"),
		ReferencePrice:  decimal.RequireFromString("1040.5000"),
	}
	if err := repo.SaveContract(context.Background(), seed); err != nil {
		t.Fatalf("seed dòng dev: %v", err)
	}
	code, _, resp := paramsCall(t, mux, "DELETE", "/api/v1/backoffice/params/contracts/"+devSeedContractCode,
		map[string]any{"version_id": 1}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusConflict {
		t.Fatalf("xoá mã dev seed: status = %d, want 409 (body %v)", code, resp)
	}
	if _, err := repo.GetContract(context.Background(), devSeedContractCode); err != nil {
		t.Fatalf("dòng dev seed phải còn nguyên: %v", err)
	}
}

// AC-1: export CSV — BOM + header 12 cột.
func TestContract_ExportCSV(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	seedContractCommodity(t, repo, "ZTS")
	paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/contracts/ZTSK25",
		contractValidBody(), "maker-1", entity.UserRoleMaker)

	req := httptest.NewRequest("GET", "/api/v1/backoffice/params/contracts/export", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("export status = %d, want 200", rr.Code)
	}
	raw := rr.Body.Bytes()
	if len(raw) < 3 || raw[0] != 0xEF || raw[1] != 0xBB || raw[2] != 0xBF {
		t.Fatalf("CSV thiếu BOM UTF-8 (3 byte đầu = % x)", raw[:min(3, len(raw))])
	}
	text := string(raw[3:])
	if !strings.Contains(text, "Mã hợp đồng,Mã hàng hóa,Tên hợp đồng,Ngày thông báo đầu tiên") {
		t.Fatalf("CSV thiếu tiêu đề: %q", text)
	}
	if !strings.Contains(text, "ZTSK25") {
		t.Fatalf("CSV thiếu dòng dữ liệu: %q", text)
	}
}

func TestCommodity_ExportCSV(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	seedUSDfxRate(t, repo)
	paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/commodities/ZTSTCSV38",
		commodityValidBody(), "maker-1", entity.UserRoleMaker)

	req := httptest.NewRequest("GET", "/api/v1/backoffice/params/commodities/export", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("export status = %d, want 200", rr.Code)
	}
	raw := rr.Body.Bytes()
	if len(raw) < 3 || raw[0] != 0xEF || raw[1] != 0xBB || raw[2] != 0xBF {
		t.Fatalf("CSV thiếu BOM UTF-8 (3 byte đầu = % x)", raw[:min(3, len(raw))])
	}
	text := string(raw[3:])
	if !strings.Contains(text, "Mã hàng hóa,Tên hàng hóa,Nhóm hàng hóa,Sở giao dịch,Mã quốc gia") {
		t.Fatalf("CSV thiếu tiêu đề: %q", text)
	}
	if !strings.Contains(text, "ZTSTCSV38") {
		t.Fatalf("CSV thiếu dòng dữ liệu: %q", text)
	}
}

// 09-36 reflect: tạo trùng Mã mà client KHÔNG chặn (bỏ guard UI) ⇒ 400 với
// thông điệp version, KHÔNG phải 500 và KHÔNG ghi đè dòng cũ.
func TestTradingMember_DuplicateCreateIsRejected(t *testing.T) {
	mux := newParamsTestMux()
	paramsCall(t, mux, "PUT", paramsMemberPath+"990060", memberCreateBody(),
		"maker-1", entity.UserRoleMaker)
	code, _, resp := paramsCall(t, mux, "PUT", paramsMemberPath+"990060", memberCreateBody(),
		"maker-1", entity.UserRoleMaker)
	if code != http.StatusBadRequest {
		t.Fatalf("tạo trùng mã: status = %d, want 400 (body %v)", code, resp)
	}
	_, _, list := paramsCall(t, mux, "GET", "/api/v1/backoffice/params/members", nil,
		"admin-1", entity.UserRoleAdmin)
	if rows, _ := list["data"].([]any); len(rows) != 1 {
		t.Fatalf("phải còn đúng 1 dòng (không ghi đè), thực tế %d", len(rows))
	}
}

// AC-3 (09-39 UNIFY follow-up): `fxRateFor` chỉ dùng tỷ giá **ACTIVE** và
// lấy dòng `effective_date` mới nhất.
func TestPickActiveFXRate(t *testing.T) {
	old := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	recent := time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC)

	// Không có dòng nào ACTIVE cho mã đó ⇒ false.
	if _, ok := pickActiveFXRate(nil, "USD"); ok {
		t.Fatalf("pickActiveFXRate(nil) phai tra false")
	}
	// Dòng INACTIVE bị bỏ qua.
	inactive := entity.CurrencyExchangeRate{
		CurrencyCode: "USD", ExchangeRate: decimal.RequireFromString("25000.0000"),
		Status: "INACTIVE", EffectiveDate: recent,
	}
	if _, ok := pickActiveFXRate([]entity.CurrencyExchangeRate{inactive}, "USD"); ok {
		t.Fatalf("dong INACTIVE khong duoc dung lam ty gia")
	}
	// Nhiều dòng ACTIVE ⇒ lấy `effective_date` mới nhất.
	older := entity.CurrencyExchangeRate{
		CurrencyCode: "USD", ExchangeRate: decimal.RequireFromString("24000.0000"),
		Status: "ACTIVE", EffectiveDate: old,
	}
	newer := entity.CurrencyExchangeRate{
		CurrencyCode: "USD", ExchangeRate: decimal.RequireFromString("25000.0000"),
		Status: "ACTIVE", EffectiveDate: recent,
	}
	rate, ok := pickActiveFXRate([]entity.CurrencyExchangeRate{older, newer}, "USD")
	if !ok {
		t.Fatalf("phai tim thay ty gia ACTIVE")
	}
	if !rate.Equal(decimal.RequireFromString("25000.0000")) {
		t.Fatalf("phai lay dong effective_date moi nhat, got %s", rate)
	}
}

// AC-3: hàng hóa không tính được ký quỹ VND khi tỷ giá đã ngừng áp dụng.
func TestCommodity_RejectsInactiveFXRate(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	seedContractCommodity(t, repo, "ZTS")
	rate := &entity.CurrencyExchangeRate{
		CurrencyCode: "USD", ExchangeRate: decimal.RequireFromString("25000.0000"),
		BuyRate: decimal.RequireFromString("25450.0000"), SellRate: decimal.RequireFromString("25660.0000"),
		Status: "INACTIVE",
	}
	if err := repo.SaveFXRate(context.Background(), rate); err != nil {
		t.Fatalf("seed ty gia: %v", err)
	}
	code, _, resp := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/commodities/ZTSK25",
		contractValidBody(), "maker-1", entity.UserRoleMaker)
	if code != http.StatusBadRequest {
		t.Fatalf("ty gia INACTIVE phai bi tu choi: status = %d, want 400 (body %v)", code, resp)
	}
}
