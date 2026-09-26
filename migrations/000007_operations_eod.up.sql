-- Migration 000007: Operations & EOD Management Schema
-- Description: System status control, after-hours order queue, EOD batch logging, MXV 13-catalog queries, and 3-tab reconciliation tables.

CREATE TABLE IF NOT EXISTS system_status (
    id VARCHAR(32) PRIMARY KEY DEFAULT 'MAIN',
    status VARCHAR(20) NOT NULL DEFAULT 'OPEN',
    closed_at TIMESTAMP WITH TIME ZONE,
    closed_by VARCHAR(50),
    opened_at TIMESTAMP WITH TIME ZONE,
    opened_by VARCHAR(50),
    eod_date DATE NOT NULL DEFAULT CURRENT_DATE,
    eod_status VARCHAR(20) NOT NULL DEFAULT 'PENDING',
    eod_started_at TIMESTAMP WITH TIME ZONE,
    eod_completed_at TIMESTAMP WITH TIME ZONE,
    eod_duration_seconds INT DEFAULT 0,
    version_id BIGINT NOT NULL DEFAULT 1,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO system_status (id, status, eod_status, version_id)
VALUES ('MAIN', 'OPEN', 'PENDING', 1)
ON CONFLICT (id) DO NOTHING;

CREATE TABLE IF NOT EXISTS after_hours_orders (
    id BIGSERIAL PRIMARY KEY,
    original_order_id VARCHAR(64) NOT NULL,
    sub_account_no VARCHAR(50) NOT NULL,
    contract_code VARCHAR(30) NOT NULL,
    side VARCHAR(10) NOT NULL,
    quantity INT NOT NULL,
    price NUMERIC(18,4) NOT NULL DEFAULT 0.0000,
    order_type VARCHAR(10) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'QUEUED',
    queued_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    processed_at TIMESTAMP WITH TIME ZONE
);

CREATE TABLE IF NOT EXISTS eod_batch_log (
    id BIGSERIAL PRIMARY KEY,
    batch_date DATE NOT NULL,
    step_name VARCHAR(50) NOT NULL,
    status VARCHAR(20) NOT NULL,
    started_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP WITH TIME ZONE,
    records_processed INT DEFAULT 0,
    error_message TEXT
);

CREATE TABLE IF NOT EXISTS mxv_query_log (
    id BIGSERIAL PRIMARY KEY,
    query_type VARCHAR(50) NOT NULL,
    requested_by VARCHAR(50) NOT NULL,
    requested_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    status VARCHAR(20) NOT NULL,
    response_time_ms INT DEFAULT 0,
    records_received INT DEFAULT 0
);

CREATE TABLE IF NOT EXISTS mxv_requests (
    id BIGSERIAL PRIMARY KEY,
    request_code VARCHAR(50) NOT NULL UNIQUE,
    generated_transaction VARCHAR(50),
    sub_account_no VARCHAR(50) NOT NULL,
    account_number VARCHAR(50) NOT NULL,
    quantity_amount NUMERIC(18,4) NOT NULL,
    description TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'PENDING',
    mxv_reject_reason TEXT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by VARCHAR(50) NOT NULL,
    completed_at TIMESTAMP WITH TIME ZONE
);

CREATE TABLE IF NOT EXISTS reconciliation_results (
    id BIGSERIAL PRIMARY KEY,
    batch_date DATE NOT NULL,
    reconciliation_type VARCHAR(20) NOT NULL, -- CASH, POSITION, ORDER
    sub_account_no VARCHAR(50) NOT NULL,
    fcom_value NUMERIC(18,4) NOT NULL DEFAULT 0.0000,
    mxv_value NUMERIC(18,4) NOT NULL DEFAULT 0.0000,
    difference NUMERIC(18,4) NOT NULL DEFAULT 0.0000,
    status VARCHAR(20) NOT NULL, -- BALANCED, UNBALANCED
    checked_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_after_hours_sub ON after_hours_orders(sub_account_no, status);
CREATE INDEX IF NOT EXISTS idx_eod_batch_date ON eod_batch_log(batch_date);
CREATE INDEX IF NOT EXISTS idx_mxv_requests_code ON mxv_requests(request_code);
CREATE INDEX IF NOT EXISTS idx_recon_batch_sub ON reconciliation_results(batch_date, sub_account_no);
