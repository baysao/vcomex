package postgres

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

var _ port.TradingBotRepository = (*PgTradingBotRepository)(nil)

// PgTradingBotRepository lưu instances + fills trading-bot trong Postgres (16-20 AC-3).
type PgTradingBotRepository struct {
	pool *pgxpool.Pool
}

// NewPgTradingBotRepository khởi tạo store từ pool đã Ping.
func NewPgTradingBotRepository(pool *pgxpool.Pool) *PgTradingBotRepository {
	return &PgTradingBotRepository{pool: pool}
}

func isUniqueViolation(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		return false
	}
	return constraint == "" || strings.Contains(pgErr.ConstraintName, constraint)
}

func (r *PgTradingBotRepository) Save(ctx context.Context, b *entity.TradingBot) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO trading_bot_instances
		(id, owner_sub_no, type, symbol, direction, leverage_x, params, capital, status, paper, version_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,1)`,
		b.ID, b.OwnerSubNo, string(b.Type), b.Symbol, b.Direction, b.LeverageX,
		string(b.ParamsJSON), b.Capital.StringFixed(4), string(b.Status), b.Paper)
	if err != nil {
		if isUniqueViolation(err, "trading_bot_instances_pkey") {
			return port.ErrTradingBotExists
		}
		return err
	}
	return nil
}

func scanBot(row pgx.Row) (*entity.TradingBot, error) {
	var b entity.TradingBot
	var typ, status, params string
	err := row.Scan(&b.ID, &b.OwnerSubNo, &typ, &b.Symbol, &b.Direction, &b.LeverageX,
		&params, &b.Capital, &status, &b.Paper, &b.Version, &b.CreatedAt, &b.UpdatedAt)
	if err != nil {
		return nil, err
	}
	b.Type = entity.BotType(typ)
	b.Status = entity.BotStatus(status)
	b.ParamsJSON = []byte(params)
	return &b, nil
}

const botColumns = `id, owner_sub_no, type, symbol, direction, leverage_x, params, capital, status, paper, version_id, created_at, updated_at`

func (r *PgTradingBotRepository) FindByID(ctx context.Context, id string) (*entity.TradingBot, error) {
	b, err := scanBot(r.pool.QueryRow(ctx, `SELECT `+botColumns+` FROM trading_bot_instances WHERE id=$1`, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, port.ErrTradingBotNotFound
		}
		return nil, err
	}
	return b, nil
}

func (r *PgTradingBotRepository) ListByOwner(ctx context.Context, ownerSubNo string) ([]*entity.TradingBot, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+botColumns+` FROM trading_bot_instances
		WHERE owner_sub_no=$1 ORDER BY created_at DESC, id DESC`, ownerSubNo)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*entity.TradingBot{}
	for rows.Next() {
		b, err := scanBot(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (r *PgTradingBotRepository) UpdateStatus(ctx context.Context, id string, version int64, status entity.BotStatus) error {
	tag, err := r.pool.Exec(ctx, `UPDATE trading_bot_instances
		SET status=$1, version_id=version_id+1, updated_at=now()
		WHERE id=$2 AND version_id=$3`, string(status), id, version)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		if _, ferr := r.FindByID(ctx, id); ferr != nil {
			return ferr
		}
		return port.ErrTradingBotVersionConflict
	}
	return nil
}

func (r *PgTradingBotRepository) AppendFill(ctx context.Context, f *port.TradingBotFill) error {
	err := r.pool.QueryRow(ctx, `INSERT INTO trading_bot_fills
		(instance_id, code, side, price, qty, fee, simulated)
		VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id, filled_at`,
		f.InstanceID, f.Code, f.Side, f.Price.StringFixed(4), f.Qty.StringFixed(4),
		f.Fee.StringFixed(4), f.Simulated).Scan(&f.ID, &f.FilledAt)
	if err != nil {
		if isUniqueViolation(err, "trading_bot_fills_code_key") {
			return port.ErrTradingBotFillExists
		}
		return err
	}
	return nil
}

func (r *PgTradingBotRepository) ListFills(ctx context.Context, instanceID string) ([]*port.TradingBotFill, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, instance_id, code, side, price, qty, fee, simulated, filled_at
		FROM trading_bot_fills WHERE instance_id=$1 ORDER BY id ASC`, instanceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*port.TradingBotFill{}
	for rows.Next() {
		var f port.TradingBotFill
		if err := rows.Scan(&f.ID, &f.InstanceID, &f.Code, &f.Side, &f.Price, &f.Qty,
			&f.Fee, &f.Simulated, &f.FilledAt); err != nil {
			return nil, err
		}
		out = append(out, &f)
	}
	return out, rows.Err()
}
