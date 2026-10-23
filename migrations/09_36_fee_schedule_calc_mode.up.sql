-- 09-44 (09_36): them cot "cach tinh" cho bang bieu phi (fee_schedules).
-- ADDITIVE: khong sua/doi ten cot cua bo 000002, khong doi len.
-- VẤ: `calc_mode` VARCHAR(20) NOT NULL DEFAULT 'FIXED_VALUE'.
--      FIXED_VALUE (gia tri co dinh) | PERCENT (ty le phan tram) | PRESCRIBED (gia tri quy dinh).
ALTER TABLE fee_schedules
    ADD COLUMN IF NOT EXISTS calc_mode VARCHAR(20) NOT NULL DEFAULT 'FIXED_VALUE';
