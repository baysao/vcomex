-- Migration: 09_30_system_param_drop_status.up.sql
-- Description: Gỡ cột `status` khỏi `system_parameters` — bỏ luồng maker-checker
-- (GD 9998) của tham số hệ thống theo yêu cầu user (09-34).
--
-- VÌ SAO: `09_28` thêm cột `status` (PENDING/APPROVED) + `09_29` mở thêm
-- PENDING_DELETE để dựng vòng "tạo/sửa/xoá → chờ duyệt". Sau khi gỡ vòng duyệt:
--   - tạo/sửa ⇒ ghi thẳng giá trị đang hiệu lực (không còn "chờ duyệt");
--   - xoá ⇒ xoá vật lý (không còn "chờ duyệt xoá").
-- ⇒ cột `status` KHÔNG còn giá trị nào để mang ⇒ bỏ hẳn thay vì giữ một cột
-- chỉ chứa được 'APPROVED' (trạng thái chết, gây hiểu nhầm khi đọc schema).
--
-- `DROP COLUMN` kéo theo CHECK của cột (`system_parameters_status_check`) nên
-- không cần DROP constraint riêng. Idempotent: `DROP COLUMN IF EXISTS`.
--
-- DỮ LIỆU: `DROP COLUMN` KHÔNG xoá dòng nào — dòng dev `THAM_SO` giữ nguyên
-- `param_value` (Shared Dev Seed Rule).
--
-- Rollback: `09_30_system_param_drop_status.down.sql` thêm lại cột + CHECK
-- 2 giá trị (PENDING, APPROVED) theo mẫu idempotent của `09_28`.

ALTER TABLE system_parameters
    DROP COLUMN IF EXISTS status;
