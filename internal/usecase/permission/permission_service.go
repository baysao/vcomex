package permission

import (
	"context"
	"fmt"
	"time"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/persistence"
	"fcom-trading-platform/internal/infrastructure/security"
)

// DTO Requests & Responses
type CreateFunctionalGroupRequest struct {
	GroupCode   string `json:"group_code"`
	GroupName   string `json:"group_name"`
	Description string `json:"description"`
	MakerID     string `json:"maker_id"`
}

type SetGroupPermissionsRequest struct {
	GroupID     string                        `json:"group_id"`
	Permissions []entity.FunctionalPermission `json:"permissions"`
	AdminID     string                        `json:"admin_id"`
}

type CreateCarebyGroupRequest struct {
	GroupCode   string `json:"group_code"`
	GroupName   string `json:"group_name"`
	Description string `json:"description"`
	MakerID     string `json:"maker_id"`
}

type CreateUserRequest struct {
	Username  string `json:"username"`
	FullName  string `json:"full_name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	Role      string `json:"role"`
	CreatorID string `json:"creator_id"`
}

type PermissionService struct {
	repo      persistence.PermissionRepository
	rbacGuard *security.RBACGuard
}

func NewPermissionService(repo persistence.PermissionRepository, rbacGuard *security.RBACGuard) *PermissionService {
	return &PermissionService{
		repo:      repo,
		rbacGuard: rbacGuard,
	}
}

// ----------------------------------------------------
// Functional Groups (Maker-Checker)
// ----------------------------------------------------
func (s *PermissionService) CreateFunctionalGroup(ctx context.Context, req CreateFunctionalGroupRequest) (*entity.FunctionalGroup, error) {
	if req.GroupCode == "" || req.GroupName == "" || req.MakerID == "" {
		return nil, fmt.Errorf("invalid request: group_code, group_name and maker_id are required")
	}

	group := &entity.FunctionalGroup{
		ID:          fmt.Sprintf("fg_%d", time.Now().UnixNano()),
		GroupCode:   req.GroupCode,
		GroupName:   req.GroupName,
		Description: req.Description,
		Status:      entity.StatusPending,
		MakerID:     req.MakerID,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
		VersionID:   1,
	}

	if err := s.repo.CreateFunctionalGroup(ctx, group); err != nil {
		return nil, err
	}
	return group, nil
}

func (s *PermissionService) ApproveFunctionalGroup(ctx context.Context, id string, checkerID string) error {
	group, err := s.repo.GetFunctionalGroupByID(ctx, id)
	if err != nil {
		return err
	}

	// Enforcement of SoD: Maker cannot approve own functional group
	if s.rbacGuard != nil {
		if err := s.rbacGuard.EnforceSoD(checkerID, group.MakerID, fmt.Sprintf("FUNCTIONAL_GROUP_%s", id)); err != nil {
			return err
		}
	} else if checkerID == group.MakerID {
		return fmt.Errorf("SoD breach: checker_id equals maker_id")
	}

	return s.repo.ApproveFunctionalGroup(ctx, id, checkerID)
}

func (s *PermissionService) RejectFunctionalGroup(ctx context.Context, id string, checkerID string) error {
	group, err := s.repo.GetFunctionalGroupByID(ctx, id)
	if err != nil {
		return err
	}

	if s.rbacGuard != nil {
		if err := s.rbacGuard.EnforceSoD(checkerID, group.MakerID, fmt.Sprintf("FUNCTIONAL_GROUP_%s", id)); err != nil {
			return err
		}
	} else if checkerID == group.MakerID {
		return fmt.Errorf("SoD breach: checker_id equals maker_id")
	}

	return s.repo.RejectFunctionalGroup(ctx, id, checkerID)
}

func (s *PermissionService) ListFunctionalGroups(ctx context.Context) ([]*entity.FunctionalGroup, error) {
	return s.repo.ListFunctionalGroups(ctx)
}

func (s *PermissionService) GetFunctionalGroup(ctx context.Context, id string) (*entity.FunctionalGroup, error) {
	return s.repo.GetFunctionalGroupByID(ctx, id)
}

func (s *PermissionService) DeleteFunctionalGroup(ctx context.Context, id string) error {
	return s.repo.DeleteFunctionalGroup(ctx, id)
}

func (s *PermissionService) SetGroupPermissions(ctx context.Context, req SetGroupPermissionsRequest) error {
	return s.repo.SetGroupPermissions(ctx, req.GroupID, req.Permissions)
}

func (s *PermissionService) GetGroupPermissions(ctx context.Context, groupID string) ([]entity.FunctionalPermission, error) {
	return s.repo.GetGroupPermissions(ctx, groupID)
}

func (s *PermissionService) AssignUsersToGroup(ctx context.Context, groupID string, userIDs []string, adminID string) error {
	return s.repo.AssignUsersToFunctionalGroup(ctx, groupID, userIDs, adminID)
}

func (s *PermissionService) GetGroupUserIDs(ctx context.Context, groupID string) ([]string, error) {
	return s.repo.GetFunctionalGroupUserIDs(ctx, groupID)
}

// ----------------------------------------------------
// Careby Groups
// ----------------------------------------------------
func (s *PermissionService) CreateCarebyGroup(ctx context.Context, req CreateCarebyGroupRequest) (*entity.CarebyGroup, error) {
	if req.GroupCode == "" || req.GroupName == "" || req.MakerID == "" {
		return nil, fmt.Errorf("invalid request: group_code, group_name and maker_id are required")
	}

	group := &entity.CarebyGroup{
		ID:          fmt.Sprintf("cg_%d", time.Now().UnixNano()),
		GroupCode:   req.GroupCode,
		GroupName:   req.GroupName,
		Description: req.Description,
		Status:      entity.StatusActive,
		MakerID:     req.MakerID,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}

	if err := s.repo.CreateCarebyGroup(ctx, group); err != nil {
		return nil, err
	}
	return group, nil
}

func (s *PermissionService) ListCarebyGroups(ctx context.Context) ([]*entity.CarebyGroup, error) {
	return s.repo.ListCarebyGroups(ctx)
}

func (s *PermissionService) GetCarebyGroup(ctx context.Context, id string) (*entity.CarebyGroup, error) {
	return s.repo.GetCarebyGroupByID(ctx, id)
}

func (s *PermissionService) DeleteCarebyGroup(ctx context.Context, id string) error {
	return s.repo.DeleteCarebyGroup(ctx, id)
}

func (s *PermissionService) AssignUsersToCarebyGroup(ctx context.Context, groupID string, userIDs []string, adminID string) error {
	return s.repo.AssignUsersToCarebyGroup(ctx, groupID, userIDs, adminID)
}

func (s *PermissionService) GetCarebyGroupUserIDs(ctx context.Context, groupID string) ([]string, error) {
	return s.repo.GetCarebyGroupUserIDs(ctx, groupID)
}

// ----------------------------------------------------
// Users Management
// ----------------------------------------------------
func (s *PermissionService) CreateUser(ctx context.Context, req CreateUserRequest) (*entity.BackofficeUser, error) {
	if req.Username == "" || req.FullName == "" || req.Email == "" {
		return nil, fmt.Errorf("invalid request: username, full_name and email are required")
	}

	role := req.Role
	if role == "" {
		role = entity.UserRoleMaker
	}

	user := &entity.BackofficeUser{
		ID:           fmt.Sprintf("usr_%d", time.Now().UnixNano()),
		Username:     req.Username,
		FullName:     req.FullName,
		Email:        req.Email,
		Phone:        req.Phone,
		Role:         role,
		Status:       entity.StatusActive,
		PasswordHash: "hashed_default_pwd",
		CreatorID:    req.CreatorID,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}

	if err := s.repo.CreateUser(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *PermissionService) ListUsers(ctx context.Context) ([]*entity.BackofficeUser, error) {
	return s.repo.ListUsers(ctx)
}

func (s *PermissionService) GetUser(ctx context.Context, id string) (*entity.BackofficeUser, error) {
	return s.repo.GetUserByID(ctx, id)
}

func (s *PermissionService) AssignFunctionalGroupsToUser(ctx context.Context, userID string, groupIDs []string, adminID string) error {
	return s.repo.AssignFunctionalGroupsToUser(ctx, userID, groupIDs, adminID)
}

func (s *PermissionService) GetUserFunctionalGroups(ctx context.Context, userID string) ([]*entity.FunctionalGroup, error) {
	return s.repo.GetUserFunctionalGroups(ctx, userID)
}

func (s *PermissionService) AssignCarebyGroupsToUser(ctx context.Context, userID string, groupIDs []string, adminID string) error {
	return s.repo.AssignCarebyGroupsToUser(ctx, userID, groupIDs, adminID)
}

func (s *PermissionService) GetUserCarebyGroups(ctx context.Context, userID string) ([]*entity.CarebyGroup, error) {
	return s.repo.GetUserCarebyGroups(ctx, userID)
}

func (s *PermissionService) SetUserPermissionOverrides(ctx context.Context, userID string, overrides []entity.UserPermissionOverride, adminID string) error {
	return s.repo.SetUserPermissionOverrides(ctx, userID, overrides)
}

func (s *PermissionService) GetUserPermissionOverrides(ctx context.Context, userID string) ([]entity.UserPermissionOverride, error) {
	return s.repo.GetUserPermissionOverrides(ctx, userID)
}

// ----------------------------------------------------
// Effective Permissions & Permission Matrix Lookup
// ----------------------------------------------------
func (s *PermissionService) GetEffectivePermissions(ctx context.Context, userID string) (map[string]map[string]entity.EffectivePermission, error) {
	return s.repo.GetEffectivePermissions(ctx, userID)
}

func (s *PermissionService) GetPermissionMatrix(ctx context.Context, groupID string, userID string) (*entity.PermissionMatrix, error) {
	return s.repo.GetPermissionMatrix(ctx, groupID, userID)
}

// EnforceDynamicPermission kiểm tra quyền truy cập động của user trên một function_code và action
func (s *PermissionService) EnforceDynamicPermission(ctx context.Context, userID string, functionCode string, action string) (bool, error) {
	eff, err := s.repo.GetEffectivePermissions(ctx, userID)
	if err != nil {
		return false, err
	}

	if fnMap, ok := eff[functionCode]; ok {
		if cell, ok := fnMap[action]; ok {
			return cell.Allowed, nil
		}
	}
	return false, nil
}
