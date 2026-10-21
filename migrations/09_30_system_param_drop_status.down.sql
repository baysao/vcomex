-- Migration: 09_30_system_param_drop_status.down.sql
-- Description: Khôi phục cột `status` của `system_parameters` (rollback 09_30).
--
-- Idempotent: `ADD COLUMN IF NOT EXISTS` + kiểm `pg_constraint` trước khi thêm
-- CHECK (Postgres không có `ADD CONSTRAINT IF NOT EXISTS`) — đúng mẫu của
-- `09_28_system_parameter_status.up.sql`.
--
-- Giá trị mặc định 'APPROVED': dòng đã có (vd `THAM_SO`) trước khi gỡ vòng duyệt
-- đang hiệu lực ⇒ coi là đã duyệt. Dòng MỚI do handler tạo không còn ghi cột này.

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
