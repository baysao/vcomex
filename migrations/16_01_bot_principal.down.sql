-- Rollback cho 16_01_bot_principal.up.sql.

DROP INDEX IF EXISTS idx_bot_principals_sub;
DROP TABLE IF EXISTS bot_principals;
