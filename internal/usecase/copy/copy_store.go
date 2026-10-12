package copy

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PgCopyStore lưu masters/subs/broadcasts (16-05 Task 1). Không chạm venue,
// không đụng bảng live. Schema: 16_05_copy_trade.
type PgCopyStore struct {
	pool *pgxpool.Pool
}

func NewPgCopyStore(pool *pgxpool.Pool) *PgCopyStore { return &PgCopyStore{pool: pool} }

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func (s *PgCopyStore) SaveMaster(ctx context.Context, m *CopyMaster) error {
	const q = `
		INSERT INTO copy_masters (master_id, owner_sub_no, strategy_id, symbol, status, maker_id, checker_id, risk_score, version_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		ON CONFLICT (master_id) DO UPDATE SET
			owner_sub_no=EXCLUDED.owner_sub_no, strategy_id=EXCLUDED.strategy_id,
			symbol=EXCLUDED.symbol, status=EXCLUDED.status, maker_id=EXCLUDED.maker_id,
			checker_id=EXCLUDED.checker_id, risk_score=EXCLUDED.risk_score, version_id=EXCLUDED.version_id
	`
	_, err := s.pool.Exec(ctx, q, m.ID, m.OwnerSubNo, m.StrategyID, m.Symbol,
		string(m.Status), m.MakerID, m.CheckerID, m.RiskScore, m.VersionID)
	return err
}

func scanMaster(row pgx.Row) (*CopyMaster, error) {
	var m CopyMaster
	var status string
	err := row.Scan(&m.ID, &m.OwnerSubNo, &m.StrategyID, &m.Symbol, &status,
		&m.MakerID, &m.CheckerID, &m.RiskScore, &m.VersionID, &m.CreatedAt)
	if err != nil {
		return nil, err
	}
	m.Status = MasterStatus(status)
	return &m, nil
}

