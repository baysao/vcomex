-- ==============================================================================
-- FCom Trading Platform - PostgreSQL DDL Migration
-- Migration: 000003_security_and_audit_trail.up.sql
-- Domain: Security, Immutable Cryptographic Hash Chain Audit Trail & S3 WORM Compliance
-- Standard: PostgreSQL 16+, 5-Year Legal Retention, SHA-256 Hash Chain
-- ==============================================================================

-- 1. Bảng audit_logs: Lưu vết bất biến toàn bộ tác vụ tài chính và hệ thống
CREATE TABLE IF NOT EXISTS audit_logs (
    log_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    audit_uuid VARCHAR(50) NOT NULL,
    timestamp TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    actor_user_id BIGINT,
    actor_username VARCHAR(50) NOT NULL,
    actor_role VARCHAR(30) NOT NULL,
    client_ip VARCHAR(50) NOT NULL,
    user_agent VARCHAR(255),
    operation VARCHAR(50) NOT NULL, -- PLACE_ORDER, CANCEL_ORDER, DEPOSIT, WITHDRAW, FORCE_CLOSE, MODIFY_BALANCE
    resource VARCHAR(50) NOT NULL,  -- orders, cash_transactions, sub_accounts, users
    resource_id VARCHAR(100) NOT NULL,
    before_state JSONB,
    after_state JSONB,
    prev_hash VARCHAR(64) NOT NULL,
    current_hash VARCHAR(64) NOT NULL,
    worm_status VARCHAR(20) NOT NULL DEFAULT 'PENDING_UPLOAD', -- PENDING_UPLOAD, UPLOADED, LOCKED
    worm_s3_uri VARCHAR(500),
    worm_retention_until TIMESTAMPTZ NOT NULL DEFAULT (clock_timestamp() + INTERVAL '5 years'),
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);

-- Unique index trên UUID của bản ghi kiểm toán
CREATE UNIQUE INDEX IF NOT EXISTS uq_audit_logs_uuid ON audit_logs (audit_uuid);

-- Index tra cứu theo tài nguyên và mã tài nguyên (orders, cash_transactions...)
CREATE INDEX IF NOT EXISTS idx_audit_logs_resource ON audit_logs (resource, resource_id);

-- Index tra cứu theo người thực hiện và thời gian
CREATE INDEX IF NOT EXISTS idx_audit_logs_actor ON audit_logs (actor_user_id, created_at DESC);

-- Index dòng thời gian kiểm toán
CREATE INDEX IF NOT EXISTS idx_audit_logs_created_at ON audit_logs (created_at DESC);

-- Partial Index tối ưu tiến trình đẩy dữ liệu đồng bộ S3 WORM
CREATE INDEX IF NOT EXISTS idx_audit_logs_worm_pending
ON audit_logs (created_at ASC)
WHERE worm_status = 'PENDING_UPLOAD';
