package postgres

// 09-21: chứng minh 21 method chuyển từ RAM sang Postgres giữ nguyên hành vi.
//
// Cách kiểm: chạy ĐÚNG một kịch bản trên cả hai backend rồi so kết quả quan
// sát được. Không so chữ ký hàm hay câu SQL — chỉ so thứ service/handler nhìn
// thấy. Mốc thời gian bị loại có chủ đích: RAM giữ nguyên time.Time người gọi
// truyền vào còn Postgres cắt còn micro giây, khác nhau ở đây không phải hành
// vi nghiệp vụ.

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/persistence"
)

// perm0921Obs là những gì kịch bản nhìn thấy, đã chuẩn hoá để so sánh được.
type perm0921Obs struct {
	groupAfterApprove  string
	groupVersion       int64
	permsAfterReplace  []string
	overrideRows       []string
	effective          []string
	matrixUser         []string
	matrixGroup        []string
	matrixTargetUser   string
	matrixTargetGroup  string
	userCareby         []string
	carebyUsers        []string
	carebyAfterUpdate  string
	carebyCodes        []string
	errDuplicateCode   string
	errGroupNotFound   string
	errCarebyNotFound  string
	errMatrixNoTarget  string
	errOverrideNoUser  string
	errEffectiveNoUser string
}

