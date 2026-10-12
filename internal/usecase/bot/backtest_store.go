package bot

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
)

// BacktestStore lưu trữ các run backtest và fills mô phỏng (16-04 AC-2/AC-3).
// Không chạm venue, không thay đổi dữ liệu live.
// Schema: backtest_runs, backtest_fills (versioned cùng engine+config).
type BacktestStore struct {
	pool *pgxpool.Pool
}

// NewBacktestStore khởi tạo store từ pgx pool đã Ping.
func NewBacktestStore(pool *pgxpool.Pool) *BacktestStore {
	return &BacktestStore{pool: pool}
}

// BacktestRun là ảnh chụp một lần chạy backtest (config snapshot, thời gian, kết quả tóm tắt).
type BacktestRun struct {
	ID           int64
	StrategyID   string // ví dụ "GRID-ARITH"
	SubAccountNo string
	Symbol       string
	Timeframe    string // ví dụ "1h"
	StartedAt    time.Time
	EndedAt      time.Time
	ConfigJSON   []byte // BacktestConfig mã hoá JSON
	ResultJSON   []byte // BacktestResult mã hoá JSON (tóm tắt báo cáo)
	CreatedAt    time.Time
	VersionID    int64  // optimistic lock như live
	CreatedBy    string // hoặc để trống nếu auto-gen
}

// BacktestFill là một fill mô phỏng trong backtest (đơn giản hơn venue fill vì không có order id thật).
type BacktestFill struct {
	ID        int64
	RunID     int64
	BarIndex  int    // chỉ số nến trong chuỗi input
	OrderID   string // id lệnh trong engine
	Side      entity.OrderSide
	Quantity  decimal.Decimal
	Price     decimal.Decimal
	Fee       decimal.Decimal
	FilledAt  time.Time // thời gian giả lập (bar close)
	VersionID int64
}

// SaveRun lưu cấu hình + kết quả tóm tắt của một run backtest.
// Thêm mới (INSERT) — không UPDATE vì mỗi run là bản ghi không thay đổi.
func (s *BacktestStore) SaveRun(ctx context.Context, run BacktestRun) (int64, error) {
	const q = `
		INSERT INTO backtest_runs (
			strategy_id, sub_account_no, symbol, timeframe,
			started_at, ended_at, config_json, result_json,
			created_at, version_id, created_by
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
		) RETURNING id
	`
	var id int64
	err := s.pool.QueryRow(ctx, q,
		run.StrategyID, run.SubAccountNo, run.Symbol, run.Timeframe,
		run.StartedAt, run.EndedAt, run.ConfigJSON, run.ResultJSON,
		time.Now().UTC(), run.VersionID, run.CreatedBy,
	).Scan(&id)
	return id, err
}

// SaveFills lưu loạt fill mô phỏng cho một run (INSERT batch).
func (s *BacktestStore) SaveFills(ctx context.Context, fills []BacktestFill) error {
	if len(fills) == 0 {
		return nil
	}
	const q = `
		INSERT INTO backtest_fills (
			run_id, bar_index, order_id, side, quantity, price, fee, filled_at, version_id
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tx.Rollback(ctx)
			return
		}
		err = tx.Commit(ctx)
	}()
	for _, f := range fills {
		_, err := tx.Exec(ctx, q,
			f.RunID, f.BarIndex, f.OrderID, f.Side, f.Quantity, f.Price, f.Fee, f.FilledAt, f.VersionID,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

// ListRunsByStrategy trả về danh sách run theo strategy (mới nhất trước).
func (s *BacktestStore) ListRunsByStrategy(ctx context.Context, strategyID string, limit int) ([]BacktestRun, error) {
	const q = `
		SELECT id, strategy_id, sub_account_no, symbol, timeframe,
		       started_at, ended_at, config_json, result_json,
		       created_at, version_id, created_by
		FROM backtest_runs
		WHERE strategy_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`
	rows, err := s.pool.Query(ctx, q, strategyID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var runs []BacktestRun
	for rows.Next() {
		var r BacktestRun
		if err := rows.Scan(
			&r.ID, &r.StrategyID, &r.SubAccountNo, &r.Symbol, &r.Timeframe,
			&r.StartedAt, &r.EndedAt, &r.ConfigJSON, &r.ResultJSON,
			&r.CreatedAt, &r.VersionID, &r.CreatedBy,
		); err != nil {
			return nil, err
		}
		runs = append(runs, r)
	}
	return runs, rows.Err()
}

// GetRunByID lấy chi tiết một run theo ID.
func (s *BacktestStore) GetRunByID(ctx context.Context, id int64) (*BacktestRun, error) {
	const q = `
		SELECT id, strategy_id, sub_account_no, symbol, timeframe,
		       started_at, ended_at, config_json, result_json,
		       created_at, version_id, created_by
		FROM backtest_runs
		WHERE id = $1
	`
	var r BacktestRun
	err := s.pool.QueryRow(ctx, q, id).Scan(
		&r.ID, &r.StrategyID, &r.SubAccountNo, &r.Symbol, &r.Timeframe,
		&r.StartedAt, &r.EndedAt, &r.ConfigJSON, &r.ResultJSON,
		&r.CreatedAt, &r.VersionID, &r.CreatedBy,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &r, nil
}

// ListFillsByRun trả về fill mô phỏng của một run (theo bar_index).
func (s *BacktestStore) ListFillsByRun(ctx context.Context, runID int64) ([]BacktestFill, error) {
	const q = `
		SELECT id, run_id, bar_index, order_id, side, quantity, price, fee, filled_at, version_id
		FROM backtest_fills
		WHERE run_id = $1
		ORDER BY bar_index, id
	`
	rows, err := s.pool.Query(ctx, q, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var fills []BacktestFill
	for rows.Next() {
		var f BacktestFill
		if err := rows.Scan(
			&f.ID, &f.RunID, &f.BarIndex, &f.OrderID, &f.Side, &f.Quantity, &f.Price, &f.Fee, &f.FilledAt, &f.VersionID,
		); err != nil {
			return nil, err
		}
		fills = append(fills, f)
	}
	return fills, rows.Err()
}
