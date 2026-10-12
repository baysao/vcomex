-- Migration 16_02: Bot grid tables per 16-02-PLAN (AC-1).
-- bot_grids: 1 config/bot; bot_levels: levels + intent idempotency key UNIQUE.
-- Idempotent: chạy lại lần 2 không lỗi (IF NOT EXISTS).

CREATE TABLE IF NOT EXISTS bot_grids (
    grid_id       TEXT PRIMARY KEY,
    sub_account_no TEXT NOT NULL,
    symbol        TEXT NOT NULL,
    lower_price   NUMERIC(18,4) NOT NULL CHECK (lower_price > 0),
    upper_price   NUMERIC(18,4) NOT NULL CHECK (upper_price > lower_price),
    grid_count    INT NOT NULL CHECK (grid_count >= 2),
    capital       NUMERIC(18,4) NOT NULL CHECK (capital > 0),
    fee_bps       NUMERIC(18,4) NOT NULL DEFAULT 0 CHECK (fee_bps >= 0),
    target_bps    NUMERIC(18,4) NOT NULL DEFAULT 0 CHECK (target_bps >= 0),
    status        TEXT NOT NULL DEFAULT 'ACTIVE' CHECK (status IN ('ACTIVE','PAUSED','STOPPED')),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS bot_levels (
    grid_id         TEXT NOT NULL REFERENCES bot_grids(grid_id) ON DELETE CASCADE,
    level_idx       INT NOT NULL,
    price           NUMERIC(18,4) NOT NULL,
    side            TEXT NOT NULL CHECK (side IN ('BUY','SELL')),
    quantity        NUMERIC(18,4) NOT NULL CHECK (quantity > 0),
    client_order_id TEXT NOT NULL UNIQUE,
    status          TEXT NOT NULL DEFAULT 'OPEN' CHECK (status IN ('OPEN','FILLED','CANCELED')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (grid_id, level_idx)
);

CREATE INDEX IF NOT EXISTS idx_bot_levels_status ON bot_levels (status);
