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
	"fcom-trading-platform/internal/infrastructure/security"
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
	NewParamsHandler(persistence.NewInMemoryProductConfigRepository(), security.NewRBACGuard(nil), nil).Register(mux)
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

// 09-50: TestSystemParam_SubmitAndApproveFlow phủ toàn bộ vòng lặp Maker submit -> SoD 403 -> Checker duyệt.
func TestSystemParam_SubmitAndApproveFlow(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	ctx := t.Context()
	const approvals = "/api/v1/backoffice/params/approvals"

	// 1. Maker submit tạo mới -> 201, trans_code = 9999, PENDING, bảng chính chưa có
	code, _, body := paramsCall(t, mux, "PUT", paramsSysPath+"ZTST_SP",
		map[string]any{"param_value": "val1", "description": "desc1"}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusCreated {
		t.Fatalf("PUT tạo mới status = %d, want 201 (body %v)", code, body)
	}
	envelopeOK(t, body)
	tx, _ := body["data"].(map[string]any)
	if got := tx["trans_code"]; got != "9999" {
		t.Fatalf("trans_code = %v, want 9999", got)
	}
	if got := tx["status"]; got != "PENDING" {
		t.Fatalf("status = %v, want PENDING", got)
	}
	if _, err := repo.GetSystemParam(ctx, "ZTST_SP"); err == nil {
		t.Fatalf("submit chưa được ghi bảng chính system_parameters")
	}

	// 2. Maker tự duyệt -> 403 SoD
	txID, _ := tx["id"].(string)
	code, _, resp := paramsCall(t, mux, "POST", approvals+"/"+txID+"/approve", nil, "maker-1", entity.UserRoleChecker)
	if code != http.StatusForbidden {
		t.Fatalf("tự duyệt (SoD) = %d, want 403 (body %v)", code, resp)
	}

	// 3. Checker duyệt -> 200, row xuất hiện trong bảng chính
	code, _, resp = paramsCall(t, mux, "POST", approvals+"/"+txID+"/approve", nil, "checker-1", entity.UserRoleChecker)
	if code != http.StatusOK {
		t.Fatalf("CHECKER duyệt = %d, want 200 (body %v)", code, resp)
	}
	row, err := repo.GetSystemParam(ctx, "ZTST_SP")
	if err != nil {
		t.Fatalf("duyệt xong phải có ZTST_SP: %v", err)
	}
	if row.ParamValue != "val1" || row.CheckerID != "checker-1" {
		t.Fatalf("sau duyệt: val=%s checker=%s", row.ParamValue, row.CheckerID)
	}

	// 4. Maker submit Sửa -> 200, trans_code = 9998, PENDING
	code, _, body = paramsCall(t, mux, "PUT", paramsSysPath+"ZTST_SP",
		map[string]any{"param_value": "val2", "version_id": row.VersionID}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusOK {
		t.Fatalf("sửa status = %d, want 200 (body %v)", code, body)
	}
	txEdit, _ := body["data"].(map[string]any)
	if got := txEdit["trans_code"]; got != "9998" {
		t.Fatalf("trans_code sửa = %v, want 9998", got)
	}
	txEditID, _ := txEdit["id"].(string)

	// Checker duyệt sửa -> 200, giá trị cập nhật
	code, _, _ = paramsCall(t, mux, "POST", approvals+"/"+txEditID+"/approve", nil, "checker-1", entity.UserRoleChecker)
	if code != http.StatusOK {
		t.Fatalf("duyệt sửa = %d, want 200", code)
	}
	rowUpdated, _ := repo.GetSystemParam(ctx, "ZTST_SP")
	if rowUpdated.ParamValue != "val2" {
		t.Fatalf("sau duyệt sửa: val=%s, want val2", rowUpdated.ParamValue)
	}

	// 5. Maker submit Xóa -> 200, trans_code = 9997, PENDING, bản ghi vẫn còn
	code, _, body = paramsCall(t, mux, "DELETE", paramsSysPath+"ZTST_SP",
		map[string]any{"version_id": rowUpdated.VersionID}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusOK {
		t.Fatalf("submit xóa status = %d, want 200 (body %v)", code, body)
	}
	txDel, _ := body["data"].(map[string]any)
	if got := txDel["trans_code"]; got != "9997" {
		t.Fatalf("trans_code xóa = %v, want 9997", got)
	}
	if _, err := repo.GetSystemParam(ctx, "ZTST_SP"); err != nil {
		t.Fatalf("submit xóa chưa được xóa bảng chính: %v", err)
	}
	txDelID, _ := txDel["id"].(string)

	// Checker duyệt xóa -> 200, bản ghi biến mất
	code, _, _ = paramsCall(t, mux, "POST", approvals+"/"+txDelID+"/approve", nil, "checker-1", entity.UserRoleChecker)
	if code != http.StatusOK {
		t.Fatalf("duyệt xóa = %d, want 200", code)
	}
	if _, err := repo.GetSystemParam(ctx, "ZTST_SP"); err == nil {
		t.Fatalf("sau duyệt xóa: ZTST_SP phải bị xóa khỏi bảng chính")
	}
}

// Khoá lạc quan của đường xoá: thiếu version 400 · sai version 409 · mã thiếu 404.
func TestSystemParam_DeleteValidation(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	ctx := t.Context()
	_ = repo.SaveSystemParam(ctx, &entity.SystemParameter{
		ParamKey: "ZTST_DELV", ParamValue: "1", VersionID: 1,
	})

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
		map[string]any{"version_id": int64(99)}, "maker-1", entity.UserRoleMaker)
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
		map[string]any{"version_id": int64(1)}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusNotFound {
		t.Fatalf("DELETE mã thiếu = %d, want 404 (body %v)", code, body)
	}
}

// CSV export: 3 cột (không còn cột trạng thái), BOM UTF-8, tiêu đề tiếng Việt.
func TestSystemParam_ExportCSV(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	_ = repo.SaveSystemParam(t.Context(), &entity.SystemParameter{
		ParamKey: "ZTST_CSV", ParamValue: "1", Description: "mô tả test",
	})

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
			"maker-1", entity.UserRoleChecker)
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
				"maker-1", entity.UserRoleChecker)
			if code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (body %v)", code, resp)
			}
		})
	}
	// Giá trị hợp lệ ⇒ 201.
	code, _, resp := paramsCall(t, mux, "PUT", paramsFXPath+"ZTSTOK1", fxCreateBody(),
		"maker-1", entity.UserRoleChecker)
	if code != http.StatusCreated {
		t.Fatalf("tạo hợp lệ: status = %d, want 201 (body %v)", code, resp)
	}
}

// AC-6: mã nguyên tệ > 10 ký tự ⇒ 400 (cột VARCHAR(10), không được thành 500).
func TestFXRate_RejectsLongCurrencyCode(t *testing.T) {
	mux := newParamsTestMux()
	code, _, resp := paramsCall(t, mux, "PUT", paramsFXPath+"ABCDEFGHIJK", fxCreateBody(),
		"maker-1", entity.UserRoleChecker)
	if code != http.StatusBadRequest {
		t.Fatalf("mã 11 ký tự: status = %d, want 400 (body %v)", code, resp)
	}
	if got, _ := resp["code"].(string); got != ErrCodeParamsValidation {
		t.Fatalf("error code = %q, want %q", got, ErrCodeParamsValidation)
	}
}

// AC-4 (backend): xoá ⇒ Maker submit GD 9997, Checker duyệt ⇒ dòng biến mất thật.
func TestFXRate_DeleteRemovesRow(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	ctx := t.Context()
	const approvals = "/api/v1/backoffice/params/approvals"
	_ = repo.SaveFXRate(ctx, &entity.CurrencyExchangeRate{
		CurrencyCode: "ZTSTDEL1", ExchangeRate: decimal.RequireFromString("25400"),
		BuyRate: decimal.RequireFromString("25350"), SellRate: decimal.RequireFromString("25450"),
		Status: "ACTIVE", VersionID: 1,
	})

	code, _, resp := paramsCall(t, mux, "DELETE", paramsFXPath+"ZTSTDEL1",
		map[string]any{"version_id": int64(1)}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusOK {
		t.Fatalf("DELETE status = %d, want 200 (body %v)", code, resp)
	}
	envelopeOK(t, resp)
	tx, _ := resp["data"].(map[string]any)
	if got := tx["trans_code"]; got != "9997" {
		t.Fatalf("trans_code = %v, want 9997", got)
	}
	txID, _ := tx["id"].(string)

	// Dòng vẫn còn trước khi duyệt
	if _, err := repo.GetFXRate(ctx, "ZTSTDEL1"); err != nil {
		t.Fatalf("dòng chưa được xóa trước khi duyệt: %v", err)
	}

	// Checker duyệt xóa -> 200
	code, _, _ = paramsCall(t, mux, "POST", approvals+"/"+txID+"/approve", nil, "checker-1", entity.UserRoleChecker)
	if code != http.StatusOK {
		t.Fatalf("duyệt xóa = %d, want 200", code)
	}

	// GET ⇒ 404
	code, _, body := paramsCall(t, mux, "GET", paramsFXPath+"ZTSTDEL1", nil,
		"admin-1", entity.UserRoleAdmin)
	if code != http.StatusNotFound {
		t.Fatalf("GET sau xoá = %d, want 404 (body %v)", code, body)
	}
	if got, _ := body["code"].(string); got != ErrCodeParamsNotFound {
		t.Fatalf("error code = %q, want %q", got, ErrCodeParamsNotFound)
	}
}

// AC-6: DELETE thiếu version ⇒ 400; sai version ⇒ 409; mã không tồn tại ⇒ 404.
func TestFXRate_DeleteValidation(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	ctx := t.Context()
	_ = repo.SaveFXRate(ctx, &entity.CurrencyExchangeRate{
		CurrencyCode: "ZTSTV1", ExchangeRate: decimal.RequireFromString("25400"),
		BuyRate: decimal.RequireFromString("25350"), SellRate: decimal.RequireFromString("25450"),
		Status: "ACTIVE", VersionID: 1,
	})

	// Thiếu version_id ⇒ 400.
	code, _, body := paramsCall(t, mux, "DELETE", paramsFXPath+"ZTSTV1",
		map[string]any{}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusBadRequest {
		t.Fatalf("DELETE thiếu version = %d, want 400 (body %v)", code, body)
	}

	// Sai version ⇒ 409, dòng còn nguyên.
	code, _, body = paramsCall(t, mux, "DELETE", paramsFXPath+"ZTSTV1",
		map[string]any{"version_id": int64(99)}, "maker-1", entity.UserRoleMaker)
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
		map[string]any{"version_id": int64(1)}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusNotFound {
		t.Fatalf("DELETE mã thiếu = %d, want 404 (body %v)", code, body)
	}
}

// AC-5: kết xuất CSV — BOM UTF-8, tiêu đề tiếng Việt, tỷ giá nguyên bản.
func TestFXRate_ExportCSV(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	_ = repo.SaveFXRate(t.Context(), &entity.CurrencyExchangeRate{
		CurrencyCode: "ZTSTCSV1", ExchangeRate: decimal.RequireFromString("25400"),
		BuyRate: decimal.RequireFromString("25350"), SellRate: decimal.RequireFromString("25450"),
		Status: "ACTIVE", VersionID: 1,
	})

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

// AC-2/AC-5: tạo mới ⇒ 201, GD PENDING, maker = actor (KHÔNG phải client).
func TestTradingMember_CreateIsValidAndDefaults(t *testing.T) {
	mux := newParamsTestMux()
	body := memberCreateBody()
	body["maker_id"] = "client-gia-mao" // client tự khai maker ⇒ phải bị bỏ qua
	code, _, resp := paramsCall(t, mux, "PUT", paramsMemberPath+"990001", body,
		"maker-1", entity.UserRoleChecker)
	if code != http.StatusCreated {
		t.Fatalf("tạo thành viên: status = %d, want 201 (body %v)", code, resp)
	}
	data, _ := resp["data"].(map[string]any)
	if got, _ := data["entity_id"].(string); got != "990001" {
		t.Fatalf("entity_id = %q, want 990001", got)
	}
	if got, _ := data["status"].(string); got != "PENDING" {
		t.Fatalf("status = %q, want PENDING", got)
	}
	if got, _ := data["maker_id"].(string); got != "maker-1" {
		t.Fatalf("maker_id = %q, want maker-1 (actor, KHÔNG phải client)", got)
	}
}

// AC-2: Mã trùng ⇒ client chặn; API thì PUT lại mã cũ là SỬA (cần version_id).
func TestTradingMember_MemberTypeAndStatusAccepted(t *testing.T) {
	mux := newParamsTestMux()
	body := memberCreateBody()
	body["member_type"] = "BROKERAGE_MEMBER"
	body["status"] = "PAUSED"
	code, _, resp := paramsCall(t, mux, "PUT", paramsMemberPath+"990002", body,
		"maker-1", entity.UserRoleChecker)
	if code != http.StatusCreated {
		t.Fatalf("status = %d, want 201 (body %v)", code, resp)
	}
	data, _ := resp["data"].(map[string]any)
	if got, _ := data["trans_code"].(string); got != "9999" {
		t.Fatalf("trans_code = %q, want 9999", got)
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
				"maker-1", entity.UserRoleChecker)
			if code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (body %v)", code, resp)
			}
			if got, _ := resp["code"].(string); got != ErrCodeParamsValidation {
				t.Fatalf("error code = %q, want %q", got, ErrCodeParamsValidation)
			}
		})
	}
}

