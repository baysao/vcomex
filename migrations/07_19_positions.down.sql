-- 07-19 — rollback bảng `positions`.
--
-- Cảnh báo tương tự `09_24_broker_order_status_check.down.sql`: rollback sẽ XOÁ hết
-- sổ vị thế. Nhưng khác 09-24, ở đây **không** mất dữ liệu nghiệp vụ gốc: mọi dòng
-- trong `positions` đều suy ra được từ `order_matches` (bảng gốc không bị đụng).
-- Nên rollback rồi chạy lại projection là dựng lại được nguyên trạng.
--
-- Không sửa `order_matches` ở đây: rollback migration phải hoàn tác đúng phần mình
-- đã tạo, không được đụng bảng khác (như `07_15_broker_orders_gtd` đã nêu).

DROP TABLE IF EXISTS positions;