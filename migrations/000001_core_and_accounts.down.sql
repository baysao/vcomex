-- ==============================================================================
-- FCom Trading Platform - PostgreSQL DDL Migration
-- Migration: 000001_core_and_accounts.down.sql
-- Rollback: Core, RBAC, Customers, Trading Accounts & Sub Accounts
-- ==============================================================================

DROP TABLE IF EXISTS account_bank_accounts CASCADE;
DROP TABLE IF EXISTS sub_accounts CASCADE;
DROP TABLE IF EXISTS account_types CASCADE;
DROP TABLE IF EXISTS trading_accounts CASCADE;
DROP TABLE IF EXISTS customers CASCADE;
DROP TABLE IF EXISTS user_roles CASCADE;
DROP TABLE IF EXISTS role_permissions CASCADE;
DROP TABLE IF EXISTS permissions CASCADE;
DROP TABLE IF EXISTS roles CASCADE;
DROP TABLE IF EXISTS users CASCADE;
