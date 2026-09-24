-- ==============================================================================
-- FCom Trading Platform - PostgreSQL DDL Rollback
-- Migration: 000003_security_and_audit_trail.down.sql
-- ==============================================================================

DROP TABLE IF EXISTS audit_logs CASCADE;
