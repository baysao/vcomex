-- Migration 09_29: mở rộng CHECK `system_parameters_status_check` cho phép
-- `PENDING_DELETE` — trạng thái "đã gửi yêu cầu xoá, chờ người khác duyệt".
--
-- VÌ SAO: 09-32 thêm nút XOA cho màn `params/system`. Xoá theo maker-checker
-- không được xoá ngay: người bấm chỉ gửi YÊU CẦU (dòng chuyển
-- `PENDING_DELETE`, vẫn còn trong bảng), người KHÁC duyệt mới xoá thật.
-- CHECK 2 giá trị của 09_28 sẽ chặn ghi trạng thái thứ ba này.
--
-- GIÁ TRỊ (3):
--   PENDING        — vừa tạo/sửa, chờ duyệt
--   APPROVED       — đã duyệt, đang hiệu lực
--   PENDING_DELETE — chờ duyệt xoá; duyệt ⇒ dòng biến mất, sửa lại ⇒ về PENDING
--
-- IDEMPOTENT: Postgres không có `ADD CONSTRAINT IF NOT EXISTS` — kiểm tra
-- `pg_get_constraintdef` trước khi DROP/ADD (chạy lại lần 2 là no-op).
-- Rollback: `09_29_system_parameter_status_delete.down.sql` chuyển các dòng
-- PENDING_DELETE về APPROVED rồi dựng lại CHECK 2 giá trị.

DO $$
DECLARE
    cdef TEXT;
BEGIN
    SELECT pg_get_constraintdef(oid) INTO cdef
    FROM pg_constraint
    WHERE conname = 'system_parameters_status_check'
      AND conrelid = 'system_parameters'::regclass;

    IF cdef IS NULL THEN
        ALTER TABLE system_parameters
            ADD CONSTRAINT system_parameters_status_check
            CHECK (status IN ('PENDING', 'APPROVED', 'PENDING_DELETE'));
    ELSIF cdef NOT LIKE '%PENDING_DELETE%' THEN
        ALTER TABLE system_parameters
            DROP CONSTRAINT system_parameters_status_check;
        ALTER TABLE system_parameters
            ADD CONSTRAINT system_parameters_status_check
            CHECK (status IN ('PENDING', 'APPROVED', 'PENDING_DELETE'));
    END IF;
END $$;
