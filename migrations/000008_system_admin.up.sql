-- Migration 000008: System Admin (Branches, Working Calendar, Message Templates, System Sessions)
-- Spec: HDSD Section 2.7

-- 1. Branches Table
CREATE TABLE IF NOT EXISTS branches (
    id VARCHAR(64) PRIMARY KEY,
    branch_code VARCHAR(32) NOT NULL UNIQUE,
    branch_name VARCHAR(255) NOT NULL,
    address TEXT NOT NULL,
    phone VARCHAR(32) NOT NULL,
    email VARCHAR(128) NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'ACTIVE',
    maker_id VARCHAR(64) NOT NULL,
    checker_id VARCHAR(64),
    approved_at TIMESTAMP WITH TIME ZONE,
    rejected_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    version_id BIGINT NOT NULL DEFAULT 1
);

CREATE INDEX idx_branches_code ON branches(branch_code);
CREATE INDEX idx_branches_status ON branches(status);

-- 2. Trading Calendar Table
CREATE TABLE IF NOT EXISTS trading_calendar (
    id VARCHAR(64) PRIMARY KEY,
    calendar_date DATE NOT NULL UNIQUE,
    is_holiday BOOLEAN NOT NULL DEFAULT FALSE,
    holiday_name VARCHAR(255),
    market_hours JSONB NOT NULL DEFAULT '{}'::jsonb,
    maker_id VARCHAR(64) NOT NULL,
    checker_id VARCHAR(64),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_trading_calendar_date ON trading_calendar(calendar_date);
CREATE INDEX idx_trading_calendar_holiday ON trading_calendar(is_holiday);

-- 3. Message Templates Table
CREATE TABLE IF NOT EXISTS message_templates (
    id VARCHAR(64) PRIMARY KEY,
    template_code VARCHAR(64) NOT NULL UNIQUE,
    template_name VARCHAR(255) NOT NULL,
    channel VARCHAR(32) NOT NULL, -- 'SMS', 'EMAIL'
    subject VARCHAR(255),
    content TEXT NOT NULL,
    variables JSONB NOT NULL DEFAULT '[]'::jsonb,
    status VARCHAR(32) NOT NULL DEFAULT 'ACTIVE',
    maker_id VARCHAR(64) NOT NULL,
    checker_id VARCHAR(64),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_templates_code ON message_templates(template_code);
CREATE INDEX idx_templates_channel ON message_templates(channel);

-- 4. System Sessions Table
CREATE TABLE IF NOT EXISTS system_sessions (
    id VARCHAR(64) PRIMARY KEY,
    session_id VARCHAR(128) NOT NULL UNIQUE,
    user_id VARCHAR(64) NOT NULL,
    user_role VARCHAR(64) NOT NULL,
    ip_address VARCHAR(64) NOT NULL,
    user_agent TEXT NOT NULL,
    login_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    last_activity_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    status VARCHAR(32) NOT NULL DEFAULT 'ACTIVE', -- 'ACTIVE', 'EXPIRED', 'KILLED'
    killed_by VARCHAR(64),
    killed_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX idx_sessions_user_status ON system_sessions(user_id, status);
CREATE INDEX idx_sessions_session_id ON system_sessions(session_id);
