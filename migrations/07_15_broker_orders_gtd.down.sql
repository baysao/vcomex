-- Migration 07_15 down: hoàn nguyên `GTD` + cột `expire_date`.
--
-- Đưa CHECK `time_in_force` về **đúng 4 giá trị gốc** như `000006` khai, và xoá
-- cột `expire_date`. Đây là điều kiện AC-1: `down` phải trả về đúng shape gốc.
--
-- CẢNH BÁO: nếu đã có dòng `time_in_force = 'GTD'` trong bảng, `VALIDATE` ở dưới
-- sẽ FAIL và rollback toàn bộ transaction (đúng như 09_24 chọn: không để lại
-- trạng thái nửa vời). Đó là hành vi **có chủ đích**, không phải bug — muốn rollback
-- thì phải dọn dữ liệu GTD trước.

ALTER TABLE broker_orders
    DROP COLUMN IF EXISTS expire_date;

DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'broker_orders_time_in_force_check'
          AND conrelid = 'broker_orders'::regclass
    ) THEN
        ALTER TABLE broker_orders DROP CONSTRAINT broker_orders_time_in_force_check;
    END IF;

    ALTER TABLE broker_orders
        ADD CONSTRAINT broker_orders_time_in_force_check
        CHECK (time_in_force IN ('DAY', 'GTC', 'IOC', 'FOK'))
        NOT VALID;
    ALTER TABLE broker_orders VALIDATE CONSTRAINT broker_orders_time_in_force_check;
END
$$;