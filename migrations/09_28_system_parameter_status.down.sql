-- Rollback 09_28: bỏ CHECK rồi bỏ cột `status` của `system_parameters`.
-- Thứ tự này bắt buộc: CHECK tham chiếu cột nên phải rơi trước.
-- `DROP COLUMN` xoá luôn dữ liệu trạng thái — chấp nhận được vì đây là bản lùi
-- về shape trước 09_28 (tham số không còn khái niệm trạng thái).

ALTER TABLE system_parameters
    DROP CONSTRAINT IF EXISTS system_parameters_status_check;

ALTER TABLE system_parameters
    DROP COLUMN IF EXISTS status;
