-- Rollback cho 09_20_auth_revoked_tokens.up.sql.
-- Chỉ gỡ những gì up.sql thêm; không đụng bảng khác.

DROP INDEX IF EXISTS idx_revoked_tokens_expires;
DROP TABLE IF EXISTS revoked_tokens;
