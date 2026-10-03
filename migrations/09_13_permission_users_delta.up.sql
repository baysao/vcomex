-- Migration 09_13: Permission Users delta per 09-13-PLAN (AC-1)
-- Bổ sung 4 cột UI mà `web/src/app/backoffice/permissions/users/page.tsx`
-- (INITIAL_USERS + UserForm) đang dùng nhưng `09_08_permission_management.sql`
-- chưa có. Cộng dồn, nullable, KHÔNG đụng schema gốc 09_08.
-- Idempotent: chạy lại lần 2 không lỗi (IF NOT EXISTS).

ALTER TABLE IF EXISTS backoffice_users ADD COLUMN IF NOT EXISTS staff_code VARCHAR(32);   -- Mã cán bộ
ALTER TABLE IF EXISTS backoffice_users ADD COLUMN IF NOT EXISTS account_code VARCHAR(16); -- Mã TK (0002/000001/...)
ALTER TABLE IF EXISTS backoffice_users ADD COLUMN IF NOT EXISTS department VARCHAR(128);  -- Phòng ban
ALTER TABLE IF EXISTS backoffice_users ADD COLUMN IF NOT EXISTS cccd VARCHAR(32);         -- CCCD

CREATE UNIQUE INDEX IF NOT EXISTS uq_backoffice_users_staff_code
    ON backoffice_users(staff_code) WHERE staff_code IS NOT NULL;
