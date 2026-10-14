-- Migration 16_13: ledger fills + realized-points + snapshots cho engine metric
-- master (16-13-PLAN Task 1). Chỉ THÊM bảng (option-a): không đụng bảng cũ.
-- DÙNG CREATE TABLE TRẦN (không IF NOT EXISTS): drift phải nổ lên, xem 07_19.

CREATE TABLE master_fills (
    intent_id       TEXT PRIMARY KEY,
    master_id       TEXT NOT NULL REFERENCES copy_masters (master_id) ON DELETE CASCADE,
    symbol          TEXT NOT NULL,
    side            TEXT NOT NULL CHECK (side IN ('BUY','SELL')),
    lots            BIGINT NOT NULL CHECK (lots > 0),
    price           NUMERIC(18,4) NOT NULL CHECK (price > 0),
    matched_lots    BIGINT NOT NULL DEFAULT 0 CHECK (matched_lots >= 0),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE master_realized (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    master_id       TEXT NOT NULL REFERENCES copy_masters (master_id) ON DELETE CASCADE,
    symbol          TEXT NOT NULL,
    close_intent_id TEXT NOT NULL,
    open_intent_id  TEXT NOT NULL,
    points          NUMERIC(18,4) NOT NULL,
    lots            BIGINT NOT NULL CHECK (lots > 0),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (close_intent_id, open_intent_id)
);

CREATE TABLE master_equity_snaps (
    master_id       TEXT NOT NULL REFERENCES copy_masters (master_id) ON DELETE CASCADE,
    day             DATE NOT NULL,
    cum_points      NUMERIC(18,4) NOT NULL,
    PRIMARY KEY (master_id, day)
);

CREATE INDEX idx_master_fills_master ON master_fills (master_id, symbol, created_at);
CREATE INDEX idx_master_realized_master ON master_realized (master_id, created_at);
