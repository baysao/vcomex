-- Migration 09_23: Account chain backoffice (EPC-06).
--
-- Lệch kiểu dữ liệu (Fact 2 của 09-23-PLAN): trading_accounts.careby_group_id
-- là BIGINT nhưng careby_groups.id là VARCHAR(64) (tạo ở 09-08). Cột này không
-- tham chiếu bảng nào nên PostgreSQL không bắt lỗi lúc tạo, nhưng điền giá trị
-- VARCHAR vào cột BIGINT sẽ hỏng. Đổi kiểu cột sang VARCHAR(64) cho khớp.
--
-- Runner (internal/infrastructure/postgres/migrate.go: UpMigrationNames) nhận
-- MỌI *.sql trừ *.down.sql, sắp xếp theo tên — tiền tố 09_23_... được pick up
-- như 09_13_/09_20_ đã làm. Không cần tiền tố số 0000NN.

DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'trading_accounts' AND column_name = 'careby_group_id'
    ) THEN
        ALTER TABLE trading_accounts
            ALTER COLUMN careby_group_id TYPE VARCHAR(64)
            USING careby_group_id::VARCHAR(64);
    END IF;
END
$$;
