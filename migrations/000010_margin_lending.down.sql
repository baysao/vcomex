-- ==============================================================================
-- FCom Trading Platform - PostgreSQL DDL Migration
-- Migration: 000010_margin_lending.down.sql
-- Domain: Margin Lending (Vay Ký quỹ) - Rollback
-- Phase: 14 (EPC-10) - Plan 14-01
-- ==============================================================================
--
-- Thứ tự DROP ngược với thứ tự CREATE để không vi phạm ràng buộc FK:
--   loan_interest_accruals -> loan_transactions -> loan_facilities -> loan_products
--
-- CẢNH BÁO: rollback sẽ XÓA vĩnh viễn toàn bộ dữ liệu tín dụng. Chỉ dùng trên
-- môi trường phát triển/test; trên production phải theo quy trình DRP
-- (xem `fcom-disaster-recovery-drp.md`).
-- ==============================================================================

DROP TABLE IF EXISTS loan_interest_accruals;
DROP TABLE IF EXISTS loan_transactions;
DROP TABLE IF EXISTS loan_facilities;
DROP TABLE IF EXISTS loan_products;
