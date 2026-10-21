-- Rollback 09_29: khôi phục CHECK 2 giá trị (PENDING/APPROVED).
--
-- Dòng PENDING_DELETE là bản APPROVED đang hiệu lực trước khi có yêu cầu xoá
-- (yêu cầu chưa được duyệt nghĩa là chưa có gì bị thay đổi) ⇒ chuyển về
-- APPROVED trước, nếu không CHECK mới sẽ nổ.
-- Chạy lại được nhiều lần (UPDATE no-op, DROP IF EXISTS, ADD lại cùng shape).

UPDATE system_parameters
   SET status = 'APPROVED'
 WHERE status = 'PENDING_DELETE';

ALTER TABLE system_parameters
    DROP CONSTRAINT IF EXISTS system_parameters_status_check;

ALTER TABLE system_parameters
    ADD CONSTRAINT system_parameters_status_check
    CHECK (status IN ('PENDING', 'APPROVED'));
