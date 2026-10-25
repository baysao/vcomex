-- 09-53 (09_37): bo sung cột cho bang customers theo spec HDSD §2.4.1
-- (form Thông tin chung 29 truong).
-- ADDITIVE: khong sua/doi ten cot cua 000004, khong doi len, khong them CHECK
-- tru tax_withholding (BOOLEAN NOT NULL DEFAULT FALSE - gia tri mac dinh an toan).
--
-- V?: 
--   phone_number2     VARCHAR(20)   - So dien thoai 2 (spec)
--   intl_name         VARCHAR(100)  - Ten quoc te / ten giao dich quoc te (spec)
--   province          VARCHAR(100)  - Tinh (spec)
--   careby_group_id   VARCHAR(50)   - Nhom quan ly, FK careby_groups(id) (spec)
--   description       TEXT          - Mo ta (spec)
--   tax_withholding   BOOLEAN       - Thu Thue TNCN, mac dinh FALSE = Khong (spec)
--   custody_account   VARCHAR(20)   - So tai khoan luu ky, unique partial (spec)
--
-- IDEMPOTENT: moi lenh ADD COLUMN IF NOT EXISTS / CREATE INDEX IF NOT EXISTS.
-- Rollback: 09_37_customers_additive_columns.down.sql xoa dung cac cot them o day.

ALTER TABLE customers
    ADD COLUMN IF NOT EXISTS phone_number2 VARCHAR(20);

ALTER TABLE customers
    ADD COLUMN IF NOT EXISTS intl_name VARCHAR(100);

ALTER TABLE customers
    ADD COLUMN IF NOT EXISTS province VARCHAR(100);

ALTER TABLE customers
    ADD COLUMN IF NOT EXISTS careby_group_id VARCHAR(50);

ALTER TABLE customers
    ADD COLUMN IF NOT EXISTS description TEXT;

ALTER TABLE customers
    ADD COLUMN IF NOT EXISTS tax_withholding BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE customers
    ADD COLUMN IF NOT EXISTS custody_account VARCHAR(20);

-- So luu ky bat buoc khong trung (chi khi da co gia tri).
CREATE UNIQUE INDEX IF NOT EXISTS uq_customers_custody_account
    ON customers (UPPER(custody_account))
    WHERE custody_account IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_customers_careby_group_id
    ON customers (careby_group_id)
    WHERE careby_group_id IS NOT NULL;
