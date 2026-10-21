-- 09-33 down: đưa `trading_members.company_name` về VARCHAR(255) (shape gốc `09_09`).
--
-- ⚠ Cảnh báo: **chỉ chạy được khi không có dòng nào `company_name` dài > 255
-- ký tự** — Postgres sẽ lỗi `value too long for type character varying(255)`.
-- Dữ liệu dev hiện rỗng (bảng `trading_members` 0 dòng) ⇒ down chạy sạch.
ALTER TABLE trading_members
    ALTER COLUMN company_name TYPE VARCHAR(255);
