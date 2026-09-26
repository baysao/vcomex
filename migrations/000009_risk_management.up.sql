-- Migration 000009: Risk Management & Margin Violation Tracking
-- HDSD Section 2.8

CREATE TABLE IF NOT EXISTS account_risk_status (
    id VARCHAR(64) PRIMARY KEY,
    sub_account_id VARCHAR(64) NOT NULL UNIQUE,
    customer_id VARCHAR(64) NOT NULL,
    tvkd_balance NUMERIC(18, 4) NOT NULL DEFAULT 0.0000,
    mxv_balance NUMERIC(18, 4) NOT NULL DEFAULT 0.0000,
    total_equity NUMERIC(18, 4) NOT NULL DEFAULT 0.0000,
    required_margin NUMERIC(18, 4) NOT NULL DEFAULT 0.0000,
    maintenance_margin NUMERIC(18, 4) NOT NULL DEFAULT 0.0000,
    af_ratio NUMERIC(7, 2) NOT NULL DEFAULT 100.00,
    status VARCHAR(32) NOT NULL CHECK (status IN ('SAFE', 'WARNING', 'CALL_MARGIN', 'FORCE_CLOSE')),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_account_risk_af ON account_risk_status(af_ratio);
CREATE INDEX IF NOT EXISTS idx_account_risk_status ON account_risk_status(status);

CREATE TABLE IF NOT EXISTS margin_violations (
    id VARCHAR(64) PRIMARY KEY,
    sub_account_id VARCHAR(64) NOT NULL,
    violation_type VARCHAR(64) NOT NULL CHECK (violation_type IN ('MXV_CALL_MARGIN', 'TVKD_CALL_MARGIN', 'MXV_FORCE_CLOSE', 'TVKD_FORCE_CLOSE')),
    af_ratio_at_violation NUMERIC(7, 2) NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'ACTION_TAKEN', 'RESOLVED')),
    action_taken VARCHAR(128),
    action_by VARCHAR(64),
    action_at TIMESTAMP WITH TIME ZONE,
    detected_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_violations_sub_acc ON margin_violations(sub_account_id);
CREATE INDEX IF NOT EXISTS idx_violations_type_status ON margin_violations(violation_type, status);

CREATE TABLE IF NOT EXISTS pending_orders_for_cancel (
    id VARCHAR(64) PRIMARY KEY,
    violation_id VARCHAR(64) NOT NULL REFERENCES margin_violations(id) ON DELETE CASCADE,
    order_id VARCHAR(64) NOT NULL,
    contract_code VARCHAR(32) NOT NULL,
    side VARCHAR(16) NOT NULL,
    remaining_qty NUMERIC(18, 4) NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'CANCELLED', 'FAILED'))
);

CREATE TABLE IF NOT EXISTS positions_for_force_close (
    id VARCHAR(64) PRIMARY KEY,
    violation_id VARCHAR(64) NOT NULL REFERENCES margin_violations(id) ON DELETE CASCADE,
    sub_account_id VARCHAR(64) NOT NULL,
    contract_code VARCHAR(32) NOT NULL,
    long_qty NUMERIC(18, 4) NOT NULL DEFAULT 0.0000,
    short_qty NUMERIC(18, 4) NOT NULL DEFAULT 0.0000,
    avg_cost NUMERIC(18, 4) NOT NULL DEFAULT 0.0000,
    status VARCHAR(32) NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'CLOSED', 'FAILED'))
);
