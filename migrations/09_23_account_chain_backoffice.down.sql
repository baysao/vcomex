-- Rollback 09_23: trả trading_accounts.careby_group_id về BIGINT.
--
-- CHỈ chạy được khi mọi giá trị hiện có đều numeric; nếu đã có mã chữ
-- (VARCHAR không parse được sang số) lệnh ALTER sẽ fail và rollback dừng —
-- đó là hành vi mong muốn (không mất dữ liệu lặng lẽ).

DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'trading_accounts' AND column_name = 'careby_group_id'
    ) THEN
        ALTER TABLE trading_accounts
            ALTER COLUMN careby_group_id TYPE BIGINT
            USING careby_group_id::BIGINT;
    END IF;
END
$$;