// AC-3: sửa cần version_id (thiếu ⇒ 400, sai ⇒ 409, đúng ⇒ 200 PENDING; Checker duyệt ⇒ 200).
func TestTradingMember_EditRequiresVersion(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	ctx := t.Context()
	const approvals = "/api/v1/backoffice/params/approvals"
	_ = repo.SaveTradingMember(ctx, &entity.TradingMember{
		ID: "990020", MemberCode: "990020", CompanyName: "Cty Goc",
		MemberType: "TRADING_MEMBER", Status: "ACTIVE", VersionID: 1,
	})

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

	// Đúng version ⇒ 200 PENDING.
	body["version_id"] = int64(1)
	code, _, resp = paramsCall(t, mux, "PUT", paramsMemberPath+"990020", body,
		"maker-1", entity.UserRoleMaker)
	if code != http.StatusOK {
		t.Fatalf("sửa đúng version: status = %d, want 200 (body %v)", code, resp)
	}
	tx, _ := resp["data"].(map[string]any)
	txID, _ := tx["id"].(string)

	// Checker duyệt sửa -> 200
	code, _, _ = paramsCall(t, mux, "POST", approvals+"/"+txID+"/approve", nil, "checker-1", entity.UserRoleChecker)
	if code != http.StatusOK {
		t.Fatalf("duyệt sửa = %d, want 200", code)
	}
	m, _ := repo.GetTradingMember(ctx, "990020")
	if m.CompanyName != "Cty Test 2" {
		t.Fatalf("company_name = %q, want Cty Test 2", m.CompanyName)
	}
}

// AC-3: xoá (submit GD 9997, Checker duyệt ⇒ dòng biến mất, GET ⇒ 404).
func TestTradingMember_DeleteRemovesRow(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	ctx := t.Context()
	const approvals = "/api/v1/backoffice/params/approvals"
	_ = repo.SaveTradingMember(ctx, &entity.TradingMember{
		ID: "990030", MemberCode: "990030", CompanyName: "Cty Del",
		MemberType: "TRADING_MEMBER", Status: "ACTIVE", VersionID: 1,
	})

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

	// Mã không tồn tại ⇒ 404.
	code, _, resp = paramsCall(t, mux, "DELETE", paramsMemberPath+"990031", map[string]any{"version_id": 1},
		"maker-1", entity.UserRoleMaker)
	if code != http.StatusNotFound {
		t.Fatalf("xoá mã lạ: status = %d, want 404 (body %v)", code, resp)
	}

	// Đúng version ⇒ 200 GD 9997 PENDING.
	code, _, resp = paramsCall(t, mux, "DELETE", paramsMemberPath+"990030", map[string]any{"version_id": int64(1)},
		"maker-1", entity.UserRoleMaker)
	if code != http.StatusOK {
		t.Fatalf("xoá đúng version: status = %d, want 200 (body %v)", code, resp)
	}
	tx, _ := resp["data"].(map[string]any)
	txID, _ := tx["id"].(string)

	// Dòng vẫn còn trước khi duyệt
	if _, err := repo.GetTradingMember(ctx, "990030"); err != nil {
		t.Fatalf("dòng phải còn trước khi duyệt xóa: %v", err)
	}

	// Checker duyệt xóa -> 200
	code, _, _ = paramsCall(t, mux, "POST", approvals+"/"+txID+"/approve", nil, "checker-1", entity.UserRoleChecker)
	if code != http.StatusOK {
		t.Fatalf("duyệt xóa: status = %d, want 200", code)
	}

	code, _, resp = paramsCall(t, mux, "GET", paramsMemberPath+"990030", nil,
		"admin-1", entity.UserRoleAdmin)
	if code != http.StatusNotFound {
		t.Fatalf("GET sau xoá: status = %d, want 404 (body %v)", code, resp)
	}
}

// AC-4: kết xuất CSV - BOM UTF-8, header 7 cột, nhãn tiếng Việt.
func TestTradingMember_ExportCSV(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	_ = repo.SaveTradingMember(t.Context(), &entity.TradingMember{
		ID: "990040", MemberCode: "990040", CompanyName: "Cty Test",
		Address: "123 Đường", Phone: "0901234567", Website: "https://x.vn",
		MemberType: "TRADING_MEMBER", Status: "ACTIVE", VersionID: 1,
	})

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
	NewParamsHandler(repo, security.NewRBACGuard(nil), nil).Register(mux)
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

// paramsTxID lấy `id` của GD từ body trả về (submit trả ApprovalTransaction).
func paramsTxID(t *testing.T, resp map[string]any) string {
	t.Helper()
	data, _ := resp["data"].(map[string]any)
	id, _ := data["id"].(string)
	if id == "" {
		t.Fatalf("body không chứa GD (data.id): %v", resp)
	}
	return id
}

// paramsApprove duyệt GD bằng CHECKER (`checker-1` — ID khác maker ⇒ qua SoD).
func paramsApprove(t *testing.T, mux *http.ServeMux, txID string) (int, map[string]any) {
	t.Helper()
	code, _, resp := paramsCall(t, mux, "POST", "/api/v1/backoffice/params/approvals/"+txID+"/approve",
		nil, "checker-1", entity.UserRoleChecker)
	return code, resp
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
				"maker-1", entity.UserRoleChecker)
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
		"maker-1", entity.UserRoleChecker)
	if code != http.StatusCreated {
		t.Fatalf("tạo hợp lệ: status = %d, want 201 (body %v)", code, resp)
	}
}

// AC-3: `margin_vnd` do SERVER tính (giá trị client gửi bị bỏ qua) + maker = actor.
// 09-52: submit chỉ tạo GD PENDING — CHECKER duyệt xong row mới vào bảng chính
// (với status ACTIVE + checker_id do engine ghi).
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
	if _, err := repo.GetCommodity(t.Context(), "ZTSTM3838"); err == nil {
		t.Fatalf("submit chưa được ghi bảng chính commodities")
	}
	aprCode, aprResp := paramsApprove(t, mux, paramsTxID(t, resp))
	if aprCode != http.StatusOK {
		t.Fatalf("CHECKER duyệt: status = %d, want 200 (body %v)", aprCode, aprResp)
	}
	data, err := repo.GetCommodity(t.Context(), "ZTSTM3838")
	if err != nil {
		t.Fatalf("duyệt xong phải có row: %v", err)
	}
	// 100.0000 × 25450.0000 = 2545000.0000
	if !data.MarginVND.Equal(decimal.RequireFromString("2545000")) {
		t.Fatalf("margin_vnd = %s, want 2545000 (server tính 100 × 25450, không lấy giá trị client)", data.MarginVND)
	}
	if data.MakerID != "maker-1" {
		t.Fatalf("maker_id = %q, want maker-1 (actor)", data.MakerID)
	}
	if data.CheckerID != "checker-1" {
		t.Fatalf("checker_id = %q, want checker-1 (do DUYET ghi)", data.CheckerID)
	}
	if data.Status != "ACTIVE" {
		t.Fatalf("status = %q, want ACTIVE (engine set khi duyệt)", data.Status)
	}
}

// AC-1: xoá version-guard (400/409/404/200). 09-52: xoá = submit GD 9997;
// duyệt xong row CÒN trong bảng với status INACTIVE (xoá mềm — FK hợp đồng
// không bao giờ bị phá).
func TestCommodity_DeleteValidation(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	seedUSDfxRate(t, repo)
	_, _, created := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/commodities/ZTSTD3838",
		commodityValidBody(), "maker-1", entity.UserRoleMaker)
	aprCode, aprResp := paramsApprove(t, mux, paramsTxID(t, created))
	if aprCode != http.StatusOK {
		t.Fatalf("duyệt tạo: status = %d, want 200 (body %v)", aprCode, aprResp)
	}
	row, err := repo.GetCommodity(t.Context(), "ZTSTD3838")
	if err != nil {
		t.Fatalf("sau duyệt phải có row: %v", err)
	}
	version := row.VersionID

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
	// Đúng version ⇒ 200 (GD 9997) + row CÒN nguyên khi CHƯA duyệt.
	code, _, resp = paramsCall(t, mux, "DELETE", "/api/v1/backoffice/params/commodities/ZTSTD3838",
		map[string]any{"version_id": version}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusOK {
		t.Fatalf("xoá đúng version: status = %d, want 200 (body %v)", code, resp)
	}
	if got, _ := resp["data"].(map[string]any)["trans_code"].(string); got != "9997" {
		t.Fatalf("trans_code = %q, want 9997", got)
	}
	if _, err := repo.GetCommodity(t.Context(), "ZTSTD3838"); err != nil {
		t.Fatalf("chưa duyệt, row vẫn phải còn: %v", err)
	}
	// Duyệt xoá ⇒ row CÒN với status INACTIVE (xoá mềm).
	aprCode, aprResp = paramsApprove(t, mux, paramsTxID(t, resp))
	if aprCode != http.StatusOK {
		t.Fatalf("duyệt xoá: status = %d, want 200 (body %v)", aprCode, aprResp)
	}
	row, err = repo.GetCommodity(t.Context(), "ZTSTD3838")
	if err != nil {
		t.Fatalf("xoá mềm không được xoá vật lý: %v", err)
	}
	if row.Status != "INACTIVE" {
		t.Fatalf("status = %q, want INACTIVE (engine set khi duyệt 9997)", row.Status)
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
		map[string]any{"version_id": 1}, "maker-1", entity.UserRoleChecker)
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
				"maker-1", entity.UserRoleChecker)
			if code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (body %v)", code, resp)
			}
			if got, _ := resp["code"].(string); got != ErrCodeParamsValidation {
				t.Fatalf("error code = %q, want %q", got, ErrCodeParamsValidation)
			}
		})
	}

	// Body hợp lệ ⇒ 201 (GD 9999) — maker_id/status mặc định nằm trong new_data
	// (bảng chính chưa có row cho tới khi CHECKER duyệt).
	mux, repo := newParamsTestMuxWithRepo()
	seedContractCommodity(t, repo, "ZTS")
	code, _, resp := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/contracts/ZTSK25",
		contractValidBody(), "maker-1", entity.UserRoleMaker)
	if code != http.StatusCreated {
		t.Fatalf("tạo hợp đồng hợp lệ: status = %d, want 201 (body %v)", code, resp)
	}
	data, _ := resp["data"].(map[string]any)
	if got, _ := data["trans_code"].(string); got != "9999" {
		t.Fatalf("trans_code = %q, want 9999", got)
	}
	var nd entity.ContractConfig
	if raw, _ := data["new_data"].(string); raw == "" {
		t.Fatalf("GD thiếu new_data: %v", data)
	} else if err := json.Unmarshal([]byte(raw), &nd); err != nil {
		t.Fatalf("parse new_data: %v", err)
	}
	if nd.MakerID != "maker-1" {
		t.Fatalf("maker_id = %q, want maker-1 (actor)", nd.MakerID)
	}
	if nd.Status != "PENDING_TRADING" {
		t.Fatalf("status = %q, want PENDING_TRADING", nd.Status)
	}
}

// AC-2: `status` mặc định PENDING_TRADING khi client không gửi (AC-3).
// 09-52: mặc định nằm trong new_data của GD (bảng chính chưa có row).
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
	var nd entity.ContractConfig
	if raw, _ := data["new_data"].(string); raw == "" {
		t.Fatalf("GD thiếu new_data: %v", data)
	} else if err := json.Unmarshal([]byte(raw), &nd); err != nil {
		t.Fatalf("parse new_data: %v", err)
	}
	if nd.Status != "PENDING_TRADING" {
		t.Fatalf("status = %q, want PENDING_TRADING (mặc định)", nd.Status)
	}
}

// AC-1: xoá version-guard (400/409/404/200). 09-52: xoá = submit GD 9997;
// duyệt xong row CÒN với status EXPIRED (xoá mềm).
func TestContract_DeleteValidation(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	seedContractCommodity(t, repo, "ZTS")
	_, _, created := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/contracts/ZTSK25",
		contractValidBody(), "maker-1", entity.UserRoleMaker)
	aprCode, aprResp := paramsApprove(t, mux, paramsTxID(t, created))
	if aprCode != http.StatusOK {
		t.Fatalf("duyệt tạo: status = %d, want 200 (body %v)", aprCode, aprResp)
	}
	row, err := repo.GetContract(t.Context(), "ZTSK25")
	if err != nil {
		t.Fatalf("sau duyệt phải có row: %v", err)
	}
	version := row.VersionID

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
	// Đúng version ⇒ 200 (GD 9997) + row CÒN nguyên khi CHƯA duyệt.
	code, _, resp = paramsCall(t, mux, "DELETE", "/api/v1/backoffice/params/contracts/ZTSK25",
		map[string]any{"version_id": version}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusOK {
		t.Fatalf("xoá đúng version: status = %d, want 200 (body %v)", code, resp)
	}
	if got, _ := resp["data"].(map[string]any)["trans_code"].(string); got != "9997" {
		t.Fatalf("trans_code = %q, want 9997", got)
	}
	if _, err := repo.GetContract(t.Context(), "ZTSK25"); err != nil {
		t.Fatalf("chưa duyệt, row vẫn phải còn: %v", err)
	}
	// Duyệt xoá ⇒ row CÒN với status EXPIRED (xoá mềm).
	aprCode, aprResp = paramsApprove(t, mux, paramsTxID(t, resp))
	if aprCode != http.StatusOK {
		t.Fatalf("duyệt xoá: status = %d, want 200 (body %v)", aprCode, aprResp)
	}
	row, err = repo.GetContract(t.Context(), "ZTSK25")
	if err != nil {
		t.Fatalf("xoá mềm không được xoá vật lý: %v", err)
	}
	if row.Status != "EXPIRED" {
		t.Fatalf("status = %q, want EXPIRED (engine set khi duyệt 9997)", row.Status)
	}
}

// AC-1: xoá mã dev seed `ZLEK26` ⇒ 409 + dòng CÒN nguyên vẹn.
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
		map[string]any{"version_id": 1}, "maker-1", entity.UserRoleChecker)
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
	code, _, created := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/contracts/ZTSK25",
		contractValidBody(), "maker-1", entity.UserRoleChecker)
	if code != http.StatusCreated {
		t.Fatalf("submit tạo: status = %d, want 201 (body %v)", code, created)
	}
	if aprCode, apr := paramsApprove(t, mux, paramsTxID(t, created)); aprCode != http.StatusOK {
		t.Fatalf("duyệt tạo: status = %d, want 200 (body %v)", aprCode, apr)
	}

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
	code, _, created := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/commodities/ZTSTCSV38",
		commodityValidBody(), "maker-1", entity.UserRoleChecker)
	if code != http.StatusCreated {
		t.Fatalf("submit tạo: status = %d, want 201 (body %v)", code, created)
	}
	if aprCode, apr := paramsApprove(t, mux, paramsTxID(t, created)); aprCode != http.StatusOK {
		t.Fatalf("duyệt tạo: status = %d, want 200 (body %v)", aprCode, apr)
	}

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

