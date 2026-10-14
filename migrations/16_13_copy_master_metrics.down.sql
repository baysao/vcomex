-- Rollback cho 16_13_copy_master_metrics.up.sql (chỉ gỡ 3 bảng đã thêm).

DROP TABLE IF EXISTS master_equity_snaps;
DROP TABLE IF EXISTS master_realized;
DROP TABLE IF EXISTS master_fills;
