-- 09-33: nới `trading_members.company_name` từ VARCHAR(255) → VARCHAR(4000).
--
-- Yêu cầu nghiệp vụ (HDSD 2.2.7 / màn `/backoffice/params/members`): "Tên công ty"
-- là **ký tự text, tối đa 4000 ký tự**. Schema `09_09` chỉ cho 255 ⇒ form ghi
-- độ dài hợp lệ sẽ bị Postgres từ chối (500) nếu không nới cột.
--
-- `address` đã là `TEXT` (09_09) ⇒ không cần đổi; độ dài 4000 validate ở tầng
-- ứng dụng (handler + UI).
--
-- Idempotent: chạy lại vẫn OK (ALTER COLUMN TYPE về cùng kiểu là no-op).
-- Không đụng dòng dữ liệu nào.
ALTER TABLE trading_members
    ALTER COLUMN company_name TYPE VARCHAR(4000);
