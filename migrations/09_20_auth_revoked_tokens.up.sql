-- Migration 09_20: Auth revoked tokens per 09-20-PLAN (AC-1/AC-3)
-- Denylist cho token phiên đã logout. Chỉ lưu SHA-256 hash (TEXT 64),
-- KHÔNG lưu token thô — DB leak không lộ phiên đang dùng.
-- Idempotent: chạy lại lần 2 không lỗi (IF NOT EXISTS).

CREATE TABLE IF NOT EXISTS revoked_tokens (
    token_hash TEXT PRIMARY KEY,
    revoked_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_revoked_tokens_expires
    ON revoked_tokens(expires_at);
