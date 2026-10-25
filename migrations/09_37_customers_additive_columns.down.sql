-- 09-53 (09_37) DOWN: xoa 7 cot da them vao bang customers.
-- KHONG xoa du lieu lien quan (careby_groups van con; day chi xoa cot tren customers).

DROP INDEX IF EXISTS idx_customers_careby_group_id;
DROP INDEX IF EXISTS uq_customers_custody_account;

ALTER TABLE customers DROP COLUMN IF EXISTS custody_account;
ALTER TABLE customers DROP COLUMN IF EXISTS tax_withholding;
ALTER TABLE customers DROP COLUMN IF EXISTS description;
ALTER TABLE customers DROP COLUMN IF EXISTS careby_group_id;
ALTER TABLE customers DROP COLUMN IF EXISTS province;
ALTER TABLE customers DROP COLUMN IF EXISTS intl_name;
ALTER TABLE customers DROP COLUMN IF EXISTS phone_number2;
