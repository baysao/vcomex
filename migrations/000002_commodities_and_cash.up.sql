-- ==============================================================================
-- FCom Trading Platform - PostgreSQL DDL Migration
-- Migration: 000002_commodities_and_cash.up.sql
-- Domain: Commodities, Contracts, Exchange Rates, Fee Schemes & Cash Ledger
-- Standard: PostgreSQL 16+, Partial Indexes, Covering Indexes, Memory Alignment
-- ==============================================================================

-- 1. Bảng commodities: Danh mục hàng hóa phái sinh liên thông Sở MXV
CREATE TABLE IF NOT EXISTS commodities (
    min_price_step NUMERIC(12,5) NOT NULL,
    initial_margin_orig NUMERIC(18,4) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    commodity_code VARCHAR(20) PRIMARY KEY, -- ZLE, ZSE, CLE...
    commodity_name VARCHAR(255) NOT NULL,
    commodity_group VARCHAR(50) NOT NULL, -- AGRICULTURE, METALS, ENERGY, INDUSTRIAL
    exchange_code VARCHAR(20) NOT NULL, -- CBOT, NYMEX, COMEX, LME, TOCOM...
    contract_size VARCHAR(100) NOT NULL, -- 5000 Bushels/Lot
    contract_unit VARCHAR(50) NOT NULL, -- Bushel, Barrel...
    price_quotation_unit VARCHAR(50) NOT NULL, -- Cent/Bushel, USD/Barrel
    currency VARCHAR(10) NOT NULL DEFAULT 'USD',
    trading_hours VARCHAR(255),
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    CONSTRAINT chk_commodities_min_step CHECK (min_price_step > 0),
    CONSTRAINT chk_commodities_imr CHECK (initial_margin_orig > 0)
);

-- 2. Bảng contracts: Chi tiết hợp đồng kỳ hạn cụ thể
CREATE TABLE IF NOT EXISTS contracts (
    ref_price NUMERIC(18,4) NOT NULL DEFAULT 0.0000,
    ceiling_price NUMERIC(18,4) NOT NULL DEFAULT 0.0000,
    floor_price NUMERIC(18,4) NOT NULL DEFAULT 0.0000,
    settlement_price NUMERIC(18,4) NOT NULL DEFAULT 0.0000,
    first_notice_date DATE,
    last_trading_date DATE NOT NULL,
    expiry_month INT NOT NULL,
    expiry_year INT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    contract_code VARCHAR(30) PRIMARY KEY, -- ZLEK25, SILF26...
    commodity_code VARCHAR(20) NOT NULL REFERENCES commodities(commodity_code) ON DELETE RESTRICT,
    contract_name VARCHAR(255) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE', -- PENDING, ACTIVE, EXPIRED
    CONSTRAINT chk_contracts_expiry_month CHECK (expiry_month BETWEEN 1 AND 12)
);

CREATE INDEX IF NOT EXISTS idx_contracts_commodity_code ON contracts (commodity_code);

-- 3. Bảng exchange_rates: Tỷ giá quy đổi nguyên tệ sang VND tính ký quỹ
CREATE TABLE IF NOT EXISTS exchange_rates (
    exchange_rate NUMERIC(18,4) NOT NULL,
    buy_rate NUMERIC(18,4) NOT NULL,
    sell_rate NUMERIC(18,4) NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    currency_code VARCHAR(10) PRIMARY KEY, -- USD, JPY, EUR, CNY
    CONSTRAINT chk_exchange_rates_positive CHECK (exchange_rate > 0 AND buy_rate > 0 AND sell_rate > 0)
);

-- 4. Bảng margin_baskets & fee_schemes: Cấu hình hệ số ký quỹ & biểu phí
CREATE TABLE IF NOT EXISTS margin_baskets (
    margin_rate NUMERIC(5,2) NOT NULL DEFAULT 100.00,
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    basket_id VARCHAR(30) PRIMARY KEY,
    basket_name VARCHAR(100) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE'
);

CREATE TABLE IF NOT EXISTS fee_schemes (
    exchange_fee NUMERIC(18,4) NOT NULL DEFAULT 0.0000,
    tvkd_fee NUMERIC(18,4) NOT NULL DEFAULT 0.0000,
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    fee_id VARCHAR(30) PRIMARY KEY,
    fee_name VARCHAR(100) NOT NULL,
    currency VARCHAR(10) NOT NULL DEFAULT 'VND',
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE'
);

-- 5. Bảng cash_transactions: Sổ cái lưu vết toàn bộ giao dịch nộp/rút tiền (DT01-DT62, DC01-DC05)
-- Sắp xếp căn lề bộ nhớ 8-byte lên trước
CREATE TABLE IF NOT EXISTS cash_transactions (
    trans_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    amount NUMERIC(18,4) NOT NULL,
    fee_amount NUMERIC(18,4) NOT NULL DEFAULT 0.0000,
    before_balance NUMERIC(18,4) NOT NULL DEFAULT 0.0000,
    after_balance NUMERIC(18,4) NOT NULL DEFAULT 0.0000,
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    approved_at TIMESTAMPTZ,
    sub_account_no VARCHAR(30) NOT NULL REFERENCES sub_accounts(sub_account_no) ON DELETE RESTRICT,
    trans_code VARCHAR(10) NOT NULL, -- DT01, DT02, DT04, DT31, DT33, DT60, DT62, DC04...
    status VARCHAR(20) NOT NULL DEFAULT 'PENDING', -- PENDING, APPROVED, REJECTED, COMPLETED
    maker_id VARCHAR(50) NOT NULL,
    checker_id VARCHAR(50),
    bank_ref_no VARCHAR(100),
    description TEXT,
    CONSTRAINT chk_cash_amount_positive CHECK (amount > 0),
    CONSTRAINT chk_cash_trans_code CHECK (trans_code ~ '^[D][TC][0-9]{2}$')
);

-- INDEX TỐI ƯU 1: Partial Index cho Backoffice Maker-Checker (sub-millisecond query cho danh sách chờ duyệt)
CREATE INDEX IF NOT EXISTS idx_cash_transactions_pending_approval
ON cash_transactions (created_at DESC)
WHERE status IN ('PENDING', 'PENDING_APPROVAL');

-- INDEX TỐI ƯU 2: Covering Index cho Lịch sử Giao dịch theo Tiểu khoản (Index-Only Scan)
CREATE INDEX IF NOT EXISTS idx_cash_transactions_sub_account_created
ON cash_transactions (sub_account_no, created_at DESC)
INCLUDE (amount, trans_code, status);