func runPerm0921Scenario(t *testing.T, repo persistence.PermissionRepository) perm0921Obs {
	t.Helper()
	ctx := context.Background()
	obs := perm0921Obs{}

	seedPerm0921Users(t, repo)

	// ── Vòng đời nhóm chức năng ────────────────────────────────────────────
	g1 := newPerm0921Group("fg1", "FG_ONE", entity.StatusPending)
	g2 := newPerm0921Group("fg2", "FG_TWO", entity.StatusPending)
	if err := repo.CreateFunctionalGroup(ctx, g1); err != nil {
		t.Fatalf("CreateFunctionalGroup fg1: %v", err)
	}
	if err := repo.CreateFunctionalGroup(ctx, g2); err != nil {
		t.Fatalf("CreateFunctionalGroup fg2: %v", err)
	}

	if err := repo.ApproveFunctionalGroup(ctx, "fg1", "checker-1"); err != nil {
		t.Fatalf("ApproveFunctionalGroup: %v", err)
	}
	approved, err := repo.GetFunctionalGroupByID(ctx, "fg1")
	if err != nil {
		t.Fatalf("GetFunctionalGroupByID fg1: %v", err)
	}
	obs.groupAfterApprove = approved.Status
	obs.groupVersion = approved.VersionID

	// ── Quyền theo nhóm: lần gọi thứ hai phải THAY THẾ, không cộng dồn ──────
	first := []entity.FunctionalPermission{
		{GroupID: "fg1", FunctionCode: entity.FuncCustomerMgmt, Action: entity.PermActionView, Allowed: true},
		{GroupID: "fg1", FunctionCode: entity.FuncCashMgmt, Action: entity.PermActionView, Allowed: true},
		{GroupID: "fg1", FunctionCode: entity.FuncOrderMgmt, Action: entity.PermActionCreate, Allowed: true},
	}
	if err := repo.SetGroupPermissions(ctx, "fg1", first); err != nil {
		t.Fatalf("SetGroupPermissions (lần 1): %v", err)
	}
	second := []entity.FunctionalPermission{
		{GroupID: "fg1", FunctionCode: entity.FuncCustomerMgmt, Action: entity.PermActionView, Allowed: true},
		{GroupID: "fg1", FunctionCode: entity.FuncOrderMgmt, Action: entity.PermActionCreate, Allowed: true},
	}
	if err := repo.SetGroupPermissions(ctx, "fg1", second); err != nil {
		t.Fatalf("SetGroupPermissions (lần 2): %v", err)
	}
	got, err := repo.GetGroupPermissions(ctx, "fg1")
	if err != nil {
		t.Fatalf("GetGroupPermissions: %v", err)
	}
	for _, p := range got {
		obs.permsAfterReplace = append(obs.permsAfterReplace,
			fmt.Sprintf("%s/%s=%t", p.FunctionCode, p.Action, p.Allowed))
	}
	sort.Strings(obs.permsAfterReplace)

	// ── Gán nhóm cho user ───────────────────────────────────────────────────
	if err := repo.AssignFunctionalGroupsToUser(ctx, "u1", []string{"fg1"}, "op-1"); err != nil {
		t.Fatalf("AssignFunctionalGroupsToUser u1: %v", err)
	}
	if err := repo.AssignFunctionalGroupsToUser(ctx, "u2", []string{"fg1", "fg2"}, "op-1"); err != nil {
		t.Fatalf("AssignFunctionalGroupsToUser u2: %v", err)
	}

	// ── Override cá nhân: u1 cấm CREATE ở ORDER_MGMT ────────────────────────
	overrides := []entity.UserPermissionOverride{
		{UserID: "u1", FunctionCode: entity.FuncOrderMgmt, Action: entity.PermActionCreate, Allowed: false, AssignedBy: "op-1"},
	}
	if err := repo.SetUserPermissionOverrides(ctx, "u1", overrides); err != nil {
		t.Fatalf("SetUserPermissionOverrides: %v", err)
	}
	gotOverrides, err := repo.GetUserPermissionOverrides(ctx, "u1")
	if err != nil {
		t.Fatalf("GetUserPermissionOverrides: %v", err)
	}
	for _, o := range gotOverrides {
		obs.overrideRows = append(obs.overrideRows,
			fmt.Sprintf("%s/%s=%t by=%s", o.FunctionCode, o.Action, o.Allowed, o.AssignedBy))
	}
	sort.Strings(obs.overrideRows)

	// ── Quyền hiệu lực + ma trận ───────────────────────────────────────────
	eff, err := repo.GetEffectivePermissions(ctx, "u1")
	if err != nil {
		t.Fatalf("GetEffectivePermissions u1: %v", err)
	}
	obs.effective = flattenEffective(eff)

	userMatrix, err := repo.GetPermissionMatrix(ctx, "", "u1")
	if err != nil {
		t.Fatalf("GetPermissionMatrix USER: %v", err)
	}
	obs.matrixTargetUser = userMatrix.TargetType + "/" + userMatrix.TargetID
	obs.matrixUser = flattenMatrix(userMatrix)

	groupMatrix, err := repo.GetPermissionMatrix(ctx, "fg1", "")
	if err != nil {
		t.Fatalf("GetPermissionMatrix GROUP: %v", err)
	}
	obs.matrixTargetGroup = groupMatrix.TargetType + "/" + groupMatrix.TargetID
	obs.matrixGroup = flattenMatrix(groupMatrix)

	// ── Nhóm careby và mapping user-careby ─────────────────────────────────
	c1 := &entity.CarebyGroup{ID: "cg1", GroupCode: "CG_ONE", GroupName: "Careby một", Status: entity.StatusActive, MakerID: "maker-1"}
	c2 := &entity.CarebyGroup{ID: "cg2", GroupCode: "CG_TWO", GroupName: "Careby hai", Status: entity.StatusActive, MakerID: "maker-1"}
	if err := repo.CreateCarebyGroup(ctx, c1); err != nil {
		t.Fatalf("CreateCarebyGroup cg1: %v", err)
	}
	if err := repo.CreateCarebyGroup(ctx, c2); err != nil {
		t.Fatalf("CreateCarebyGroup cg2: %v", err)
	}

	if err := repo.AssignUsersToCarebyGroup(ctx, "cg1", []string{"u1", "u2"}, "op-1"); err != nil {
		t.Fatalf("AssignUsersToCarebyGroup: %v", err)
	}
	if err := repo.AssignCarebyGroupsToUser(ctx, "u3", []string{"cg1", "cg2"}, "op-1"); err != nil {
		t.Fatalf("AssignCarebyGroupsToUser: %v", err)
	}

	userGroups, err := repo.GetUserCarebyGroups(ctx, "u1")
	if err != nil {
		t.Fatalf("GetUserCarebyGroups u1: %v", err)
	}
	for _, g := range userGroups {
		obs.userCareby = append(obs.userCareby, g.GroupCode)
	}
	sort.Strings(obs.userCareby)

	memberIDs, err := repo.GetCarebyGroupUserIDs(ctx, "cg1")
	if err != nil {
		t.Fatalf("GetCarebyGroupUserIDs: %v", err)
	}
	sort.Strings(memberIDs)
	obs.carebyUsers = memberIDs

	c2.GroupName = "Careby hai đổi tên"
	if err := repo.UpdateCarebyGroup(ctx, c2); err != nil {
		t.Fatalf("UpdateCarebyGroup: %v", err)
	}
	renamed, err := repo.GetCarebyGroupByCode(ctx, "CG_TWO")
	if err != nil {
		t.Fatalf("GetCarebyGroupByCode: %v", err)
	}
	obs.carebyAfterUpdate = renamed.GroupName

	list, err := repo.ListCarebyGroups(ctx)
	if err != nil {
		t.Fatalf("ListCarebyGroups: %v", err)
	}
	for _, g := range list {
		obs.carebyCodes = append(obs.carebyCodes, g.GroupCode)
	}
	sort.Strings(obs.carebyCodes)

	// ── Lỗi: chỉ so được "có lỗi", không so câu chữ ────────────────────────
	dup := newPerm0921Group("fg3", "FG_ONE", entity.StatusPending)
	obs.errDuplicateCode = errText(repo.CreateFunctionalGroup(ctx, dup))
	_, err = repo.GetFunctionalGroupByID(ctx, "khong-ton-tai")
	obs.errGroupNotFound = errText(err)
	_, err = repo.GetCarebyGroupByCode(ctx, "CG_KHONG_CO")
	obs.errCarebyNotFound = errText(err)
	_, err = repo.GetPermissionMatrix(ctx, "", "")
	obs.errMatrixNoTarget = errText(err)
	obs.errOverrideNoUser = errText(repo.SetUserPermissionOverrides(ctx, "khong-ton-tai", nil))
	_, err = repo.GetEffectivePermissions(ctx, "khong-ton-tai")
	obs.errEffectiveNoUser = errText(err)

	return obs
}

