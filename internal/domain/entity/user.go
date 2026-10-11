package entity

import "time"

// User đại diện cho tài khoản đăng nhập hệ thống FCom
type User struct {
	UserID             int64     `db:"user_id" json:"user_id"`
	Username           string    `db:"username" json:"username"`
	PasswordHash       string    `db:"password_hash" json:"-"`
	Email              string    `db:"email" json:"email"`
	PhoneNumber        string    `db:"phone_number" json:"phone_number"`
	Status             string    `db:"status" json:"status"` // ACTIVE, LOCKED, INACTIVE
	FailedLoginCount   int       `db:"failed_login_count" json:"failed_login_count"`
	TwoFactorSecret    string    `db:"two_factor_secret" json:"-"`
	IsTwoFactorEnabled bool      `db:"is_two_factor_enabled" json:"is_two_factor_enabled"`
	// SACT credentials (07-36: SACT Order Adapter)
	SACTUsername    string    `db:"sact_username" json:"-"`
	SACTPasswordHash string   `db:"sact_password_hash" json:"-"`
	SACTAccessToken  string    `db:"sact_access_token" json:"-"`
	SACTRefreshToken string    `db:"sact_refresh_token" json:"-"`
	SACTTokenExpiry  time.Time `db:"sact_token_expiry" json:"-"`
	SACTAccountID    string    `db:"sact_account_id" json:"-"`
	CreatedAt          time.Time `db:"created_at" json:"created_at"`
	UpdatedAt          time.Time `db:"updated_at" json:"updated_at"`
}

// Role đại diện cho vai trò người dùng trong hệ thống RBAC 3 tầng
type Role struct {
	RoleID      string    `db:"role_id" json:"role_id"`
	RoleLevel   int       `db:"role_level" json:"role_level"` // 1: Maker, 2: Checker, 3: Admin
	RoleName    string    `db:"role_name" json:"role_name"`
	Description string    `db:"description" json:"description"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
}

// Permission đại diện cho quyền thao tác trên tài nguyên
type Permission struct {
	PermissionID string    `db:"permission_id" json:"permission_id"`
	Resource     string    `db:"resource" json:"resource"`
	Action       string    `db:"action" json:"action"` // READ, CREATE, UPDATE, APPROVE, DELETE
	Description  string    `db:"description" json:"description"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
}
