CREATE TABLE IF NOT EXISTS customer_signature (
    id VARCHAR(64) PRIMARY KEY,
    customer_id VARCHAR(64) NOT NULL REFERENCES customers(customer_id) ON DELETE CASCADE,
    doc_type VARCHAR(32) NOT NULL DEFAULT 'SIGNATURE',
    image_path TEXT NOT NULL,
    uploaded_at TIMESTAMPTZ,
    version_id INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);