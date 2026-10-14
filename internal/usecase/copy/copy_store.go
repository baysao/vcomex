package copy

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"fcom-trading-platform/internal/domain/entity"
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
	// Zero-value rỗng = PUBLIC (tránh CHECK violation cho caller cũ/test cũ).
	vis := string(m.Visibility)
	if vis == "" {
		vis = string(MasterPublic)
	}
	const q = `
		INSERT INTO copy_masters (master_id, owner_sub_no, strategy_id, symbol, status, nickname, intro, visibility, maker_id, checker_id, risk_score, version_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		ON CONFLICT (master_id) DO UPDATE SET
			owner_sub_no=EXCLUDED.owner_sub_no, strategy_id=EXCLUDED.strategy_id,
			symbol=EXCLUDED.symbol, status=EXCLUDED.status, nickname=EXCLUDED.nickname,
			intro=EXCLUDED.intro, visibility=EXCLUDED.visibility, maker_id=EXCLUDED.maker_id,
			checker_id=EXCLUDED.checker_id, risk_score=EXCLUDED.risk_score, version_id=EXCLUDED.version_id
	`
	_, err := s.pool.Exec(ctx, q, m.ID, m.OwnerSubNo, m.StrategyID, m.Symbol,
		string(m.Status), m.Nickname, m.Intro, vis,
		m.MakerID, m.CheckerID, m.RiskScore, m.VersionID)
	return err
}

func scanMaster(row pgx.Row) (*CopyMaster, error) {
	var m CopyMaster
	var status, visibility string
	err := row.Scan(&m.ID, &m.OwnerSubNo, &m.StrategyID, &m.Symbol, &status,
		&m.Nickname, &m.Intro, &visibility,
		&m.MakerID, &m.CheckerID, &m.RiskScore, &m.VersionID, &m.CreatedAt)
	if err != nil {
		return nil, err
	}
	m.Status = MasterStatus(status)
	m.Visibility = MasterVisibility(visibility)
	return &m, nil
}

