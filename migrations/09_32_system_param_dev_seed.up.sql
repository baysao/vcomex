-- Migration: 09_32_system_param_dev_seed.up.sql
-- Description: Khôi phục dòng dev `THAM_SO` của bảng `system_parameters`.
--
-- VÌ SAO: `THAM_SO` là **dòng dev fixture** (param_value = 101) mà mọi SUMMARY
-- của Phase 9 dùng làm mốc kiểm tra "seed còn nguyên" (Shared Dev Seed Rule).
-- Nó **không có nguồn trong lịch sử git** (`git log -S "THAM_SO" --all` ⇒ rỗng)
-- ⇒ về bản chất nó là dòng "mồ côi" chỉ tồn tại trong dev DB. Rồi tới lúc
-- session song song thêm `09_31_system_parameters_defaults` (21 tham số HDSD
-- §2.2.5) vào DB dev dùng chung, dòng `THAM_SO` **biến mất** ⇒ dev seed mất
-- nguồn lẫn trong DB.
--
-- Migration này đặt `THAM_SO` **về lại trong repo** (nguồn có thật), theo đúng
-- dạng seed: `ON CONFLICT (param_key) DO NOTHING` ⇒ chạy lại là no-op, không
-- ghi đè giá trị đã vận hành sửa trên màn Backoffice.
--
-- KHÔNG có `.down.sql`: rollback bằng DELETE sẽ xoá luôn giá trị đã sửa.
--
-- Lưu ý: `09_31` (21 tham số nghiệp vụ theo HDSD) và `09_32` (dòng dev fixture)
-- là hai việc khác nhau — đừng gộp.

INSERT INTO system_parameters
    (param_key, param_value, description, data_type, category, maker_id, updated_at, version_id)
VALUES
    ('THAM_SO', '101', 'mo ta', 'STRING', 'SYSTEM', 'SYSTEM_SEED', now(), 1)
ON CONFLICT (param_key) DO NOTHING;