func newPerm0921Group(id, code, status string) *entity.FunctionalGroup {
	now := time.Now().UTC()
	return &entity.FunctionalGroup{
		ID: id, GroupCode: code, GroupName: "Nhóm " + code, Description: "09-21",
		Status: status, MakerID: "maker-1", CreatedAt: now, UpdatedAt: now, VersionID: 1,
	}
}

func seedPerm0921Users(t *testing.T, repo persistence.PermissionRepository) {
	t.Helper()
	ctx := context.Background()
	for _, u := range []*entity.BackofficeUser{
		{ID: "u1", Username: "ramtest_u1", FullName: "U1", Email: "u1@example.com", Role: entity.UserRoleMaker, Status: entity.StatusActive, PasswordHash: "$2a$10$abcdefghijklmnopqrstuv"},
		{ID: "u2", Username: "ramtest_u2", FullName: "U2", Email: "u2@example.com", Role: entity.UserRoleChecker, Status: entity.StatusActive, PasswordHash: "$2a$10$abcdefghijklmnopqrstuv"},
		{ID: "u3", Username: "ramtest_u3", FullName: "U3", Email: "u3@example.com", Role: entity.UserRoleAdmin, Status: entity.StatusActive, PasswordHash: "$2a$10$abcdefghijklmnopqrstuv"},
	} {
		if err := repo.CreateUser(ctx, u); err != nil {
			t.Fatalf("CreateUser %s: %v", u.ID, err)
		}
	}
}

// flattenEffective rút map hai tầng thành danh sách đã sắp xếp để so ổn định.
func flattenEffective(eff map[string]map[string]entity.EffectivePermission) []string {
	out := make([]string, 0)
	for fn, actions := range eff {
		for act, cell := range actions {
			out = append(out, fmt.Sprintf("%s/%s=%t src=%s group=%s",
				fn, act, cell.Allowed, cell.Source, cell.GroupID))
		}
	}
	sort.Strings(out)
	return out
}

// flattenMatrix rút toàn bộ lưới 7×7 thành danh sách đã sắp xếp.
func flattenMatrix(m *entity.PermissionMatrix) []string {
	out := make([]string, 0)
	for fn, row := range m.Rows {
		for act, cell := range row.Actions {
			out = append(out, fmt.Sprintf("%s/%s=%t src=%s group=%s",
				fn, act, cell.Allowed, cell.Source, cell.GroupID))
		}
	}
	sort.Strings(out)
	return out
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return "error"
}

// assertSame09_21 so từng trường quan sát; lỗi chỉ so "có/không", không so chữ.
func assertSame09_21(t *testing.T, field string, ram, pg string) {
	t.Helper()
	if ram != pg {
		t.Errorf("%s: RAM=%q Postgres=%q", field, ram, pg)
	}
}

func assertSameSlice09_21(t *testing.T, field string, ram, pg []string) {
	t.Helper()
	if strings.Join(ram, "|") != strings.Join(pg, "|") {
		t.Errorf("%s:\n  RAM      = %v\n  Postgres = %v", field, ram, pg)
	}
}

