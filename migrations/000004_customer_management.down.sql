-- ==============================================================================
-- FCom Trading Platform - PostgreSQL DDL Migration
-- Migration: 000004_customer_management.down.sql
-- Domain: Customer Management (Rollback)
-- ==============================================================================

DROP TABLE IF EXISTS customer_commodity_registrations CASCADE;
DROP TABLE IF EXISTS customer_online_services CASCADE;
DROP TABLE IF EXISTS customer_authorized_persons CASCADE;
DROP TABLE IF EXISTS customer_bank_accounts CASCADE;
DROP TABLE IF EXISTS customer_documents CASCADE;

ALTER TABLE sub_accounts DROP COLUMN IF EXISTS account_sub_type;
ALTER TABLE sub_accounts DROP COLUMN IF EXISTS account_type;
ALTER TABLE sub_accounts DROP COLUMN IF EXISTS customer_id;

ALTER TABLE customers DROP COLUMN IF EXISTS version_id;
ALTER TABLE customers DROP COLUMN IF EXISTS reject_reason;
ALTER TABLE customers DROP COLUMN IF EXISTS rejected_at;
ALTER TABLE customers DROP COLUMN IF EXISTS approved_at;
ALTER TABLE customers DROP COLUMN IF EXISTS checker_id;
ALTER TABLE customers DROP COLUMN IF EXISTS maker_id;
ALTER TABLE customers DROP COLUMN IF EXISTS marital_status;
ALTER TABLE customers DROP COLUMN IF EXISTS mailing_address;
ALTER TABLE customers DROP COLUMN IF EXISTS nationality;
ALTER TABLE customers DROP COLUMN IF EXISTS customer_code;
