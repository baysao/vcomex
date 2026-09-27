-- ==============================================================================
-- FCom Trading Platform - PostgreSQL DDL Migration
-- Migration: 000010_margin_lending.up.sql
-- Domain: Margin Lending (Vay Ký quỹ) - Sản phẩm vay, Hạn mức vay, Sổ cái tín dụng, Lãi tích lũy
-- Standard: PostgreSQL 16+, Partial Indexes, Covering Indexes, Memory Alignment
-- Phase: 14 (EPC-10) - Plan 14-01
-- ==============================================================================
--
-- GHI CHÚ KIẾN TRÚC (đọc trước khi sửa):
--
-- 1. `margin` trong hệ thống này là KÝ QUỸ/RỦI RO phía sàn MXV, KHÁC với TÍN DỤNG
--    của TVKD. Phase 14 xây domain tín dụng riêng, CỐ Ý không ghi vào `margin_violations`
--    và không kích hoạt force-close (xem `14-05-PLAN.md` AC-4).
--
-- 2. Cột tiền: NUMERIC(18,4) · Lãi suất: NUMERIC(9,6) dạng phân số thập phân
--    (0.12 = 12%/năm). Cấm tuyệt đối các kiểu số thực dấu phẩy (Rule #1).
--
-- 3. `version_id` chỉ đặt trên bảng CÓ SỐ DƯ (loan_products, loan_facilities).
--    Hai sổ cái `loan_transactions` và `loan_interest_accruals` là SỔ GHI THÊM
--    (append-only): dòng lệnh không bao giờ UPDATE nên không có bài toán
--    read-modify-write, không cần khóa lạc quan. Đây cũng là tiền lệ của chính
--    repo: `cash_transactions`, `margin_violations`, `positions_for_force_close`
--    đều không có `version_id`; chỉ bảng số dư (`sub_accounts`, `cash_balances`,
--    `margin_baskets`) mới có. Đừng thêm `version_id` vào hai bảng sổ cái.
--
-- 4. `maker_id` NOT NULL nhưng `checker_id` NULL — bám đúng tiền lệ `cash_transactions`
--    (migrations/000002 L89-90). Hồ sơ ở DRAFT/PENDING_APPROVAL chưa có checker, nếu
--    NOT NULL thì không lưu được trạng thái đó.
--
-- 5. Mã giao dịch tiền cho động tiền tín dụng là DT70/DT71/DT72, thỏa CHECK sẵn có
--    `chk_cash_trans_code` (`^[D][TC][0-9]{2}$`) vì mảng DT7x chưa dùng. KHÔNG cần
--    ALTER TABLE cash_transactions.
--
-- 6. Idempotency của job lãi được chốt Ở TẦNG SCHEMA bằng
--    `uq_loan_accrual_facility_date` — 14-04 không thể vô tình ghi trùng (EC-3).
-- ==============================================================================

-- 1. Bảng loan_products: Cấu hình sản phẩm vay (bảng tra cứu tham chiếu)
-- Bám convention bảng cấu hình của repo (margin_baskets, fee_schemes, product_config)
CREATE TABLE IF NOT EXISTS loan_products (
    annual_rate NUMERIC(9,6) NOT NULL, -- Lãi suất năm dạng phân số: 0.120000 = 12%/năm
    min_amount NUMERIC(18,4) NOT NULL DEFAULT 0.0000,
    max_amount NUMERIC(18,4) NOT NULL DEFAULT 0.0000,
    tenor_days INT NOT NULL, -- Kỳ hạn tính theo ngày
    product_code VARCHAR(30) PRIMARY KEY, -- VAY_KQ01, VAY_KQ02...
    product_name VARCHAR(255) NOT NULL,
    day_count_basis VARCHAR(16) NOT NULL, -- 30/360 | ACT/365 (thuộc sản phẩm vay, KHÔNG dùng DMDAY của lãi tiền gửi)
    repayment_method VARCHAR(16) NOT NULL DEFAULT 'BULLET', -- BULLET | AMORTIZING
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    maker_id VARCHAR(50) NOT NULL,
    checker_id VARCHAR(50),
    version_id BIGINT NOT NULL DEFAULT 1, -- Khóa lạc quan (Rule #3)
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    CONSTRAINT chk_loan_products_rate CHECK (annual_rate > 0),
    CONSTRAINT chk_loan_products_tenor CHECK (tenor_days > 0),
    CONSTRAINT chk_loan_products_amounts CHECK (min_amount >= 0 AND max_amount >= min_amount),
    CONSTRAINT chk_loan_products_day_count CHECK (day_count_basis IN ('30/360', 'ACT/365')),
    CONSTRAINT chk_loan_products_repayment CHECK (repayment_method IN ('BULLET', 'AMORTIZING')),
    CONSTRAINT chk_loan_products_version CHECK (version_id > 0)
);

-- 2. Bảng loan_facilities: Hồ sơ / hạn mức vay của một tiểu khoản
-- Giải ngân CỘNG CashBalanceTVKD (sổ cái tiền, mã DT70) và GHI riêng sổ cái tín dụng bên dưới
CREATE TABLE IF NOT EXISTS loan_facilities (
    approved_amount NUMERIC(18,4) NOT NULL DEFAULT 0.0000, -- Hạn mức được duyệt
    disbursed_amount NUMERIC(18,4) NOT NULL DEFAULT 0.0000, -- Đã giải ngân
    outstanding_principal NUMERIC(18,4) NOT NULL DEFAULT 0.0000, -- Gốc còn lại
    accrued_interest NUMERIC(18,4) NOT NULL DEFAULT 0.0000, -- Lãi tích lũy chưa trả
    rate_snapshot NUMERIC(9,6), -- Chốt tại thời điểm DUYỆT: đổi cấu hình sản phẩm sau không đổi hợp đồng đã ký
    origination_date DATE,
    due_date DATE, -- origination_date + loan_products.tenor_days
    facility_id VARCHAR(64) PRIMARY KEY,
    sub_account_no VARCHAR(30) NOT NULL REFERENCES sub_accounts(sub_account_no) ON DELETE RESTRICT,
    product_code VARCHAR(30) NOT NULL REFERENCES loan_products(product_code) ON DELETE RESTRICT,
    day_count_snapshot VARCHAR(16), -- Chốt tại thời điểm DUYỆT
    status VARCHAR(32) NOT NULL DEFAULT 'DRAFT', -- DRAFT, PENDING_APPROVAL, APPROVED, ACTIVE, SETTLED, REJECTED, DEFAULTED
    maker_id VARCHAR(50) NOT NULL,
    checker_id VARCHAR(50),
    version_id BIGINT NOT NULL DEFAULT 1, -- Khóa lạc quan (Rule #3)
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    CONSTRAINT chk_loan_facilities_amounts_nonneg CHECK (
        approved_amount >= 0 AND disbursed_amount >= 0
        AND outstanding_principal >= 0 AND accrued_interest >= 0
    ),
    CONSTRAINT chk_loan_facilities_disbursed_le_approved CHECK (disbursed_amount <= approved_amount),
    CONSTRAINT chk_loan_facilities_status CHECK (status IN (
        'DRAFT', 'PENDING_APPROVAL', 'APPROVED', 'ACTIVE', 'SETTLED', 'REJECTED', 'DEFAULTED'
    )),
    CONSTRAINT chk_loan_facilities_day_count CHECK (
        day_count_snapshot IS NULL OR day_count_snapshot IN ('30/360', 'ACT/365')
    ),
    CONSTRAINT chk_loan_facilities_version CHECK (version_id > 0)
);

-- Truy vấn dự kiến: danh sách hồ sơ theo tiểu khoản, theo trạng thái, và quét hạn mức quá hạn theo ngày
CREATE INDEX IF NOT EXISTS idx_loan_facilities_sub_account_no ON loan_facilities (sub_account_no);
CREATE INDEX IF NOT EXISTS idx_loan_facilities_status ON loan_facilities (status);
CREATE INDEX IF NOT EXISTS idx_loan_facilities_due_date ON loan_facilities (due_date);

-- 3. Bảng loan_transactions: Sổ cái tín dụng (đối soát được với sổ cái tiền)
-- GHI THÊM ONLY — không có `version_id` (xem ghi chú 3 ở đầu file)
CREATE TABLE IF NOT EXISTS loan_transactions (
    loan_tx_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    amount NUMERIC(18,4) NOT NULL, -- Số tiền chính của giao dịch
    balance_before NUMERIC(18,4) NOT NULL DEFAULT 0.0000, -- Gốc còn lại trước giao dịch
    balance_after NUMERIC(18,4) NOT NULL DEFAULT 0.0000, -- Gốc còn lại sau giao dịch
    interest_amount NUMERIC(18,4) NOT NULL DEFAULT 0.0000, -- Phần lãi (trả lãi / lãi tích lũy)
    ref_cash_trans_id BIGINT REFERENCES cash_transactions(trans_id) ON DELETE SET NULL, -- Liên kết dòng tiền tương ứng (DT70/DT71/DT72)
    facility_id VARCHAR(64) NOT NULL REFERENCES loan_facilities(facility_id) ON DELETE RESTRICT,
    sub_account_no VARCHAR(30) NOT NULL REFERENCES sub_accounts(sub_account_no) ON DELETE RESTRICT,
    tx_type VARCHAR(32) NOT NULL,
    trade_date DATE NOT NULL, -- Ngày giao dịch: khóa idempotency của job lãi
    maker_id VARCHAR(50) NOT NULL,
    checker_id VARCHAR(50),
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    CONSTRAINT chk_loan_tx_type CHECK (tx_type IN (
        'ORIGINATION', 'DISBURSEMENT', 'REPAYMENT_PRINCIPAL', 'REPAYMENT_INTEREST',
        'INTEREST_ACCRUAL', 'EARLY_SETTLEMENT', 'BAD_DEBT_FLAG', 'REVERSAL'
    )),
    CONSTRAINT chk_loan_tx_amount CHECK (amount >= 0 AND interest_amount >= 0),
    CONSTRAINT chk_loan_tx_balance CHECK (balance_before >= 0 AND balance_after >= 0)
);

-- Truy vấn dự kiến: đối soát sổ cái theo hạn mức (ReconcileLedger của 14-03)
CREATE INDEX IF NOT EXISTS idx_loan_transactions_facility_id ON loan_transactions (facility_id);

-- INDEX TỐI ƯU: Covering Index cho lịch sử giao dịch theo tiểu khoản (Index-Only Scan)
CREATE INDEX IF NOT EXISTS idx_loan_transactions_sub_account_created
ON loan_transactions (sub_account_no, created_at DESC)
INCLUDE (amount, tx_type, trade_date);

-- 4. Bảng loan_interest_accruals: Bản ghi lãi tích lũy theo ngày giao dịch
-- GHI THÊM ONLY — không có `version_id` (xem ghi chú 3 ở đầu file)
-- `uq_loan_accrual_facility_date` là BẢO ĐẢM IDEMPOTENCY Ở TẦNG SCHEMA cho EC-3.
-- LƯU Ý: UNIQUE này đã tạo sẵn index btree với facility_id là cột dẫn, nên KHÔNG
-- tạo thêm index riêng trên facility_id (trùng lặp, tốn ghi).
CREATE TABLE IF NOT EXISTS loan_interest_accruals (
    accrual_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    days_counted INT NOT NULL, -- Số ngày tính lãi của kỳ này (> 0)
    principal NUMERIC(18,4) NOT NULL, -- Gốc tính lãi (chụp lại tại thời điểm tích lũy)
    annual_rate NUMERIC(9,6) NOT NULL, -- Lãi suất đã áp dụng (snapshot)
    interest_amount NUMERIC(18,4) NOT NULL, -- Lãi tính được, làm tròn 1 lần ở NUMERIC(18,4)
    facility_id VARCHAR(64) NOT NULL REFERENCES loan_facilities(facility_id) ON DELETE RESTRICT,
    trade_date DATE NOT NULL,
    day_count_basis VARCHAR(16) NOT NULL, -- 30/360 | ACT/365
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    CONSTRAINT uq_loan_accrual_facility_date UNIQUE (facility_id, trade_date),
    CONSTRAINT chk_loan_accrual_days CHECK (days_counted > 0),
    CONSTRAINT chk_loan_accrual_interest CHECK (interest_amount >= 0),
    CONSTRAINT chk_loan_accrual_day_count CHECK (day_count_basis IN ('30/360', 'ACT/365'))
);

-- Truy vấn dự kiến: chạy job lãi theo ngày giao dịch, và báo cáo lãi theo kỳ
CREATE INDEX IF NOT EXISTS idx_loan_accruals_trade_date ON loan_interest_accruals (trade_date);
