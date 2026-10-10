-- 07-36: Add unique constraint on users.username for ON CONFLICT support in UpsertSACTUser
-- The existing unique index on LOWER(username) doesn't satisfy ON CONFLICT (username)
-- which requires a unique constraint/index on the exact column.

CREATE UNIQUE INDEX IF NOT EXISTS uq_users_username ON users (username);

COMMENT ON INDEX uq_users_username IS '07-36: unique constraint on username for ON CONFLICT support in UpsertSACTUser';