-- ==============================================================================
-- FCom Trading Platform - PostgreSQL DDL Migration
-- Migration: 000001_core_and_accounts.up.sql
-- Domain: Core, RBAC, Customers, Trading Accounts & Sub Accounts
-- Standard: PostgreSQL 16+, HOT Update Optimization, Memory Alignment
-- ==============================================================================

-- 1. Bảng users: Quản trị tài khoản đăng nhập hệ thống
CREATE TABLE IF NOT EXISTS users (
    user_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    username VARCHAR(50) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    email VARCHAR(100) NOT NULL,
    phone_number VARCHAR(20),
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    failed_login_count INT NOT NULL DEFAULT 0,
    two_factor_secret VARCHAR(100),
    is_two_factor_enabled BOOLEAN NOT NULL DEFAULT FALSE
);

-- Case-insensitive unique indexes chống bypass chữ hoa/thường
CREATE UNIQUE INDEX IF NOT EXISTS uq_users_username_lower ON users (LOWER(username));
CREATE UNIQUE INDEX IF NOT EXISTS uq_users_email_lower ON users (LOWER(email));

-- 2. Bảng roles & permissions: Phân quyền RBAC 3 tầng (Maker/Checker/Admin)
CREATE TABLE IF NOT EXISTS roles (
    role_id VARCHAR(30) PRIMARY KEY,
    role_level INT NOT NULL DEFAULT 1, -- 1: Maker, 2: Checker, 3: Admin / SuperAdmin
    role_name VARCHAR(100) NOT NULL,
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);

CREATE TABLE IF NOT EXISTS permissions (
    permission_id VARCHAR(50) PRIMARY KEY,
    resource VARCHAR(50) NOT NULL,
    action VARCHAR(20) NOT NULL, -- READ, CREATE, UPDATE, APPROVE, DELETE
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);

