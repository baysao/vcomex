package persistence

import (
	"context"

	"fcom-trading-platform/internal/domain/entity"
)

// UserAggregate là phần hợp đồng được Postgres thực thi trong 09-17. Nó bao
// phủ toàn bộ aggregate users-nhóm, không chỉ đúng 9 endpoint trang users gọi,
// để cả hai chiều gán/đọc cùng nhìn một bảng.
type UserAggregate interface {
	UserRepository
	UserGroupRepository
}

// CompositePermissionRepository gộp adapter Postgres cho aggregate users-nhóm
// với adapter in-memory cho phần còn lại. Mỗi method delegate thẳng, không có
// fallback: lỗi Postgres được trả nguyên cho service/handler.
type CompositePermissionRepository struct {
	users  UserAggregate
	legacy PermissionRepository
}

var _ PermissionRepository = (*CompositePermissionRepository)(nil)

// NewCompositePermissionRepository nhận đúng một backend users-nhóm và một
// backend đầy đủ cho phần còn lại.
func NewCompositePermissionRepository(users UserAggregate, legacy PermissionRepository) *CompositePermissionRepository {
	return &CompositePermissionRepository{users: users, legacy: legacy}
}

// --- Users: Postgres ---

func (c *CompositePermissionRepository) CreateUser(ctx context.Context, user *entity.BackofficeUser) error {
	return c.users.CreateUser(ctx, user)
}

func (c *CompositePermissionRepository) UpdateUser(ctx context.Context, user *entity.BackofficeUser) error {
	return c.users.UpdateUser(ctx, user)
}

func (c *CompositePermissionRepository) DeleteUser(ctx context.Context, id string) error {
	return c.users.DeleteUser(ctx, id)
}

func (c *CompositePermissionRepository) GetUserByID(ctx context.Context, id string) (*entity.BackofficeUser, error) {
	return c.users.GetUserByID(ctx, id)
}

func (c *CompositePermissionRepository) GetUserByUsername(ctx context.Context, username string) (*entity.BackofficeUser, error) {
	return c.users.GetUserByUsername(ctx, username)
}

func (c *CompositePermissionRepository) ListUsers(ctx context.Context) ([]*entity.BackofficeUser, error) {
	return c.users.ListUsers(ctx)
}

// --- Users-nhóm: Postgres ---

func (c *CompositePermissionRepository) AssignUsersToFunctionalGroup(ctx context.Context, groupID string, userIDs []string, assignedBy string) error {
	return c.users.AssignUsersToFunctionalGroup(ctx, groupID, userIDs, assignedBy)
}

func (c *CompositePermissionRepository) AssignFunctionalGroupsToUser(ctx context.Context, userID string, groupIDs []string, assignedBy string) error {
	return c.users.AssignFunctionalGroupsToUser(ctx, userID, groupIDs, assignedBy)
}

func (c *CompositePermissionRepository) GetUserFunctionalGroups(ctx context.Context, userID string) ([]*entity.FunctionalGroup, error) {
	return c.users.GetUserFunctionalGroups(ctx, userID)
}

func (c *CompositePermissionRepository) GetFunctionalGroupUserIDs(ctx context.Context, groupID string) ([]string, error) {
	return c.users.GetFunctionalGroupUserIDs(ctx, groupID)
}

func (c *CompositePermissionRepository) GetFunctionalGroupByID(ctx context.Context, id string) (*entity.FunctionalGroup, error) {
	return c.users.GetFunctionalGroupByID(ctx, id)
}

func (c *CompositePermissionRepository) GetFunctionalGroupByCode(ctx context.Context, code string) (*entity.FunctionalGroup, error) {
	return c.users.GetFunctionalGroupByCode(ctx, code)
}

func (c *CompositePermissionRepository) ListFunctionalGroups(ctx context.Context) ([]*entity.FunctionalGroup, error) {
	return c.users.ListFunctionalGroups(ctx)
}

// --- Phần còn lại: in-memory ---

func (c *CompositePermissionRepository) CreateFunctionalGroup(ctx context.Context, group *entity.FunctionalGroup) error {
	return c.legacy.CreateFunctionalGroup(ctx, group)
}

