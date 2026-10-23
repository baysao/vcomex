-- 09-41 (09_34): revert - bo cot "dien giai ten ro chung khoan".
ALTER TABLE margin_ratio_baskets
    DROP COLUMN IF EXISTS description;
