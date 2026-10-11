-- 07-36: Thêm cột SACT credentials vào bảng users
-- Dùng để lưu trữ credentials SACT để đặt lệnh qua SACT Gateway

ALTER TABLE users ADD COLUMN IF NOT EXISTS sact_username VARCHAR(50);
ALTER TABLE users ADD COLUMN IF NOT EXISTS sact_password_hash VARCHAR(255);
ALTER TABLE users ADD COLUMN IF NOT EXISTS sact_access_token TEXT;
ALTER TABLE users ADD COLUMN IF NOT EXISTS sact_refresh_token TEXT;
ALTER TABLE users ADD COLUMN IF NOT EXISTS sact_token_expiry TIMESTAMPTZ;
ALTER TABLE users ADD COLUMN IF NOT EXISTS sact_account_id VARCHAR(50);

-- Index để tra cứu nhanh theo sact_username (unique)
CREATE UNIQUE INDEX IF NOT EXISTS uq_users_sact_username ON users (sact_username) WHERE sact_username IS NOT NULL;

COMMENT ON COLUMN users.sact_username IS '07-36: SACT username để đăng nhập SACT Gateway';
COMMENT ON COLUMN users.sact_password_hash IS '07-36: Hash mật khẩu SACT (bcrypt)';
COMMENT ON COLUMN users.sact_access_token IS '07-36: SACT OAuth access token';
COMMENT ON COLUMN users.sact_refresh_token IS '07-36: SACT OAuth refresh token';
COMMENT ON COLUMN users.sact_token_expiry IS '07-36: Thời điểm hết hạn access token SACT';
COMMENT ON COLUMN users.sact_account_id IS '07-36: SACT account ID (từ /trade/accounts)';