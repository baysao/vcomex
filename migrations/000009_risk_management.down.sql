-- Migration 000009 Down: Risk Management

DROP TABLE IF EXISTS positions_for_force_close;
DROP TABLE IF EXISTS pending_orders_for_cancel;
DROP TABLE IF EXISTS margin_violations;
DROP TABLE IF EXISTS account_risk_status;
