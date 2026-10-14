-- Migration 15_01: correlation registry cho spread (EPC-11).
-- Chi THEM bang (option-a): khong dung bang cu.
-- DUNG CREATE TABLE TRAN (khong IF NOT EXISTS): drift phai no len, xem 07_19.

CREATE TABLE spread_pairs (
    pair_id            TEXT PRIMARY KEY,
    leg_a_contract     TEXT NOT NULL,
    leg_b_contract     TEXT NOT NULL,
    correlation_ratio  NUMERIC(7,6) NOT NULL CHECK (correlation_ratio >= 0 AND correlation_ratio <= 1),
    offset_method      TEXT NOT NULL CHECK (offset_method IN ('MAX_LEG','SUM_DISCOUNT')),
    status             TEXT NOT NULL CHECK (status IN ('DRAFT','PENDING_APPROVAL','ACTIVE','SUSPENDED')),
    maker_id           TEXT NOT NULL,
    checker_id         TEXT NOT NULL,
    version_id         BIGINT NOT NULL DEFAULT 1,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (leg_a_contract <> leg_b_contract),
    UNIQUE (leg_a_contract, leg_b_contract)
);

CREATE TABLE spread_pair_approvals (
    approval_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    pair_id     TEXT NOT NULL REFERENCES spread_pairs (pair_id) ON DELETE CASCADE,
    action      TEXT NOT NULL CHECK (action IN ('CREATE','UPDATE','SUSPEND')),
    maker_id    TEXT NOT NULL,
    checker_id  TEXT NOT NULL,
    decided_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    note        TEXT NOT NULL DEFAULT ''
);

CREATE INDEX idx_spread_pairs_status ON spread_pairs (status);
CREATE INDEX idx_spread_pairs_legs ON spread_pairs (leg_a_contract, leg_b_contract);
