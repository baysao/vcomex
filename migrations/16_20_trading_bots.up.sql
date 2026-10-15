-- Migration 16_20: Trading-bots backend foundation per 16-20-PLAN (Task 1).
-- trading_bot_instances: paper-only bot (paper CHECK khóa tầng schema).
-- trading_bot_fills: fills mô phỏng, code UNIQUE = idempotency key.
-- DÙNG CREATE TABLE TRẦN (không IF NOT EXISTS): drift phải nổ lên, xem 07_19.

CREATE TABLE trading_bot_instances (
    id              TEXT PRIMARY KEY,
    owner_sub_no    TEXT NOT NULL,
    type            TEXT NOT NULL CHECK (type IN ('futures-grid','snowball','dca-futures','arbitrage','twap-futures')),
    symbol          TEXT NOT NULL,
    direction       TEXT NOT NULL,
    leverage_x      INT NOT NULL CHECK (leverage_x > 0),
    params          JSONB NOT NULL,
    capital         NUMERIC(18,4) NOT NULL CHECK (capital > 0),
    status          TEXT NOT NULL DEFAULT 'DRAFT' CHECK (status IN ('DRAFT','RUNNING','PAUSED','STOPPED')),
    paper           BOOLEAN NOT NULL DEFAULT TRUE CHECK (paper = TRUE),
    version_id      BIGINT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE trading_bot_fills (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    instance_id     TEXT NOT NULL REFERENCES trading_bot_instances (id) ON DELETE CASCADE,
    code            TEXT NOT NULL UNIQUE,
    side            TEXT NOT NULL CHECK (side IN ('BUY','SELL')),
    price           NUMERIC(18,4) NOT NULL CHECK (price > 0),
    qty             NUMERIC(18,4) NOT NULL CHECK (qty > 0),
    fee             NUMERIC(18,4) NOT NULL DEFAULT 0 CHECK (fee >= 0),
    simulated       BOOLEAN NOT NULL DEFAULT TRUE,
    filled_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_trading_bots_owner ON trading_bot_instances (owner_sub_no, status);
CREATE INDEX idx_trading_bot_fills_instance ON trading_bot_fills (instance_id);
