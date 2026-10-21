-- Migration 09_31: seed 21 tham số hệ thống (HDSD 2.2.5) với giá trị mặc định.
--
-- VÌ SAO: `09_09` tạo bảng `system_parameters` nhưng rỗng ⇒ màn
-- /backoffice/params/system trống ("Chưa có tham số nào trong hệ thống"), và
-- batch lãi tiền gửi (INTERESTPERIOD/DMDAY), thuế (TAX), loại hình tài khoản mặc
-- định khi mở/đồng bộ M-System (DMAACTYPE_*/DTAACTYPE_*) chưa có nguồn đọc.
--
-- DANH SÁCH: nguyên văn HDSD §2.2.5 (`docs/3. FCOM_WEB BACKOFFICE_HDSD_ver1.0.docx.md`
-- dòng 244-266) — 21 tham số, không thêm bớt.
--
-- IDEMPOTENT: `ON CONFLICT (param_key) DO NOTHING` — không ghi đè giá trị đã được
-- vận hành sửa trên màn (PUT tăng version_id). Chạy lại migration là no-op.
--
-- KHÔNG có .down.sql: rollback bằng DELETE sẽ xoá cả giá trị đã sửa ⇒ mất dữ liệu.
--
-- TÊN FILE: `09_31` (không phải `09_29`) vì DB dev dùng chung đã có migration
-- `09_29_system_parameter_status_delete.up.sql` (apply từ worktree khác) — tránh
-- trùng tiền tố `09_29` trong `schema_migrations`.

INSERT INTO system_parameters
    (param_key, param_value, description, data_type, category, maker_id, updated_at, version_id)
VALUES
    ('MEMBERSTATUS', 'A', 'Trạng thái thành viên: A = Active, S = Suppend', 'ENUM', 'SYSTEM', 'SYSTEM_SEED', now(), 1),
    ('MEMBERCD', '1', 'Vai trò thành viên: 1 = Thành viên kinh doanh, 2 = Thành viên môi giới', 'ENUM', 'SYSTEM', 'SYSTEM_SEED', now(), 1),
    ('COMPANYCODE', '0001', 'Mã thành viên', 'STRING', 'SYSTEM', 'SYSTEM_SEED', now(), 1),
    ('COMPANYNAME', 'FCom', 'Tên công ty', 'STRING', 'SYSTEM', 'SYSTEM_SEED', now(), 1),
    ('HOSTATUS', '1', 'Trạng thái hệ thống: 1 = Mở cửa, 2 = Đóng cửa', 'ENUM', 'SYSTEM', 'SYSTEM_SEED', now(), 1),
    ('ADDRESS', 'Chưa khai báo', 'Địa chỉ công ty', 'STRING', 'SYSTEM', 'SYSTEM_SEED', now(), 1),
    ('PHONEFAX', 'Chưa khai báo', 'Số điện thoại', 'STRING', 'SYSTEM', 'SYSTEM_SEED', now(), 1),
    ('DMAACTYPE_NORMAL', '0001', 'Loại hình DMA mặc định khi mở tài khoản / đồng bộ M-System — tiểu khoản sàn tiểu chuẩn (CBOT, CME, …)', 'STRING', 'ACCOUNT_DEFAULT', 'SYSTEM_SEED', now(), 1),
    ('DTAACTYPE_NORMAL', '0002', 'Loại hình DTA mặc định khi mở tài khoản / đồng bộ M-System — tiểu khoản sàn tiểu chuẩn (CBOT, CME, …)', 'STRING', 'ACCOUNT_DEFAULT', 'SYSTEM_SEED', now(), 1),
    ('DMAACTYPE_LME', '0001', 'Loại hình DMA mặc định khi mở tài khoản / đồng bộ M-System — tiểu khoản sàn LME', 'STRING', 'ACCOUNT_DEFAULT', 'SYSTEM_SEED', now(), 1),
    ('DTAACTYPE_LME', '0002', 'Loại hình DTA mặc định khi mở tài khoản / đồng bộ M-System — tiểu khoản sàn LME', 'STRING', 'ACCOUNT_DEFAULT', 'SYSTEM_SEED', now(), 1),
    ('DMAACTYPE_SPREADS', '0001', 'Loại hình DMA mặc định khi mở tài khoản / đồng bộ M-System — tiểu khoản Spreads', 'STRING', 'ACCOUNT_DEFAULT', 'SYSTEM_SEED', now(), 1),
    ('DTAACTYPE_SPREADS', '0002', 'Loại hình DTA mặc định khi mở tài khoản / đồng bộ M-System — tiểu khoản Spreads', 'STRING', 'ACCOUNT_DEFAULT', 'SYSTEM_SEED', now(), 1),
    ('DMAACTYPE_NANO', '0001', 'Loại hình DMA mặc định khi mở tài khoản / đồng bộ M-System — tiểu khoản Nano-sized', 'STRING', 'ACCOUNT_DEFAULT', 'SYSTEM_SEED', now(), 1),
    ('DTAACTYPE_NANO', '0002', 'Loại hình DTA mặc định khi mở tài khoản / đồng bộ M-System — tiểu khoản Nano-sized', 'STRING', 'ACCOUNT_DEFAULT', 'SYSTEM_SEED', now(), 1),
    ('TAX', '0.10', 'Tỷ lệ tính thuế (%)', 'PERCENT', 'TAX', 'SYSTEM_SEED', now(), 1),
    ('INTERESTPERIOD', 'DD', 'Chu kỳ chuyển lãi tiền gửi TVKD đến hạn: DD = hằng ngày, DM = ngày trong tháng, MM = cuối tháng', 'ENUM', 'INTEREST', 'SYSTEM_SEED', now(), 1),
    ('INTERESTPERIODDAY', '25', 'Ngày chuyển lãi tiền gửi đến hạn (chỉ áp dụng cho chu kỳ theo tháng)', 'NUMBER', 'INTEREST', 'SYSTEM_SEED', now(), 1),
    ('IMINTERESTPERIOD', 'DD', 'Chu kỳ chuyển lãi tiền gửi IM (tiền tại MXV) đến hạn: DD = hằng ngày, DM = ngày trong tháng, MM = cuối tháng', 'ENUM', 'INTEREST', 'SYSTEM_SEED', now(), 1),
    ('IMINTERESTPERIODDAY', '25', 'Ngày chuyển lãi tiền gửi IM đến hạn (chỉ áp dụng cho chu kỳ theo tháng)', 'NUMBER', 'INTEREST', 'SYSTEM_SEED', now(), 1),
    ('DMDAY', '360', 'Cơ số ngày tính lãi: 360 hoặc 365 ngày/năm', 'NUMBER', 'INTEREST', 'SYSTEM_SEED', now(), 1)
ON CONFLICT (param_key) DO NOTHING;