// 09-52 Task 1: phủ luồng Maker→Checker đầy đủ cho hàng hóa + hợp đồng.
//   - Maker submit tạo/sửa/xóa (gate ActionCreate) → GD PENDING đúng TransCode,
//     bảng chính CHƯA đổi.
//   - Tự duyệt (maker == checker) → 403 SoD; duyệt lần 2 → 400.
//   - CHECKER khác duyệt → row ghi + checker_id (COMMODITY: ACTIVE, CONTRACT: TRADING).
//   - Reject không reason → 400; có reason → REJECTED, bảng không đổi.
//   - Duyệt xóa (9997) → row CÒN nhưng INACTIVE / EXPIRED (xoá mềm).
func TestCommodityContract_SubmitDuyetLuongDayDu(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	seedUSDfxRate(t, repo)
	seedContractCommodity(t, repo, "ZTS")
	ctx := t.Context()
	const approvals = "/api/v1/backoffice/params/approvals"

	// ── Hàng hóa: submit TẠO MỚI (9999) ─────────────────────────────────────
	code, _, resp := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/commodities/ZTSTF52",
		commodityValidBody(), "maker-1", entity.UserRoleMaker)
	if code != http.StatusCreated {
		t.Fatalf("Maker submit tao hang hoa = %d, want 201 (body %v)", code, resp)
	}
	tx, _ := resp["data"].(map[string]any)
	if got, _ := tx["trans_code"].(string); got != "9999" {
		t.Fatalf("trans_code = %q, want 9999", got)
	}
	if got, _ := tx["status"].(string); got != "PENDING" {
		t.Fatalf("status = %q, want PENDING", got)
	}
	if _, err := repo.GetCommodity(ctx, "ZTSTF52"); err == nil {
		t.Fatalf("submit không được ghi bảng commodities")
	}
	txID := paramsTxID(t, resp)

	// ── Tự duyệt (maker == checker) → 403 SoD ───────────────────────────────
	code, _, resp = paramsCall(t, mux, "POST", approvals+"/"+txID+"/approve", nil,
		"maker-1", entity.UserRoleChecker)
	if code != http.StatusForbidden {
		t.Fatalf("tu duyet (SoD) = %d, want 403 (body %v)", code, resp)
	}

	// ── CHECKER duyệt → 200, row ACTIVE + checker_id ─────────────────────────
	aprCode, aprResp := paramsApprove(t, mux, txID)
	if aprCode != http.StatusOK {
		t.Fatalf("CHECKER duyet = %d, want 200 (body %v)", aprCode, aprResp)
	}
	row, err := repo.GetCommodity(ctx, "ZTSTF52")
	if err != nil {
		t.Fatalf("duyet xong phải có ZTSTF52: %v", err)
	}
	if row.Status != "ACTIVE" || row.CheckerID != "checker-1" || row.MakerID != "maker-1" {
		t.Fatalf("sau duyet: status=%s checker=%s maker=%s", row.Status, row.CheckerID, row.MakerID)
	}

	// ── Duyệt lần 2 → 400 ───────────────────────────────────────────────────
	code, _, _ = paramsCall(t, mux, "POST", approvals+"/"+txID+"/approve", nil,
		"checker-2", entity.UserRoleChecker)
	if code != http.StatusBadRequest {
		t.Fatalf("duyet lan 2 = %d, want 400", code)
	}

	// ── Maker submit SỬA (9998) → bảng chưa đổi ─────────────────────────────
	bodyEdit := commodityValidBody()
	bodyEdit["commodity_name"] = "Dau dau tuong v2"
	bodyEdit["version_id"] = row.VersionID
	code, _, resp = paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/commodities/ZTSTF52",
		bodyEdit, "maker-1", entity.UserRoleMaker)
	if code != http.StatusOK {
		t.Fatalf("Maker submit sua = %d, want 200 (body %v)", code, resp)
	}
	tx2, _ := resp["data"].(map[string]any)
	if got, _ := tx2["trans_code"].(string); got != "9998" {
		t.Fatalf("trans_code sua = %q, want 9998", got)
	}
	before, _ := repo.GetCommodity(ctx, "ZTSTF52")
	if before.CommodityName == "Dau dau tuong v2" || before.VersionID != row.VersionID {
		t.Fatalf("bảng không được đổi khi submit sua: name=%q version=%d",
			before.CommodityName, before.VersionID)
	}
	txID2 := paramsTxID(t, resp)

	// Reject không reason → 400; có reason → 200 REJECTED, bảng không đổi.
	code, _, _ = paramsCall(t, mux, "POST", approvals+"/"+txID2+"/reject", map[string]any{},
		"checker-1", entity.UserRoleChecker)
	if code != http.StatusBadRequest {
		t.Fatalf("reject khong reason = %d, want 400", code)
	}
	code, _, resp = paramsCall(t, mux, "POST", approvals+"/"+txID2+"/reject",
		map[string]any{"reason": "ten hang sai"}, "checker-1", entity.UserRoleChecker)
	if code != http.StatusOK {
		t.Fatalf("reject = %d, want 200 (body %v)", code, resp)
	}
	rj, _ := resp["data"].(map[string]any)
	if got, _ := rj["status"].(string); got != "REJECTED" {
		t.Fatalf("trang thai sau reject = %q, want REJECTED", got)
	}
	afterRJ, _ := repo.GetCommodity(ctx, "ZTSTF52")
	if afterRJ.CommodityName == "Dau dau tuong v2" {
		t.Fatalf("reject không được ghi bảng: name=%q", afterRJ.CommodityName)
	}

	// ── Maker submit XÓA (9997) → approve → row CÒN, INACTIVE ───────────────
	code, _, resp = paramsCall(t, mux, "DELETE", "/api/v1/backoffice/params/commodities/ZTSTF52",
		map[string]any{"version_id": afterRJ.VersionID}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusOK {
		t.Fatalf("Maker submit xoa = %d, want 200 (body %v)", code, resp)
	}
	tx3, _ := resp["data"].(map[string]any)
	if got, _ := tx3["trans_code"].(string); got != "9997" {
		t.Fatalf("trans_code xoa = %q, want 9997", got)
	}
	if aprCode, _ = paramsApprove(t, mux, paramsTxID(t, resp)); aprCode != http.StatusOK {
		t.Fatalf("duyet xoa hang hoa = %d, want 200", aprCode)
	}
	afterDel, err := repo.GetCommodity(ctx, "ZTSTF52")
	if err != nil {
		t.Fatalf("xoa approve vẫn giữ dòng (xoá mềm): %v", err)
	}
	if afterDel.Status != "INACTIVE" {
		t.Fatalf("sau duyet xoa hang hoa: status = %s, want INACTIVE", afterDel.Status)
	}

	// ── Hợp đồng: submit TẠO MỚI (9999) → approve → TRADING ─────────────────
	code, _, resp = paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/contracts/ZTSK25",
		contractValidBody(), "maker-1", entity.UserRoleMaker)
	if code != http.StatusCreated {
		t.Fatalf("Maker submit tao hop dong = %d, want 201 (body %v)", code, resp)
	}
	ctxTx, _ := resp["data"].(map[string]any)
	if got, _ := ctxTx["trans_code"].(string); got != "9999" {
		t.Fatalf("hop dong trans_code = %q, want 9999", got)
	}
	if _, err := repo.GetContract(ctx, "ZTSK25"); err == nil {
		t.Fatalf("submit không được ghi bảng contracts")
	}
	aprCode, aprResp = paramsApprove(t, mux, paramsTxID(t, resp))
	if aprCode != http.StatusOK {
		t.Fatalf("duyet tao hop dong = %d, want 200 (body %v)", aprCode, aprResp)
	}
	ctr, err := repo.GetContract(ctx, "ZTSK25")
	if err != nil {
		t.Fatalf("duyet xong phải có ZTSK25: %v", err)
	}
	if ctr.Status != "TRADING" || ctr.CheckerID != "checker-1" {
		t.Fatalf("sau duyet hop dong: status=%s checker=%s", ctr.Status, ctr.CheckerID)
	}

	// ── Hợp đồng: XÓA (9997) → approve → row CÒN, EXPIRED ───────────────────
	code, _, resp = paramsCall(t, mux, "DELETE", "/api/v1/backoffice/params/contracts/ZTSK25",
		map[string]any{"version_id": ctr.VersionID}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusOK {
		t.Fatalf("Maker submit xoa hop dong = %d, want 200 (body %v)", code, resp)
	}
	if got, _ := resp["data"].(map[string]any)["trans_code"].(string); got != "9997" {
		t.Fatalf("hop dong trans_code xoa = %q, want 9997", got)
	}
	if aprCode, _ = paramsApprove(t, mux, paramsTxID(t, resp)); aprCode != http.StatusOK {
		t.Fatalf("duyet xoa hop dong = %d, want 200", aprCode)
	}
	ctrDel, err := repo.GetContract(ctx, "ZTSK25")
	if err != nil {
		t.Fatalf("xoa approve vẫn giữ dòng hop dong: %v", err)
	}
	if ctrDel.Status != "EXPIRED" {
		t.Fatalf("sau duyet xoa hop dong: status = %s, want EXPIRED", ctrDel.Status)
	}
}

// 09-36 reflect: tạo trùng Mã mà client KHÔNG chặn (bỏ guard UI) ⇒ 400 với
// thông điệp version, KHÔNG phải 500 và KHÔNG ghi đè dòng cũ.
func TestTradingMember_DuplicateCreateIsRejected(t *testing.T) {
	mux := newParamsTestMux()
	paramsCall(t, mux, "PUT", paramsMemberPath+"990060", memberCreateBody(),
		"maker-1", entity.UserRoleChecker)
	code, _, resp := paramsCall(t, mux, "PUT", paramsMemberPath+"990060", memberCreateBody(),
		"maker-1", entity.UserRoleChecker)
	if code != http.StatusBadRequest {
		t.Fatalf("tạo trùng mã: status = %d, want 400 (body %v)", code, resp)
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
		contractValidBody(), "maker-1", entity.UserRoleChecker)
	if code != http.StatusBadRequest {
		t.Fatalf("ty gia INACTIVE phai bi tu choi: status = %d, want 400 (body %v)", code, resp)
	}
}

// ── 09-41: Rổ hệ số ký quỹ (margin_ratio_baskets) ─────────────────────────────

// ptrTime tra con tro toi moc thoi gian (09-41: `EffectiveDate` la con tri
// vi cot `effective_date` NULLable trong DB).
func ptrTime(t time.Time) *time.Time { return &t }

// marginBasketValidBody là body hợp lệ (8 field theo đặc tả + 1 dòng items).
func marginBasketValidBody() map[string]any {
	return map[string]any{
		"basket_code":    "0019",
		"basket_name":    "Rổ hệ số ký quỹ cá nhân",
		"description":    "Diễn giải tên rổ chứng khoán",
		"nature":         "NORMAL",
		"effective_date": "2026-01-01",
		"expiry_date":    "2126-01-01",
		"status":         "ACTIVE",
		"items": []map[string]any{{
			"id":                          "0019-ZTSTC41",
			"contract_code":               "ZTSTC41",
			"individual_margin_ratio_pct": "100",
			"corporate_margin_ratio_pct":  "80",
		}},
	}
}

// seedMarginContract seed 1 hợp đồng vào RAM (items tham chiếu tới nó).
func seedMarginContract(t *testing.T, repo *persistence.InMemoryProductConfigRepository, code string) {
	t.Helper()
	ltd := time.Date(2026, 5, 20, 0, 0, 0, 0, time.UTC)
	c := &entity.ContractConfig{
		ContractCode: code, CommodityCode: "ZTS", ContractName: "HD test",
		LastTradingDay: &ltd, Status: "TRADING", ExpiryMonth: 5, ExpiryYear: 2026,
		FloorPrice:      decimal.RequireFromString("650.0000"),
		CeilingPrice:    decimal.RequireFromString("1450.0000"),
		SettlementPrice: decimal.RequireFromString("1040.5000"),
		ReferencePrice:  decimal.RequireFromString("1040.5000"),
	}
	if err := repo.SaveContract(context.Background(), c); err != nil {
		t.Fatalf("seed hop dong: %v", err)
	}
}

