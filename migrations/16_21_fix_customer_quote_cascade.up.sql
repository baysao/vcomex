-- Migration 16_21: khôi phục ON DELETE CASCADE cho các FK đã được khai báo CASCADE
-- nhưng DB dev lại đang ở NO ACTION (drift).
--
-- VÌ SAO có drift: các volume dev được tạo trước khi file migration thêm CASCADE,
-- và `CREATE TABLE IF NOT EXISTS` KHÔNG sửa được FK của bảng đã tồn tại. Vì file
-- migration cũ đã nằm trong `schema_migrations`, sửa file không bao giờ chạy lại —
-- nên phải có một migration tiến mới (đúng bài học 07_19: drift phải nổ lên, không
-- im lặng bỏ qua).
--
-- Nguồn khai báo gốc:
--   * migrations/000004_customer_management.up.sql — 5 bảng con của `customers`.
--   * migrations/07_market_data_quotes.up.sql — `contract_quotes` → `contracts`.
-- Các FK `sub_accounts`/`trading_accounts` → `customers` VẪN là RESTRICT theo thiết
-- kế (000004 dòng 90) nên KHÔNG đụng tới.
--
-- IDEMPOTENT: DROP CONSTRAINT IF EXISTS rồi ADD lại với CASCADE ⇒ chạy trên DB đã
-- đúng (đã CASCADE) vẫn cho kết quả CASCADE, không lỗi "constraint already exists".

ALTER TABLE customer_documents
    DROP CONSTRAINT IF EXISTS customer_documents_customer_id_fkey,
    ADD CONSTRAINT customer_documents_customer_id_fkey
        FOREIGN KEY (customer_id) REFERENCES customers (customer_id) ON DELETE CASCADE;

ALTER TABLE customer_bank_accounts
    DROP CONSTRAINT IF EXISTS customer_bank_accounts_customer_id_fkey,
    ADD CONSTRAINT customer_bank_accounts_customer_id_fkey
        FOREIGN KEY (customer_id) REFERENCES customers (customer_id) ON DELETE CASCADE;

ALTER TABLE customer_authorized_persons
    DROP CONSTRAINT IF EXISTS customer_authorized_persons_customer_id_fkey,
    ADD CONSTRAINT customer_authorized_persons_customer_id_fkey
        FOREIGN KEY (customer_id) REFERENCES customers (customer_id) ON DELETE CASCADE;

ALTER TABLE customer_online_services
    DROP CONSTRAINT IF EXISTS customer_online_services_customer_id_fkey,
    ADD CONSTRAINT customer_online_services_customer_id_fkey
        FOREIGN KEY (customer_id) REFERENCES customers (customer_id) ON DELETE CASCADE;

ALTER TABLE customer_commodity_registrations
    DROP CONSTRAINT IF EXISTS customer_commodity_registrations_customer_id_fkey,
    ADD CONSTRAINT customer_commodity_registrations_customer_id_fkey
        FOREIGN KEY (customer_id) REFERENCES customers (customer_id) ON DELETE CASCADE;

ALTER TABLE contract_quotes
    DROP CONSTRAINT IF EXISTS fk_contract_quotes_contract,
    ADD CONSTRAINT fk_contract_quotes_contract
        FOREIGN KEY (contract_code) REFERENCES contracts (contract_code) ON DELETE CASCADE;
