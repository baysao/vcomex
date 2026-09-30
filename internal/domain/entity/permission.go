package entity

import (
	"time"
)

// Const enums cho UserRole trong Backoffice
const (
	UserRoleAdmin       = "ADMIN"
	UserRoleRiskManager = "RISK_MANAGER"
	UserRoleChecker     = "CHECKER"
	UserRoleMaker       = "MAKER"
)

// Const enums cho PermissionAction
const (
	PermActionView    = "VIEW"
	PermActionCreate  = "CREATE"
	PermActionEdit    = "EDIT"
	PermActionDelete  = "DELETE"
	PermActionApprove = "APPROVE"
	PermActionReject  = "REJECT"
	PermActionExport  = "EXPORT"
)

// Const enums cho FunctionCode
const (
	FuncCustomerMgmt   = "CUSTOMER_MGMT"
	FuncCashMgmt       = "CASH_MGMT"
	FuncOrderMgmt      = "ORDER_MGMT"
	FuncRiskMgmt       = "RISK_MGMT"
	FuncAdmin          = "ADMIN"
	FuncReconciliation = "RECONCILIATION"
	FuncSystem         = "SYSTEM"
)

// Status constants
const (
	StatusPending  = "PENDING"
	StatusActive   = "ACTIVE"
	StatusRejected = "REJECTED"
	StatusInactive = "INACTIVE"
	StatusLocked   = "LOCKED"
)

// PermissionSource constants
const (
	PermSourceGroup    = "GROUP"
	PermSourceOverride = "OVERRIDE"
)

// FunctionalGroup đại diện cho nhóm quyền chức năng (HDSD Section 2.9.1)
type FunctionalGroup struct {
	ID          string     `db:"id" json:"id"`
	GroupCode   string     `db:"group_code" json:"group_code"`
	GroupName   string     `db:"group_name" json:"group_name"`
	Description string     `db:"description" json:"description"`
	Status      string     `db:"status" json:"status"` // PENDING, ACTIVE, REJECTED, INACTIVE
	MakerID     string     `db:"maker_id" json:"maker_id"`
	CheckerID   *string    `db:"checker_id" json:"checker_id,omitempty"`
	ApprovedAt  *time.Time `db:"approved_at" json:"approved_at,omitempty"`
	RejectedAt  *time.Time `db:"rejected_at" json:"rejected_at,omitempty"`
	CreatedAt   time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at" json:"updated_at"`
	VersionID   int64      `db:"version_id" json:"version_id"`
}

