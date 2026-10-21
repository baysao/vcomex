-- Migration 09_28: thêm `status` (maker-checker) cho `system_parameters`.
--
-- VÌ SAO: màn `params/system` phải hiển thị CỘT "Trạng thái" có thật, và luồng
-- maker-checker của tham số hệ thống phải chặn "sửa thẳng giá trị đang chạy".
-- Trước 09_28, `system_parameters` không có cột trạng thái: mọi lần SaveSystemParam
-- đều ghi đè giá trị đang hiệu lực ngay, không có bước duyệt (khác
-- `branches`/`functional_groups` đã có PENDING/APPROVED).
--
-- GIÁ TRỊ: chỉ hai trạng thái, đúng ngữ nghĩa dùng ở UI + CHECK ở DB:
--   PENDING  — vừa tạo/sửa, chờ người khác duyệt
--   APPROVED — đã duyệt, là giá trị đang hiệu lực
--
-- DEFAULT 'APPROVED' cho dòng đã có: các tham số đang chạy (seed 09_09) đã
-- được coi là hiệu lực từ trước; gán PENDING cho chúng sẽ khoá nhầm giá trị
-- đang dùng. Dòng MỚI do handler tạo luôn set 'PENDING' tường minh.
--
-- IDEMPOTENT: `ADD COLUMN IF NOT EXISTS` + kiểm tra `pg_constraint` trước khi
-- thêm CHECK (Postgres không có `ADD CONSTRAINT IF NOT EXISTS`).
-- Rollback: `09_28_system_parameter_status.down.sql` xoá constraint rồi cột.

ALTER TABLE system_parameters
    ADD COLUMN IF NOT EXISTS status VARCHAR(20) NOT NULL DEFAULT 'APPROVED';

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'system_parameters_status_check'
    ) THEN
        ALTER TABLE system_parameters
            ADD CONSTRAINT system_parameters_status_check
            CHECK (status IN ('PENDING', 'APPROVED'));
    END IF;
END $$;
