-- Migration: 09_09_system_parameters_product_config.sql
-- Description: System Parameters, Product Package Declaration & GD 9999/9998/9997 Approval Engine per HDSD 2.2

BEGIN;

-- 1. System Parameters Table (HDSD 2.2.5)
CREATE TABLE IF NOT EXISTS system_parameters (
    param_key VARCHAR(100) PRIMARY KEY,
    param_value TEXT NOT NULL,
    description TEXT,
    data_type VARCHAR(20) NOT NULL DEFAULT 'STRING', -- STRING, NUMBER, PERCENT, BOOLEAN, ENUM
    category VARCHAR(50) NOT NULL DEFAULT 'SYSTEM', -- SYSTEM, ACCOUNT_DEFAULT, TAX, INTEREST
    maker_id VARCHAR(50),
    checker_id VARCHAR(50),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    version_id BIGINT NOT NULL DEFAULT 1
);

-- 2. Currency Exchange Rates Table (HDSD 2.2.6)
CREATE TABLE IF NOT EXISTS currency_exchange_rates (
    currency_code VARCHAR(10) PRIMARY KEY, -- USD, JPY, MYR, CNY
    exchange_rate NUMERIC(18,4) NOT NULL DEFAULT 1.0000,
    buy_rate NUMERIC(18,4) NOT NULL DEFAULT 1.0000,
    sell_rate NUMERIC(18,4) NOT NULL DEFAULT 1.0000,
    effective_date TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    maker_id VARCHAR(50),
    checker_id VARCHAR(50),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    version_id BIGINT NOT NULL DEFAULT 1
);

-- 3. Trading Members Table (HDSD 2.2.7)
CREATE TABLE IF NOT EXISTS trading_members (
    id VARCHAR(50) PRIMARY KEY,
    member_code VARCHAR(20) NOT NULL UNIQUE,
    member_type VARCHAR(30) NOT NULL DEFAULT 'TRADING_MEMBER', -- TRADING_MEMBER, BROKERAGE_MEMBER
    company_name VARCHAR(255) NOT NULL,
    address TEXT,
    phone VARCHAR(50),
    website VARCHAR(255),
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE', -- ACTIVE, PAUSED, STOPPED, TERMINATED
    maker_id VARCHAR(50),
    checker_id VARCHAR(50),
    approved_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    version_id BIGINT NOT NULL DEFAULT 1
);

-- 4. Commodities Table (HDSD 2.2.8)
CREATE TABLE IF NOT EXISTS commodities (
    id VARCHAR(50) PRIMARY KEY,
    commodity_code VARCHAR(20) NOT NULL UNIQUE,
    commodity_name VARCHAR(255) NOT NULL,
    commodity_group VARCHAR(50) NOT NULL, -- AGRICULTURE, METALS, INDUSTRIAL_RAW, ENERGY
    exchange VARCHAR(50) NOT NULL, -- CBOT, CME, ICE_EU, ICE_US, SGX, LME, NYMEX, COMEX, TOCOM, BMDX
    country_code VARCHAR(10) DEFAULT 'US',
    min_tick_step NUMERIC(18,5) NOT NULL DEFAULT 0.00001,
    contract_size TEXT NOT NULL,
    contract_unit TEXT NOT NULL,
    lot INT NOT NULL DEFAULT 1,
    min_qty INT NOT NULL DEFAULT 1,
    price_quote_desc TEXT,
    price_quote_unit NUMERIC(18,4) NOT NULL DEFAULT 1.0000,
    expiration_months TEXT,
    margin_original_currency NUMERIC(18,4) NOT NULL DEFAULT 0.0000,
    margin_vnd NUMERIC(18,4) NOT NULL DEFAULT 0.0000,
    currency_code VARCHAR(10) NOT NULL DEFAULT 'USD',
    commodity_fee NUMERIC(18,4) NOT NULL DEFAULT 0.0000,
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE', -- ACTIVE, INACTIVE
    price_limit_type VARCHAR(20) DEFAULT 'ABSOLUTE', -- ABSOLUTE, RELATIVE
    price_limit_value NUMERIC(18,4) DEFAULT 0.0000,
    trading_hours TEXT,
    notes TEXT,
    maker_id VARCHAR(50),
    checker_id VARCHAR(50),
    version_id BIGINT NOT NULL DEFAULT 1
);

