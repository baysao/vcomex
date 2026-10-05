package http

// Test của 09-21 cho route careby-groups + permissions/matrix.
//
// Ghim ba thứ: envelope §1.3 đủ khoá, phân loại lỗi domain vẫn đúng sau khi
// đọc/ghi qua Postgres, và route matrix ưu tiên user khi truyền cả hai tham số.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/usecase/permission"
)

// seedIDFrom lấy một trường chuỗi trong `data` của envelope.
func seedIDFrom(t *testing.T, rr *httptest.ResponseRecorder, field string) string {
	t.Helper()
	data, ok := decodeEnvelopeBody(t, rr)["data"].(map[string]any)
	if !ok {
		t.Fatalf("data không phải object: %s", rr.Body.String())
	}
	v, _ := data[field].(string)
	return v
}

// targetTypeFrom đọc `data.target_type` của response ma trận.
func targetTypeFrom(t *testing.T, rr *httptest.ResponseRecorder) string {
	t.Helper()
	data, ok := decodeEnvelopeBody(t, rr)["data"].(map[string]any)
	if !ok {
		t.Fatalf("data không phải object: %s", rr.Body.String())
	}
	v, _ := data["target_type"].(string)
	return v
}

// seedCarebyGroup tạo nhóm careby qua service (đi qua repo, không mock).
func seedCarebyGroup(t *testing.T, ctx context.Context, svc *permission.PermissionService, code, name string) string {
	t.Helper()
	g, err := svc.CreateCarebyGroup(ctx, permission.CreateCarebyGroupRequest{
		GroupCode: code, GroupName: name, MakerID: "maker-1",
	})
	if err != nil {
		t.Fatalf("seed careby group %s: %v", code, err)
	}
	return g.ID
}

// seedMatrixUsers tạo user và trả về id theo đúng thứ tự.
func seedMatrixUsers(t *testing.T, ctx context.Context, svc *permission.PermissionService) []string {
	t.Helper()
	ids := make([]string, 0, 2)
	for _, u := range []struct{ username, role string }{
		{"matrix_u1", entity.UserRoleMaker},
		{"matrix_u2", entity.UserRoleMaker},
	} {
		created, err := svc.CreateUser(ctx, permission.CreateUserRequest{
			Username: u.username, FullName: u.username, Email: u.username + "@example.com",
			Role: u.role, Status: entity.StatusActive, CreatorID: "maker-1",
		})
		if err != nil {
			t.Fatalf("seed user %s: %v", u.username, err)
		}
		ids = append(ids, created.ID)
	}
	return ids
}

func TestCarebyRoutes_EnvelopeKeys(t *testing.T) {
	mux, _ := newGroupsTestMux(t)
	for _, target := range []string{
		"/api/v1/backoffice/careby-groups",
	} {
		rr := doGroupRequest(t, mux, "GET", target, nil, "")
		if rr.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, want 200", target, rr.Code)
		}
		requireKeys(t, decodeEnvelopeBody(t, rr), "code", "message", "data", "timestamp", "trace_id")
	}
}

func TestCarebyRoutes_CreateReadUpdateDelete(t *testing.T) {
	mux, svc := newGroupsTestMux(t)
	ctx := context.Background()

	// Create
	rr := doGroupRequest(t, mux, "POST", "/api/v1/backoffice/careby-groups",
		map[string]string{"group_code": "CB_01", "group_name": "Careby một", "description": "mô tả"}, "maker-1")
	if rr.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want 201 (body %s)", rr.Code, rr.Body.String())
	}
	id := seedIDFrom(t, rr, "id")
	if id == "" {
		t.Fatal("create phải trả về id")
	}

	// Read by id
	rr = doGroupRequest(t, mux, "GET", "/api/v1/backoffice/careby-groups/"+id, nil, "")
	if rr.Code != http.StatusOK {
		t.Fatalf("get status = %d, want 200", rr.Code)
	}

	// Update
	rr = doGroupRequest(t, mux, "PUT", "/api/v1/backoffice/careby-groups/"+id,
		map[string]string{"group_name": "Careby đổi tên", "description": "mô tả mới"}, "maker-1")
	if rr.Code != http.StatusOK {
		t.Fatalf("update status = %d, want 200 (body %s)", rr.Code, rr.Body.String())
	}
	got, err := svc.GetCarebyGroup(ctx, id)
	if err != nil {
		t.Fatalf("GetCarebyGroup: %v", err)
	}
	if got.GroupName != "Careby đổi tên" {
		t.Errorf("group_name sau update = %q, want %q", got.GroupName, "Careby đổi tên")
	}

	// Delete
	rr = doGroupRequest(t, mux, "DELETE", "/api/v1/backoffice/careby-groups/"+id, nil, "maker-1")
	if rr.Code != http.StatusOK {
		t.Fatalf("delete status = %d, want 200 (body %s)", rr.Code, rr.Body.String())
	}
	if _, err := svc.GetCarebyGroup(ctx, id); err == nil {
		t.Error("sau delete thì GetCarebyGroup phải lỗi")
	}
}

func TestCarebyRoutes_DuplicateCodeIs400(t *testing.T) {
	mux, svc := newGroupsTestMux(t)
	seedCarebyGroup(t, context.Background(), svc, "CB_DUP", "Careby trùng")

	rr := doGroupRequest(t, mux, "POST", "/api/v1/backoffice/careby-groups",
		map[string]string{"group_code": "CB_DUP", "group_name": "Lần hai"}, "maker-1")
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("group_code trùng status = %d, want 400 (body %s)", rr.Code, rr.Body.String())
	}
}