// AC-1: validate đủ luật (bảng case) + body hợp lệ ⇒ 201.
func TestMarginBasket_ValidatesFields(t *testing.T) {
	cases := []struct {
		name string
		mut  func(map[string]any)
	}{
		{"thiếu mã rổ", func(b map[string]any) { delete(b, "basket_code") }},
		{"mã rổ không phải 4 chữ số", func(b map[string]any) { b["basket_code"] = "ABC" }},
		{"thiếu tên rổ", func(b map[string]any) { delete(b, "basket_name") }},
		{"tính chất rổ sai", func(b map[string]any) { b["nature"] = "XYZ" }},
		{"trạng thái sai", func(b map[string]any) { b["status"] = "XYZ" }},
		{"thiếu ngày hiệu lực", func(b map[string]any) { delete(b, "effective_date") }},
		{"ngày hiệu lực sai định dạng", func(b map[string]any) { b["effective_date"] = "01/01/2026" }},
		{"ngày hết hạn <= ngày hiệu lực", func(b map[string]any) { b["expiry_date"] = "2025-01-01" }},
		{"ngày hết hạn < hôm nay", func(b map[string]any) { b["expiry_date"] = "2000-01-01" }},
		{"hệ số cá nhân = 0", func(b map[string]any) {
			b["items"] = []map[string]any{{"contract_code": "ZTSTC41", "individual_margin_ratio_pct": "0", "corporate_margin_ratio_pct": "80"}}
		}},
		{"hệ số tổ chức > 999", func(b map[string]any) {
			b["items"] = []map[string]any{{"contract_code": "ZTSTC41", "individual_margin_ratio_pct": "100", "corporate_margin_ratio_pct": "1000"}}
		}},
		{"hệ số có phần thập phân", func(b map[string]any) {
			b["items"] = []map[string]any{{"contract_code": "ZTSTC41", "individual_margin_ratio_pct": "10.5", "corporate_margin_ratio_pct": "80"}}
		}},
		{"mã hợp đồng không tồn tại", func(b map[string]any) {
			b["items"] = []map[string]any{{"contract_code": "ZTSTNOPE", "individual_margin_ratio_pct": "100", "corporate_margin_ratio_pct": "80"}}
		}},
		{"mã hợp đồng lặp trong rổ", func(b map[string]any) {
			b["items"] = []map[string]any{
				{"contract_code": "ZTSTC41", "individual_margin_ratio_pct": "100", "corporate_margin_ratio_pct": "80"},
				{"contract_code": "ZTSTC41", "individual_margin_ratio_pct": "90", "corporate_margin_ratio_pct": "80"},
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mux, repo := newParamsTestMuxWithRepo()
			seedMarginContract(t, repo, "ZTSTC41")
			body := marginBasketValidBody()
			tc.mut(body)
			code, _, resp := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/margin-baskets/0019", body,
				"maker-1", entity.UserRoleChecker)
			if code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (body %v)", code, resp)
			}
			if got, _ := resp["code"].(string); got != ErrCodeParamsValidation {
				t.Fatalf("error code = %q, want %q", got, ErrCodeParamsValidation)
			}
		})
	}

	// Body hợp lệ ⇒ 201 (Submit PENDING) -> Checker duyệt -> ACTIVE trong repo.
	mux, repo := newParamsTestMuxWithRepo()
	seedMarginContract(t, repo, "ZTSTC41")
	code, _, resp := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/margin-baskets/0019",
		marginBasketValidBody(), "maker-1", entity.UserRoleMaker)
	if code != http.StatusCreated {
		t.Fatalf("tao ro hop le: status = %d, want 201 (body %v)", code, resp)
	}
	tx, _ := resp["data"].(map[string]any)
	if got, _ := tx["maker_id"].(string); got != "maker-1" {
		t.Fatalf("maker_id = %q, want maker-1 (actor)", got)
	}
	if got, _ := tx["status"].(string); got != "PENDING" {
		t.Fatalf("status = %q, want PENDING", got)
	}
	txID, _ := tx["id"].(string)
	paramsCall(t, mux, "POST", "/api/v1/backoffice/params/approvals/"+txID+"/approve", nil, "checker-1", entity.UserRoleChecker)
	row, err := repo.GetMarginBasket(context.Background(), "0019")
	if err != nil {
		t.Fatalf("sau duyet ro phai co trong repo: %v", err)
	}
	if row.ApprovalStatus != "ACTIVE" {
		t.Fatalf("approval_status = %q, want ACTIVE", row.ApprovalStatus)
	}
	if len(row.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(row.Items))
	}
}

// AC-1: DELETE version-guard + chặn xoá rổ còn items (409, không phải 500).
func TestMarginBasket_DeleteValidation(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	seedMarginContract(t, repo, "ZTSTC41")
	_, _, created := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/margin-baskets/0019",
		marginBasketValidBody(), "maker-1", entity.UserRoleMaker)
	tx, _ := created["data"].(map[string]any)
	txID, _ := tx["id"].(string)
	paramsCall(t, mux, "POST", "/api/v1/backoffice/params/approvals/"+txID+"/approve", nil, "checker-1", entity.UserRoleChecker)
	row, _ := repo.GetMarginBasket(context.Background(), "0019")
	version := float64(row.VersionID)

	// Rổ còn items ⇒ 409.
	code, _, resp := paramsCall(t, mux, "DELETE", "/api/v1/backoffice/params/margin-baskets/0019",
		map[string]any{"version_id": version}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusConflict {
		t.Fatalf("xoá ro con items: status = %d, want 409 (body %v)", code, resp)
	}
	if got, _ := resp["code"].(string); got != ErrCodeParamsConflict {
		t.Fatalf("error code = %q, want %q", got, ErrCodeParamsConflict)
	}

	// Thiếu version ⇒ 400.
	code, _, _ = paramsCall(t, mux, "DELETE", "/api/v1/backoffice/params/margin-baskets/0019",
		nil, "maker-1", entity.UserRoleMaker)
	if code != http.StatusBadRequest {
		t.Fatalf("xoá thieu version: status = %d, want 400", code)
	}
	// Sai version ⇒ 409.
	code, _, _ = paramsCall(t, mux, "DELETE", "/api/v1/backoffice/params/margin-baskets/0019",
		map[string]any{"version_id": 99}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusConflict {
		t.Fatalf("xoá sai version: status = %d, want 409", code)
	}
	// Mã không có ⇒ 404.
	code, _, _ = paramsCall(t, mux, "DELETE", "/api/v1/backoffice/params/margin-baskets/0099",
		map[string]any{"version_id": 1}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusNotFound {
		t.Fatalf("xoá mã lạ: status = %d, want 404", code)
	}

	// Bỏ items (gửi mảng rỗng) -> duyệt -> rồi xoá -> duyệt xoá -> 404.
	empty := marginBasketValidBody()
	empty["items"] = []map[string]any{}
	empty["version_id"] = version
	_, _, upd := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/margin-baskets/0019", empty,
		"maker-1", entity.UserRoleMaker)
	txUpd, _ := upd["data"].(map[string]any)
	txUpdID, _ := txUpd["id"].(string)
	paramsCall(t, mux, "POST", "/api/v1/backoffice/params/approvals/"+txUpdID+"/approve", nil, "checker-1", entity.UserRoleChecker)
	rowUpd, _ := repo.GetMarginBasket(context.Background(), "0019")

	code, _, delResp := paramsCall(t, mux, "DELETE", "/api/v1/backoffice/params/margin-baskets/0019",
		map[string]any{"version_id": float64(rowUpd.VersionID)}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusOK {
		t.Fatalf("submit xoá ro: status = %d, want 200", code)
	}
	txDel, _ := delResp["data"].(map[string]any)
	txDelID, _ := txDel["id"].(string)
	paramsCall(t, mux, "POST", "/api/v1/backoffice/params/approvals/"+txDelID+"/approve", nil, "checker-1", entity.UserRoleChecker)

	code, _, _ = paramsCall(t, mux, "GET", "/api/v1/backoffice/params/margin-baskets/0019", nil,
		"admin-1", entity.UserRoleAdmin)
	if code != http.StatusNotFound {
		t.Fatalf("GET sau khi xoá: status = %d, want 404", code)
	}
}

// AC-2: next-code trả mã 4 chữ số không trùng.
func TestMarginBasket_NextCode(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	seedContractCommodity(t, repo, "ZTS")
	// 2 rổ đã có mã 0017, 0018 ⇒ next = 0019.
	for _, code := range []string{"0017", "0018"} {
		b := &entity.MarginRatioBasket{
			ID: code, BasketCode: code, BasketName: "Ro " + code, Nature: "NORMAL",
			Status: "ACTIVE", ApprovalStatus: "ACTIVE",
			EffectiveDate: ptrTime(time.Now()),
		}
		if err := repo.SaveMarginBasket(context.Background(), b); err != nil {
			t.Fatalf("seed ro %s: %v", code, err)
		}
	}
	code, _, resp := paramsCall(t, mux, "GET", "/api/v1/backoffice/params/margin-baskets/next-code", nil,
		"admin-1", entity.UserRoleAdmin)
	if code != http.StatusOK {
		t.Fatalf("next-code: status = %d, want 200 (body %v)", code, resp)
	}
	data, _ := resp["data"].(map[string]any)
	if got, _ := data["code"].(string); got != "0019" {
		t.Fatalf("next-code = %q, want 0019", got)
	}
}

// AC-1: export CSV — BOM UTF-8 + header tiếng Việt.
func TestMarginBasket_ExportCSV(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	seedContractCommodity(t, repo, "ZTS")
	seedMarginContract(t, repo, "ZTSTC41")
	_, _, putResp := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/margin-baskets/0019",
		marginBasketValidBody(), "maker-1", entity.UserRoleChecker)
	tx, _ := putResp["data"].(map[string]any)
	txID, _ := tx["id"].(string)
	paramsCall(t, mux, "POST", "/api/v1/backoffice/params/approvals/"+txID+"/approve", nil, "checker-1", entity.UserRoleChecker)

	req := httptest.NewRequest("GET", "/api/v1/backoffice/params/margin-baskets/export", nil)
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
	if !strings.Contains(text, "Mã rổ,Tên rổ,Diễn giải tên rổ chứng khoán") {
		t.Fatalf("CSV thiếu tiêu đề: %q", text)
	}
	if !strings.Contains(text, "0019") {
		t.Fatalf("CSV thiếu dòng dữ liệu: %q", text)
	}

	// Export items.
	req2 := httptest.NewRequest("GET", "/api/v1/backoffice/params/margin-basket-items/export", nil)
	rr2 := httptest.NewRecorder()
	mux.ServeHTTP(rr2, req2)
	if rr2.Code != http.StatusOK {
		t.Fatalf("export items status = %d, want 200", rr2.Code)
	}
	raw2 := rr2.Body.Bytes()
	if len(raw2) < 3 || raw2[0] != 0xEF {
		t.Fatalf("export items thiếu BOM UTF-8")
	}
	if !strings.Contains(string(raw2[3:]), "Mã rổ,Mã Hợp đồng,Hệ số ký quỹ cá nhân (%),Hệ số ký quỹ tổ chức (%)") {
		t.Fatalf("export items thiếu tiêu đề: %q", string(raw2[3:]))
	}
}

// ── 09-42: Rổ hạn mức vị thế (position_limit_baskets) ───────────────────────

// limitBasketValidBody là body hợp lệ (8 field theo đặc tả + 1 dòng items).
func limitBasketValidBody() map[string]any {
	return map[string]any{
		"basket_code":    "0019",
		"basket_name":    "Rổ hạn mức test",
		"description":    "Diễn giải tên rổ chứng khoán",
		"nature":         "NORMAL",
		"effective_date": "2026-01-01",
		"expiry_date":    "2126-01-01",
		"status":         "ACTIVE",
		"items": []map[string]any{{
			"ref_type":         "COMMODITY",
			"ref_code":         "ZTSTH41",
			"individual_limit": "100",
			"corporate_limit":  "500",
		}},
	}
}

// seedLimitRefs seed 1 hàng hóa + 1 hợp đồng vào RAM (mã tham chiếu).
func seedLimitRefs(t *testing.T, repo *persistence.InMemoryProductConfigRepository) {
	t.Helper()
	seedContractCommodity(t, repo, "ZTSTH41")
	seedMarginContract(t, repo, "ZTSTC41")
}

// AC-1: validate đủ luật (bảng case) + body hợp lệ ⇒ 201.
func TestLimitBasket_ValidatesFields(t *testing.T) {
	cases := []struct {
		name string
		mut  func(map[string]any)
	}{
		{"thiếu mã rổ", func(b map[string]any) { delete(b, "basket_code") }},
		{"mã rổ không phải 4 chữ số", func(b map[string]any) { b["basket_code"] = "ABC" }},
		{"thiếu tên rổ", func(b map[string]any) { delete(b, "basket_name") }},
		{"tính chất rổ sai", func(b map[string]any) { b["nature"] = "XYZ" }},
		{"trạng thái sai", func(b map[string]any) { b["status"] = "XYZ" }},
		{"thiếu ngày hiệu lực", func(b map[string]any) { delete(b, "effective_date") }},
		{"ngày hiệu lực sai định dạng", func(b map[string]any) { b["effective_date"] = "01/01/2026" }},
		{"ngày hết hạn <= ngày hiệu lực", func(b map[string]any) { b["expiry_date"] = "2025-01-01" }},
		{"ngày hết hạn < hôm nay", func(b map[string]any) { b["expiry_date"] = "2000-01-01" }},
		{"loại tham chiếu sai", func(b map[string]any) {
			b["items"] = []map[string]any{{"ref_type": "XYZ", "ref_code": "ZTSTH41", "individual_limit": "100", "corporate_limit": "500"}}
		}},
		{"mã tham chiếu rỗng", func(b map[string]any) {
			b["items"] = []map[string]any{{"ref_type": "COMMODITY", "ref_code": "", "individual_limit": "100", "corporate_limit": "500"}}
		}},
		{"mã tham chiếu không tồn tại", func(b map[string]any) {
			b["items"] = []map[string]any{{"ref_type": "COMMODITY", "ref_code": "ZTSTNOPE", "individual_limit": "100", "corporate_limit": "500"}}
		}},
		{"mã tham chiếu lặp trong rổ", func(b map[string]any) {
			b["items"] = []map[string]any{
				{"ref_type": "COMMODITY", "ref_code": "ZTSTH41", "individual_limit": "100", "corporate_limit": "500"},
				{"ref_type": "COMMODITY", "ref_code": "ZTSTH41", "individual_limit": "90", "corporate_limit": "500"},
			}
		}},
		{"hạn mức cá nhân = 0", func(b map[string]any) {
			b["items"] = []map[string]any{{"ref_type": "COMMODITY", "ref_code": "ZTSTH41", "individual_limit": "0", "corporate_limit": "500"}}
		}},
		{"hạn mức có phần thập phân", func(b map[string]any) {
			b["items"] = []map[string]any{{"ref_type": "COMMODITY", "ref_code": "ZTSTH41", "individual_limit": "10.5", "corporate_limit": "500"}}
		}},
		{"hạn mức vượt INT", func(b map[string]any) {
			b["items"] = []map[string]any{{"ref_type": "COMMODITY", "ref_code": "ZTSTH41", "individual_limit": "2147483648", "corporate_limit": "500"}}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mux, repo := newParamsTestMuxWithRepo()
			seedLimitRefs(t, repo)
			body := limitBasketValidBody()
			tc.mut(body)
			code, _, resp := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/limit-baskets/0019", body,
				"maker-1", entity.UserRoleChecker)
			if code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (body %v)", code, resp)
			}
			if got, _ := resp["code"].(string); got != ErrCodeParamsValidation {
				t.Fatalf("error code = %q, want %q", got, ErrCodeParamsValidation)
			}
		})
	}

	// Body hợp lệ ⇒ 201 (Submit PENDING) -> Checker duyệt -> ACTIVE trong repo.
	mux, repo := newParamsTestMuxWithRepo()
	seedLimitRefs(t, repo)
	code, _, resp := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/limit-baskets/0019",
		limitBasketValidBody(), "maker-1", entity.UserRoleMaker)
	if code != http.StatusCreated {
		t.Fatalf("tạo rổ hợp lệ: status = %d, want 201 (body %v)", code, resp)
	}
	tx, _ := resp["data"].(map[string]any)
	if got, _ := tx["maker_id"].(string); got != "maker-1" {
		t.Fatalf("maker_id = %q, want maker-1 (actor, không lấy từ body)", got)
	}
	if got, _ := tx["status"].(string); got != "PENDING" {
		t.Fatalf("status = %q, want PENDING", got)
	}
	txID, _ := tx["id"].(string)
	paramsCall(t, mux, "POST", "/api/v1/backoffice/params/approvals/"+txID+"/approve", nil, "checker-1", entity.UserRoleChecker)
	row, err := repo.GetLimitBasket(context.Background(), "0019")
	if err != nil {
		t.Fatalf("sau duyệt rổ phải có trong repo: %v", err)
	}
	if row.ApprovalStatus != "ACTIVE" {
		t.Fatalf("approval_status = %q, want ACTIVE", row.ApprovalStatus)
	}
	if len(row.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(row.Items))
	}
	if row.Items[0].ID != "0019-COMMODITY-ZTSTH41" {
		t.Fatalf("item id = %q, want 0019-COMMODITY-ZTSTH41", row.Items[0].ID)
	}
}

