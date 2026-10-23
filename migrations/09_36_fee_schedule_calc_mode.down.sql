-- 09-44 (09_36): revert - bo cot "cach tinh".
ALTER TABLE fee_schedules
    DROP COLUMN IF EXISTS calc_mode;
