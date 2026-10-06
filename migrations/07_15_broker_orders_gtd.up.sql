-- Migration 07_15 delta: `GTD` (Good Till Date) cho bảng `broker_orders`.
--
-- LÝ DO (07-15-PLAN.md, AC-1):
-- `000006_broker_order_management.up.sql` khai
--     time_in_force VARCHAR(10) NOT NULL DEFAULT 'DAY'
--       CHECK (time_in_force IN ('DAY', 'GTC', 'IOC', 'FOK'))
-- trong khi domain đã khai `entity.TIFGTC/TIFFOK/TIFIOC` và plan này bổ sung
-- `TIFGTD`. Chưa có cột nào mang ngày hết hạn ⇒ `GTD` không biết lệnh sống
-- đến bao giờ, và FIX tag 59 (ExpireDate) không có dữ liệu để điền.
--
-- Đây là migration DELTA: **không sửa file `000006`** (đã chốt), theo đúng tiền lệ
-- `09_23_account_chain_backoffice` và `09_24_broker_order_status_check`. Runner
-- (postgres/migrate.go:UpMigrationNames) nhận mọi *.sql trừ *.down.sql và tự chạy
-- lúc backend khởi động.
--
-- KHÁC 09_24 MỘT ĐIỂM CỐ Ý — KHÔNG `UPDATE` dữ liệu cũ:
-- 09_24 phải chuẩn hoá `CANCELLED`→`CANCELED`, `PARTIAL`→`PARTIAL_FILLED` vì nó
-- **siết** CHECK sang bộ giá trị KHÁC, khiến dòng cũ vi phạm. Migration này chỉ
-- **nới** CHECK (thêm `'GTD'`) và thêm cột NULL-able ⇒ không dòng nào trở nên vi
-- phạm. Thêm `UPDATE` ở đây là thừa và gây hiểu nhầm về cơ chế.
--
-- Tên constraint đã tra thật trên PostgreSQL dev (`pg_constraint`), KHÔNG đoán:
-- `broker_orders_time_in_force_check`.

-- 1) Thêm cột ngày hết hạn. NULL là hợp lệ: chỉ lệnh GTD mới có ngày.
ALTER TABLE broker_orders
    ADD COLUMN IF NOT EXISTS expire_date TIMESTAMPTZ;

-- 2) Nới CHECK time_in_force để nhận 'GTD'.
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'broker_orders_time_in_force_check'
          AND conrelid = 'broker_orders'::regclass
    ) THEN
        ALTER TABLE broker_orders DROP CONSTRAINT broker_orders_time_in_force_check;
    END IF;

    -- NOT VALID rồi VALIDATE để không khóa bảng lâu hơn cần thiết.
    ALTER TABLE broker_orders
        ADD CONSTRAINT broker_orders_time_in_force_check
        CHECK (time_in_force IN ('DAY', 'GTC', 'GTD', 'IOC', 'FOK'))
        NOT VALID;
    ALTER TABLE broker_orders VALIDATE CONSTRAINT broker_orders_time_in_force_check;
END
$$;

-- 3) CHECK lưu ý cho lần đọc schema sau này:
-- `broker_orders_status_check` đã được 09_24 sửa thành bộ giá trị domain
-- ('CANCELED' / 'PARTIAL_FILLED'). Migration này **không** đụng vào nó.