-- 09-42 (09_35): revert - bo cot "dien giai ten ro chung khoan".
ALTER TABLE position_limit_baskets
    DROP COLUMN IF EXISTS description;