func (c *CompositePermissionRepository) UpdateFunctionalGroup(ctx context.Context, group *entity.FunctionalGroup) error {
	return c.legacy.UpdateFunctionalGroup(ctx, group)
}

func (c *CompositePermissionRepository) ApproveFunctionalGroup(ctx context.Context, id string, checkerID string) error {
	return c.legacy.ApproveFunctionalGroup(ctx, id, checkerID)
}

func (c *CompositePermissionRepository) RejectFunctionalGroup(ctx context.Context, id string, checkerID string) error {
	return c.legacy.RejectFunctionalGroup(ctx, id, checkerID)
}

func (c *CompositePermissionRepository) DeleteFunctionalGroup(ctx context.Context, id string) error {
	return c.legacy.DeleteFunctionalGroup(ctx, id)
}

func (c *CompositePermissionRepository) SetGroupPermissions(ctx context.Context, groupID string, perms []entity.FunctionalPermission) error {
	return c.legacy.SetGroupPermissions(ctx, groupID, perms)
}

func (c *CompositePermissionRepository) GetGroupPermissions(ctx context.Context, groupID string) ([]entity.FunctionalPermission, error) {
	return c.legacy.GetGroupPermissions(ctx, groupID)
}

func (c *CompositePermissionRepository) CreateCarebyGroup(ctx context.Context, group *entity.CarebyGroup) error {
	return c.legacy.CreateCarebyGroup(ctx, group)
}

func (c *CompositePermissionRepository) UpdateCarebyGroup(ctx context.Context, group *entity.CarebyGroup) error {
	return c.legacy.UpdateCarebyGroup(ctx, group)
}

func (c *CompositePermissionRepository) GetCarebyGroupByID(ctx context.Context, id string) (*entity.CarebyGroup, error) {
	return c.legacy.GetCarebyGroupByID(ctx, id)
}

func (c *CompositePermissionRepository) GetCarebyGroupByCode(ctx context.Context, code string) (*entity.CarebyGroup, error) {
	return c.legacy.GetCarebyGroupByCode(ctx, code)
}

func (c *CompositePermissionRepository) ListCarebyGroups(ctx context.Context) ([]*entity.CarebyGroup, error) {
	return c.legacy.ListCarebyGroups(ctx)
}

func (c *CompositePermissionRepository) DeleteCarebyGroup(ctx context.Context, id string) error {
	return c.legacy.DeleteCarebyGroup(ctx, id)
}

func (c *CompositePermissionRepository) AssignUsersToCarebyGroup(ctx context.Context, groupID string, userIDs []string, assignedBy string) error {
	return c.legacy.AssignUsersToCarebyGroup(ctx, groupID, userIDs, assignedBy)
}

func (c *CompositePermissionRepository) AssignCarebyGroupsToUser(ctx context.Context, userID string, groupIDs []string, assignedBy string) error {
	return c.legacy.AssignCarebyGroupsToUser(ctx, userID, groupIDs, assignedBy)
}

func (c *CompositePermissionRepository) GetUserCarebyGroups(ctx context.Context, userID string) ([]*entity.CarebyGroup, error) {
	return c.legacy.GetUserCarebyGroups(ctx, userID)
}

func (c *CompositePermissionRepository) GetCarebyGroupUserIDs(ctx context.Context, groupID string) ([]string, error) {
	return c.legacy.GetCarebyGroupUserIDs(ctx, groupID)
}

func (c *CompositePermissionRepository) SetUserPermissionOverrides(ctx context.Context, userID string, overrides []entity.UserPermissionOverride) error {
	return c.legacy.SetUserPermissionOverrides(ctx, userID, overrides)
}

func (c *CompositePermissionRepository) GetUserPermissionOverrides(ctx context.Context, userID string) ([]entity.UserPermissionOverride, error) {
	return c.legacy.GetUserPermissionOverrides(ctx, userID)
}

func (c *CompositePermissionRepository) GetEffectivePermissions(ctx context.Context, userID string) (map[string]map[string]entity.EffectivePermission, error) {
	return c.legacy.GetEffectivePermissions(ctx, userID)
}

func (c *CompositePermissionRepository) GetPermissionMatrix(ctx context.Context, groupID string, userID string) (*entity.PermissionMatrix, error) {
	return c.legacy.GetPermissionMatrix(ctx, groupID, userID)
}
