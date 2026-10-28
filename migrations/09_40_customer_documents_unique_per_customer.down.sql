DROP INDEX IF EXISTS uq_customer_documents_cust_type_num;
CREATE UNIQUE INDEX IF NOT EXISTS uq_customer_documents_type_num
  ON customer_documents (doc_type, UPPER(doc_number));
