-- 09-54 (09_38) DOWN: xoa 2 bang moi + xoa 7 cot them cua authorized_persons.
-- Seed message_templates ZTST-TPL-* van giu (khong phai cua migration nay
-- chi quyen so huu; chi drop neu muon clean). D4 seed an toan bo qua.

-- 1. Xoa bang con.
DROP TABLE IF EXISTS customer_sms_email_regs;
DROP TABLE IF EXISTS customer_signatures;

-- 2. Xoa 7 cot them cua authorized_persons.
ALTER TABLE customer_authorized_persons DROP COLUMN IF EXISTS version_id;
ALTER TABLE customer_authorized_persons DROP COLUMN IF EXISTS expiry_date;
ALTER TABLE customer_authorized_persons DROP COLUMN IF EXISTS effective_date;
ALTER TABLE customer_authorized_persons DROP COLUMN IF EXISTS id_issue_date;
ALTER TABLE customer_authorized_persons DROP COLUMN IF EXISTS id_issue_place;
ALTER TABLE customer_authorized_persons DROP COLUMN IF EXISTS address;
ALTER TABLE customer_authorized_persons DROP COLUMN IF EXISTS phone_number;

-- 3. (Optional) Xoa seed templates — chi neu clean truong hop muon.
-- DELETE FROM message_templates WHERE template_code IN ('SMS_THONG_BAO', 'EMAIL_THONG_BAO');