// AC-1: DELETE version-guard + chặn xoá rổ còn dòng hạn mức (409, không phải 500).
func TestLimitBasket_DeleteValidation(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	seedLimitRefs(t, repo)
	_, _, created := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/limit-baskets/0019",
		limitBasketValidBody(), "maker-1", entity.UserRoleMaker)
	tx, _ := created["data"].(map[string]any)
	txID, _ := tx["id"].(string)
	paramsCall(t, mux, "POST", "/api/v1/backoffice/params/approvals/"+txID+"/approve", nil, "checker-1", entity.UserRoleChecker)
	row, _ := repo.GetLimitBasket(context.Background(), "0019")
	version := float64(row.VersionID)

	// Rổ còn dòng hạn mức ⇒ 409.
	code, _, resp := paramsCall(t, mux, "DELETE", "/api/v1/backoffice/params/limit-baskets/0019",
		map[string]any{"version_id": version}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusConflict {
		t.Fatalf("xoá rổ còn items: status = %d, want 409 (body %v)", code, resp)
	}
	if got, _ := resp["code"].(string); got != ErrCodeParamsConflict {
		t.Fatalf("error code = %q, want %q", got, ErrCodeParamsConflict)
	}

	// Thiếu version ⇒ 400.
	code, _, _ = paramsCall(t, mux, "DELETE", "/api/v1/backoffice/params/limit-baskets/0019",
		nil, "maker-1", entity.UserRoleMaker)
	if code != http.StatusBadRequest {
		t.Fatalf("xoá thiếu version: status = %d, want 400", code)
	}
	// Sai version ⇒ 409.
	code, _, _ = paramsCall(t, mux, "DELETE", "/api/v1/backoffice/params/limit-baskets/0019",
		map[string]any{"version_id": 99}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusConflict {
		t.Fatalf("xoá sai version: status = %d, want 409", code)
	}
	// Mã không có ⇒ 404.
	code, _, _ = paramsCall(t, mux, "DELETE", "/api/v1/backoffice/params/limit-baskets/0099",
		map[string]any{"version_id": 1}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusNotFound {
		t.Fatalf("xoá mã lạ: status = %d, want 404", code)
	}

	// Bỏ items (gửi mảng rỗng) -> duyệt -> rồi xoá -> duyệt xoá -> 404.
	empty := limitBasketValidBody()
	empty["items"] = []map[string]any{}
	empty["version_id"] = version
	_, _, upd := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/limit-baskets/0019", empty,
		"maker-1", entity.UserRoleMaker)
	txUpd, _ := upd["data"].(map[string]any)
	txUpdID, _ := txUpd["id"].(string)
	paramsCall(t, mux, "POST", "/api/v1/backoffice/params/approvals/"+txUpdID+"/approve", nil, "checker-1", entity.UserRoleChecker)
	rowUpd, _ := repo.GetLimitBasket(context.Background(), "0019")

	code, _, delResp := paramsCall(t, mux, "DELETE", "/api/v1/backoffice/params/limit-baskets/0019",
		map[string]any{"version_id": float64(rowUpd.VersionID)}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusOK {
		t.Fatalf("submit xoá rổ: status = %d, want 200", code)
	}
	txDel, _ := delResp["data"].(map[string]any)
	txDelID, _ := txDel["id"].(string)
	paramsCall(t, mux, "POST", "/api/v1/backoffice/params/approvals/"+txDelID+"/approve", nil, "checker-1", entity.UserRoleChecker)

	code, _, _ = paramsCall(t, mux, "GET", "/api/v1/backoffice/params/limit-baskets/0019", nil,
		"admin-1", entity.UserRoleAdmin)
	if code != http.StatusNotFound {
		t.Fatalf("GET sau khi xoá: status = %d, want 404", code)
	}
}

// AC-1: PUT không gửi key `items` ⇒ items cũ GIỮ NGUYÊN (defect nhánh duyệt).
func TestLimitBasket_ItemsNotWipedWhenKeyAbsent(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	seedLimitRefs(t, repo)
	_, _, created := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/limit-baskets/0019",
		limitBasketValidBody(), "maker-1", entity.UserRoleMaker)
	tx, _ := created["data"].(map[string]any)
	txID, _ := tx["id"].(string)
	paramsCall(t, mux, "POST", "/api/v1/backoffice/params/approvals/"+txID+"/approve", nil, "checker-1", entity.UserRoleChecker)
	row, _ := repo.GetLimitBasket(context.Background(), "0019")
	version := float64(row.VersionID)

	// Sửa header, KHÔNG gửi key `items`.
	body := limitBasketValidBody()
	delete(body, "items")
	body["basket_name"] = "Rổ hạn mức đã sửa"
	body["version_id"] = version
	code, _, resp := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/limit-baskets/0019", body,
		"maker-1", entity.UserRoleMaker)
	if code != http.StatusOK {
		t.Fatalf("sửa rổ: status = %d, want 200 (body %v)", code, resp)
	}
	txEdit, _ := resp["data"].(map[string]any)
	txEditID, _ := txEdit["id"].(string)
	paramsCall(t, mux, "POST", "/api/v1/backoffice/params/approvals/"+txEditID+"/approve", nil, "checker-1", entity.UserRoleChecker)

	rowAfter, _ := repo.GetLimitBasket(context.Background(), "0019")
	if len(rowAfter.Items) != 1 {
		t.Fatalf("items sau khi sửa header = %d, want 1 (KHÔNG được xoá sạch)", len(rowAfter.Items))
	}
}

// AC-2: next-code trả mã 4 chữ số không trùng.
func TestLimitBasket_NextCode(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	// 2 rổ đã có mã 0017, 0018 ⇒ next = 0019.
	for _, code := range []string{"0017", "0018"} {
		b := &entity.PositionLimitBasket{
			ID: code, BasketCode: code, BasketName: "Rổ " + code, Nature: "NORMAL",
			Status: "ACTIVE", ApprovalStatus: "ACTIVE",
			EffectiveDate: ptrTime(time.Now()),
		}
		if err := repo.SaveLimitBasket(context.Background(), b); err != nil {
			t.Fatalf("seed rổ %s: %v", code, err)
		}
	}
	code, _, resp := paramsCall(t, mux, "GET", "/api/v1/backoffice/params/limit-baskets/next-code", nil,
		"admin-1", entity.UserRoleAdmin)
	if code != http.StatusOK {
		t.Fatalf("next-code: status = %d, want 200 (body %v)", code, resp)
	}
	data, _ := resp["data"].(map[string]any)
	if got, _ := data["code"].(string); got != "0019" {
		t.Fatalf("next-code = %q, want 0019", got)
	}
}

// AC-1: export CSV — BOM UTF-8 + header tiếng Việt (2 endpoint).
func TestLimitBasket_ExportCSV(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	seedLimitRefs(t, repo)
	_, _, putResp := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/limit-baskets/0019",
		limitBasketValidBody(), "maker-1", entity.UserRoleChecker)
	tx, _ := putResp["data"].(map[string]any)
	txID, _ := tx["id"].(string)
	paramsCall(t, mux, "POST", "/api/v1/backoffice/params/approvals/"+txID+"/approve", nil, "checker-1", entity.UserRoleChecker)

	req := httptest.NewRequest("GET", "/api/v1/backoffice/params/limit-baskets/export", nil)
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
	if !strings.Contains(text, "Mã rổ,Tên rổ,Diễn giải tên rổ chứng khoán") {
		t.Fatalf("CSV thiếu tiêu đề: %q", text)
	}
	if !strings.Contains(text, "0019") {
		t.Fatalf("CSV thiếu dòng dữ liệu: %q", text)
	}

	// Export items.
	req2 := httptest.NewRequest("GET", "/api/v1/backoffice/params/limit-basket-items/export", nil)
	rr2 := httptest.NewRecorder()
	mux.ServeHTTP(rr2, req2)
	if rr2.Code != http.StatusOK {
		t.Fatalf("export items status = %d, want 200", rr2.Code)
	}
	raw2 := rr2.Body.Bytes()
	if len(raw2) < 3 || raw2[0] != 0xEF {
		t.Fatalf("export items thiếu BOM UTF-8")
	}
	if !strings.Contains(string(raw2[3:]), "Mã rổ,Tên rổ,Loại tham chiếu,Mã tham chiếu,Hạn mức cá nhân,Hạn mức tổ chức") {
		t.Fatalf("export items thiếu tiêu đề: %q", string(raw2[3:]))
	}
}

// ── 09-44: Biểu phí (fee_schedules) + chi tiết ───────────────────────────────

// feeValidBody là body hợp lệ (18 field theo đặc tả + 1 dòng chi tiết).
// Ngày hiệu lực = HÔM NAY (đặc tả: ngày hiệu lực ≥ ngày hệ thống).
func feeValidBody() map[string]any {
	return map[string]any{
		"fee_code":       "0011",
		"fee_name":       "Phí GD nano",
		"fee_type":       "TRADING_FEE",
		"nature":         "SYSTEM",
		"scope":          "COMMODITY",
		"calc_type":      "FIXED",
		"calc_mode":      "FIXED_VALUE",
		"calc_basis":     "TRANSACTION_QTY",
		"channel":        "ALL",
		"order_side":     "ALL",
		"status":         "ACTIVE",
		"min_fee":        "0",
		"max_fee":        "350000",
		"fee_value":      "350000",
		"effective_date": time.Now().Format("2006-01-02"),
		"expiry_date":    "2126-01-01",
		"details": []map[string]any{{
			"ref_type":  "COMMODITY",
			"ref_code":  "ZTSTH41",
			"fee_value": "350000",
		}},
	}
}

// seedFeeRefs seed 1 hàng hóa + 1 hợp đồng vào RAM (mã tham chiếu).
func seedFeeRefs(t *testing.T, repo *persistence.InMemoryProductConfigRepository) {
	t.Helper()
	seedContractCommodity(t, repo, "ZTSTH41")
	seedMarginContract(t, repo, "ZTSTC41")
}

// AC-1: validate đủ luật (bảng case) + body hợp lệ ⇒ 201.
func TestFeeSchedule_ValidatesFields(t *testing.T) {
	cases := []struct {
		name string
		mut  func(map[string]any)
	}{
		{"thiếu mã biểu phí", func(b map[string]any) { delete(b, "fee_code") }},
		{"thiếu tên biểu phí", func(b map[string]any) { delete(b, "fee_name") }},
		{"loại biểu phí sai", func(b map[string]any) { b["fee_type"] = "XYZ" }},
		{"tính chất sai", func(b map[string]any) { b["nature"] = "XYZ" }},
		{"phạm vi sai", func(b map[string]any) { b["scope"] = "XYZ" }},
		{"loại (calc_type) sai", func(b map[string]any) { b["calc_type"] = "XYZ" }},
		{"cách tính (calc_mode) sai", func(b map[string]any) { b["calc_mode"] = "XYZ" }},
		{"tính theo (calc_basis) sai", func(b map[string]any) { b["calc_basis"] = "XYZ" }},
		{"trạng thái sai", func(b map[string]any) { b["status"] = "XYZ" }},
		{"kênh giao dịch sai", func(b map[string]any) { b["channel"] = "XYZ" }},
		{"loại lệnh sai", func(b map[string]any) { b["order_side"] = "XYZ" }},
		{"thiếu ngày hiệu lực", func(b map[string]any) { delete(b, "effective_date") }},
		{"ngày hiệu lực < hôm nay", func(b map[string]any) { b["effective_date"] = "2020-01-01" }},
		{"ngày hết hạn < ngày hiệu lực", func(b map[string]any) { b["expiry_date"] = "2020-01-01" }},
		{"giá trị tối thiểu âm", func(b map[string]any) { b["min_fee"] = "-1" }},
		{"giá trị tối đa < tối thiểu", func(b map[string]any) { b["min_fee"] = "100"; b["max_fee"] = "50" }},
		{"giá trị quy định âm", func(b map[string]any) { b["fee_value"] = "-1" }},
		{"loại tham chiếu sai", func(b map[string]any) {
			b["details"] = []map[string]any{{"ref_type": "XYZ", "ref_code": "ZTSTH41", "fee_value": "1"}}
		}},
		{"mã tham chiếu không tồn tại", func(b map[string]any) {
			b["details"] = []map[string]any{{"ref_type": "COMMODITY", "ref_code": "ZTSTNOPE", "fee_value": "1"}}
		}},
		{"giá trị dòng chi tiết = 0", func(b map[string]any) {
			b["details"] = []map[string]any{{"ref_type": "COMMODITY", "ref_code": "ZTSTH41", "fee_value": "0"}}
		}},
		{"mã tham chiếu lặp trong biểu phí", func(b map[string]any) {
			b["details"] = []map[string]any{
				{"ref_type": "COMMODITY", "ref_code": "ZTSTH41", "fee_value": "1"},
				{"ref_type": "COMMODITY", "ref_code": "ZTSTH41", "fee_value": "2"},
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mux, repo := newParamsTestMuxWithRepo()
			seedFeeRefs(t, repo)
			body := feeValidBody()
			tc.mut(body)
			code, _, resp := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/fees/0011", body,
				"maker-1", entity.UserRoleChecker)
			if code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (body %v)", code, resp)
			}
			if got, _ := resp["code"].(string); got != ErrCodeParamsValidation {
				t.Fatalf("error code = %q, want %q", got, ErrCodeParamsValidation)
			}
		})
	}

	// Body hợp lệ ⇒ 201 (Submit PENDING) -> Checker duyệt -> ACTIVE trong repo.
	mux, repo := newParamsTestMuxWithRepo()
	seedFeeRefs(t, repo)
	code, _, resp := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/fees/0011",
		feeValidBody(), "maker-1", entity.UserRoleMaker)
	if code != http.StatusCreated {
		t.Fatalf("tạo biểu phí hợp lệ: status = %d, want 201 (body %v)", code, resp)
	}
	tx, _ := resp["data"].(map[string]any)
	if got, _ := tx["maker_id"].(string); got != "maker-1" {
		t.Fatalf("maker_id = %q, want maker-1 (actor, không lấy từ body)", got)
	}
	if got, _ := tx["status"].(string); got != "PENDING" {
		t.Fatalf("status = %q, want PENDING", got)
	}
	txID, _ := tx["id"].(string)
	paramsCall(t, mux, "POST", "/api/v1/backoffice/params/approvals/"+txID+"/approve", nil, "checker-1", entity.UserRoleChecker)
	row, err := repo.GetFeeSchedule(context.Background(), "0011")
	if err != nil {
		t.Fatalf("sau duyệt biểu phí phải có trong repo: %v", err)
	}
	if row.CalcMode != "FIXED_VALUE" {
		t.Fatalf("calc_mode = %q, want FIXED_VALUE", row.CalcMode)
	}
	if len(row.Details) != 1 {
		t.Fatalf("details = %d, want 1", len(row.Details))
	}
	if len(row.Details[0].ID) != 32 {
		t.Fatalf("id dòng chi tiết = %q, want 32 hex (server sinh)", row.Details[0].ID)
	}
}

