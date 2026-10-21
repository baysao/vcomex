-- Rollback 16_21: trả các FK về ON DELETE NO ACTION — đúng trạng thái quan sát
-- được trước khi vá (drift). Không khôi phục CASCADE ở đây vì CASCADE mới chính là
-- thứ được thêm vào; down phải đưa DB về trạng thái trước migration.

ALTER TABLE customer_documents
    DROP CONSTRAINT IF EXISTS customer_documents_customer_id_fkey,
    ADD CONSTRAINT customer_documents_customer_id_fkey
        FOREIGN KEY (customer_id) REFERENCES customers (customer_id) ON DELETE NO ACTION;

ALTER TABLE customer_bank_accounts
    DROP CONSTRAINT IF EXISTS customer_bank_accounts_customer_id_fkey,
    ADD CONSTRAINT customer_bank_accounts_customer_id_fkey
        FOREIGN KEY (customer_id) REFERENCES customers (customer_id) ON DELETE NO ACTION;

ALTER TABLE customer_authorized_persons
    DROP CONSTRAINT IF EXISTS customer_authorized_persons_customer_id_fkey,
    ADD CONSTRAINT customer_authorized_persons_customer_id_fkey
        FOREIGN KEY (customer_id) REFERENCES customers (customer_id) ON DELETE NO ACTION;

ALTER TABLE customer_online_services
    DROP CONSTRAINT IF EXISTS customer_online_services_customer_id_fkey,
    ADD CONSTRAINT customer_online_services_customer_id_fkey
        FOREIGN KEY (customer_id) REFERENCES customers (customer_id) ON DELETE NO ACTION;

ALTER TABLE customer_commodity_registrations
    DROP CONSTRAINT IF EXISTS customer_commodity_registrations_customer_id_fkey,
    ADD CONSTRAINT customer_commodity_registrations_customer_id_fkey
        FOREIGN KEY (customer_id) REFERENCES customers (customer_id) ON DELETE NO ACTION;

ALTER TABLE contract_quotes
    DROP CONSTRAINT IF EXISTS fk_contract_quotes_contract,
    ADD CONSTRAINT fk_contract_quotes_contract
        FOREIGN KEY (contract_code) REFERENCES contracts (contract_code) ON DELETE NO ACTION;
