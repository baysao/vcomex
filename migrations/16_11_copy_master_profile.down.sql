-- Rollback cho 16_11_copy_master_profile.up.sql (chỉ gỡ 3 cột đã thêm).

ALTER TABLE copy_masters DROP COLUMN IF EXISTS visibility;
ALTER TABLE copy_masters DROP COLUMN IF EXISTS intro;
ALTER TABLE copy_masters DROP COLUMN IF EXISTS nickname;
