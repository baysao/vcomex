-- ==============================================================================
-- FCom Trading Platform - PostgreSQL DDL Migration
-- Migration: 000004_customer_management.up.sql
-- Domain: Customer Management (HDSD Section 2.3)
-- ==============================================================================

-- 1. Alter customers table to support full HDSD 2.3 fields & Maker-Checker auditing
ALTER TABLE customers ADD COLUMN IF NOT EXISTS customer_code VARCHAR(50);
ALTER TABLE customers ADD COLUMN IF NOT EXISTS nationality VARCHAR(50) DEFAULT 'VN';
ALTER TABLE customers ADD COLUMN IF NOT EXISTS mailing_address VARCHAR(500);
ALTER TABLE customers ADD COLUMN IF NOT EXISTS marital_status VARCHAR(20) DEFAULT 'SINGLE';
ALTER TABLE customers ADD COLUMN IF NOT EXISTS maker_id BIGINT;
ALTER TABLE customers ADD COLUMN IF NOT EXISTS checker_id BIGINT;
ALTER TABLE customers ADD COLUMN IF NOT EXISTS approved_at TIMESTAMPTZ;
ALTER TABLE customers ADD COLUMN IF NOT EXISTS rejected_at TIMESTAMPTZ;
ALTER TABLE customers ADD COLUMN IF NOT EXISTS reject_reason TEXT;
ALTER TABLE customers ADD COLUMN IF NOT EXISTS version_id BIGINT NOT NULL DEFAULT 1;

CREATE UNIQUE INDEX IF NOT EXISTS uq_customers_customer_code ON customers (UPPER(customer_code)) WHERE customer_code IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_customers_status_pending ON customers (status) WHERE status IN ('PENDING', 'PENDING_KYC');

-- 2. Table customer_documents: Giấy tờ chứng thực (CCCD, Passport, ĐKKD)
CREATE TABLE IF NOT EXISTS customer_documents (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    customer_id VARCHAR(30) NOT NULL REFERENCES customers(customer_id) ON DELETE CASCADE,
    doc_type VARCHAR(30) NOT NULL, -- CCCD, PASSPORT, BUSINESS_LICENSE, OTHER
    doc_number VARCHAR(50) NOT NULL,
    issue_date DATE,
    issue_place VARCHAR(255),
    expiry_date DATE,
    file_path VARCHAR(500),
    verified BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);

CREATE INDEX IF NOT EXISTS idx_customer_documents_cust_id ON customer_documents (customer_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_customer_documents_type_num ON customer_documents (doc_type, UPPER(doc_number));

-- 3. Table customer_bank_accounts: Tài khoản ngân hàng chuyển tiền trực tuyến
CREATE TABLE IF NOT EXISTS customer_bank_accounts (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    customer_id VARCHAR(30) NOT NULL REFERENCES customers(customer_id) ON DELETE CASCADE,
    account_number VARCHAR(50) NOT NULL,
    account_holder VARCHAR(255) NOT NULL,
    bank_code VARCHAR(20) NOT NULL,
    bank_name VARCHAR(255) NOT NULL,
    is_default BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);

CREATE INDEX IF NOT EXISTS idx_customer_bank_accounts_cust_id ON customer_bank_accounts (customer_id);

-- 4. Table customer_authorized_persons: Người được ủy quyền
CREATE TABLE IF NOT EXISTS customer_authorized_persons (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    customer_id VARCHAR(30) NOT NULL REFERENCES customers(customer_id) ON DELETE CASCADE,
    id_number VARCHAR(50) NOT NULL,
    customer_code_ref VARCHAR(50),
    full_name VARCHAR(255) NOT NULL,
    relationship VARCHAR(50),
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);

CREATE INDEX IF NOT EXISTS idx_customer_authorized_persons_cust_id ON customer_authorized_persons (customer_id);

-- 5. Table customer_online_services: Đăng ký dịch vụ trực tuyến (GD, Nộp/Rút tiền)
CREATE TABLE IF NOT EXISTS customer_online_services (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    customer_id VARCHAR(30) NOT NULL REFERENCES customers(customer_id) ON DELETE CASCADE,
    service_type VARCHAR(30) NOT NULL, -- TRADING, DEPOSIT, WITHDRAW, STATEMENT
    auth_method VARCHAR(20) NOT NULL, -- PIN, OTP, BIOMETRIC
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    registered_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);

CREATE INDEX IF NOT EXISTS idx_customer_online_services_cust_id ON customer_online_services (customer_id);

-- 6. Table customer_commodity_registrations: Đăng ký rổ hàng hóa giao dịch
CREATE TABLE IF NOT EXISTS customer_commodity_registrations (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    customer_id VARCHAR(30) NOT NULL REFERENCES customers(customer_id) ON DELETE CASCADE,
    commodity_group VARCHAR(50) NOT NULL, -- NONG_SAN, KIM_LOAI, NGUYEN_LIEU, NANG_LUONG
    commodity_code VARCHAR(50) NOT NULL, -- ZCE, CLE, QT, etc.
    registered_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);

CREATE INDEX IF NOT EXISTS idx_customer_commodity_registrations_cust_id ON customer_commodity_registrations (customer_id);

-- 7. Extend sub_accounts with customer link and types
ALTER TABLE sub_accounts ADD COLUMN IF NOT EXISTS customer_id VARCHAR(30) REFERENCES customers(customer_id) ON DELETE RESTRICT;
ALTER TABLE sub_accounts ADD COLUMN IF NOT EXISTS account_type VARCHAR(20) DEFAULT 'TRADING'; -- MARGIN, TRADING
ALTER TABLE sub_accounts ADD COLUMN IF NOT EXISTS account_sub_type VARCHAR(20) DEFAULT 'NORMAL'; -- NORMAL, LME, SPREAD, NANO

CREATE INDEX IF NOT EXISTS idx_sub_accounts_customer_id ON sub_accounts (customer_id);
