-- Migration 09_24 delta: CHECK constraint `broker_orders.status` khớp domain/FIX.
--
-- LÝ DO (UAT-001 + UAT-003, xem 09-24-UAT.md):
-- `000006_broker_order_management.up.sql` cho phép
--     status IN ('PENDING','APPROVED','REJECTED','SENT','PARTIAL','FILLED','CANCELLED','EXPIRED')
-- nhưng domain dùng bộ giá trị KHÁC:
--   - 'CANCELED' (một chữ L) — chuẩn FIX 35=4 OrdStatus=4, khai báo tại
--     `entity.OrderStatusCanceled`;
--   - 'PARTIAL_FILLED' — khai báo tại `entity.OrderStatusPartialFilled`.
-- Hệ quả: mọi lần ghi CANCELED hoặc PARTIAL_FILLED đều bị PostgreSQL từ chối
-- (SQLSTATE 23514 ⇒ HTTP 422). Nghĩa là **hủy lệnh không bao giờ thành công**
-- và trạng thái khớp một phần không ghi được.
--
-- QUYẾT ĐỊNH: lấy **ngữ nghĩa domain/FIX làm chuẩn**, sửa schema — KHÔNG sửa
-- hằng trong `entity/order.go` vì đó là đường nóng FIX đã công bố P99.
--
-- Đây là migration DELTA: không sửa file `000006` (đã chốt), theo đúng tiền lệ
-- `09_23_account_chain_backoffice`. Runner (postgres/migrate.go: UpMigrationNames)
-- nhận mọi *.sql trừ *.down.sql và tự chạy lúc backend khởi động.

-- 1) Chuẩn hoá dữ liệu cũ TRƯỚC khi siết CHECK (nếu có dòng dùng chữ viết cũ).
UPDATE broker_orders SET status = 'CANCELED'     WHERE status = 'CANCELLED';
UPDATE broker_orders SET status = 'PARTIAL_FILLED' WHERE status = 'PARTIAL';

-- 2) Thay CHECK bằng bộ giá trị thống nhất domain.
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'broker_orders_status_check'
          AND conrelid = 'broker_orders'::regclass
    ) THEN
        ALTER TABLE broker_orders DROP CONSTRAINT broker_orders_status_check;
    END IF;

    -- NOT VALID rồi VALIDATE để không khóa bảng lâu hơn cần thiết; nếu có dữ
    -- liệu vi phạm (không thể xảy ra sau bước 1) thì VALIDATE fail và rollback
    -- toàn bộ transaction ⇒ không để lại trạng thái nửa vời.
    ALTER TABLE broker_orders
        ADD CONSTRAINT broker_orders_status_check
        CHECK (status IN ('PENDING', 'APPROVED', 'SENT', 'PARTIAL_FILLED',
                          'FILLED', 'CANCELED', 'REJECTED', 'EXPIRED'))
        NOT VALID;
    ALTER TABLE broker_orders VALIDATE CONSTRAINT broker_orders_status_check;
END
$$;