func (s *PgCopyStore) GetMaster(ctx context.Context, id string) (*CopyMaster, error) {
	const q = `SELECT master_id, owner_sub_no, strategy_id, symbol, status, nickname, intro, visibility, maker_id, checker_id, risk_score, version_id, created_at FROM copy_masters WHERE master_id=$1`
	m, err := scanMaster(s.pool.QueryRow(ctx, q, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("%w: %s", ErrMasterNotFound, id)
	}
	return m, err
}

func (s *PgCopyStore) ListDiscoverableMasters(ctx context.Context) ([]*CopyMaster, error) {
	const q = `SELECT master_id, owner_sub_no, strategy_id, symbol, status, nickname, intro, visibility, maker_id, checker_id, risk_score, version_id, created_at FROM copy_masters WHERE status IN ('APPROVED','RETIRED') AND visibility='PUBLIC' ORDER BY created_at`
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

// ListOwnerMasters trả mọi master của 1 owner (kể PENDING — chủ xem đơn mình,
// 16-11 đóng backlog 16-07).
func (s *PgCopyStore) ListOwnerMasters(ctx context.Context, ownerSubNo string) ([]*CopyMaster, error) {
	const q = `SELECT master_id, owner_sub_no, strategy_id, symbol, status, nickname, intro, visibility, maker_id, checker_id, risk_score, version_id, created_at FROM copy_masters WHERE owner_sub_no=$1 ORDER BY created_at`
	rows, err := s.pool.Query(ctx, q, ownerSubNo)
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

func (s *PgCopyStore) ListFollowerSubs(ctx context.Context, followerSubNo string) ([]*CopySubscription, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+subCols+` FROM copy_subscriptions WHERE follower_sub_no=$1 ORDER BY created_at`, followerSubNo)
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
	_ FillStore      = (*PgCopyStore)(nil)
	_ MasterStore    = (*MemStores)(nil)
	_ SubStore       = (*MemStores)(nil)
	_ BroadcastStore = (*MemStores)(nil)
	_ FillStore      = (*MemStores)(nil)
)

// --- FillStore PG (16-13) -------------------------------------------------

func (s *PgCopyStore) AppendFill(ctx context.Context, f MasterFill) error {
	// Idempotent theo intent (cùng semantics legs follower): publish lại cùng
	// intent không lỗi; matching dưới tính lại deterministically.
	const q = `
		INSERT INTO master_fills (intent_id, master_id, symbol, side, lots, price, matched_lots)
		VALUES ($1,$2,$3,$4,$5,$6,0)
		ON CONFLICT (intent_id) DO NOTHING
	`
	_, err := s.pool.Exec(ctx, q, f.IntentID, f.MasterID, f.Symbol, string(f.Side), f.QtyLots, f.Price)
	return err
}

const fillCols = `intent_id, master_id, symbol, side, lots, price, matched_lots, created_at`

func scanFill(row pgx.Row) (*MasterFill, error) {
	var f MasterFill
	var side string
	err := row.Scan(&f.IntentID, &f.MasterID, &f.Symbol, &side, &f.QtyLots, &f.Price, &f.MatchedLots, &f.CreatedAt)
	if err != nil {
		return nil, err
	}
	f.Side = entity.OrderSide(side)
	return &f, nil
}

func (s *PgCopyStore) ListOpenFills(ctx context.Context, masterID, symbol string) ([]*MasterFill, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+fillCols+` FROM master_fills WHERE master_id=$1 AND symbol=$2 AND matched_lots < lots ORDER BY created_at, intent_id`, masterID, symbol)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*MasterFill
	for rows.Next() {
		f, err := scanFill(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (s *PgCopyStore) MarkFillMatched(ctx context.Context, intentID string, matchedLots int64) error {
	tag, err := s.pool.Exec(ctx, `UPDATE master_fills SET matched_lots=$2 WHERE intent_id=$1`, intentID, matchedLots)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("không thấy fill %s", intentID)
	}
	return nil
}

func (s *PgCopyStore) ListFillsSince(ctx context.Context, masterID string, since time.Time) ([]*MasterFill, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+fillCols+` FROM master_fills WHERE master_id=$1 AND created_at >= $2 ORDER BY created_at, intent_id`, masterID, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*MasterFill
	for rows.Next() {
		f, err := scanFill(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (s *PgCopyStore) AppendRealized(ctx context.Context, r MasterRealized) error {
	const q = `INSERT INTO master_realized (master_id, symbol, close_intent_id, open_intent_id, points, lots)
		VALUES ($1,$2,$3,$4,$5,$6) ON CONFLICT (close_intent_id, open_intent_id) DO NOTHING`
	_, err := s.pool.Exec(ctx, q, r.MasterID, r.Symbol, r.CloseIntent, r.OpenIntent, r.Points, r.Lots)
	return err
}

func (s *PgCopyStore) GetFill(ctx context.Context, intentID string) (*MasterFill, error) {
	f, err := scanFill(s.pool.QueryRow(ctx, `SELECT `+fillCols+` FROM master_fills WHERE intent_id=$1`, intentID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("không thấy fill %s", intentID)
	}
	return f, err
}

func (s *PgCopyStore) ListRealizedSince(ctx context.Context, masterID string, since time.Time) ([]*MasterRealized, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, master_id, symbol, points, lots, created_at FROM master_realized WHERE master_id=$1 AND created_at >= $2 ORDER BY created_at, id`, masterID, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*MasterRealized
	for rows.Next() {
		var r MasterRealized
		if err := rows.Scan(&r.ID, &r.MasterID, &r.Symbol, &r.Points, &r.Lots, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &r)
	}
	return out, rows.Err()
}

func (s *PgCopyStore) UpsertSnap(ctx context.Context, snap MasterEquitySnap) error {
	day, err := time.Parse("2006-01-02", snap.Day)
	if err != nil {
		return err
	}
	const q = `
		INSERT INTO master_equity_snaps (master_id, day, cum_points)
		VALUES ($1,$2,$3)
		ON CONFLICT (master_id, day) DO UPDATE SET cum_points=EXCLUDED.cum_points
	`
	_, err = s.pool.Exec(ctx, q, snap.MasterID, day, snap.CumPoints)
	return err
}

func (s *PgCopyStore) ListSnaps(ctx context.Context, masterID string, limit int) ([]*MasterEquitySnap, error) {
	if limit <= 0 {
		limit = 30
	}
	rows, err := s.pool.Query(ctx, `SELECT master_id, day, cum_points FROM master_equity_snaps WHERE master_id=$1 ORDER BY day DESC LIMIT $2`, masterID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*MasterEquitySnap
	for rows.Next() {
		var snap MasterEquitySnap
		var day time.Time
		if err := rows.Scan(&snap.MasterID, &day, &snap.CumPoints); err != nil {
			return nil, err
		}
		snap.Day = day.Format("2006-01-02")
		out = append(out, &snap)
	}
	return out, rows.Err()
}
