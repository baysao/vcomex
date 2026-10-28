CREATE TABLE IF NOT EXISTS customer_trading_terms (
    id VARCHAR(64) PRIMARY KEY,
    customer_id VARCHAR(64) NOT NULL REFERENCES customers(customer_id) ON DELETE CASCADE,
    agreed_terms BOOLEAN NOT NULL DEFAULT FALSE,
    agreed_privacy BOOLEAN NOT NULL DEFAULT FALSE,
    agreed_mxv_sharing BOOLEAN NOT NULL DEFAULT FALSE,
    effective_date DATE,
    expiry_date DATE,
    version_id INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