// AC-1: DELETE version-guard + chặn xoá biểu phí còn chi tiết (409).
func TestFeeSchedule_DeleteValidation(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	seedFeeRefs(t, repo)
	_, _, created := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/fees/0011",
		feeValidBody(), "maker-1", entity.UserRoleMaker)
	tx, _ := created["data"].(map[string]any)
	txID, _ := tx["id"].(string)
	paramsCall(t, mux, "POST", "/api/v1/backoffice/params/approvals/"+txID+"/approve", nil, "checker-1", entity.UserRoleChecker)
	row, _ := repo.GetFeeSchedule(context.Background(), "0011")
	version := float64(row.VersionID)

	// Còn dòng chi tiết ⇒ 409.
	code, _, resp := paramsCall(t, mux, "DELETE", "/api/v1/backoffice/params/fees/0011",
		map[string]any{"version_id": version}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusConflict {
		t.Fatalf("xoá biểu phí còn chi tiết: status = %d, want 409 (body %v)", code, resp)
	}
	if got, _ := resp["code"].(string); got != ErrCodeParamsConflict {
		t.Fatalf("error code = %q, want %q", got, ErrCodeParamsConflict)
	}
	// Thiếu version ⇒ 400.
	code, _, _ = paramsCall(t, mux, "DELETE", "/api/v1/backoffice/params/fees/0011",
		nil, "maker-1", entity.UserRoleMaker)
	if code != http.StatusBadRequest {
		t.Fatalf("xoá thiếu version: status = %d, want 400", code)
	}
	// Sai version ⇒ 409.
	code, _, _ = paramsCall(t, mux, "DELETE", "/api/v1/backoffice/params/fees/0011",
		map[string]any{"version_id": 99}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusConflict {
		t.Fatalf("xoá sai version: status = %d, want 409", code)
	}
	// Mã không có ⇒ 404.
	code, _, _ = paramsCall(t, mux, "DELETE", "/api/v1/backoffice/params/fees/0099",
		map[string]any{"version_id": 1}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusNotFound {
		t.Fatalf("xoá mã lạ: status = %d, want 404", code)
	}
	// Bỏ chi tiết (mảng rỗng) -> duyệt -> rồi xoá -> duyệt xoá -> 404.
	empty := feeValidBody()
	empty["details"] = []map[string]any{}
	empty["version_id"] = version
	_, _, upd := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/fees/0011", empty,
		"maker-1", entity.UserRoleMaker)
	txUpd, _ := upd["data"].(map[string]any)
	txUpdID, _ := txUpd["id"].(string)
	paramsCall(t, mux, "POST", "/api/v1/backoffice/params/approvals/"+txUpdID+"/approve", nil, "checker-1", entity.UserRoleChecker)
	rowUpd, _ := repo.GetFeeSchedule(context.Background(), "0011")

	code, _, delResp := paramsCall(t, mux, "DELETE", "/api/v1/backoffice/params/fees/0011",
		map[string]any{"version_id": float64(rowUpd.VersionID)}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusOK {
		t.Fatalf("submit xoá biểu phí: status = %d, want 200", code)
	}
	txDel, _ := delResp["data"].(map[string]any)
	txDelID, _ := txDel["id"].(string)
	paramsCall(t, mux, "POST", "/api/v1/backoffice/params/approvals/"+txDelID+"/approve", nil, "checker-1", entity.UserRoleChecker)

	code, _, _ = paramsCall(t, mux, "GET", "/api/v1/backoffice/params/fees/0011", nil,
		"admin-1", entity.UserRoleAdmin)
	if code != http.StatusNotFound {
		t.Fatalf("GET sau khi xoá: status = %d, want 404", code)
	}
}

// AC-3: PUT không gửi key `details` ⇒ chi tiết cũ GIỮ NGUYÊN (defect nhánh duyệt).
func TestFeeSchedule_DetailsNotWipedWhenKeyAbsent(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	seedFeeRefs(t, repo)
	_, _, created := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/fees/0011",
		feeValidBody(), "maker-1", entity.UserRoleMaker)
	tx, _ := created["data"].(map[string]any)
	txID, _ := tx["id"].(string)
	paramsCall(t, mux, "POST", "/api/v1/backoffice/params/approvals/"+txID+"/approve", nil, "checker-1", entity.UserRoleChecker)
	row, _ := repo.GetFeeSchedule(context.Background(), "0011")
	version := float64(row.VersionID)

	body := feeValidBody()
	delete(body, "details")
	body["fee_name"] = "Phí GD nano (đã sửa)"
	body["version_id"] = version
	code, _, resp := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/fees/0011", body,
		"maker-1", entity.UserRoleMaker)
	if code != http.StatusOK {
		t.Fatalf("sửa biểu phí: status = %d, want 200 (body %v)", code, resp)
	}
	txEdit, _ := resp["data"].(map[string]any)
	txEditID, _ := txEdit["id"].(string)
	paramsCall(t, mux, "POST", "/api/v1/backoffice/params/approvals/"+txEditID+"/approve", nil, "checker-1", entity.UserRoleChecker)

	rowAfter, _ := repo.GetFeeSchedule(context.Background(), "0011")
	if len(rowAfter.Details) != 1 {
		t.Fatalf("details sau khi sửa header = %d, want 1 (KHÔNG được xoá sạch)", len(rowAfter.Details))
	}
}

// AC-2: next-code trả mã 4 chữ số không trùng.
func TestFeeSchedule_NextCode(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	for _, code := range []string{"0017", "0018"} {
		f := &entity.FeeScheduleConfig{
			ID: code, FeeCode: code, FeeName: "Phí " + code, FeeType: "TRADING_FEE",
			Nature: "SYSTEM", Scope: "ALL", CalcType: "FIXED", CalcMode: "FIXED_VALUE",
			CalcBasis: "TRANSACTION_QTY", Status: "ACTIVE", Channel: "ALL", OrderSide: "ALL",
			EffectiveDate: ptrTime(time.Now()),
		}
		if err := repo.SaveFeeSchedule(context.Background(), f); err != nil {
			t.Fatalf("seed biểu phí %s: %v", code, err)
		}
	}
	code, _, resp := paramsCall(t, mux, "GET", "/api/v1/backoffice/params/fees/next-code", nil,
		"admin-1", entity.UserRoleAdmin)
	if code != http.StatusOK {
		t.Fatalf("next-code: status = %d, want 200 (body %v)", code, resp)
	}
	data, _ := resp["data"].(map[string]any)
	if got, _ := data["code"].(string); got != "0019" {
		t.Fatalf("next-code = %q, want 0019", got)
	}
}

// AC-1: export CSV — BOM UTF-8 + header tiếng Việt (2 endpoint).
func TestFeeSchedule_ExportCSV(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	seedFeeRefs(t, repo)
	_, _, putResp := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/fees/0011",
		feeValidBody(), "maker-1", entity.UserRoleChecker)
	tx, _ := putResp["data"].(map[string]any)
	txID, _ := tx["id"].(string)
	paramsCall(t, mux, "POST", "/api/v1/backoffice/params/approvals/"+txID+"/approve", nil, "checker-1", entity.UserRoleChecker)

	req := httptest.NewRequest("GET", "/api/v1/backoffice/params/fees/export", nil)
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
	if !strings.Contains(text, "Mã biểu phí,Tên biểu phí,Loại biểu phí,Tính chất") {
		t.Fatalf("CSV thiếu tiêu đề: %q", text)
	}
	if !strings.Contains(text, "0011") {
		t.Fatalf("CSV thiếu dòng dữ liệu: %q", text)
	}

	req2 := httptest.NewRequest("GET", "/api/v1/backoffice/params/fee-details/export", nil)
	rr2 := httptest.NewRecorder()
	mux.ServeHTTP(rr2, req2)
	if rr2.Code != http.StatusOK {
		t.Fatalf("export details status = %d, want 200", rr2.Code)
	}
	raw2 := rr2.Body.Bytes()
	if len(raw2) < 3 || raw2[0] != 0xEF {
		t.Fatalf("export details thiếu BOM UTF-8")
	}
	if !strings.Contains(string(raw2[3:]), "Mã biểu phí,Tên biểu phí,Loại tham chiếu,Mã tham chiếu,Giá trị") {
		t.Fatalf("export details thiếu tiêu đề: %q", string(raw2[3:]))
	}
}

// AC-3 (09-45): 1 PUT với **N dòng chi tiết** ⇒ server lưu N dòng (mảng
// `details` đã hỗ trợ từ 09-44; client multi-select chỉ là cách gửi N mã).
func TestFeeSchedule_DetailsMultipleInOnePut(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	seedContractCommodity(t, repo, "ZTSTH41")
	seedContractCommodity(t, repo, "ZTSTH42")

	body := feeValidBody()
	body["scope"] = "COMMODITY"
	body["details"] = []map[string]any{
		{"ref_type": "COMMODITY", "ref_code": "ZTSTH41", "fee_value": "350000"},
		{"ref_type": "COMMODITY", "ref_code": "ZTSTH42", "fee_value": "350000"},
	}
	code, _, resp := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/fees/0011", body,
		"maker-1", entity.UserRoleMaker)
	if code != http.StatusCreated {
		t.Fatalf("tạo biểu phí 2 dòng chi tiết: status = %d, want 201 (body %v)", code, resp)
	}
	tx, _ := resp["data"].(map[string]any)
	txID, _ := tx["id"].(string)
	paramsCall(t, mux, "POST", "/api/v1/backoffice/params/approvals/"+txID+"/approve", nil, "checker-1", entity.UserRoleChecker)
	row, err := repo.GetFeeSchedule(context.Background(), "0011")
	if err != nil {
		t.Fatalf("sau duyệt: %v", err)
	}
	if len(row.Details) != 2 {
		t.Fatalf("details = %d, want 2 (1 lần lưu nhiều mã)", len(row.Details))
	}
	idA := row.Details[0].ID
	idB := row.Details[1].ID
	if len(idA) != 32 || len(idB) != 32 {
		t.Fatalf("id dòng chi tiết phải là 32 hex, got %q / %q", idA, idB)
	}
	if idA == idB {
		t.Fatalf("2 dòng khác mã phải có id KHÁC nhau, got %q", idA)
	}

	// Trùng (loại, mã) trong 1 lần lưu ⇒ 400 ERR_PARAMS_001.
	dup := feeValidBody()
	dup["scope"] = "COMMODITY"
	dup["details"] = []map[string]any{
		{"ref_type": "COMMODITY", "ref_code": "ZTSTH41", "fee_value": "350000"},
		{"ref_type": "COMMODITY", "ref_code": "ZTSTH41", "fee_value": "500"},
	}
	code, _, resp = paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/fees/0011", dup,
		"maker-1", entity.UserRoleChecker)
	if code != http.StatusBadRequest {
		t.Fatalf("2 dòng trùng mã: status = %d, want 400 (body %v)", code, resp)
	}
	if got, _ := resp["code"].(string); got != ErrCodeParamsValidation {
		t.Fatalf("error code = %q, want %q", got, ErrCodeParamsValidation)
	}

	// Mã tham chiếu không tồn tại ⇒ 400.
	bad := feeValidBody()
	bad["scope"] = "COMMODITY"
	bad["details"] = []map[string]any{
		{"ref_type": "COMMODITY", "ref_code": "ZTSTNOPE", "fee_value": "350000"},
	}
	code, _, _ = paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/fees/0011", bad,
		"maker-1", entity.UserRoleChecker)
	if code != http.StatusBadRequest {
		t.Fatalf("mã tham chiếu không tồn tại: status = %d, want 400", code)
	}
}

// ── 09-46: role-gate đường ghi params/* + maker_id server-side ────────────────

