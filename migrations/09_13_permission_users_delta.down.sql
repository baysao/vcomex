-- Rollback cho 09_13_permission_users_delta.up.sql (AC-1).
-- Chỉ gỡ những gì up.sql thêm; dữ liệu các cột gốc 09_08 giữ nguyên.

DROP INDEX IF EXISTS uq_backoffice_users_staff_code;

ALTER TABLE IF EXISTS backoffice_users DROP COLUMN IF EXISTS staff_code;
ALTER TABLE IF EXISTS backoffice_users DROP COLUMN IF EXISTS account_code;
ALTER TABLE IF EXISTS backoffice_users DROP COLUMN IF EXISTS department;
ALTER TABLE IF EXISTS backoffice_users DROP COLUMN IF EXISTS cccd;
