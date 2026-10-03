-- Migration 09_08: Permission Management per HDSD Section 2.9
-- Tables for Functional Groups, Careby Groups, Backoffice Users, Group Permissions & Overrides

-- 1. Functional Groups Table (Nhóm quyền chức năng)
CREATE TABLE IF NOT EXISTS functional_groups (
    id VARCHAR(64) PRIMARY KEY,
    group_code VARCHAR(32) NOT NULL UNIQUE,
    group_name VARCHAR(255) NOT NULL,
    description TEXT,
    status VARCHAR(32) NOT NULL DEFAULT 'PENDING', -- PENDING, ACTIVE, REJECTED, INACTIVE
    maker_id VARCHAR(64) NOT NULL,
    checker_id VARCHAR(64),
    approved_at TIMESTAMP WITH TIME ZONE,
    rejected_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    version_id BIGINT NOT NULL DEFAULT 1
);

CREATE INDEX IF NOT EXISTS idx_func_groups_code ON functional_groups(group_code);
CREATE INDEX IF NOT EXISTS idx_func_groups_status ON functional_groups(status);

-- 2. Functional Permissions Table (Phân quyền chức năng theo nhóm)
CREATE TABLE IF NOT EXISTS functional_permissions (
    id VARCHAR(64) PRIMARY KEY,
    group_id VARCHAR(64) NOT NULL REFERENCES functional_groups(id) ON DELETE CASCADE,
    function_code VARCHAR(64) NOT NULL, -- e.g., CUSTOMER_MGMT, CASH_MGMT, ORDER_MGMT, RISK_MGMT, ADMIN, RECONCILIATION
    action VARCHAR(32) NOT NULL, -- VIEW, CREATE, EDIT, DELETE, APPROVE, REJECT, EXPORT
    allowed BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_func_perm_group_action UNIQUE (group_id, function_code, action)
);

CREATE INDEX IF NOT EXISTS idx_func_perm_group ON functional_permissions(group_id);
CREATE INDEX IF NOT EXISTS idx_func_perm_code ON functional_permissions(function_code);

-- 3. Careby Groups Table (Nhóm khách hàng Careby)
CREATE TABLE IF NOT EXISTS careby_groups (
    id VARCHAR(64) PRIMARY KEY,
    group_code VARCHAR(32) NOT NULL UNIQUE,
    group_name VARCHAR(255) NOT NULL,
    description TEXT,
    status VARCHAR(32) NOT NULL DEFAULT 'ACTIVE', -- PENDING, ACTIVE, REJECTED, INACTIVE
    maker_id VARCHAR(64) NOT NULL,
    checker_id VARCHAR(64),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_careby_groups_code ON careby_groups(group_code);
CREATE INDEX IF NOT EXISTS idx_careby_groups_status ON careby_groups(status);

-- 4. Backoffice Users Table (Người sử dụng). Tên bảng PHẢI là
-- backoffice_users vì 000001 đã có bảng users (user_id BIGINT) cho tài khoản
-- đăng nhập hệ thống — hai aggregate khác nhau, không được trùng tên.
CREATE TABLE IF NOT EXISTS backoffice_users (
    id VARCHAR(64) PRIMARY KEY,
    username VARCHAR(64) NOT NULL UNIQUE,
    full_name VARCHAR(255) NOT NULL,
    email VARCHAR(128) NOT NULL,
    phone VARCHAR(32),
    role VARCHAR(32) NOT NULL DEFAULT 'MAKER', -- ADMIN, RISK_MANAGER, CHECKER, MAKER
    status VARCHAR(32) NOT NULL DEFAULT 'ACTIVE', -- ACTIVE, INACTIVE, LOCKED
    password_hash VARCHAR(255) NOT NULL,
    last_login_at TIMESTAMP WITH TIME ZONE,
    failed_login_count INT NOT NULL DEFAULT 0,
    locked_until TIMESTAMP WITH TIME ZONE,
    creator_id VARCHAR(64),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_backoffice_users_username ON backoffice_users(username);
CREATE INDEX IF NOT EXISTS idx_backoffice_users_role ON backoffice_users(role);
CREATE INDEX IF NOT EXISTS idx_backoffice_users_status ON backoffice_users(status);

-- 5. User Functional Groups Mapping (Gán người dùng vào nhóm quyền chức năng)
CREATE TABLE IF NOT EXISTS user_functional_groups (
    id VARCHAR(64) PRIMARY KEY,
    user_id VARCHAR(64) NOT NULL REFERENCES backoffice_users(id) ON DELETE CASCADE,
    functional_group_id VARCHAR(64) NOT NULL REFERENCES functional_groups(id) ON DELETE CASCADE,
    assigned_by VARCHAR(64) NOT NULL,
    assigned_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_user_func_group UNIQUE (user_id, functional_group_id)
);

CREATE INDEX IF NOT EXISTS idx_user_func_groups_user ON user_functional_groups(user_id);
CREATE INDEX IF NOT EXISTS idx_user_func_groups_group ON user_functional_groups(functional_group_id);

-- 6. User Careby Groups Mapping (Gán người dùng vào nhóm careby)
CREATE TABLE IF NOT EXISTS user_careby_groups (
    id VARCHAR(64) PRIMARY KEY,
    user_id VARCHAR(64) NOT NULL REFERENCES backoffice_users(id) ON DELETE CASCADE,
    careby_group_id VARCHAR(64) NOT NULL REFERENCES careby_groups(id) ON DELETE CASCADE,
    assigned_by VARCHAR(64) NOT NULL,
    assigned_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_user_careby_group UNIQUE (user_id, careby_group_id)
);

CREATE INDEX IF NOT EXISTS idx_user_careby_groups_user ON user_careby_groups(user_id);
CREATE INDEX IF NOT EXISTS idx_user_careby_groups_group ON user_careby_groups(careby_group_id);

-- 7. User Permission Overrides Table (Ghi đè quyền cấp cá nhân)
CREATE TABLE IF NOT EXISTS user_permissions (
    id VARCHAR(64) PRIMARY KEY,
    user_id VARCHAR(64) NOT NULL REFERENCES backoffice_users(id) ON DELETE CASCADE,
    function_code VARCHAR(64) NOT NULL,
    action VARCHAR(32) NOT NULL,
    allowed BOOLEAN NOT NULL DEFAULT TRUE,
    assigned_by VARCHAR(64) NOT NULL,
    assigned_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_user_perm_override UNIQUE (user_id, function_code, action)
);

CREATE INDEX IF NOT EXISTS idx_user_perm_user ON user_permissions(user_id);
CREATE INDEX IF NOT EXISTS idx_user_perm_composite ON user_permissions(user_id, function_code, action);