// AC-2 (09-52): hàng hóa chuyển sang luồng submit — gate đổi từ writeGated
// (MAKER chỉ đọc) sang ActionCreate (MAKER submit được, 201) + ActionApprove
// (MAKER KHÔNG duyệt được, 403 ERR_PARAMS_005). GET vẫn 200 cho MAKER.
func TestParams_MakerSubmit_KhongDuyetDuoc(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	seedUSDfxRate(t, repo)
	const p = "/api/v1/backoffice/params/commodities/ZTSTGATE"

	// MAKER submit tạo mới (gate ActionCreate) ⇒ 201 — GD PENDING, chưa vào bảng.
	code, _, resp := paramsCall(t, mux, "PUT", p,
		commodityValidBody(), "maker-1", entity.UserRoleMaker)
	if code != http.StatusCreated {
		t.Fatalf("MAKER tạo: status = %d, want 201 (body %v)", code, resp)
	}
	if _, err := repo.GetCommodity(t.Context(), "ZTSTGATE"); err == nil {
		t.Fatalf("submit chưa được ghi bảng chính")
	}

	// Route đọc không bọc gate ghi: MAKER GET list → 200.
	code, _, _ = paramsCall(t, mux, "GET", "/api/v1/backoffice/params/commodities", nil,
		"maker-1", entity.UserRoleMaker)
	if code != http.StatusOK {
		t.Fatalf("MAKER GET list: status = %d, want 200", code)
	}

	// MAKER tự duyệt ⇒ 403 (gate ActionApprove: rank MAKER < CHECKER).
	txID := paramsTxID(t, resp)
	code, _, resp = paramsCall(t, mux, "POST",
		"/api/v1/backoffice/params/approvals/"+txID+"/approve", nil,
		"maker-1", entity.UserRoleMaker)
	if code != http.StatusForbidden {
		t.Fatalf("MAKER duyệt: status = %d, want 403 (body %v)", code, resp)
	}
	if got, _ := resp["code"].(string); got != ErrCodeParamsForbidden {
		t.Fatalf("MAKER duyệt error code = %q, want %q", got, ErrCodeParamsForbidden)
	}

	// CHECKER duyệt ⇒ 200 + row vào bảng ⇒ GET item 200.
	aprCode, apr := paramsApprove(t, mux, txID)
	if aprCode != http.StatusOK {
		t.Fatalf("CHECKER duyệt: status = %d, want 200 (body %v)", aprCode, apr)
	}
	if _, err := repo.GetCommodity(t.Context(), "ZTSTGATE"); err != nil {
		t.Fatalf("duyệt xong phải có row: %v", err)
	}
	code, _, _ = paramsCall(t, mux, "GET", p, nil, "maker-1", entity.UserRoleMaker)
	if code != http.StatusOK {
		t.Fatalf("MAKER GET item sau duyệt: status = %d, want 200", code)
	}
}

// AC-3: `maker_id` = actor — body gửi `maker_id` giả bị bỏ; `checker_id` của
// bản ghi cũ (thời còn luồng duyệt) bị reset về rỗng khi sửa.
func TestAccountType_MakerIDServerSideVaCheckerReset(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	const p = "/api/v1/backoffice/params/account-types/ACC01"

	if err := repo.SaveAccountType(context.Background(), &entity.AccountTypeConfig{
		ID: "ACC01", AccountTypeCode: "ACC01", AccountTypeName: "ACC01",
		AccountCategory: "MARGIN_M", Nature: "COMPLIANCE", Status: "ACTIVE",
		MaintenanceMarginPct: decimal.RequireFromString("80.00"),
		CallMarginPct:        decimal.RequireFromString("70.00"),
		ForceClosePct:        decimal.RequireFromString("50.00"),
		ApplicableSubtype:    "STANDARD",
		CheckerID:            "checker-cu",
		VersionID:            1,
	}); err != nil {
		t.Fatalf("seed account type: %v", err)
	}

	code, _, resp := paramsCall(t, mux, "PUT", p, map[string]any{
		"account_type_name": "ACC01 da sua",
		"maker_id":          "client-gia-mao",
		"checker_id":        "client-checker",
		"version_id":        1,
	}, "maker-1", entity.UserRoleChecker)
	if code != http.StatusOK {
		t.Fatalf("submit account-type: status = %d, want 200 (body %v)", code, resp)
	}
	// 09-47: maker_id/checker_id không còn nằm ở bảng — chúng nằm trên GD PENDING
	// (maker = actor, checker reset để CHECKER điền lúc duyệt).
	data, _ := resp["data"].(map[string]any)
	if got, _ := data["maker_id"].(string); got != "maker-1" {
		t.Fatalf("maker_id = %q, want maker-1 (actor, KHÔNG lấy từ body)", got)
	}
	if got, _ := data["checker_id"].(string); got != "" {
		t.Fatalf("checker_id = %q, want rỗng (checker do DUYET ghi)", got)
	}
	// Bảng account_types KHÔNG đổi khi submit — dòng ACC01 còn nguyên version 1
	// và checker cũ.
	row, err := repo.GetAccountType(context.Background(), "ACC01")
	if err != nil {
		t.Fatalf("đọc lại account type: %v", err)
	}
	if row.VersionID != 1 || row.CheckerID != "checker-cu" {
		t.Fatalf("bảng không được đổi khi submit: version=%d checker=%q", row.VersionID, row.CheckerID)
	}
}

