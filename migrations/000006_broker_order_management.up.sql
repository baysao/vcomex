-- Migration 000006: Broker Order Management (HDSD 2.5)

CREATE TABLE IF NOT EXISTS broker_orders (
    order_id VARCHAR(64) PRIMARY KEY,
    sub_account_no VARCHAR(32) NOT NULL,
    customer_id VARCHAR(64) NOT NULL,
    side VARCHAR(10) NOT NULL CHECK (side IN ('BUY', 'SELL')),
    order_type VARCHAR(10) NOT NULL CHECK (order_type IN ('LO', 'MKT', 'STP', 'STL')),
    contract_code VARCHAR(32) NOT NULL,
    quantity INT NOT NULL CHECK (quantity > 0),
    price NUMERIC(18, 4) DEFAULT 0.0000,
    stop_price NUMERIC(18, 4) DEFAULT 0.0000,
    time_in_force VARCHAR(10) NOT NULL DEFAULT 'DAY' CHECK (time_in_force IN ('DAY', 'GTC', 'IOC', 'FOK')),
    status VARCHAR(32) NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'APPROVED', 'REJECTED', 'SENT', 'PARTIAL', 'FILLED', 'CANCELLED', 'EXPIRED')),
    maker_id VARCHAR(64) NOT NULL,
    checker_id VARCHAR(64),
    approved_at TIMESTAMPTZ,
    rejected_at TIMESTAMPTZ,
    reject_reason TEXT,
    order_engine_id VARCHAR(64),
    version_id INT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS order_modifications (
    id BIGSERIAL PRIMARY KEY,
    order_id VARCHAR(64) NOT NULL REFERENCES broker_orders(order_id) ON DELETE CASCADE,
    action VARCHAR(20) NOT NULL CHECK (action IN ('CANCEL', 'MODIFY')),
    original_quantity INT NOT NULL,
    new_quantity INT,
    original_price NUMERIC(18, 4),
    new_price NUMERIC(18, 4),
    original_stop_price NUMERIC(18, 4),
    new_stop_price NUMERIC(18, 4),
    status VARCHAR(32) NOT NULL DEFAULT 'PENDING',
    maker_id VARCHAR(64) NOT NULL,
    checker_id VARCHAR(64),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS position_closures (
    id BIGSERIAL PRIMARY KEY,
    sub_account_no VARCHAR(32) NOT NULL,
    contract_code VARCHAR(32) NOT NULL,
    long_qty INT NOT NULL DEFAULT 0,
    short_qty INT NOT NULL DEFAULT 0,
    close_long_qty INT NOT NULL DEFAULT 0,
    close_short_qty INT NOT NULL DEFAULT 0,
    action_type VARCHAR(20) NOT NULL CHECK (action_type IN ('CLOSE', 'REVERSE')),
    status VARCHAR(32) NOT NULL DEFAULT 'COMPLETED',
    maker_id VARCHAR(64) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS order_matches (
    match_id VARCHAR(64) PRIMARY KEY,
    order_id VARCHAR(64) NOT NULL REFERENCES broker_orders(order_id),
    sub_account_no VARCHAR(32) NOT NULL,
    contract_code VARCHAR(32) NOT NULL,
    side VARCHAR(10) NOT NULL,
    quantity INT NOT NULL,
    price NUMERIC(18, 4) NOT NULL,
    fee NUMERIC(18, 4) NOT NULL DEFAULT 0.0000,
    matched_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_broker_orders_sub_acc_status ON broker_orders(sub_account_no, status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_broker_orders_pending_approval ON broker_orders(status) WHERE status = 'PENDING';
CREATE INDEX IF NOT EXISTS idx_order_matches_sub_account ON order_matches(sub_account_no, matched_at DESC);
