package postgres

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"fcom-trading-platform/internal/domain/entity"
)

var ErrTradingTermNotFound = errors.New("không tìm thấy điều khoản giao dịch")

type tradingTermQuerier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

type PgTradingTermRepository struct {
	pool tradingTermQuerier
}

func NewPgTradingTermRepository(pool tradingTermQuerier) *PgTradingTermRepository {
	return &PgTradingTermRepository{pool: pool}
}

const tradingTermColumns = `id, customer_id, agreed_terms, agreed_privacy, agreed_mxv_sharing,
	effective_date, expiry_date, version_id, created_at, updated_at`

func scanTradingTerm(row pgx.Row) (*entity.TradingTerm, error) {
	t := &entity.TradingTerm{}
	err := row.Scan(
		&t.ID,
		&t.CustomerID,
		&t.AgreedTerms,
		&t.AgreedPrivacy,
		&t.AgreedMxvSharing,
		&t.EffectiveDate,
		&t.ExpiryDate,
		&t.VersionID,
		&t.CreatedAt,
		&t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return t, nil
}

func (r *PgTradingTermRepository) Create(ctx context.Context, term *entity.TradingTerm) error {
	if strings.TrimSpace(term.ID) == "" {
		return errors.New("trading_term id is required")
	}

	const query = `INSERT INTO customer_trading_terms (id, customer_id, agreed_terms, agreed_privacy, agreed_mxv_sharing,
		effective_date, expiry_date, version_id, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING created_at, updated_at, version_id`

	return r.pool.QueryRow(ctx, query,
		term.ID,
		term.CustomerID,
		term.AgreedTerms,
		term.AgreedPrivacy,
		term.AgreedMxvSharing,
		dateArg(derefTime(term.EffectiveDate)),
		dateArg(derefTime(term.ExpiryDate)),
		maxInt64(term.VersionID, 1),
	).Scan(&term.CreatedAt, &term.UpdatedAt, &term.VersionID)
}

func (r *PgTradingTermRepository) GetByCustomerID(ctx context.Context, customerID string) ([]*entity.TradingTerm, error) {
	const query = `SELECT ` + tradingTermColumns + ` FROM customer_trading_terms WHERE customer_id = $1 ORDER BY id`
	rows, err := r.pool.Query(ctx, query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*entity.TradingTerm
	for rows.Next() {
		t, err := scanTradingTerm(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return results, nil
}

func (r *PgTradingTermRepository) Save(ctx context.Context, term *entity.TradingTerm) error {
	if strings.TrimSpace(term.ID) == "" {
		return errors.New("trading_term id is required")
	}

	const query = `UPDATE customer_trading_terms SET
		agreed_terms = $3, agreed_privacy = $4, agreed_mxv_sharing = $5,
		effective_date = $6, expiry_date = $7, version_id = version_id + 1
		WHERE id = $1 AND customer_id = $2
		RETURNING version_id`

	return r.pool.QueryRow(ctx, query,
		term.ID, term.CustomerID,
		term.AgreedTerms, term.AgreedPrivacy, term.AgreedMxvSharing,
		dateArg(derefTime(term.EffectiveDate)),
		dateArg(derefTime(term.ExpiryDate)),
	).Scan(&term.VersionID)
}

func (r *PgTradingTermRepository) DeleteByCustomerID(ctx context.Context, customerID string) error {
	const query = `DELETE FROM customer_trading_terms WHERE customer_id = $1`
	tag, err := r.pool.Exec(ctx, query, customerID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrTradingTermNotFound
	}
	return nil
}