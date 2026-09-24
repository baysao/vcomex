-- ==============================================================================
-- FCom Trading Platform - PostgreSQL DDL Migration
-- Migration: 000002_commodities_and_cash.down.sql
-- Rollback: Commodities, Contracts, Exchange Rates, Fee Schemes & Cash Ledger
-- ==============================================================================

DROP TABLE IF EXISTS cash_transactions CASCADE;
DROP TABLE IF EXISTS fee_schemes CASCADE;
DROP TABLE IF EXISTS margin_baskets CASCADE;
DROP TABLE IF EXISTS exchange_rates CASCADE;
DROP TABLE IF EXISTS contracts CASCADE;
DROP TABLE IF EXISTS commodities CASCADE;
