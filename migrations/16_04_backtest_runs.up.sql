-- Migration 16_04: Backtest runs + fills per 16-04-PLAN (AC-2/AC-3).
-- backtest_runs: 1 run = config snapshot versioned + result tóm tắt (immutable, chỉ INSERT).
-- backtest_fills: fills mô phỏng theo bar_index (không phải venue fill).
-- DÙNG CREATE TABLE TRẦN (không IF NOT EXISTS): drift phải nổ lên, xem 07_19.

CREATE TABLE backtest_runs (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    strategy_id     TEXT NOT NULL,
    sub_account_no  TEXT NOT NULL,
    symbol          TEXT NOT NULL,
    timeframe       TEXT NOT NULL,
    started_at      TIMESTAMPTZ NOT NULL,
    ended_at        TIMESTAMPTZ NOT NULL,
    config_json     JSONB NOT NULL,
    result_json     JSONB NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    version_id      BIGINT NOT NULL DEFAULT 1,
    created_by      TEXT NOT NULL DEFAULT ''
);

CREATE TABLE backtest_fills (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    run_id      BIGINT NOT NULL REFERENCES backtest_runs (id) ON DELETE CASCADE,
    bar_index   INT NOT NULL CHECK (bar_index >= 0),
    order_id    TEXT NOT NULL,
    side        TEXT NOT NULL CHECK (side IN ('BUY','SELL')),
    quantity    NUMERIC(18,4) NOT NULL CHECK (quantity > 0),
    price       NUMERIC(18,4) NOT NULL CHECK (price > 0),
    fee         NUMERIC(18,4) NOT NULL DEFAULT 0 CHECK (fee >= 0),
    filled_at   TIMESTAMPTZ NOT NULL,
    version_id  BIGINT NOT NULL DEFAULT 1
);

CREATE INDEX idx_backtest_runs_strategy ON backtest_runs (strategy_id, created_at DESC);
CREATE INDEX idx_backtest_fills_run ON backtest_fills (run_id, bar_index);
