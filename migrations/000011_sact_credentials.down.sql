-- 07-36: Rollback cột SACT credentials

DROP INDEX IF EXISTS uq_users_sact_username;
ALTER TABLE users DROP COLUMN IF EXISTS sact_username;
ALTER TABLE users DROP COLUMN IF EXISTS sact_password_hash;
ALTER TABLE users DROP COLUMN IF EXISTS sact_access_token;
ALTER TABLE users DROP COLUMN IF EXISTS sact_refresh_token;
ALTER TABLE users DROP COLUMN IF EXISTS sact_token_expiry;
ALTER TABLE users DROP COLUMN IF EXISTS sact_account_id;