package http

// Test của 09-15 cho groups_handler (AC-1/AC-2/AC-3).
//
// Như `envelope_test.go`: khẳng định **TÊN KHOÁ JSON** (§1.3), và ghim hành vi
// SoD (maker tự duyệt → 422) ở tầng HTTP.

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/persistence"
	"fcom-trading-platform/internal/usecase/permission"
)

func newGroupsTestMux(t *testing.T) (*http.ServeMux, *permission.PermissionService) {
	t.Helper()
	repo := persistence.NewInMemPermissionRepository()
	svc := permission.NewPermissionService(repo, nil)
	h := NewGroupsHandler(svc)
	mux := http.NewServeMux()
	h.Register(mux)
	return mux, svc
}

func doGroupRequest(t *testing.T, mux *http.ServeMux, method, target string, body any, userID string) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	req := httptest.NewRequest(method, target, &buf)
	if userID != "" {
		req.Header.Set("X-User-ID", userID)
	}
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	return rr
}

func seedPendingGroup(t *testing.T, ctx context.Context, svc *permission.PermissionService, code, maker string) string {
	t.Helper()
	g, err := svc.CreateFunctionalGroup(ctx, permission.CreateFunctionalGroupRequest{
		GroupCode: code, GroupName: code, MakerID: maker,
	})
	if err != nil {
		t.Fatalf("seed group %s: %v", code, err)
	}
	// ID sinh từ đồng hồ — ngủ 2ms tránh trùng tick (dev-only, xem 09-14).
	time.Sleep(2 * time.Millisecond)
	return g.ID
}

func TestGroupsHandler_EnvelopeKeys(t *testing.T) {
	mux, _ := newGroupsTestMux(t)
	rr := doGroupRequest(t, mux, "GET", "/api/v1/backoffice/permission-groups", nil, "")
	if rr.Code != http.StatusOK {
		t.Fatalf("list status = %d, want 200", rr.Code)
	}
	raw := decodeEnvelopeBody(t, rr)
	requireKeys(t, raw, "code", "message", "data", "timestamp", "trace_id")
}

func TestGroupsHandler_CreateValidation(t *testing.T) {
	mux, _ := newGroupsTestMux(t)

	// Thiếu group_code → 400.
	rr := doGroupRequest(t, mux, "POST", "/api/v1/backoffice/permission-groups",
		map[string]string{"group_name": "No Code"}, "maker-1")
	if rr.Code != http.StatusBadRequest {
		t.Errorf("missing code status = %d, want 400", rr.Code)
	}

	// Happy path → 201, status PENDING.
	rr = doGroupRequest(t, mux, "POST", "/api/v1/backoffice/permission-groups",
		map[string]string{"group_code": "GRP_NEW", "group_name": "New"}, "maker-1")
	if rr.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want 201; body=%s", rr.Code, rr.Body.String())
	}
	var env struct {
		Data entity.FunctionalGroup `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode create: %v", err)
	}
	if env.Data.Status != entity.StatusPending {
		t.Errorf("new group status = %s, want PENDING", env.Data.Status)
	}
}

func TestGroupsHandler_MakerCheckerSoD(t *testing.T) {
	mux, svc := newGroupsTestMux(t)
	ctx := context.Background()
	gid := seedPendingGroup(t, ctx, svc, "GRP_SOD", "maker-alice")

	// Maker tự duyệt → 422 (guard trả "checker_id..."/SoD).
	rr := doGroupRequest(t, mux, "POST",
		"/api/v1/backoffice/permission-groups/"+gid+"/approve", nil, "maker-alice")
	if rr.Code != http.StatusUnprocessableEntity {
		t.Errorf("self-approve status = %d, want 422", rr.Code)
	}

	// Checker khác duyệt → 200 + ACTIVE.
	rr = doGroupRequest(t, mux, "POST",
		"/api/v1/backoffice/permission-groups/"+gid+"/approve", nil, "checker-bob")
	if rr.Code != http.StatusOK {
		t.Fatalf("approve status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	var env struct {
		Data entity.FunctionalGroup `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode approve: %v", err)
	}
	if env.Data.Status != entity.StatusActive {
		t.Errorf("approved status = %s, want ACTIVE", env.Data.Status)
	}
}