-- 5. Contracts Table (HDSD 2.2.8)
CREATE TABLE IF NOT EXISTS contracts (
    id VARCHAR(50) PRIMARY KEY,
    commodity_code VARCHAR(20) NOT NULL REFERENCES commodities(commodity_code) ON DELETE CASCADE,
    contract_code VARCHAR(30) NOT NULL UNIQUE, -- e.g. SILF25
    contract_name VARCHAR(255) NOT NULL,
    last_trading_day DATE,
    first_notice_day DATE,
    expiry_month INT NOT NULL,
    expiry_year INT NOT NULL,
    floor_price NUMERIC(18,4) DEFAULT 0.0000,
    ceiling_price NUMERIC(18,4) DEFAULT 0.0000,
    reference_price NUMERIC(18,4) DEFAULT 0.0000,
    settlement_price NUMERIC(18,4) DEFAULT 0.0000,
    status VARCHAR(30) NOT NULL DEFAULT 'TRADING', -- PENDING_TRADING, TRADING, EXPIRED
    maker_id VARCHAR(50),
    checker_id VARCHAR(50),
    version_id BIGINT NOT NULL DEFAULT 1
);

-- 6. Margin Ratio Baskets & Items (HDSD 2.2.9)
CREATE TABLE IF NOT EXISTS margin_ratio_baskets (
    id VARCHAR(50) PRIMARY KEY,
    basket_code VARCHAR(50) NOT NULL UNIQUE,
    basket_name VARCHAR(255) NOT NULL,
    nature VARCHAR(20) NOT NULL DEFAULT 'NORMAL', -- SYSTEM, COMPLIANCE, NORMAL
    effective_date TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    expiry_date TIMESTAMP WITH TIME ZONE,
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE', -- ACTIVE, EXPIRED
    approval_status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE', -- ACTIVE, PENDING
    maker_id VARCHAR(50),
    checker_id VARCHAR(50),
    version_id BIGINT NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS margin_ratio_basket_items (
    id VARCHAR(50) PRIMARY KEY,
    basket_id VARCHAR(50) NOT NULL REFERENCES margin_ratio_baskets(id) ON DELETE CASCADE,
    contract_code VARCHAR(30) NOT NULL,
    individual_margin_ratio_pct NUMERIC(5,2) NOT NULL DEFAULT 100.00,
    corporate_margin_ratio_pct NUMERIC(5,2) NOT NULL DEFAULT 100.00
);

-- 7. Position Limit Baskets & Items (HDSD 2.2.10)
CREATE TABLE IF NOT EXISTS position_limit_baskets (
    id VARCHAR(50) PRIMARY KEY,
    basket_code VARCHAR(50) NOT NULL UNIQUE,
    basket_name VARCHAR(255) NOT NULL,
    nature VARCHAR(20) NOT NULL DEFAULT 'NORMAL', -- SYSTEM, COMPLIANCE, NORMAL
    effective_date TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    expiry_date TIMESTAMP WITH TIME ZONE,
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE', -- ACTIVE, EXPIRED
    approval_status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE', -- ACTIVE, PENDING
    maker_id VARCHAR(50),
    checker_id VARCHAR(50),
    version_id BIGINT NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS position_limit_basket_items (
    id VARCHAR(50) PRIMARY KEY,
    basket_id VARCHAR(50) NOT NULL REFERENCES position_limit_baskets(id) ON DELETE CASCADE,
    ref_type VARCHAR(20) NOT NULL, -- COMMODITY, CONTRACT
    ref_code VARCHAR(50) NOT NULL,
    individual_limit INT NOT NULL DEFAULT 100,
    corporate_limit INT NOT NULL DEFAULT 500
);

-- 8. Fee Schedules & Details (HDSD 2.2.11)
CREATE TABLE IF NOT EXISTS fee_schedules (
    id VARCHAR(50) PRIMARY KEY,
    fee_code VARCHAR(50) NOT NULL UNIQUE,
    fee_name VARCHAR(255) NOT NULL,
    fee_type VARCHAR(30) NOT NULL DEFAULT 'TRADING_FEE', -- TRADING_FEE, CASH_INTEREST, IM_INTEREST
    nature VARCHAR(20) NOT NULL DEFAULT 'NORMAL', -- SYSTEM, NORMAL, CUSTOMER
    scope VARCHAR(20) NOT NULL DEFAULT 'ALL', -- ALL, COMMODITY, CONTRACT
    min_fee NUMERIC(18,4) DEFAULT 0.0000,
    max_fee NUMERIC(18,4) DEFAULT 0.0000,
    calc_type VARCHAR(20) NOT NULL DEFAULT 'FIXED', -- FIXED, PERCENTAGE
    calc_basis VARCHAR(30) NOT NULL DEFAULT 'TRANSACTION_QTY', -- TRANSACTION_VALUE, TRANSACTION_QTY
    fee_value NUMERIC(18,4) NOT NULL DEFAULT 0.0000,
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE', -- ACTIVE, INACTIVE
    effective_date TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    expiry_date TIMESTAMP WITH TIME ZONE,
    channel VARCHAR(30) NOT NULL DEFAULT 'ALL', -- ALL, ONLINE, FLOOR, CALL_CENTER, MOBILE, OPEN_API
    order_side VARCHAR(10) NOT NULL DEFAULT 'ALL', -- ALL, BUY, SELL
    maker_id VARCHAR(50),
    checker_id VARCHAR(50),
    version_id BIGINT NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS fee_schedule_details (
    id VARCHAR(50) PRIMARY KEY,
    fee_schedule_id VARCHAR(50) NOT NULL REFERENCES fee_schedules(id) ON DELETE CASCADE,
    ref_type VARCHAR(20) NOT NULL, -- COMMODITY, CONTRACT
    ref_code VARCHAR(50) NOT NULL,
    fee_value NUMERIC(18,4) NOT NULL DEFAULT 0.0000
);

-- 9. Account Types (HDSD 2.2.12)
CREATE TABLE IF NOT EXISTS account_types (
    id VARCHAR(50) PRIMARY KEY,
    account_type_code VARCHAR(50) NOT NULL UNIQUE,
    account_type_name VARCHAR(255) NOT NULL,
    account_category VARCHAR(20) NOT NULL DEFAULT 'MARGIN_M', -- MARGIN_M, TRADING_T
    nature VARCHAR(20) NOT NULL DEFAULT 'NORMAL_N', -- COMPLIANCE_C, SYSTEM_S, NORMAL_N
    margin_basket_id VARCHAR(50) REFERENCES margin_ratio_baskets(id) ON DELETE SET NULL,
    limit_basket_id VARCHAR(50) REFERENCES position_limit_baskets(id) ON DELETE SET NULL,
    maintenance_margin_pct NUMERIC(5,2) NOT NULL DEFAULT 80.00,
    call_margin_pct NUMERIC(5,2) NOT NULL DEFAULT 70.00,
    force_close_pct NUMERIC(5,2) NOT NULL DEFAULT 50.00,
    applicable_subtype VARCHAR(30) NOT NULL DEFAULT 'STANDARD', -- STANDARD, LME, SPREAD, NANO
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE', -- ACTIVE, INACTIVE
    maker_id VARCHAR(50),
    checker_id VARCHAR(50),
    version_id BIGINT NOT NULL DEFAULT 1
);

-- 10. Approval Transactions Table (GD 9999 / 9998 / 9997 Approval Engine)
CREATE TABLE IF NOT EXISTS approval_transactions (
    id VARCHAR(50) PRIMARY KEY,
    trans_code VARCHAR(10) NOT NULL, -- 9999 (Add), 9998 (Edit), 9997 (Delete)
    entity_type VARCHAR(50) NOT NULL, -- SYSTEM_PARAM, CURRENCY_RATE, MEMBER, COMMODITY, CONTRACT, MARGIN_BASKET, LIMIT_BASKET, FEE_SCHEDULE, ACCOUNT_TYPE
    entity_id VARCHAR(100) NOT NULL,
    old_data JSONB,
    new_data JSONB NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'PENDING', -- PENDING, APPROVED, REJECTED
    maker_id VARCHAR(50) NOT NULL,
    checker_id VARCHAR(50),
    reject_reason TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    approved_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX IF NOT EXISTS idx_approval_transactions_pending ON approval_transactions(created_at) WHERE status = 'PENDING';

COMMIT;
