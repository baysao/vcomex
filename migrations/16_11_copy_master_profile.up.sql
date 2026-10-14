-- Migration 16_11: hồ sơ master kiểu Binance be-leader (16-11-PLAN Task 1).
-- CHỈ THÊM CỘT (option-a 09-27): hàng cũ đọc được, profile rỗng.
-- visibility PRIVATE = giấu khỏi discovery (id vẫn là lời mời bám trực tiếp).

ALTER TABLE copy_masters ADD COLUMN nickname TEXT NOT NULL DEFAULT '';
ALTER TABLE copy_masters ADD COLUMN intro TEXT NOT NULL DEFAULT '';
ALTER TABLE copy_masters ADD COLUMN visibility TEXT NOT NULL DEFAULT 'PUBLIC'
    CHECK (visibility IN ('PUBLIC','PRIVATE'));
