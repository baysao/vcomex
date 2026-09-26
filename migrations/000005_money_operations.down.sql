-- Migration 000005 DOWN: Money Operations

DROP TABLE IF EXISTS position_cost_basis CASCADE;
DROP TABLE IF EXISTS cash_balances CASCADE;

DROP INDEX IF EXISTS idx_cash_transactions_sub_account_type;
DROP INDEX IF EXISTS idx_cash_transactions_pending_approval;

ALTER TABLE cash_transactions
    DROP COLUMN IF EXISTS reject_reason,
    DROP COLUMN IF EXISTS rejected_at,
    DROP COLUMN IF EXISTS approved_at,
    DROP COLUMN IF EXISTS checker_id,
    DROP COLUMN IF EXISTS maker_id,
    DROP COLUMN IF EXISTS reference_transaction_id,
    DROP COLUMN IF EXISTS beneficiary_name,
    DROP COLUMN IF EXISTS beneficiary_bank,
    DROP COLUMN IF EXISTS beneficiary_account,
    DROP COLUMN IF EXISTS fee_type,
    DROP COLUMN IF EXISTS fee_amount;
