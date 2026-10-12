-- Migration 16_01: Bot principals per 16-01-PLAN (AC-1, U2 = service account).
-- Principal trade-only, gắn 1 sub_account, revoke một lệnh (revoked_at).
-- Idempotent: chạy lại lần 2 không lỗi (IF NOT EXISTS).

CREATE TABLE IF NOT EXISTS bot_principals (
    principal_id  TEXT PRIMARY KEY,
    name          TEXT NOT NULL UNIQUE,
    scopes        TEXT NOT NULL DEFAULT 'trade' CHECK (scopes IN ('trade')),
    sub_account_no TEXT NOT NULL,
    revoked_at    TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_bot_principals_sub ON bot_principals (sub_account_no);