func (s *PgCopyStore) GetMaster(ctx context.Context, id string) (*CopyMaster, error) {
	const q = `SELECT master_id, owner_sub_no, strategy_id, symbol, status, maker_id, checker_id, risk_score, version_id, created_at FROM copy_masters WHERE master_id=$1`
	m, err := scanMaster(s.pool.QueryRow(ctx, q, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("%w: %s", ErrMasterNotFound, id)
	}
	return m, err
}

func (s *PgCopyStore) ListDiscoverableMasters(ctx context.Context) ([]*CopyMaster, error) {
	const q = `SELECT master_id, owner_sub_no, strategy_id, symbol, status, maker_id, checker_id, risk_score, version_id, created_at FROM copy_masters WHERE status IN ('APPROVED','RETIRED') ORDER BY created_at`
	rows, err := s.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*CopyMaster
	for rows.Next() {
		m, err := scanMaster(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *PgCopyStore) SaveSub(ctx context.Context, sub *CopySubscription) error {
	const q = `
		INSERT INTO copy_subscriptions (sub_id, master_id, follower_sub_no, mode, amount, equity, max_slippage_bps, csl_pct, hwm, consecutive_skips, paused, detached, version_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
	`
	_, err := s.pool.Exec(ctx, q, sub.ID, sub.MasterID, sub.FollowerSubNo, string(sub.Mode),
		sub.Amount, sub.Equity, sub.MaxSlippageBps, sub.CslPct, sub.HWM,
		sub.ConsecutiveSkips, sub.Paused, sub.Detached, sub.VersionID)
	if isUniqueViolation(err) {
		return fmt.Errorf("%w: %s/%s", ErrSubExists, sub.MasterID, sub.FollowerSubNo)
	}
	return err
}

func scanSub(row pgx.Row) (*CopySubscription, error) {
	var sub CopySubscription
	var mode string
	err := row.Scan(&sub.ID, &sub.MasterID, &sub.FollowerSubNo, &mode, &sub.Amount,
		&sub.Equity, &sub.MaxSlippageBps, &sub.CslPct, &sub.HWM, &sub.ConsecutiveSkips,
		&sub.Paused, &sub.Detached, &sub.VersionID, &sub.CreatedAt)
	if err != nil {
		return nil, err
	}
	sub.Mode = SubMode(mode)
	return &sub, nil
}

const subCols = `sub_id, master_id, follower_sub_no, mode, amount, equity, max_slippage_bps, csl_pct, hwm, consecutive_skips, paused, detached, version_id, created_at`

func (s *PgCopyStore) GetSub(ctx context.Context, id string) (*CopySubscription, error) {
	sub, err := scanSub(s.pool.QueryRow(ctx, `SELECT `+subCols+` FROM copy_subscriptions WHERE sub_id=$1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("%w: %s", ErrSubNotFound, id)
	}
	return sub, err
}

func (s *PgCopyStore) ListActiveSubs(ctx context.Context, masterID string) ([]*CopySubscription, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+subCols+` FROM copy_subscriptions WHERE master_id=$1 AND detached=FALSE ORDER BY created_at`, masterID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*CopySubscription
	for rows.Next() {
		sub, err := scanSub(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, sub)
	}
	return out, rows.Err()
}

func (s *PgCopyStore) UpdateSub(ctx context.Context, sub *CopySubscription) error {
	const q = `
		UPDATE copy_subscriptions SET mode=$2, amount=$3, equity=$4, max_slippage_bps=$5,
			csl_pct=$6, hwm=$7, consecutive_skips=$8, paused=$9, detached=$10, version_id=$11
		WHERE sub_id=$1
	`
	tag, err := s.pool.Exec(ctx, q, sub.ID, string(sub.Mode), sub.Amount, sub.Equity,
		sub.MaxSlippageBps, sub.CslPct, sub.HWM, sub.ConsecutiveSkips, sub.Paused, sub.Detached, sub.VersionID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: %s", ErrSubNotFound, sub.ID)
	}
	return nil
}

func (s *PgCopyStore) AppendBroadcast(ctx context.Context, r BroadcastRecord) error {
	const q = `
		INSERT INTO copy_broadcasts (master_intent_id, master_id, follower_sub_no, follower_client_order_id, side, quantity, master_price)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
	`
	_, err := s.pool.Exec(ctx, q, r.MasterIntentID, r.MasterID, r.FollowerSubNo,
		r.FollowerClientOrder, r.Side, r.Quantity, r.MasterPrice)
	if isUniqueViolation(err) {
		return fmt.Errorf("broadcast trùng leg %s", r.FollowerClientOrder)
	}
	return err
}

const bcCols = `id, master_intent_id, master_id, follower_sub_no, follower_client_order_id, side, quantity, master_price, created_at`

func scanBroadcast(row pgx.Row) (BroadcastRecord, error) {
	var r BroadcastRecord
	err := row.Scan(&r.ID, &r.MasterIntentID, &r.MasterID, &r.FollowerSubNo,
		&r.FollowerClientOrder, &r.Side, &r.Quantity, &r.MasterPrice, &r.CreatedAt)
	return r, err
}

func (s *PgCopyStore) ListByMasterIntent(ctx context.Context, intentID string) ([]BroadcastRecord, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+bcCols+` FROM copy_broadcasts WHERE master_intent_id=$1 ORDER BY id`, intentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BroadcastRecord
	for rows.Next() {
		r, err := scanBroadcast(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *PgCopyStore) FindByFollowerOrder(ctx context.Context, clientOrderID string) (*BroadcastRecord, error) {
	r, err := scanBroadcast(s.pool.QueryRow(ctx, `SELECT `+bcCols+` FROM copy_broadcasts WHERE follower_client_order_id=$1`, clientOrderID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("không thấy leg %s", clientOrderID)
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// Đảm bảo PG store thỏa seam service dùng.
var (
	_ MasterStore    = (*PgCopyStore)(nil)
	_ SubStore       = (*PgCopyStore)(nil)
	_ BroadcastStore = (*PgCopyStore)(nil)
	_ MasterStore    = (*MemStores)(nil)
	_ SubStore       = (*MemStores)(nil)
	_ BroadcastStore = (*MemStores)(nil)
)