// FunctionalPermission đại diện cho phân quyền của nhóm đối với chức năng & hành động
type FunctionalPermission struct {
	ID           string    `db:"id" json:"id"`
	GroupID      string    `db:"group_id" json:"group_id"`
	FunctionCode string    `db:"function_code" json:"function_code"`
	Action       string    `db:"action" json:"action"`
	Allowed      bool      `db:"allowed" json:"allowed"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
}

// CarebyGroup đại diện cho nhóm quản lý khách hàng Careby (HDSD Section 2.9.2)
type CarebyGroup struct {
	ID          string    `db:"id" json:"id"`
	GroupCode   string    `db:"group_code" json:"group_code"`
	GroupName   string    `db:"group_name" json:"group_name"`
	Description string    `db:"description" json:"description"`
	Status      string    `db:"status" json:"status"`
	MakerID     string    `db:"maker_id" json:"maker_id"`
	CheckerID   *string   `db:"checker_id" json:"checker_id,omitempty"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`
}

// BackofficeUser đại diện cho thông tin tài khoản người dùng quản trị (HDSD Section 2.9.3)
type BackofficeUser struct {
	ID           string `db:"id" json:"id"`
	Username     string `db:"username" json:"username"`
	FullName     string `db:"full_name" json:"full_name"`
	Email        string `db:"email" json:"email"`
	Phone        string `db:"phone" json:"phone"`
	Role         string `db:"role" json:"role"`     // ADMIN, RISK_MANAGER, CHECKER, MAKER
	Status       string `db:"status" json:"status"` // ACTIVE, INACTIVE, LOCKED
	PasswordHash string `db:"password_hash" json:"-"`
	// 09-13: 4 cột UI từ `permissions/users/page.tsx` (nullable, omitempty).
	StaffCode        string     `db:"staff_code" json:"staff_code,omitempty"`     // Mã cán bộ
	AccountCode      string     `db:"account_code" json:"account_code,omitempty"` // Mã TK (0002/000001/...)
	Department       string     `db:"department" json:"department,omitempty"`     // Phòng ban
	CCCD             string     `db:"cccd" json:"cccd,omitempty"`                 // CCCD
	LastLoginAt      *time.Time `db:"last_login_at" json:"last_login_at,omitempty"`
	FailedLoginCount int        `db:"failed_login_count" json:"failed_login_count"`
	LockedUntil      *time.Time `db:"locked_until" json:"locked_until,omitempty"`
	CreatorID        string     `db:"creator_id" json:"creator_id"`
	CreatedAt        time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt        time.Time  `db:"updated_at" json:"updated_at"`
}

// UserFunctionalGroup mapping giữa người dùng và nhóm quyền chức năng
type UserFunctionalGroup struct {
	ID                string    `db:"id" json:"id"`
	UserID            string    `db:"user_id" json:"user_id"`
	FunctionalGroupID string    `db:"functional_group_id" json:"functional_group_id"`
	AssignedBy        string    `db:"assigned_by" json:"assigned_by"`
	AssignedAt        time.Time `db:"assigned_at" json:"assigned_at"`
}

// UserCarebyGroup mapping giữa người dùng và nhóm careby
type UserCarebyGroup struct {
	ID            string    `db:"id" json:"id"`
	UserID        string    `db:"user_id" json:"user_id"`
	CarebyGroupID string    `db:"careby_group_id" json:"careby_group_id"`
	AssignedBy    string    `db:"assigned_by" json:"assigned_by"`
	AssignedAt    time.Time `db:"assigned_at" json:"assigned_at"`
}

// UserPermissionOverride ghi đè quyền cấp người dùng
type UserPermissionOverride struct {
	ID           string    `db:"id" json:"id"`
	UserID       string    `db:"user_id" json:"user_id"`
	FunctionCode string    `db:"function_code" json:"function_code"`
	Action       string    `db:"action" json:"action"`
	Allowed      bool      `db:"allowed" json:"allowed"`
	AssignedBy   string    `db:"assigned_by" json:"assigned_by"`
	AssignedAt   time.Time `db:"assigned_at" json:"assigned_at"`
}

// EffectivePermission kết quả quyền hiệu lực của người dùng
type EffectivePermission struct {
	UserID       string `json:"user_id"`
	FunctionCode string `json:"function_code"`
	Action       string `json:"action"`
	Allowed      bool   `json:"allowed"`
	Source       string `json:"source"` // GROUP, OVERRIDE
	GroupID      string `json:"group_id,omitempty"`
}

// PermissionMatrixCell điểm dữ liệu trong ma trận phân quyền
type PermissionMatrixCell struct {
	FunctionCode string `json:"function_code"`
	Action       string `json:"action"`
	Allowed      bool   `json:"allowed"`
	Source       string `json:"source"`
	GroupID      string `json:"group_id,omitempty"`
}

// PermissionMatrixRow dòng trong ma trận phân quyền (theo FunctionCode)
type PermissionMatrixRow struct {
	FunctionCode string                          `json:"function_code"`
	Actions      map[string]PermissionMatrixCell `json:"actions"`
}

// PermissionMatrix report ma trận phân quyền cho User hoặc Group
type PermissionMatrix struct {
	TargetType string                         `json:"target_type"` // USER / GROUP
	TargetID   string                         `json:"target_id"`
	Rows       map[string]PermissionMatrixRow `json:"rows"`
}

// ComputeEffectivePermissions tính toán quyền tổng hợp từ danh sách nhóm quyền và danh sách override
func ComputeEffectivePermissions(userID string, groupPerms []FunctionalPermission, overrides []UserPermissionOverride) map[string]map[string]EffectivePermission {
	result := make(map[string]map[string]EffectivePermission)

	// 1. Áp dụng quyền từ nhóm
	for _, p := range groupPerms {
		if _, ok := result[p.FunctionCode]; !ok {
			result[p.FunctionCode] = make(map[string]EffectivePermission)
		}
		// Group permission allows override if already false or empty
		existing, exists := result[p.FunctionCode][p.Action]
		if !exists || p.Allowed {
			result[p.FunctionCode][p.Action] = EffectivePermission{
				UserID:       userID,
				FunctionCode: p.FunctionCode,
				Action:       p.Action,
				Allowed:      p.Allowed,
				Source:       PermSourceGroup,
				GroupID:      p.GroupID,
			}
		} else {
			// keep existing if it was true
			_ = existing
		}
	}

	// 2. Ghi đè bằng UserPermissionOverride (Ưu tiên cao hơn nhóm)
	for _, o := range overrides {
		if _, ok := result[o.FunctionCode]; !ok {
			result[o.FunctionCode] = make(map[string]EffectivePermission)
		}
		result[o.FunctionCode][o.Action] = EffectivePermission{
			UserID:       userID,
			FunctionCode: o.FunctionCode,
			Action:       o.Action,
			Allowed:      o.Allowed,
			Source:       PermSourceOverride,
		}
	}

	return result
}
