package persistence

import (
	"context"

	"fcom-trading-platform/internal/domain/entity"
)

// Các interface hẹp cho phép Postgres và in-memory cùng tồn tại sau cùng một
// PermissionService. Chữ ký giữ nguyên chữ ký cũ, chỉ tách nhóm theo bảng và
// hướng truy cập, nên service và test hiện có không cần sửa.

// UserRepository bao phủ toàn bộ vòng đời bảng users.
type UserRepository interface {
	CreateUser(ctx context.Context, user *entity.BackofficeUser) error
	UpdateUser(ctx context.Context, user *entity.BackofficeUser) error
	DeleteUser(ctx context.Context, id string) error
	GetUserByID(ctx context.Context, id string) (*entity.BackofficeUser, error)
	GetUserByUsername(ctx context.Context, username string) (*entity.BackofficeUser, error)
	ListUsers(ctx context.Context) ([]*entity.BackofficeUser, error)
}

// UserGroupRepository bao phủ cả ba bảng của aggregate users-nhóm.
// Cả hai chiều gán/đọc mapping đều phải cùng một backend để hai màn hình quản
// trị không nhìn hai ảnh khác nhau của cùng một bảng.
type UserGroupRepository interface {
	AssignUsersToFunctionalGroup(ctx context.Context, groupID string, userIDs []string, assignedBy string) error
	AssignFunctionalGroupsToUser(ctx context.Context, userID string, groupIDs []string, assignedBy string) error
	GetUserFunctionalGroups(ctx context.Context, userID string) ([]*entity.FunctionalGroup, error)
	GetFunctionalGroupUserIDs(ctx context.Context, groupID string) ([]string, error)
	GetFunctionalGroupByID(ctx context.Context, id string) (*entity.FunctionalGroup, error)
	GetFunctionalGroupByCode(ctx context.Context, code string) (*entity.FunctionalGroup, error)
	ListFunctionalGroups(ctx context.Context) ([]*entity.FunctionalGroup, error)
}

// UserAggregate là hợp đồng phần aggregate users-nhóm. Nó bao phủ toàn bộ vòng
// dài gán/đọc mapping, không chỉ đúng các endpoint trang users gọi, để cả hai
// chiều nhìn cùng một bảng. 09-21 bỏ CompositePermissionRepository nên interface
// này chuyển từ kiểu tham số của composite sang chốt chặn tĩnh trong
// permission_ports.go: adapter Postgres phải thỏa cả hai vế.
type UserAggregate interface {
	UserRepository
	UserGroupRepository
}

// FunctionalGroupLifecycleRepository bao phủ vòng đời tạo/duyệt nhóm.
// Option-a 09-17 để nhóm method này ở in-memory cho tới plan sau.
type FunctionalGroupLifecycleRepository interface {
	CreateFunctionalGroup(ctx context.Context, group *entity.FunctionalGroup) error
	UpdateFunctionalGroup(ctx context.Context, group *entity.FunctionalGroup) error
	ApproveFunctionalGroup(ctx context.Context, id string, checkerID string) error
	RejectFunctionalGroup(ctx context.Context, id string, checkerID string) error
	DeleteFunctionalGroup(ctx context.Context, id string) error
}

// FunctionalGroupPermissionRepository bao phủ phân quyền theo nhóm.
type FunctionalGroupPermissionRepository interface {
	SetGroupPermissions(ctx context.Context, groupID string, perms []entity.FunctionalPermission) error
	GetGroupPermissions(ctx context.Context, groupID string) ([]entity.FunctionalPermission, error)
}

// CarebyGroupRepository bao phủ vòng đời nhóm careby.
type CarebyGroupRepository interface {
	CreateCarebyGroup(ctx context.Context, group *entity.CarebyGroup) error
	UpdateCarebyGroup(ctx context.Context, group *entity.CarebyGroup) error
	GetCarebyGroupByID(ctx context.Context, id string) (*entity.CarebyGroup, error)
	GetCarebyGroupByCode(ctx context.Context, code string) (*entity.CarebyGroup, error)
	ListCarebyGroups(ctx context.Context) ([]*entity.CarebyGroup, error)
	DeleteCarebyGroup(ctx context.Context, id string) error
}

// CarebyAssignmentRepository bao phủ mapping user-careby.
type CarebyAssignmentRepository interface {
	AssignUsersToCarebyGroup(ctx context.Context, groupID string, userIDs []string, assignedBy string) error
	AssignCarebyGroupsToUser(ctx context.Context, userID string, groupIDs []string, assignedBy string) error
	GetUserCarebyGroups(ctx context.Context, userID string) ([]*entity.CarebyGroup, error)
	GetCarebyGroupUserIDs(ctx context.Context, groupID string) ([]string, error)
}

// UserOverrideRepository bao phủ quyền ghi đè cấp cá nhân.
type UserOverrideRepository interface {
	SetUserPermissionOverrides(ctx context.Context, userID string, overrides []entity.UserPermissionOverride) error
	GetUserPermissionOverrides(ctx context.Context, userID string) ([]entity.UserPermissionOverride, error)
}

// PermissionMatrixRepository bao phủ quyền hiệu lực và ma trận.
type PermissionMatrixRepository interface {
	GetEffectivePermissions(ctx context.Context, userID string) (map[string]map[string]entity.EffectivePermission, error)
	GetPermissionMatrix(ctx context.Context, groupID string, userID string) (*entity.PermissionMatrix, error)
}

// PermissionRepository vẫn là hợp đồng đầy đủ mà PermissionService đang dùng.
// Đây là tổng các interface hẹp, nên mọi triển khai cũ tiếp tục thỏa mà không
// đổi chữ ký service.
type PermissionRepository interface {
	UserRepository
	UserGroupRepository
	FunctionalGroupLifecycleRepository
	FunctionalGroupPermissionRepository
	CarebyGroupRepository
	CarebyAssignmentRepository
	UserOverrideRepository
	PermissionMatrixRepository
}
