package permission

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strings"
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
	Username    string `json:"username"`
	FullName    string `json:"full_name"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	Role        string `json:"role"`
	Status      string `json:"status"`
	StaffCode   string `json:"staff_code"`
	AccountCode string `json:"account_code"`
	Department  string `json:"department"`
	CCCD        string `json:"cccd"`
	CreatorID   string `json:"creator_id"`
}

// UpdateUserRequest cập nhật hồ sơ user. ActorID là người thực hiện — dùng cho
// guard chống tự khóa/tự xóa chính mình.
type UpdateUserRequest struct {
	ID          string `json:"id"`
	FullName    string `json:"full_name"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	Role        string `json:"role"`
	Status      string `json:"status"`
	StaffCode   string `json:"staff_code"`
	AccountCode string `json:"account_code"`
	Department  string `json:"department"`
	CCCD        string `json:"cccd"`
	ActorID     string `json:"actor_id"`
}

// validateUserFields kiểm tra role/status/email theo enum của entity.
func validateUserFields(role, status, email string) error {
	switch role {
	case entity.UserRoleAdmin, entity.UserRoleRiskManager, entity.UserRoleChecker, entity.UserRoleMaker:
	default:
		return fmt.Errorf("invalid role %q: must be ADMIN/RISK_MANAGER/CHECKER/MAKER", role)
	}
	switch status {
	case entity.StatusActive, entity.StatusInactive, entity.StatusLocked:
	default:
		return fmt.Errorf("invalid status %q: must be ACTIVE/INACTIVE/LOCKED", status)
	}
	if !strings.Contains(email, "@") {
		return fmt.Errorf("invalid email %q: must contain @", email)
	}
	return nil
}

type PermissionService struct {
	repo           persistence.PermissionRepository
	rbacGuard      *security.RBACGuard
	passwordHasher PasswordHasher
}

func NewPermissionService(repo persistence.PermissionRepository, rbacGuard *security.RBACGuard, opts ...PermissionServiceOption) *PermissionService {
	svc := &PermissionService{
		repo:           repo,
		rbacGuard:      rbacGuard,
		passwordHasher: NewBcryptPasswordHasher(0),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(svc)
		}
	}
	return svc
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

