-- Rollback 09_24 delta: trả CHECK `broker_orders_status_check` về bộ giá trị
-- gốc của `000006` (bao gồm chính tả 'CANCELLED'/'PARTIAL' bị sai).
--
-- CHỈ chạy được khi mọi dòng đã chuyển về chữ viết cũ; dòng nào đang
-- 'CANCELED'/'PARTIAL_FILLED' sẽ làm lệnh UPDATE fail và rollback dừng — đúng
-- hành vi mong muốn: không tự động đổi dữ liệu nghiệp vụ khi rollback schema.

UPDATE broker_orders SET status = 'CANCELLED'     WHERE status = 'CANCELED';
UPDATE broker_orders SET status = 'PARTIAL'       WHERE status = 'PARTIAL_FILLED';

DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'broker_orders_status_check'
          AND conrelid = 'broker_orders'::regclass
    ) THEN
        ALTER TABLE broker_orders DROP CONSTRAINT broker_orders_status_check;
    END IF;

    ALTER TABLE broker_orders
        ADD CONSTRAINT broker_orders_status_check
        CHECK (status IN ('PENDING', 'APPROVED', 'REJECTED', 'SENT',
                          'PARTIAL', 'FILLED', 'CANCELLED', 'EXPIRED'));
END
$$;