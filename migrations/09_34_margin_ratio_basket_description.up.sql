-- 09-41 (09_34): them cot "dien giai ten ro chung khoan" cho bang rổ he so ky quy.
-- ADDITIVE: khong sua/doi ten cot cua bo 000002, khong doi len, khong them CHECK.
-- Vấ: `description` nullable VARCHAR(500).
ALTER TABLE margin_ratio_baskets
    ADD COLUMN IF NOT EXISTS description VARCHAR(500);
