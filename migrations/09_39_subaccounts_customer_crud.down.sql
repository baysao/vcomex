-- Rollback 09_39: xoa 11 cot nullable da them cho CRUD tieu khoan.
-- Chi DROP cac cot moi (IF EXISTS) — khong cham cot cu.

ALTER TABLE sub_accounts
    DROP COLUMN IF EXISTS mxv_account_type_id,
    DROP COLUMN IF EXISTS mxv_safe_ratio,
    DROP COLUMN IF EXISTS mxv_liquidation_ratio,
    DROP COLUMN IF EXISTS mxv_warning_ratio,
    DROP COLUMN IF EXISTS sub_account_name,
    DROP COLUMN IF EXISTS margin_group,
    DROP COLUMN IF EXISTS limit_group,
    DROP COLUMN IF EXISTS safe_ratio,
    DROP COLUMN IF EXISTS warning_ratio,
    DROP COLUMN IF EXISTS liquidation_ratio,
    DROP COLUMN IF EXISTS closed_at;
