-- 09-42 (09_35): them cot "dien giai ten ro chung khoan" cho bang ro han muc vị thế.
-- ADDITIVE: khong sua/doi ten cot cua bo 000002, khong doi len, khong them CHECK.
-- VẤ: `description` nullable VARCHAR(500).
ALTER TABLE position_limit_baskets
    ADD COLUMN IF NOT EXISTS description VARCHAR(500);
