-- 09-54 (09_38): bang con cua customer cho 8 tab Thong tin chi tiet
-- (HDSD §2.4.1) — customer_signatures, customer_sms_email_regs + bo sung
-- cot cho customer_authorized_persons + seed 2 message_templates (D4).
--
-- ADDITIVE: khong sua bang da co tru authorized_persons (them cot moi),
-- khong cham customer_documents.doc_type (F13: da la VARCHAR).
--
-- V?:
--   customer_signatures        - anh chu ky (upload disk + URL)
--   customer_sms_email_regs    - dang ky nhan SMS/Email (FK message_templates)
--   customer_authorized_persons + phone_number, address, id_issue_place,
--     id_issue_date, effective_date, expiry_date, version_id
--
-- IDEMPOTENT: CREATE TABLE IF NOT EXISTS / ALTER ADD COLUMN IF NOT EXISTS /
-- CREATE INDEX IF NOT EXISTS / INSERT ON CONFLICT DO NOTHING.
-- Rollback: 09_38_customer_subentities.down.sql.

-- 1. Bang chu ky.
CREATE TABLE IF NOT EXISTS customer_signatures (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    customer_id VARCHAR(30) NOT NULL REFERENCES customers(customer_id) ON DELETE CASCADE,
    image_url VARCHAR(500) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    version_id INT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);

CREATE INDEX IF NOT EXISTS idx_customer_signatures_cust_id
    ON customer_signatures (customer_id);

-- 2. Bang dang ky nhan SMS/Email.
CREATE TABLE IF NOT EXISTS customer_sms_email_regs (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    customer_id VARCHAR(30) NOT NULL REFERENCES customers(customer_id) ON DELETE CASCADE,
    template_code VARCHAR(64) NOT NULL REFERENCES message_templates(template_code),
    template_name VARCHAR(255) NOT NULL,
    channel VARCHAR(32) NOT NULL,
    period VARCHAR(20) NOT NULL DEFAULT 'Thang',
    has_fee BOOLEAN NOT NULL DEFAULT FALSE,
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    version_id INT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);

CREATE INDEX IF NOT EXISTS idx_customer_sms_email_regs_cust_id
    ON customer_sms_email_regs (customer_id);

-- 3. Bo sung cot cho customer_authorized_persons (7 cot cu giu nguyen).
ALTER TABLE customer_authorized_persons
    ADD COLUMN IF NOT EXISTS phone_number VARCHAR(30);

ALTER TABLE customer_authorized_persons
    ADD COLUMN IF NOT EXISTS address VARCHAR(500);

ALTER TABLE customer_authorized_persons
    ADD COLUMN IF NOT EXISTS id_issue_place VARCHAR(200);

ALTER TABLE customer_authorized_persons
    ADD COLUMN IF NOT EXISTS id_issue_date DATE;

ALTER TABLE customer_authorized_persons
    ADD COLUMN IF NOT EXISTS effective_date DATE;

ALTER TABLE customer_authorized_persons
    ADD COLUMN IF NOT EXISTS expiry_date DATE;

ALTER TABLE customer_authorized_persons
    ADD COLUMN IF NOT EXISTS version_id INT NOT NULL DEFAULT 1;

-- 4. Seed 2 message_templates (D4) — chi khi chua co (idempotent).
INSERT INTO message_templates
    (id, template_code, template_name, channel, subject, content, variables, status, maker_id, checker_id)
VALUES
    ('ZTST-TPL-SMS', 'SMS_THONG_BAO', 'Thong bao SMS', 'SMS', NULL,
     'FCOM: { noi_dung }', '[]'::jsonb, 'ACTIVE', 'system', NULL),
    ('ZTST-TPL-EMAIL', 'EMAIL_THONG_BAO', 'Thong bao Email', 'EMAIL', 'Thong bao FCOM',
     'FCOM: { noi_dung }', '[]'::jsonb, 'ACTIVE', 'system', NULL)
ON CONFLICT (template_code) DO NOTHING;
