-- 09-57 (09_39): bo sung cot nullable cho CRUD tieu khoan o man chi tiet KH
-- (listing 18 cot theo anh Image 1). Bo sung them, khong drop cot nao dang co.
--
-- Anh xha 18 cot listing -> cot:
--   Loai hinh            -> account_type_id      (da co)
--   Loai hinh MXV        -> mxv_account_type_id  (MOI)
--   Ro MXV               -> ten tu account_types[mxv_account_type_id] (frontend derive)
--   Ty le an toan MXV    -> mxv_safe_ratio       (MOI)
--   Ty le xu ly MXV     -> mxv_liquidation_ratio(MOI)
--   Ty le canh bao MXV   -> mxv_warning_ratio    (MOI)
--   So tieu khoan        -> sub_account_no       (da co)
--   Ten tieu khoan       -> sub_account_name     (MOI)
--   Ro ky quy            -> margin_group         (MOI)
--   Ro han muc           -> limit_group          (MOI)
--   TL an toan           -> safe_ratio           (MOI)
--   TL canh bao          -> warning_ratio        (MOI)
--   TL xu ly             -> liquidation_ratio    (MOI)
--   Ngay mo              -> created_at           (da co)
--   Ngay dong            -> closed_at            (MOI)
--   Trang thai           -> status               (da co)
--   Lan cap nhat         -> updated_at           (da co)
--
-- IDEMPOTENT: ADD COLUMN IF NOT EXISTS. Moi cot moi nullable de doc duong
-- cu (row cu) khong panic/500 (NULL scan safe). Ratio so <=999.99 -> NUMERIC(5,2).
-- Rollback: 09_39_subaccounts_customer_crud.down.sql.

ALTER TABLE sub_accounts
    ADD COLUMN IF NOT EXISTS mxv_account_type_id    VARCHAR(30),
    ADD COLUMN IF NOT EXISTS mxv_safe_ratio         NUMERIC(5,2),
    ADD COLUMN IF NOT EXISTS mxv_liquidation_ratio  NUMERIC(5,2),
    ADD COLUMN IF NOT EXISTS mxv_warning_ratio      NUMERIC(5,2),
    ADD COLUMN IF NOT EXISTS sub_account_name       VARCHAR(255),
    ADD COLUMN IF NOT EXISTS margin_group            VARCHAR(50),
    ADD COLUMN IF NOT EXISTS limit_group             VARCHAR(50),
    ADD COLUMN IF NOT EXISTS safe_ratio              NUMERIC(5,2),
    ADD COLUMN IF NOT EXISTS warning_ratio           NUMERIC(5,2),
    ADD COLUMN IF NOT EXISTS liquidation_ratio       NUMERIC(5,2),
    ADD COLUMN IF NOT EXISTS closed_at               TIMESTAMPTZ;
