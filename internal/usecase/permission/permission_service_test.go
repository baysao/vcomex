package permission

import (
	"context"
	"strings"
	"testing"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/persistence"
	"fcom-trading-platform/internal/infrastructure/security"
)

func TestPermissionService_MakerChecker_SoD(t *testing.T) {
	repo := persistence.NewInMemPermissionRepository()
	guard := security.NewRBACGuard(nil)
	svc := NewPermissionService(repo, guard)
	ctx := context.Background()

	// 1. Maker creates Functional Group
	group, err := svc.CreateFunctionalGroup(ctx, CreateFunctionalGroupRequest{
		GroupCode:   "GRP_RISK",
		GroupName:   "Nhóm Quản Trị Rủi Ro",
		Description: "Nhóm giám sát trạng thái tài khoản & vị thế",
		MakerID:     "maker_alice",
	})
	if err != nil {
		t.Fatalf("CreateFunctionalGroup error: %v", err)
	}

	if group.Status != entity.StatusPending {
		t.Fatalf("Expected status PENDING, got %s", group.Status)
	}

	// 2. Maker tries to approve own group -> Should fail due to SoD
	err = svc.ApproveFunctionalGroup(ctx, group.ID, "maker_alice")
	if err == nil {
		t.Fatalf("Expected error when maker approves own group, got nil")
	}
	if !strings.Contains(err.Error(), "checker_id") && !strings.Contains(err.Error(), "SoD") {
		t.Fatalf("Expected SoD error message, got: %v", err)
	}

	// 3. Checker approves -> Should succeed
	err = svc.ApproveFunctionalGroup(ctx, group.ID, "checker_bob")
	if err != nil {
		t.Fatalf("ApproveFunctionalGroup failed for checker_bob: %v", err)
	}

	approvedGroup, _ := svc.GetFunctionalGroup(ctx, group.ID)
	if approvedGroup.Status != entity.StatusActive {
		t.Fatalf("Expected ACTIVE status, got %s", approvedGroup.Status)
	}
}

func TestPermissionService_CarebyAndUserAssignments(t *testing.T) {
	repo := persistence.NewInMemPermissionRepository()
	svc := NewPermissionService(repo, nil)
	ctx := context.Background()

	// 1. Create User
	user, err := svc.CreateUser(ctx, CreateUserRequest{
		Username:  "careby_agent_01",
		FullName:  "Nguyen Van A",
		Email:     "nva@fcom.vn",
		Role:      entity.UserRoleMaker,
		CreatorID: "admin",
	})
	if err != nil {
		t.Fatalf("CreateUser error: %v", err)
	}

	// 2. Create Careby Group
	cg, err := svc.CreateCarebyGroup(ctx, CreateCarebyGroupRequest{
		GroupCode:   "CB_HN_VIP",
		GroupName:   "Careby Hà Nội VIP",
		Description: "Nhóm hỗ trợ khách hàng VIP khu vực Hà Nội",
		MakerID:     "admin",
	})
	if err != nil {
		t.Fatalf("CreateCarebyGroup error: %v", err)
	}

	// 3. Assign User to Careby Group
	err = svc.AssignCarebyGroupsToUser(ctx, user.ID, []string{cg.ID}, "admin")
	if err != nil {
		t.Fatalf("AssignCarebyGroupsToUser error: %v", err)
	}

	userCareby, err := svc.GetUserCarebyGroups(ctx, user.ID)
	if err != nil || len(userCareby) != 1 || userCareby[0].ID != cg.ID {
		t.Fatalf("GetUserCarebyGroups failed: expected 1 group, got %v", userCareby)
	}
}

func TestPermissionService_DynamicPermissionsAndMatrix(t *testing.T) {
	repo := persistence.NewInMemPermissionRepository()
	svc := NewPermissionService(repo, nil)
	ctx := context.Background()

	// Create Admin User
	admin, _ := svc.CreateUser(ctx, CreateUserRequest{
		Username: "admin_user",
		FullName: "System Administrator",
		Email:    "admin@fcom.vn",
		Role:     entity.UserRoleAdmin,
	})

	// Create Group & Approve
	fg, _ := svc.CreateFunctionalGroup(ctx, CreateFunctionalGroupRequest{
		GroupCode: "GRP_CASH_OPS",
		GroupName: "Cash Operations Group",
		MakerID:   "maker_1",
	})
	_ = repo.ApproveFunctionalGroup(ctx, fg.ID, "checker_1")

	// Set permissions for group
	_ = svc.SetGroupPermissions(ctx, SetGroupPermissionsRequest{
		GroupID: fg.ID,
		Permissions: []entity.FunctionalPermission{
			{GroupID: fg.ID, FunctionCode: entity.FuncCashMgmt, Action: entity.PermActionView, Allowed: true},
			{GroupID: fg.ID, FunctionCode: entity.FuncCashMgmt, Action: entity.PermActionApprove, Allowed: true},
		},
		AdminID: admin.ID,
	})

	// Assign group to admin
	_ = svc.AssignFunctionalGroupsToUser(ctx, admin.ID, []string{fg.ID}, "system")

	// Verify dynamic permission enforcement
	allowed, err := svc.EnforceDynamicPermission(ctx, admin.ID, entity.FuncCashMgmt, entity.PermActionApprove)
	if err != nil || !allowed {
		t.Fatalf("Expected dynamic permission CASH_MGMT APPROVE allowed=true, got allowed=%v, err=%v", allowed, err)
	}

	denied, _ := svc.EnforceDynamicPermission(ctx, admin.ID, entity.FuncCashMgmt, entity.PermActionDelete)
	if denied {
		t.Fatalf("Expected dynamic permission CASH_MGMT DELETE allowed=false")
	}

	// Verify Matrix
	matrix, err := svc.GetPermissionMatrix(ctx, "", admin.ID)
	if err != nil {
		t.Fatalf("GetPermissionMatrix error: %v", err)
	}

	cashRow, exists := matrix.Rows[entity.FuncCashMgmt]
	if !exists {
		t.Fatalf("CASH_MGMT row missing in matrix")
	}
	if !cashRow.Actions[entity.PermActionApprove].Allowed {
		t.Fatalf("CASH_MGMT APPROVE in matrix should be allowed")
	}
}