func TestPgPermissionRepositoryMatchesRAMOn09_21Methods(t *testing.T) {
	pool := requirePostgres(t)
	ram := runPerm0921Scenario(t, persistence.NewInMemPermissionRepository())
	pg := runPerm0921Scenario(t, NewPgPermissionRepository(pool))

	assertSame09_21(t, "groupAfterApprove", ram.groupAfterApprove, pg.groupAfterApprove)
	if ram.groupVersion != pg.groupVersion {
		t.Errorf("groupVersion: RAM=%d Postgres=%d", ram.groupVersion, pg.groupVersion)
	}
	assertSameSlice09_21(t, "permsAfterReplace (phải thay thế, không cộng dồn)", ram.permsAfterReplace, pg.permsAfterReplace)
	assertSameSlice09_21(t, "overrideRows", ram.overrideRows, pg.overrideRows)
	assertSameSlice09_21(t, "effective", ram.effective, pg.effective)
	assertSame09_21(t, "matrixTargetUser", ram.matrixTargetUser, pg.matrixTargetUser)
	assertSameSlice09_21(t, "matrixUser", ram.matrixUser, pg.matrixUser)
	assertSame09_21(t, "matrixTargetGroup", ram.matrixTargetGroup, pg.matrixTargetGroup)
	assertSameSlice09_21(t, "matrixGroup", ram.matrixGroup, pg.matrixGroup)
	assertSameSlice09_21(t, "userCareby", ram.userCareby, pg.userCareby)
	assertSameSlice09_21(t, "carebyUsers", ram.carebyUsers, pg.carebyUsers)
	assertSame09_21(t, "carebyAfterUpdate", ram.carebyAfterUpdate, pg.carebyAfterUpdate)
	assertSameSlice09_21(t, "carebyCodes", ram.carebyCodes, pg.carebyCodes)

	// Lỗi: cả hai phải cùng có hoặc cùng không.
	for _, c := range []struct {
		field   string
		ram, pg string
	}{
		{"errDuplicateCode", ram.errDuplicateCode, pg.errDuplicateCode},
		{"errGroupNotFound", ram.errGroupNotFound, pg.errGroupNotFound},
		{"errCarebyNotFound", ram.errCarebyNotFound, pg.errCarebyNotFound},
		{"errMatrixNoTarget", ram.errMatrixNoTarget, pg.errMatrixNoTarget},
		{"errOverrideNoUser", ram.errOverrideNoUser, pg.errOverrideNoUser},
		{"errEffectiveNoUser", ram.errEffectiveNoUser, pg.errEffectiveNoUser},
	} {
		assertSame09_21(t, c.field, c.ram, c.pg)
	}

	// Chốt rõ hành vi thay thế: sau hai lần SetGroupPermissions còn đúng 2 quyền.
	if len(pg.permsAfterReplace) != 2 {
		t.Errorf("SetGroupPermissions phải thay thế còn 2 quyền, nhận %d: %v",
			len(pg.permsAfterReplace), pg.permsAfterReplace)
	}
}

// TestPgPermissionRepositoryRejectsMissingCarebyAssignment khẳng định chủ ý
// lệch với RAM: RAM bỏ qua âm thầm user/nhóm không tồn tại, Postgres báo lỗi
// tường minh để không gán được nửa vời. Đây là quyết định của plan 09-21, nên
// test riêng thay vì trong phép so sánh tương đương.
func TestPgPermissionRepositoryRejectsMissingCarebyAssignment(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	repo := NewPgPermissionRepository(pool)

	if err := repo.CreateCarebyGroup(ctx, &entity.CarebyGroup{
		ID: "cg_reject", GroupCode: "CG_REJECT", GroupName: "Careby reject",
		Status: entity.StatusActive, MakerID: "maker-1",
	}); err != nil {
		t.Fatalf("CreateCarebyGroup: %v", err)
	}

	err := repo.AssignUsersToCarebyGroup(ctx, "cg_reject", []string{"khong-ton-tai"}, "op-1")
	if err == nil {
		t.Fatal("AssignUsersToCarebyGroup với user không tồn tại phải báo lỗi")
	}
	if users, err := repo.GetCarebyGroupUserIDs(ctx, "cg_reject"); err != nil {
		t.Fatalf("GetCarebyGroupUserIDs: %v", err)
	} else if len(users) != 0 {
		t.Fatalf("user không tồn tại không được gán, nhận %v", users)
	}

	err = repo.AssignCarebyGroupsToUser(ctx, "u1", []string{"cg_khong_co"}, "op-1")
	if err == nil {
		t.Fatal("AssignCarebyGroupsToUser với nhóm không tồn tại phải báo lỗi")
	}
}