func TestGroupsHandler_PermissionsRoundTrip(t *testing.T) {
	mux, svc := newGroupsTestMux(t)
	ctx := context.Background()
	gid := seedPendingGroup(t, ctx, svc, "GRP_PERM", "maker-1")

	// Enum sai → 400.
	rr := doGroupRequest(t, mux, "PUT",
		"/api/v1/backoffice/permission-groups/"+gid+"/permissions",
		map[string]any{"permissions": []any{map[string]any{
			"function_code": "NOPE", "action": "VIEW", "allowed": true,
		}}}, "admin-1")
	if rr.Code != http.StatusBadRequest {
		t.Errorf("bad enum status = %d, want 400", rr.Code)
	}

	// Lưu 2 ô → đọc lại khớp.
	body := map[string]any{"permissions": []any{
		map[string]any{"function_code": entity.FuncCashMgmt, "action": entity.PermActionView, "allowed": true},
		map[string]any{"function_code": entity.FuncCashMgmt, "action": entity.PermActionApprove, "allowed": true},
	}}
	rr = doGroupRequest(t, mux, "PUT",
		"/api/v1/backoffice/permission-groups/"+gid+"/permissions", body, "admin-1")
	if rr.Code != http.StatusOK {
		t.Fatalf("set status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	rr = doGroupRequest(t, mux, "GET",
		"/api/v1/backoffice/permission-groups/"+gid+"/permissions", nil, "")
	if rr.Code != http.StatusOK {
		t.Fatalf("get status = %d, want 200", rr.Code)
	}
	var env struct {
		Data []entity.FunctionalPermission `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode perms: %v", err)
	}
	if len(env.Data) != 2 {
		t.Errorf("perms count = %d, want 2", len(env.Data))
	}
}

func TestGroupsHandler_AssignIdempotent(t *testing.T) {
	mux, svc := newGroupsTestMux(t)
	ctx := context.Background()
	gid := seedPendingGroup(t, ctx, svc, "GRP_ASSIGN", "maker-1")

	u, err := svc.CreateUser(ctx, permission.CreateUserRequest{
		Username: "dual_list", FullName: "Dual", Email: "d@fcom.vn", CreatorID: "seed",
	})
	if err != nil {
		t.Fatalf("seed user: %v", err)
	}
	body := map[string]any{"user_ids": []string{u.ID}}

	for i := 0; i < 2; i++ {
		rr := doGroupRequest(t, mux, "POST",
			"/api/v1/backoffice/permission-groups/"+gid+"/users", body, "admin-1")
		if rr.Code != http.StatusOK {
			t.Fatalf("assign #%d status = %d, want 200", i, rr.Code)
		}
	}
	rr := doGroupRequest(t, mux, "GET",
		"/api/v1/backoffice/permission-groups/"+gid+"/users", nil, "")
	var env struct {
		Data []string `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode group users: %v", err)
	}
	if len(env.Data) != 1 || env.Data[0] != u.ID {
		t.Errorf("group users = %v, want [%s] (idempotent)", env.Data, u.ID)
	}
}

func TestGroupsHandler_ListMovedFromUsers(t *testing.T) {
	// Hồi quy dời ListGroups (09-14 → 09-15): cùng shape, sắp xếp theo code.
	mux, svc := newGroupsTestMux(t)
	ctx := context.Background()
	seedPendingGroup(t, ctx, svc, "GRP_Z_LAST", "maker-seed")
	seedPendingGroup(t, ctx, svc, "GRP_A_FIRST", "maker-seed")

	rr := doGroupRequest(t, mux, "GET", "/api/v1/backoffice/permission-groups", nil, "")
	if rr.Code != http.StatusOK {
		t.Fatalf("groups status = %d, want 200", rr.Code)
	}
	var env struct {
		Data []entity.FunctionalGroup `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode groups: %v", err)
	}
	if len(env.Data) != 2 || env.Data[0].GroupCode != "GRP_A_FIRST" {
		t.Errorf("groups shape/sort vỡ sau dời: %+v", env.Data)
	}
}
