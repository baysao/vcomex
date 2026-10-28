-- 09-66: uq_customer_documents_type_num trước đây là index UNIQ TOÀN CỤC
-- (doc_type, UPPER(doc_number)) không có customer_id. Dev-seed KH
-- CUST-045C000123 đã giữ key (CCCD_FRONT/'') và (CCCD_BACK/'') ⇒ PUT của
-- KH khác mang placeholder documents (doc_number rỗng) duplicate-key 500.
-- Sửa: unique theo từng KH — giữ Within-customer không trùng, cho phép
-- nhiều KH cùng doc_number rỗng (placeholder chưa khai số).
DROP INDEX IF EXISTS uq_customer_documents_type_num;
CREATE UNIQUE INDEX IF NOT EXISTS uq_customer_documents_cust_type_num
  ON customer_documents (customer_id, doc_type, UPPER(doc_number));