CREATE TABLE IF NOT EXISTS role_permissions (
    role_id VARCHAR(30) NOT NULL REFERENCES roles(role_id) ON DELETE CASCADE,
    permission_id VARCHAR(50) NOT NULL REFERENCES permissions(permission_id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE IF NOT EXISTS user_roles (
    user_id BIGINT NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    role_id VARCHAR(30) NOT NULL REFERENCES roles(role_id) ON DELETE CASCADE,
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    PRIMARY KEY (user_id, role_id)
);

CREATE INDEX IF NOT EXISTS idx_user_roles_user_id ON user_roles (user_id);

-- 3. Bảng customers: Hồ sơ thông tin khách hàng (Cá nhân / Doanh nghiệp)
CREATE TABLE IF NOT EXISTS customers (
    user_id BIGINT REFERENCES users(user_id) ON DELETE SET NULL,
    dob DATE,
    id_issue_date DATE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    customer_id VARCHAR(30) PRIMARY KEY,
    full_name VARCHAR(255) NOT NULL,
    customer_type VARCHAR(20) NOT NULL, -- INDIVIDUAL, ORGANIZATION
    resident_status VARCHAR(20) NOT NULL DEFAULT 'DOMESTIC', -- DOMESTIC, FOREIGN
    id_type VARCHAR(20) NOT NULL, -- CCCD, CMND, PASSPORT, TAX_CODE, TRADING_CODE
    id_number VARCHAR(50) NOT NULL,
    id_issue_place VARCHAR(255),
    gender VARCHAR(10) NOT NULL DEFAULT 'OTHER', -- MALE, FEMALE, OTHER
    email VARCHAR(100) NOT NULL,
    phone_number VARCHAR(20) NOT NULL,
    address VARCHAR(500),
    tax_code VARCHAR(50),
    call_pin VARCHAR(6),
    status VARCHAR(20) NOT NULL DEFAULT 'PENDING', -- PENDING, ACTIVE, REJECTED, CLOSED
    is_online_trading BOOLEAN NOT NULL DEFAULT TRUE,
    is_call_trading BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE INDEX IF NOT EXISTS idx_customers_user_id ON customers (user_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_customers_email_lower ON customers (LOWER(email));
CREATE UNIQUE INDEX IF NOT EXISTS uq_customers_id_number ON customers (UPPER(id_number));

-- 4. Bảng trading_accounts: Tài khoản lưu ký chính tại TVKD và Sở MXV
CREATE TABLE IF NOT EXISTS trading_accounts (
    careby_group_id BIGINT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    account_number VARCHAR(20) PRIMARY KEY, -- Ví dụ: 045C000123
    customer_id VARCHAR(30) NOT NULL REFERENCES customers(customer_id) ON DELETE RESTRICT,
    account_status VARCHAR(20) NOT NULL DEFAULT 'PENDING', -- PENDING, ACTIVE, SUSPENDED, CLOSED
    mxv_account_status VARCHAR(20) NOT NULL DEFAULT 'PENDING' -- PENDING, ACTIVE, REJECTED
);

CREATE INDEX IF NOT EXISTS idx_trading_accounts_customer_id ON trading_accounts (customer_id);

-- 5. Bảng account_types: Cấu hình loại hình tài khoản DTA/DMA
CREATE TABLE IF NOT EXISTS account_types (
    margin_maintenance_ratio NUMERIC(5,2) NOT NULL, -- Ví dụ: 80.00 (%)
    margin_call_pending_ratio NUMERIC(5,2) NOT NULL, -- Ví dụ: 70.00 (%)
    force_close_ratio NUMERIC(5,2) NOT NULL, -- Ví dụ: 30.00 (%)
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    account_type_id VARCHAR(30) PRIMARY KEY,
    account_type_name VARCHAR(255) NOT NULL,
    category VARCHAR(10) NOT NULL, -- M (Ký quỹ), T (Giao dịch)
    nature VARCHAR(20) NOT NULL, -- SYSTEM, COMPLIANCE, NORMAL
    target_sub_account_type VARCHAR(20) NOT NULL, -- STANDARD, LME, SPREAD, NANO
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE'
);

-- 6. Bảng sub_accounts: Tiểu khoản giao dịch phái sinh (Update-Heavy Table)
-- Sắp xếp căn lề bộ nhớ: BIGINT, NUMERIC, TIMESTAMPTZ -> VARCHAR
CREATE TABLE IF NOT EXISTS sub_accounts (
    version_id BIGINT NOT NULL DEFAULT 1,
    cash_balance_tvkd NUMERIC(18,4) NOT NULL DEFAULT 0.0000,
    cash_balance_mxv NUMERIC(18,4) NOT NULL DEFAULT 0.0000,
    pending_deposit_mxv NUMERIC(18,4) NOT NULL DEFAULT 0.0000,
    pending_withdraw_mxv NUMERIC(18,4) NOT NULL DEFAULT 0.0000,
    pending_withdraw_bank NUMERIC(18,4) NOT NULL DEFAULT 0.0000,
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    sub_account_no VARCHAR(30) PRIMARY KEY, -- Ví dụ: 045C000123-1
    account_number VARCHAR(20) NOT NULL REFERENCES trading_accounts(account_number) ON DELETE RESTRICT,
    sub_account_type VARCHAR(20) NOT NULL, -- STANDARD, NANO, LME, SPREAD
    account_type_id VARCHAR(30) REFERENCES account_types(account_type_id) ON DELETE RESTRICT,
    fee_scheme_id VARCHAR(30),
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE' -- ACTIVE, LOCKED, CLOSED
);

-- Tối ưu HOT Updates: Dành 15% trống trong trang dữ liệu cho tuple update và autovacuum scale-factor thấp
ALTER TABLE sub_accounts SET (
    fillfactor = 85,
    autovacuum_vacuum_scale_factor = 0.05,
    autovacuum_vacuum_threshold = 500
);

-- Chỉ index khóa ngoại trỏ tới tài khoản chính (Không index các cột số dư hay version_id để đạt 100% HOT Updates)
CREATE INDEX IF NOT EXISTS idx_sub_accounts_account_number ON sub_accounts (account_number);

-- 7. Bảng account_bank_accounts: Tài khoản thụ hưởng ngân hàng của NĐT
CREATE TABLE IF NOT EXISTS account_bank_accounts (
    bank_account_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    account_number VARCHAR(20) NOT NULL REFERENCES trading_accounts(account_number) ON DELETE CASCADE,
    bank_code VARCHAR(20) NOT NULL,
    bank_name VARCHAR(255) NOT NULL,
    bank_branch VARCHAR(255),
    bank_account_no VARCHAR(50) NOT NULL,
    bank_account_name VARCHAR(255) NOT NULL,
    is_default BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE INDEX IF NOT EXISTS idx_account_bank_accounts_acc_num ON account_bank_accounts (account_number);