// 09-47 Task 1: phủ luồng Maker→Checker đầy đủ cho account-types.
// - Maker submit tạo/sửa/xóa được (gate ActionCreate) → GD PENDING đúng TransCode.
// - Tự duyệt (maker == checker) → 403 SoD.
// - CHECKER khác duyệt → row ghi ACTIVE/APPROVED + checker_id.
// - Từ chối (reason) → REJECTED; duyệt lần 2 → 400.
// - Cap nature-category sai (D4) / % sai (D6) → 400; xóa-approve → INACTIVE.
func TestAccountType_SubmitDuyetLuongDayDu(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	ctx := t.Context()
	const path = "/api/v1/backoffice/params/account-types/ACC99"
	const approvals = "/api/v1/backoffice/params/approvals"

	// ── Maker submit TẠO MỚI (9999) ──────────────────────────────────────────
	code, _, resp := paramsCall(t, mux, "PUT", path, map[string]any{
		"account_type_name":      "Ky quy 99",
		"account_category":       "MARGIN_M",
		"nature":                 "COMPLIANCE",
		"maintenance_margin_pct": "80",
		"call_margin_pct":        "70",
		"force_close_pct":        "50",
	}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusCreated {
		t.Fatalf("Maker submit tao = %d, want 201 (body %v)", code, resp)
	}
	tx, _ := resp["data"].(map[string]any)
	if got, _ := tx["trans_code"].(string); got != "9999" {
		t.Fatalf("trans_code = %q, want 9999", got)
	}
	if got, _ := tx["status"].(string); got != "PENDING" {
		t.Fatalf("status = %q, want PENDING", got)
	}
	if _, err := repo.GetAccountType(ctx, "ACC99"); err == nil {
		t.Fatalf("submit không được ghi bảng account_types")
	}

	// ── Tự duyệt (maker == checker) → 403 SoD ───────────────────────────────
	txID, _ := tx["id"].(string)
	code, _, resp = paramsCall(t, mux, "POST", approvals+"/"+txID+"/approve", nil, "maker-1", entity.UserRoleChecker)
	if code != http.StatusForbidden {
		t.Fatalf("tu duyet (SoD) = %d, want 403 (body %v)", code, resp)
	}

	// ── CHECKER khác duyệt → 200, row ACTIVE ─────────────────────────────────
	code, _, resp = paramsCall(t, mux, "POST", approvals+"/"+txID+"/approve", nil, "checker-1", entity.UserRoleChecker)
	if code != http.StatusOK {
		t.Fatalf("CHECKER duyet = %d, want 200 (body %v)", code, resp)
	}
	row, err := repo.GetAccountType(ctx, "ACC99")
	if err != nil {
		t.Fatalf("duyet xong phải có ACC99: %v", err)
	}
	if row.Status != "ACTIVE" || row.CheckerID != "checker-1" {
		t.Fatalf("sau duyet: status=%s checker=%s", row.Status, row.CheckerID)
	}
	if row.MaintenanceMarginPct.String() != "80" {
		t.Fatalf("ngưỡng duy trì = %s, want 80", row.MaintenanceMarginPct)
	}

	// ── Duyệt lần 2 → 400 ───────────────────────────────────────────────────
	code, _, _ = paramsCall(t, mux, "POST", approvals+"/"+txID+"/approve", nil, "checker-2", entity.UserRoleChecker)
	if code != http.StatusBadRequest {
		t.Fatalf("duyet lan 2 = %d, want 400", code)
	}

	// ── Maker submit SỬA (9998) + CHECKER từ chối (reason) ─────────────────
	code, _, resp = paramsCall(t, mux, "PUT", path, map[string]any{
		"account_type_name":      "Ky quy 99 v2",
		"maintenance_margin_pct": "82",
		"call_margin_pct":        "70",
		"force_close_pct":        "50",
		"version_id":             row.VersionID,
	}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusOK {
		t.Fatalf("Maker submit sua = %d, want 200 (body %v)", code, resp)
	}
	tx2, _ := resp["data"].(map[string]any)
	if got, _ := tx2["trans_code"].(string); got != "9998" {
		t.Fatalf("trans_code sua = %q, want 9998", got)
	}
	txID2, _ := tx2["id"].(string)

	// Reject KHÔNG reason → 400.
	code, _, _ = paramsCall(t, mux, "POST", approvals+"/"+txID2+"/reject", map[string]any{}, "checker-1", entity.UserRoleChecker)
	if code != http.StatusBadRequest {
		t.Fatalf("reject khong reason = %d, want 400", code)
	}
	// Reject CÓ reason → 200.
	code, _, resp = paramsCall(t, mux, "POST", approvals+"/"+txID2+"/reject", map[string]any{"reason": "nguong qua cao"}, "checker-1", entity.UserRoleChecker)
	if code != http.StatusOK {
		t.Fatalf("reject = %d, want 200 (body %v)", code, resp)
	}
	rj, _ := resp["data"].(map[string]any)
	if got, _ := rj["status"].(string); got != "REJECTED" {
		t.Fatalf("trang thai sau reject = %q, want REJECTED", got)
	}
	// Sau reject, bảng không đổi (vẫn 80, không phải 82).
	afterRJ, _ := repo.GetAccountType(ctx, "ACC99")
	if afterRJ.MaintenanceMarginPct.String() != "80" {
		t.Fatalf("reject không được ghi bảng: %s", afterRJ.MaintenanceMarginPct)
	}

	// ── Cap D4 sai → 400 ─────────────────────────────────────────────────────
	code, _, _ = paramsCall(t, mux, "PUT", path, map[string]any{
		"account_type_name": "Ky quy 99", "account_category": "TRADING_T",
		"nature": "COMPLIANCE",
	}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusBadRequest {
		t.Fatalf("cap D4 sai = %d, want 400", code)
	}

	// ── % không nguyên (D6) → 400 ────────────────────────────────────────────
	code, _, _ = paramsCall(t, mux, "PUT", path, map[string]any{
		"account_type_name": "Ky quy 99", "maintenance_margin_pct": "80.5",
		"call_margin_pct": "70", "force_close_pct": "50",
	}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusBadRequest {
		t.Fatalf("phan le %% = %d, want 400", code)
	}

	// ── Xóa (9997) → approve → INACTIVE ─────────────────────────────────────
	code, _, resp = paramsCall(t, mux, "DELETE", path, nil, "maker-1", entity.UserRoleMaker)
	if code != http.StatusOK {
		t.Fatalf("Maker submit xoa = %d, want 200 (body %v)", code, resp)
	}
	tx3, _ := resp["data"].(map[string]any)
	if got, _ := tx3["trans_code"].(string); got != "9997" {
		t.Fatalf("trans_code xoa = %q, want 9997", got)
	}
	txID3, _ := tx3["id"].(string)
	code, _, _ = paramsCall(t, mux, "POST", approvals+"/"+txID3+"/approve", nil, "checker-1", entity.UserRoleChecker)
	if code != http.StatusOK {
		t.Fatalf("duyet xoa = %d, want 200", code)
	}
	afterDel, err := repo.GetAccountType(ctx, "ACC99")
	if err != nil {
		t.Fatalf("xoa approve vẫn giữ dòng (INACTIVE, không xóa bay): %v", err)
	}
	if afterDel.Status != "INACTIVE" {
		t.Fatalf("sau duyet xoa: status = %s, want INACTIVE", afterDel.Status)
	}
}

// AC-3: SaveSystemParam bỏ client-precedence — body `maker_id` không còn thắng actor.
func TestSystemParam_MakerIDServerSide(t *testing.T) {
	mux := newParamsTestMux()
	code, _, resp := paramsCall(t, mux, "PUT", paramsSysPath+"ZTST_MID",
		map[string]any{"param_value": "1", "maker_id": "client-gia-mao"},
		"maker-1", entity.UserRoleChecker)
	if code != http.StatusCreated {
		t.Fatalf("tạo system param: status = %d, want 201 (body %v)", code, resp)
	}
	data, _ := resp["data"].(map[string]any)
	if got, _ := data["maker_id"].(string); got != "maker-1" {
		t.Fatalf("maker_id = %q, want maker-1 (actor)", got)
	}
}

// AC-3: SaveFXRate — body `maker_id` bị bỏ, `checker_id` reset.
func TestFXRate_MakerIDServerSide(t *testing.T) {
	mux := newParamsTestMux()
	body := fxCreateBody()
	body["maker_id"] = "client-gia-mao"
	code, _, resp := paramsCall(t, mux, "PUT", paramsFXPath+"ZTSTMID", body,
		"maker-1", entity.UserRoleChecker)
	if code != http.StatusCreated {
		t.Fatalf("tạo tỷ giá: status = %d, want 201 (body %v)", code, resp)
	}
	data, _ := resp["data"].(map[string]any)
	if got, _ := data["maker_id"].(string); got != "maker-1" {
		t.Fatalf("maker_id = %q, want maker-1 (actor)", got)
	}
	if got, _ := data["checker_id"].(string); got != "" {
		t.Fatalf("checker_id = %q, want rỗng", got)
	}
}

// AC-4: client cũ (thời 09-41) vẫn gửi `approval_status` trong body ⇒ 2xx
// (decodeBody không bật DisallowUnknownFields ⇒ field lạ bị bỏ im lặng),
// response trả ACTIVE (mặc định DB — không còn đường duyệt).
func TestMarginBasket_ApprovalStatusLegacyVan2xx(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	seedMarginContract(t, repo, "ZTSTC41")
	body := marginBasketValidBody()
	body["approval_status"] = "PENDING"
	code, _, resp := paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/margin-baskets/0019",
		body, "maker-1", entity.UserRoleMaker)
	if code != http.StatusCreated {
		t.Fatalf("client cũ gửi approval_status: status = %d, want 201 (body %v)", code, resp)
	}
	tx, _ := resp["data"].(map[string]any)
	txID, _ := tx["id"].(string)
	paramsCall(t, mux, "POST", "/api/v1/backoffice/params/approvals/"+txID+"/approve", nil, "checker-1", entity.UserRoleChecker)
	row, _ := repo.GetMarginBasket(context.Background(), "0019")
	if row.ApprovalStatus != "ACTIVE" {
		t.Fatalf("approval_status = %q, want ACTIVE (sau duyệt)", row.ApprovalStatus)
	}
}

// 09-50: TestParams_SubmitAndApprove kiểm tra toàn diện 3 aggregate (system, currency, members)
// qua chu kỳ: Maker submit tạo (201 PENDING) -> SoD 403 khi tự duyệt -> Checker duyệt (200 APPROVED)
// -> Maker submit xóa (200 PENDING) -> Checker duyệt xóa (200 APPROVED) -> row biến mất khỏi repo.
// Kèm nhánh Checker từ chối (REJECTED kèm reason).
func TestParams_SubmitAndApprove(t *testing.T) {
	mux, repo := newParamsTestMuxWithRepo()
	ctx := t.Context()
	const approvals = "/api/v1/backoffice/params/approvals"

	// ── 1. SYSTEM_PARAM ──────────────────────────────────────────────────────
	code, _, resp := paramsCall(t, mux, "PUT", paramsSysPath+"ZTST_SUB1", map[string]any{
		"param_value": "100", "description": "test submit",
	}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusCreated {
		t.Fatalf("system param submit = %d, want 201", code)
	}
	tx, _ := resp["data"].(map[string]any)
	txID, _ := tx["id"].(string)

	// Self-approve 403
	code, _, _ = paramsCall(t, mux, "POST", approvals+"/"+txID+"/approve", nil, "maker-1", entity.UserRoleChecker)
	if code != http.StatusForbidden {
		t.Fatalf("system param self-approve = %d, want 403", code)
	}
	// Checker approve 200
	code, _, _ = paramsCall(t, mux, "POST", approvals+"/"+txID+"/approve", nil, "checker-1", entity.UserRoleChecker)
	if code != http.StatusOK {
		t.Fatalf("system param checker approve = %d, want 200", code)
	}
	sp, err := repo.GetSystemParam(ctx, "ZTST_SUB1")
	if err != nil || sp.ParamValue != "100" {
		t.Fatalf("system param sau duyet khong khop: %v", err)
	}

	// ── 2. FX_RATE ───────────────────────────────────────────────────────────
	code, _, resp = paramsCall(t, mux, "PUT", paramsFXPath+"ZTSTFX1", fxCreateBody(), "maker-1", entity.UserRoleMaker)
	if code != http.StatusCreated {
		t.Fatalf("fx rate submit = %d, want 201", code)
	}
	tx, _ = resp["data"].(map[string]any)
	txID, _ = tx["id"].(string)

	// Self-approve 403
	code, _, _ = paramsCall(t, mux, "POST", approvals+"/"+txID+"/approve", nil, "maker-1", entity.UserRoleChecker)
	if code != http.StatusForbidden {
		t.Fatalf("fx rate self-approve = %d, want 403", code)
	}
	// Checker approve 200
	code, _, _ = paramsCall(t, mux, "POST", approvals+"/"+txID+"/approve", nil, "checker-1", entity.UserRoleChecker)
	if code != http.StatusOK {
		t.Fatalf("fx rate checker approve = %d, want 200", code)
	}
	fx, err := repo.GetFXRate(ctx, "ZTSTFX1")
	if err != nil || fx.ExchangeRate.String() != "25400" {
		t.Fatalf("fx rate sau duyet khong khop: %v", err)
	}

	// ── 3. TRADING_MEMBER ────────────────────────────────────────────────────
	code, _, resp = paramsCall(t, mux, "PUT", paramsMemberPath+"990088", memberCreateBody(), "maker-1", entity.UserRoleMaker)
	if code != http.StatusCreated {
		t.Fatalf("member submit = %d, want 201", code)
	}
	tx, _ = resp["data"].(map[string]any)
	txID, _ = tx["id"].(string)

	// Self-approve 403
	code, _, _ = paramsCall(t, mux, "POST", approvals+"/"+txID+"/approve", nil, "maker-1", entity.UserRoleChecker)
	if code != http.StatusForbidden {
		t.Fatalf("member self-approve = %d, want 403", code)
	}
	// Checker approve 200
	code, _, _ = paramsCall(t, mux, "POST", approvals+"/"+txID+"/approve", nil, "checker-1", entity.UserRoleChecker)
	if code != http.StatusOK {
		t.Fatalf("member checker approve = %d, want 200", code)
	}
	tm, err := repo.GetTradingMember(ctx, "990088")
	if err != nil || tm.CompanyName != "Cty Test" {
		t.Fatalf("member sau duyet khong khop: %v", err)
	}

	// ── 4. REJECT WITH REASON ────────────────────────────────────────────────
	code, _, resp = paramsCall(t, mux, "PUT", paramsSysPath+"ZTST_REJ", map[string]any{
		"param_value": "999",
	}, "maker-1", entity.UserRoleMaker)
	if code != http.StatusCreated {
		t.Fatalf("system param reject submit = %d, want 201", code)
	}
	tx, _ = resp["data"].(map[string]any)
	txID, _ = tx["id"].(string)

	// Checker reject with reason
	code, _, resp = paramsCall(t, mux, "POST", approvals+"/"+txID+"/reject", map[string]any{
		"reason": "Sai gia tri",
	}, "checker-1", entity.UserRoleChecker)
	if code != http.StatusOK {
		t.Fatalf("checker reject = %d, want 200 (body %v)", code, resp)
	}
	txRej, _ := resp["data"].(map[string]any)
	if got := txRej["status"]; got != "REJECTED" {
		t.Fatalf("status reject = %v, want REJECTED", got)
	}
	if got := txRej["reject_reason"]; got != "Sai gia tri" {
		t.Fatalf("reject_reason = %v, want 'Sai gia tri'", got)
	}
	// Row must NOT exist in repo
	if _, err := repo.GetSystemParam(ctx, "ZTST_REJ"); err == nil {
		t.Fatalf("row bị reject không được ghi vào repo")
	}

	// ── 5. MARGIN_BASKET (09-51) ─────────────────────────────────────────────
	seedContractCommodity(t, repo, "ZTST_MB")
	seedMarginContract(t, repo, "ZTST_MBK26")
	mbBody := map[string]any{
		"basket_code": "0088", "basket_name": "Rổ ký quỹ 88",
		"description": "desc", "nature": "NORMAL", "status": "ACTIVE",
		"effective_date": "2026-01-01",
		"items": []map[string]any{{
			"contract_code": "ZTST_MBK26", "individual_margin_ratio_pct": "100", "corporate_margin_ratio_pct": "120",
		}},
	}
	code, _, resp = paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/margin-baskets/0088", mbBody, "maker-1", entity.UserRoleMaker)
	if code != http.StatusCreated {
		t.Fatalf("margin basket submit = %d, want 201", code)
	}
	tx, _ = resp["data"].(map[string]any)
	txID, _ = tx["id"].(string)
	// SoD 403
	code, _, _ = paramsCall(t, mux, "POST", approvals+"/"+txID+"/approve", nil, "maker-1", entity.UserRoleChecker)
	if code != http.StatusForbidden {
		t.Fatalf("margin basket self-approve = %d, want 403", code)
	}
	// Checker approve 200
	code, _, _ = paramsCall(t, mux, "POST", approvals+"/"+txID+"/approve", nil, "checker-1", entity.UserRoleChecker)
	if code != http.StatusOK {
		t.Fatalf("margin basket checker approve = %d, want 200", code)
	}
	mbRow, err := repo.GetMarginBasket(ctx, "0088")
	if err != nil || mbRow.BasketName != "Rổ ký quỹ 88" {
		t.Fatalf("margin basket sau duyet: %v", err)
	}

	// ── 6. LIMIT_BASKET (09-51) ──────────────────────────────────────────────
	lbBody := map[string]any{
		"basket_code": "0088", "basket_name": "Rổ hạn mức 88",
		"description": "desc", "nature": "NORMAL", "status": "ACTIVE",
		"effective_date": "2026-01-01",
		"items": []map[string]any{{
			"ref_type": "COMMODITY", "ref_code": "ZTST_MB", "individual_limit": "50", "corporate_limit": "100",
		}},
	}
	code, _, resp = paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/limit-baskets/0088", lbBody, "maker-1", entity.UserRoleMaker)
	if code != http.StatusCreated {
		t.Fatalf("limit basket submit = %d, want 201", code)
	}
	tx, _ = resp["data"].(map[string]any)
	txID, _ = tx["id"].(string)
	// SoD 403
	code, _, _ = paramsCall(t, mux, "POST", approvals+"/"+txID+"/approve", nil, "maker-1", entity.UserRoleChecker)
	if code != http.StatusForbidden {
		t.Fatalf("limit basket self-approve = %d, want 403", code)
	}
	// Checker approve 200
	code, _, _ = paramsCall(t, mux, "POST", approvals+"/"+txID+"/approve", nil, "checker-1", entity.UserRoleChecker)
	if code != http.StatusOK {
		t.Fatalf("limit basket checker approve = %d, want 200", code)
	}
	lbRow, err := repo.GetLimitBasket(ctx, "0088")
	if err != nil || lbRow.BasketName != "Rổ hạn mức 88" {
		t.Fatalf("limit basket sau duyet: %v", err)
	}

	// ── 7. FEE_SCHEDULE (09-51) ──────────────────────────────────────────────
	feeBody := feeValidBody()
	feeBody["fee_code"] = "0088"
	feeBody["fee_name"] = "Biểu phí 88"
	feeBody["scope"] = "ALL"
	delete(feeBody, "details")
	code, _, resp = paramsCall(t, mux, "PUT", "/api/v1/backoffice/params/fees/0088", feeBody, "maker-1", entity.UserRoleMaker)
	if code != http.StatusCreated {
		t.Fatalf("fee schedule submit = %d, want 201 (body %v)", code, resp)
	}
	tx, _ = resp["data"].(map[string]any)
	txID, _ = tx["id"].(string)
	// SoD 403
	code, _, _ = paramsCall(t, mux, "POST", approvals+"/"+txID+"/approve", nil, "maker-1", entity.UserRoleChecker)
	if code != http.StatusForbidden {
		t.Fatalf("fee schedule self-approve = %d, want 403", code)
	}
	// Checker approve 200
	code, _, _ = paramsCall(t, mux, "POST", approvals+"/"+txID+"/approve", nil, "checker-1", entity.UserRoleChecker)
	if code != http.StatusOK {
		t.Fatalf("fee schedule checker approve = %d, want 200", code)
	}
	fsRow, err := repo.GetFeeSchedule(ctx, "0088")
	if err != nil || fsRow.FeeName != "Biểu phí 88" {
		t.Fatalf("fee schedule sau duyet: %v", err)
	}
}

// AC-8 (18_01): allowlist sàn nhận 4 mã MXV mới (ACM/OSE/ICEEU/ICEUS) và vẫn
// từ chối mã ngoài danh sách. FE `COMMODITY_EXCHANGES` phải khớp danh sách này.
// 09-52: PUT chỉ tạo GD PENDING - CHECKER duyệt xong row mới vào bảng chính.
func TestCommodity_ExchangeAllowlist(t *testing.T) {
	cases := []struct{ code, exchange string }{
		{"ZTSTEXA1", "ACM"},
		{"ZTSTEXA2", "OSE"},
		{"ZTSTEXA3", "ICEEU"},
		{"ZTSTEXA4", "ICEUS"},
		{"ZTSTEXA5", "CBOT"},
		{"ZTSTEXA6", "ICE EU"},
	}
	for _, c := range cases {
		t.Run("nhận "+c.exchange, func(t *testing.T) {
			mux, repo := newParamsTestMuxWithRepo()
			seedUSDfxRate(t, repo)
			body := commodityValidBody()
			body["exchange"] = c.exchange
			got, _, resp := paramsCall(t, mux, "PUT",
				"/api/v1/backoffice/params/commodities/"+c.code, body, "maker-1", entity.UserRoleMaker)
			if got != http.StatusCreated {
				t.Fatalf("sàn %q: status = %d, want 201 (body %v)", c.exchange, got, resp)
			}
			if aprCode, aprResp := paramsApprove(t, mux, paramsTxID(t, resp)); aprCode != http.StatusOK {
				t.Fatalf("sàn %q: duyệt: status = %d (body %v)", c.exchange, aprCode, aprResp)
			}
			row, err := repo.GetCommodity(t.Context(), c.code)
			if err != nil {
				t.Fatalf("sàn %q: đọc lại: %v", c.exchange, err)
			}
			if row.Exchange != c.exchange {
				t.Fatalf("exchange = %q, want %q", row.Exchange, c.exchange)
			}
		})
	}

	t.Run("từ chối mã rác", func(t *testing.T) {
		mux, repo := newParamsTestMuxWithRepo()
		seedUSDfxRate(t, repo)
		body := commodityValidBody()
		body["exchange"] = "NASDAQ"
		got, _, resp := paramsCall(t, mux, "PUT",
			"/api/v1/backoffice/params/commodities/ZTSTEXBAD", body, "maker-1", entity.UserRoleChecker)
		if got != http.StatusBadRequest {
			t.Fatalf("sàn rác: status = %d, want 400 (body %v)", got, resp)
		}
		if ec, ok := resp["error"].(map[string]any); ok {
			if code, _ := ec["code"].(string); code != ErrCodeParamsValidation {
				t.Fatalf("error code = %q, want %q", code, ErrCodeParamsValidation)
			}
		}
	})
}
