-- Migration 16_05: Copy-trade tables per 16-05-PLAN (Task 1).
-- copy_masters: master paper + maker/checker duyệt (không tự duyệt — EnforceSoD ở service).
-- copy_subscriptions: follower sub + mode RATIO/FIXED + guard params + HWM/skips state.
-- copy_broadcasts: master intent → follower legs (client_order_id UNIQUE = idempotency key).
-- DÙNG CREATE TABLE TRẦN (không IF NOT EXISTS): drift phải nổ lên, xem 07_19.

CREATE TABLE copy_masters (
    master_id       TEXT PRIMARY KEY,
    owner_sub_no    TEXT NOT NULL,
    strategy_id     TEXT NOT NULL,
    symbol          TEXT NOT NULL,
    status          TEXT NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING','APPROVED','PAUSED','RETIRED')),
    maker_id        TEXT NOT NULL,
    checker_id      TEXT NOT NULL DEFAULT '',
    risk_score      NUMERIC(18,4) NOT NULL DEFAULT 0 CHECK (risk_score >= 0),
    version_id      BIGINT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE copy_subscriptions (
    sub_id              TEXT PRIMARY KEY,
    master_id           TEXT NOT NULL REFERENCES copy_masters (master_id) ON DELETE CASCADE,
    follower_sub_no     TEXT NOT NULL,
    mode                TEXT NOT NULL CHECK (mode IN ('RATIO','FIXED')),
    amount              NUMERIC(18,4) NOT NULL CHECK (amount > 0),
    equity              NUMERIC(18,4) NOT NULL DEFAULT 0 CHECK (equity >= 0),
    max_slippage_bps    NUMERIC(18,4) NOT NULL DEFAULT 50 CHECK (max_slippage_bps >= 0),
    csl_pct             NUMERIC(18,4) NOT NULL DEFAULT 0 CHECK (csl_pct >= 0),
    hwm                 NUMERIC(18,4) NOT NULL DEFAULT 0,
    consecutive_skips   INT NOT NULL DEFAULT 0 CHECK (consecutive_skips >= 0),
    paused              BOOLEAN NOT NULL DEFAULT FALSE,
    detached            BOOLEAN NOT NULL DEFAULT FALSE,
    version_id          BIGINT NOT NULL DEFAULT 1,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (master_id, follower_sub_no)
);

CREATE TABLE copy_broadcasts (
    id                  BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    master_intent_id    TEXT NOT NULL,
    master_id           TEXT NOT NULL REFERENCES copy_masters (master_id) ON DELETE CASCADE,
    follower_sub_no     TEXT NOT NULL,
    follower_client_order_id TEXT NOT NULL UNIQUE,
    side                TEXT NOT NULL CHECK (side IN ('BUY','SELL')),
    quantity            BIGINT NOT NULL CHECK (quantity > 0),
    master_price        NUMERIC(18,4) NOT NULL CHECK (master_price > 0),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_copy_subs_master ON copy_subscriptions (master_id);
CREATE INDEX idx_copy_broadcasts_intent ON copy_broadcasts (master_intent_id);