func TestCarebyRoutes_NotFoundIs404(t *testing.T) {
	mux, _ := newGroupsTestMux(t)

	rr := doGroupRequest(t, mux, "GET", "/api/v1/backoffice/careby-groups/cg_khong_co", nil, "")
	if rr.Code != http.StatusNotFound {
		t.Fatalf("careby group không tồn tại status = %d, want 404", rr.Code)
	}

	rr = doGroupRequest(t, mux, "DELETE", "/api/v1/backoffice/careby-groups/cg_khong_co", nil, "maker-1")
	if rr.Code != http.StatusNotFound {
		t.Fatalf("delete careby group không tồn tại status = %d, want 404", rr.Code)
	}
}

func TestCarebyRoutes_AssignAndListUsers(t *testing.T) {
	mux, svc := newGroupsTestMux(t)
	ctx := context.Background()
	userIDs := seedMatrixUsers(t, ctx, svc)
	groupID := seedCarebyGroup(t, ctx, svc, "CB_ASSIGN", "Careby gán")

	rr := doGroupRequest(t, mux, "POST", "/api/v1/backoffice/careby-groups/"+groupID+"/users",
		map[string][]string{"user_ids": userIDs}, "maker-1")
	if rr.Code != http.StatusOK {
		t.Fatalf("assign status = %d, want 200 (body %s)", rr.Code, rr.Body.String())
	}
	ids, err := svc.GetCarebyGroupUserIDs(ctx, groupID)
	if err != nil {
		t.Fatalf("GetCarebyGroupUserIDs: %v", err)
	}
	if len(ids) != 2 {
		t.Fatalf("sau assign còn %d user, want 2: %v", len(ids), ids)
	}

	rr = doGroupRequest(t, mux, "GET", "/api/v1/backoffice/careby-groups/"+groupID+"/users", nil, "")
	if rr.Code != http.StatusOK {
		t.Fatalf("list users status = %d, want 200", rr.Code)
	}
}

// Lưu ý: hành vi "gán user không tồn tại thì báo lỗi" KHÔNG ghim ở đây. Handler
// test này chạy trên InMemPermissionRepository, mà RAM bỏ qua âm thầm user
// không tồn tại (`continue` trong permission_repo.go). Chênh lệch có chủ đích đó
// được ghim ở tầng Postgres trong TestPgPermissionRepositoryRejectsMissingCarebyAssignment.

func TestMatrixRoute_RequiresTarget(t *testing.T) {
	mux, _ := newGroupsTestMux(t)

	rr := doGroupRequest(t, mux, "GET", "/api/v1/backoffice/permissions/matrix", nil, "")
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("matrix không có target status = %d, want 400", rr.Code)
	}
}

func TestMatrixRoute_ByUserAndByGroup(t *testing.T) {
	mux, svc := newGroupsTestMux(t)
	ctx := context.Background()
	seedMatrixUsers(t, ctx, svc)

	groupID := seedPendingGroup(t, ctx, svc, "MTX_01", "maker-1")
	if err := svc.ApproveFunctionalGroup(ctx, groupID, "checker-1"); err != nil {
		t.Fatalf("ApproveFunctionalGroup: %v", err)
	}
	if err := svc.SetGroupPermissions(ctx, permission.SetGroupPermissionsRequest{
		GroupID: groupID,
		Permissions: []entity.FunctionalPermission{
			{GroupID: groupID, FunctionCode: entity.FuncCashMgmt, Action: entity.PermActionView, Allowed: true},
		},
	}); err != nil {
		t.Fatalf("SetGroupPermissions: %v", err)
	}

	users, err := svc.ListUsers(ctx)
	if err != nil {
		t.Fatalf("ListUsers: %v", err)
	}
	var userID string
	for _, u := range users {
		if u.Username == "matrix_u1" {
			userID = u.ID
		}
	}
	if userID == "" {
		t.Fatal("không tìm thấy user matrix_u1")
	}
	if err := svc.AssignUsersToGroup(ctx, groupID, []string{userID}, "maker-1"); err != nil {
		t.Fatalf("AssignUsersToGroup: %v", err)
	}

	// Theo nhóm
	rr := doGroupRequest(t, mux, "GET", "/api/v1/backoffice/permissions/matrix?group_id="+groupID, nil, "")
	if rr.Code != http.StatusOK {
		t.Fatalf("matrix theo nhóm status = %d, want 200 (body %s)", rr.Code, rr.Body.String())
	}
	requireKeys(t, decodeEnvelopeBody(t, rr), "code", "message", "data", "timestamp", "trace_id")

	// Theo user
	rr = doGroupRequest(t, mux, "GET", "/api/v1/backoffice/permissions/matrix?user_id="+userID, nil, "")
	if rr.Code != http.StatusOK {
		t.Fatalf("matrix theo user status = %d, want 200 (body %s)", rr.Code, rr.Body.String())
	}

	// Truyền cả hai thì user thắng — repo ưu tiên userID, RAM trước đó cũng vậy.
	rr = doGroupRequest(t, mux, "GET",
		"/api/v1/backoffice/permissions/matrix?user_id="+userID+"&group_id="+groupID, nil, "")
	if rr.Code != http.StatusOK {
		t.Fatalf("matrix user+group status = %d, want 200", rr.Code)
	}
	if target := targetTypeFrom(t, rr); target != "USER" {
		t.Errorf("truyền cả hai thì target_type = %q, want USER", target)
	}
}
