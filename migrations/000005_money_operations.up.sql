-- Migration 000005: Money Operations (HDSD Section 2.4 - DT01-DT62, DC04, DC05)

-- 1. Extend cash_transactions table with fee, beneficiary, and reference details
ALTER TABLE cash_transactions
    ADD COLUMN IF NOT EXISTS fee_amount NUMERIC(18, 4) DEFAULT 0.0000 NOT NULL,
    ADD COLUMN IF NOT EXISTS fee_type VARCHAR(10) DEFAULT 'IN' NOT NULL, -- IN (Trong), OUT (Ngoai)
    ADD COLUMN IF NOT EXISTS beneficiary_account VARCHAR(50),
    ADD COLUMN IF NOT EXISTS beneficiary_bank VARCHAR(50),
    ADD COLUMN IF NOT EXISTS beneficiary_name VARCHAR(100),
    ADD COLUMN IF NOT EXISTS reference_transaction_id BIGINT REFERENCES cash_transactions(trans_id),
    ADD COLUMN IF NOT EXISTS maker_id BIGINT,
    ADD COLUMN IF NOT EXISTS checker_id BIGINT,
    ADD COLUMN IF NOT EXISTS approved_at TIMESTAMP WITH TIME ZONE,
    ADD COLUMN IF NOT EXISTS rejected_at TIMESTAMP WITH TIME ZONE,
    ADD COLUMN IF NOT EXISTS reject_reason VARCHAR(255);

-- Index for pending cash transaction approvals
CREATE INDEX IF NOT EXISTS idx_cash_transactions_pending_approval
    ON cash_transactions (status, created_at)
    WHERE status IN ('PENDING', 'PENDING_APPROVAL');

-- Index for filtering by sub-account and type. Cột phải khớp schema gốc
-- 000002: sub_account_no (không phải sub_account_id), trans_code (không phải
-- transaction_type) — bản cũ trỏ cột không tồn tại nên migration fail thật.
CREATE INDEX IF NOT EXISTS idx_cash_transactions_sub_account_type
    ON cash_transactions (sub_account_no, trans_code, status);

-- 2. Extend cash_balances table to track detailed balances per sub-account
CREATE TABLE IF NOT EXISTS cash_balances (
    sub_account_no VARCHAR(30) PRIMARY KEY REFERENCES sub_accounts(sub_account_no) ON DELETE CASCADE,
    tvkd_balance NUMERIC(18, 4) DEFAULT 0.0000 NOT NULL,
    mxv_balance NUMERIC(18, 4) DEFAULT 0.0000 NOT NULL,
    pending_deposit_margin NUMERIC(18, 4) DEFAULT 0.0000 NOT NULL,
    pending_withdrawal_tvkd NUMERIC(18, 4) DEFAULT 0.0000 NOT NULL,
    pending_withdrawal_mxv NUMERIC(18, 4) DEFAULT 0.0000 NOT NULL,
    pending_withdrawal_nh NUMERIC(18, 4) DEFAULT 0.0000 NOT NULL,
    usable_balance_tvkd NUMERIC(18, 4) DEFAULT 0.0000 NOT NULL,
    usable_balance_mxv NUMERIC(18, 4) DEFAULT 0.0000 NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL,
    version_id INT DEFAULT 1 NOT NULL
);

-- 3. Position Cost Basis table for DC05 (Cập nhật giá vốn vị thế)
CREATE TABLE IF NOT EXISTS position_cost_basis (
    cost_basis_id BIGSERIAL PRIMARY KEY,
    sub_account_no VARCHAR(30) NOT NULL REFERENCES sub_accounts(sub_account_no) ON DELETE CASCADE,
    contract_code VARCHAR(20) NOT NULL,
    long_qty INT DEFAULT 0 NOT NULL,
    short_qty INT DEFAULT 0 NOT NULL,
    avg_long_cost NUMERIC(18, 4) DEFAULT 0.0000 NOT NULL,
    avg_short_cost NUMERIC(18, 4) DEFAULT 0.0000 NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL,
    version_id INT DEFAULT 1 NOT NULL,
    CONSTRAINT uq_sub_account_contract UNIQUE (sub_account_no, contract_code)
);

CREATE INDEX IF NOT EXISTS idx_position_cost_basis_sub_account
    ON position_cost_basis (sub_account_no, contract_code);
