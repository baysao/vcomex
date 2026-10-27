CREATE TABLE IF NOT EXISTS customer_sms_email (
    id VARCHAR(64) PRIMARY KEY,
    customer_id VARCHAR(64) NOT NULL REFERENCES customers(customer_id) ON DELETE CASCADE,
    channel VARCHAR(16) NOT NULL CHECK (channel IN ('SMS','EMAIL')),
    template_code VARCHAR(64),
    recipient VARCHAR(255),
    content TEXT,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    version_id INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);