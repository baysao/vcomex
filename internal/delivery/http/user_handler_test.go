package http

// Test của 09-13 cho user_handler (AC-3).
//
// Như `envelope_test.go`: khẳng định **TÊN KHOÁ JSON** (§1.3), không chỉ mã
// HTTP — mã 200 với khoá sai vẫn là bug.

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/persistence"
	"fcom-trading-platform/internal/usecase/permission"
)

func newUserTestMux(t *testing.T) (*http.ServeMux, *permission.PermissionService) {
	t.Helper()
	repo := persistence.NewInMemPermissionRepository()
	svc := permission.NewPermissionService(repo, nil)
	h := NewUserHandler(svc)
	mux := http.NewServeMux()
	h.Register(mux)
	return mux, svc
}

func seedActiveGroup(t *testing.T, ctx context.Context, svc *permission.PermissionService, code, maker string) string {
	t.Helper()
	g, err := svc.CreateFunctionalGroup(ctx, permission.CreateFunctionalGroupRequest{
		GroupCode: code, GroupName: code, MakerID: maker,
	})
	if err != nil {
		t.Fatalf("seed group %s: %v", code, err)
	}
	if err := svc.ApproveFunctionalGroup(ctx, g.ID, maker+"-checker"); err != nil {
		t.Fatalf("approve group %s: %v", code, err)
	}
	return g.ID
}

func doUserRequest(t *testing.T, mux *http.ServeMux, method, target string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	req := httptest.NewRequest(method, target, &buf)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	return rr
}

func TestUserHandler_EnvelopeKeys(t *testing.T) {
	mux, _ := newUserTestMux(t)
	rr := doUserRequest(t, mux, "GET", "/api/v1/backoffice/users", nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("list status = %d, want 200", rr.Code)
	}
	raw := decodeEnvelopeBody(t, rr)
	requireKeys(t, raw, "code", "message", "data", "meta", "timestamp", "trace_id")
}

func TestUserHandler_CreateValidation(t *testing.T) {
	mux, _ := newUserTestMux(t)

	// Thiếu username → 400.
	rr := doUserRequest(t, mux, "POST", "/api/v1/backoffice/users", map[string]string{
		"full_name": "No Username", "email": "x@fcom.vn",
	})
	if rr.Code != http.StatusBadRequest {
		t.Errorf("missing username status = %d, want 400", rr.Code)
	}

	// Role sai → 400 từ service validation.
	rr = doUserRequest(t, mux, "POST", "/api/v1/backoffice/users", map[string]string{
		"username": "bad_role", "full_name": "Bad", "email": "b@fcom.vn", "role": "GOD",
	})
	if rr.Code != http.StatusBadRequest {
		t.Errorf("bad role status = %d, want 400", rr.Code)
	}

	// Happy path → 201 + đủ 4 field 09-13.
	rr = doUserRequest(t, mux, "POST", "/api/v1/backoffice/users", map[string]string{
		"username": "gdv_an", "full_name": "Nguyen Van An", "email": "an@fcom.vn",
		"role": "MAKER", "staff_code": "NV001", "account_code": "0002",
		"department": "HCM", "cccd": "45045",
	})
	if rr.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want 201; body=%s", rr.Code, rr.Body.String())
	}
	var env struct {
		Data struct {
			User entity.BackofficeUser `json:"user"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if env.Data.User.StaffCode != "NV001" || env.Data.User.AccountCode != "0002" {
		t.Errorf("4 field 09-13 không round-trip: %+v", env.Data.User)
	}
}

func TestUserHandler_GetNotFound(t *testing.T) {
	mux, _ := newUserTestMux(t)
	rr := doUserRequest(t, mux, "GET", "/api/v1/backoffice/users/no-such-id", nil)
	if rr.Code != http.StatusNotFound {
		t.Errorf("get missing status = %d, want 404", rr.Code)
	}
}

func TestUserHandler_UpdateDeleteGuards(t *testing.T) {
	mux, svc := newUserTestMux(t)
	ctx := context.Background()

	u, err := svc.CreateUser(ctx, permission.CreateUserRequest{
		Username: "self_lock", FullName: "Self", Email: "s@fcom.vn",
		Role: entity.UserRoleAdmin, CreatorID: "seed",
	})
	if err != nil {
		t.Fatalf("seed user: %v", err)
	}

	// Tự khóa chính mình → 422.
	req := httptest.NewRequest("PUT", "/api/v1/backoffice/users/"+u.ID, bytes.NewReader([]byte(`{"status":"LOCKED"}`)))
	req.Header.Set("X-User-ID", u.ID)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnprocessableEntity {
		t.Errorf("self-lock status = %d, want 422", rr.Code)
	}

	// Tự xóa chính mình → 422.
	req = httptest.NewRequest("DELETE", "/api/v1/backoffice/users/"+u.ID, nil)
	req.Header.Set("X-User-ID", u.ID)
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnprocessableEntity {
		t.Errorf("self-delete status = %d, want 422", rr.Code)
	}

	// Xóa ADMIN ACTIVE cuối cùng (actor khác) → 422.
	req = httptest.NewRequest("DELETE", "/api/v1/backoffice/users/"+u.ID, nil)
	req.Header.Set("X-User-ID", "other-admin")
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnprocessableEntity {
		t.Errorf("last-admin-delete status = %d, want 422", rr.Code)
	}
}

func TestUserHandler_AssignGroupsAndMatrix(t *testing.T) {
	mux, svc := newUserTestMux(t)
	ctx := context.Background()

	gid := seedActiveGroup(t, ctx, svc, "GRP_TRADING_OPS", "maker-seed")
	u, err := svc.CreateUser(ctx, permission.CreateUserRequest{
		Username: "assign_me", FullName: "Assign", Email: "a@fcom.vn", CreatorID: "seed",
	})
	if err != nil {
		t.Fatalf("seed user: %v", err)
	}

	// Gán nhóm ACTIVE → 200, response kèm groups.
	rr := doUserRequest(t, mux, "POST", "/api/v1/backoffice/users/"+u.ID+"/groups", map[string]any{
		"group_ids": []string{gid},
	})
	if rr.Code != http.StatusOK {
		t.Fatalf("assign status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}

	// Gán nhóm không tồn tại → 404.
	rr = doUserRequest(t, mux, "POST", "/api/v1/backoffice/users/"+u.ID+"/groups", map[string]any{
		"group_ids": []string{"no-such-group"},
	})
	if rr.Code != http.StatusNotFound {
		t.Errorf("assign missing group status = %d, want 404", rr.Code)
	}

	// Matrix → 200, có dòng theo FunctionCode.
	rr = doUserRequest(t, mux, "GET", "/api/v1/backoffice/users/"+u.ID+"/matrix", nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("matrix status = %d, want 200", rr.Code)
	}
	var menv struct {
		Data entity.PermissionMatrix `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &menv); err != nil {
		t.Fatalf("decode matrix: %v", err)
	}
	if _, ok := menv.Data.Rows[entity.FuncCustomerMgmt]; !ok {
		t.Errorf("matrix thiếu dòng %s", entity.FuncCustomerMgmt)
	}

	// Gỡ nhóm → 200; gỡ lại nhóm đã gỡ → 404.
	rr = doUserRequest(t, mux, "DELETE", "/api/v1/backoffice/users/"+u.ID+"/groups/"+gid, nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("remove status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	rr = doUserRequest(t, mux, "DELETE", "/api/v1/backoffice/users/"+u.ID+"/groups/"+gid, nil)
	if rr.Code != http.StatusNotFound {
		t.Errorf("remove-again status = %d, want 404", rr.Code)
	}
}