// UpdateFunctionalGroup đổi tên/mô tả nhóm. Giữ nguyên code/maker/status —
// đổi code là đổi định danh mà cây phân quyền và mapping đang bám vào.
func (s *PermissionService) UpdateFunctionalGroup(ctx context.Context, id string, groupName string, description string) (*entity.FunctionalGroup, error) {
	if id == "" {
		return nil, fmt.Errorf("invalid request: id is required")
	}
	g, err := s.repo.GetFunctionalGroupByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(groupName) != "" {
		g.GroupName = strings.TrimSpace(groupName)
	}
	g.Description = description
	g.UpdatedAt = time.Now().UTC()
	if err := s.repo.UpdateFunctionalGroup(ctx, g); err != nil {
		return nil, err
	}
	return g, nil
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

// UpdateCarebyGroup sửa tên/mô tả nhóm careby. 09-21 thêm để route PUT có
// service thật đứng sau; repo đã có UpdateCarebyGroup từ trước nên đây chỉ là
// passthrough, không thêm quy tắc nghiệp vụ mới.
func (s *PermissionService) UpdateCarebyGroup(ctx context.Context, id, groupName, description string) (*entity.CarebyGroup, error) {
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("invalid request: careby group id is required")
	}
	if strings.TrimSpace(groupName) == "" {
		return nil, fmt.Errorf("invalid request: group_name is required")
	}
	group, err := s.repo.GetCarebyGroupByID(ctx, id)
	if err != nil {
		return nil, err
	}
	group.GroupName = strings.TrimSpace(groupName)
	group.Description = description
	group.UpdatedAt = time.Now().UTC()
	if err := s.repo.UpdateCarebyGroup(ctx, group); err != nil {
		return nil, err
	}
	return group, nil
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
	status := req.Status
	if status == "" {
		status = entity.StatusActive
	}
	if err := validateUserFields(role, status, req.Email); err != nil {
		return nil, err
	}

	// Request hiện không mang mật khẩu người dùng đặt. Sinh mật khẩu ngẫu nhiên
	// rồi băm thật để cột NOT NULL không bao giờ nhận chuỗi giả. Không trả
	// plaintext về bất kỳ response nào.
	randomPassword := make([]byte, 24)
	if _, err := rand.Read(randomPassword); err != nil {
		return nil, fmt.Errorf("cannot generate initial password: %w", err)
	}
	passwordHash, err := s.passwordHasher.HashPassword(ctx, base64.RawURLEncoding.EncodeToString(randomPassword))
	if err != nil {
		return nil, fmt.Errorf("cannot hash initial password: %w", err)
	}

	user := &entity.BackofficeUser{
		ID:           fmt.Sprintf("usr_%d", time.Now().UnixNano()),
		Username:     req.Username,
		FullName:     req.FullName,
		Email:        req.Email,
		Phone:        req.Phone,
		Role:         role,
		Status:       status,
		PasswordHash: passwordHash,
		StaffCode:    req.StaffCode,
		AccountCode:  req.AccountCode,
		Department:   req.Department,
		CCCD:         req.CCCD,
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

// UpdateUser cập nhật hồ sơ user. Guard: không tự khóa/deactivate chính mình.
func (s *PermissionService) UpdateUser(ctx context.Context, req UpdateUserRequest) (*entity.BackofficeUser, error) {
	if req.ID == "" {
		return nil, fmt.Errorf("invalid request: id is required")
	}
	u, err := s.repo.GetUserByID(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	if req.FullName != "" {
		u.FullName = req.FullName
	}
	if req.Email != "" {
		u.Email = req.Email
	}
	if req.Phone != "" {
		u.Phone = req.Phone
	}
	if req.Role != "" {
		u.Role = req.Role
	}
	if req.Status != "" {
		if req.ActorID != "" && req.ActorID == req.ID && req.Status != entity.StatusActive {
			return nil, fmt.Errorf("cannot deactivate/lock own account")
		}
		u.Status = req.Status
	}
	if err := validateUserFields(u.Role, u.Status, u.Email); err != nil {
		return nil, err
	}
	u.StaffCode = req.StaffCode
	u.AccountCode = req.AccountCode
	u.Department = req.Department
	u.CCCD = req.CCCD
	u.UpdatedAt = time.Now().UTC()
	if err := s.repo.UpdateUser(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

// DeleteUser xóa user. Guard: không tự xóa chính mình; không xóa ADMIN
// ACTIVE cuối cùng của hệ.
func (s *PermissionService) DeleteUser(ctx context.Context, id string, actorID string) error {
	if id == "" {
		return fmt.Errorf("invalid request: id is required")
	}
	if actorID != "" && actorID == id {
		return fmt.Errorf("cannot delete own account")
	}
	target, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		return err
	}
	if target.Role == entity.UserRoleAdmin && target.Status == entity.StatusActive {
		users, err := s.repo.ListUsers(ctx)
		if err != nil {
			return err
		}
		activeAdmins := 0
		for _, u := range users {
			if u.Role == entity.UserRoleAdmin && u.Status == entity.StatusActive {
				activeAdmins++
			}
		}
		if activeAdmins <= 1 {
			return fmt.Errorf("cannot delete the last active ADMIN")
		}
	}
	return s.repo.DeleteUser(ctx, id)
}

// AssignUserGroups gán tập nhóm chức năng cho user (thay thế toàn bộ).
// Validate: mọi group phải tồn tại và ACTIVE; idempotent qua repo reset.
func (s *PermissionService) AssignUserGroups(ctx context.Context, userID string, groupIDs []string, assignedBy string) error {
	if userID == "" {
		return fmt.Errorf("invalid request: userID is required")
	}
	if _, err := s.repo.GetUserByID(ctx, userID); err != nil {
		return err
	}
	for _, gid := range groupIDs {
		g, err := s.repo.GetFunctionalGroupByID(ctx, gid)
		if err != nil {
			return fmt.Errorf("functional group %s: %w", gid, err)
		}
		if g.Status != entity.StatusActive {
			return fmt.Errorf("functional group %s is not ACTIVE (status=%s)", gid, g.Status)
		}
	}
	return s.repo.AssignFunctionalGroupsToUser(ctx, userID, groupIDs, assignedBy)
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
