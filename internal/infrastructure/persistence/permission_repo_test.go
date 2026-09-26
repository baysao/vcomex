package persistence

import (
	"context"
	"testing"

	"fcom-trading-platform/internal/domain/entity"
)

func TestPermissionRepository_FunctionalGroup_CRUD(t *testing.T) {
	repo := NewInMemPermissionRepository()
	ctx := context.Background()

	group := &entity.FunctionalGroup{
		ID:          "fg_001",
		GroupCode:   "GRP_TRADING_OPS",
		GroupName:   "Nhóm Vận Hành Giao Dịch",
		Description: "Nhóm có quyền xem và đặt lệnh",
		Status:      entity.StatusPending,
		MakerID:     "maker_01",
	}

	// 1. Create
	err := repo.CreateFunctionalGroup(ctx, group)
	if err != nil {
		t.Fatalf("CreateFunctionalGroup failed: %v", err)
	}

	// 2. Get by ID
	fetched, err := repo.GetFunctionalGroupByID(ctx, "fg_001")
	if err != nil || fetched.GroupName != group.GroupName {
		t.Fatalf("GetFunctionalGroupByID failed: %v", err)
	}

	// 3. Approve Maker-Checker
	err = repo.ApproveFunctionalGroup(ctx, "fg_001", "checker_01")
	if err != nil {
		t.Fatalf("ApproveFunctionalGroup failed: %v", err)
	}

	fetched, _ = repo.GetFunctionalGroupByID(ctx, "fg_001")
	if fetched.Status != entity.StatusActive || *fetched.CheckerID != "checker_01" {
		t.Fatalf("Expected Active group with checker_01, got status=%s", fetched.Status)
	}
}

func TestPermissionRepository_EffectivePermissions(t *testing.T) {
	repo := NewInMemPermissionRepository()
	ctx := context.Background()

	// Create User
	user := &entity.BackofficeUser{
		ID:       "usr_001",
		Username: "trader_john",
		FullName: "John Doe",
		Email:    "john@fcom.vn",
		Role:     entity.UserRoleMaker,
		Status:   entity.StatusActive,
	}
	_ = repo.CreateUser(ctx, user)

	// Create Group & Approve
	fg := &entity.FunctionalGroup{
		ID:        "fg_order",
		GroupCode: "GRP_ORDER",
		GroupName: "Order Ops",
		Status:    entity.StatusActive,
		MakerID:   "admin",
	}
	_ = repo.CreateFunctionalGroup(ctx, fg)

	// Assign perms to group
	perms := []entity.FunctionalPermission{
		{GroupID: "fg_order", FunctionCode: entity.FuncOrderMgmt, Action: entity.PermActionView, Allowed: true},
		{GroupID: "fg_order", FunctionCode: entity.FuncOrderMgmt, Action: entity.PermActionCreate, Allowed: true},
	}
	_ = repo.SetGroupPermissions(ctx, "fg_order", perms)

	// Assign User to Group
	_ = repo.AssignFunctionalGroupsToUser(ctx, "usr_001", []string{"fg_order"}, "admin")

	// Get Effective Permissions
	eff, err := repo.GetEffectivePermissions(ctx, "usr_001")
	if err != nil {
		t.Fatalf("GetEffectivePermissions error: %v", err)
	}

	if !eff[entity.FuncOrderMgmt][entity.PermActionView].Allowed {
		t.Fatalf("Expected VIEW allowed for ORDER_MGMT")
	}

	// Add User Override (Deny CREATE for ORDER_MGMT)
	overrides := []entity.UserPermissionOverride{
		{UserID: "usr_001", FunctionCode: entity.FuncOrderMgmt, Action: entity.PermActionCreate, Allowed: false},
	}
	_ = repo.SetUserPermissionOverrides(ctx, "usr_001", overrides)

	eff, _ = repo.GetEffectivePermissions(ctx, "usr_001")
	if eff[entity.FuncOrderMgmt][entity.PermActionCreate].Allowed {
		t.Fatalf("Expected CREATE to be overridden to false for usr_001")
	}
	if eff[entity.FuncOrderMgmt][entity.PermActionCreate].Source != entity.PermSourceOverride {
		t.Fatalf("Expected source OVERRIDE")
	}
}

func TestPermissionRepository_Matrix(t *testing.T) {
	repo := NewInMemPermissionRepository()
	ctx := context.Background()

	user := &entity.BackofficeUser{
		ID:       "usr_matrix",
		Username: "matrix_user",
		Role:     entity.UserRoleMaker,
		Status:   entity.StatusActive,
	}
	_ = repo.CreateUser(ctx, user)

	matrix, err := repo.GetPermissionMatrix(ctx, "", "usr_matrix")
	if err != nil {
		t.Fatalf("GetPermissionMatrix error: %v", err)
	}

	if matrix.TargetType != "USER" || matrix.TargetID != "usr_matrix" {
		t.Fatalf("Matrix target header mismatch")
	}
	if len(matrix.Rows) == 0 {
		t.Fatalf("Matrix rows should not be empty")
	}
}
