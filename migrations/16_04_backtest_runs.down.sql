-- Rollback cho 16_04_backtest_runs.up.sql (fills trước vì FK).

DROP TABLE IF EXISTS backtest_fills;
DROP TABLE IF EXISTS backtest_runs;
