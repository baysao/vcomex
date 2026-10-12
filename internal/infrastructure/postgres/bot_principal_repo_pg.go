package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

var _ port.BotPrincipalRepository = (*PgBotPrincipalRepository)(nil)

// PgBotPrincipalRepository lưu principal bot trong Postgres (16-01 AC-1).
type PgBotPrincipalRepository struct {
	pool *pgxpool.Pool
}

// NewPgBotPrincipalRepository khởi tạo store từ pool đã Ping.
func NewPgBotPrincipalRepository(pool *pgxpool.Pool) *PgBotPrincipalRepository {
	return &PgBotPrincipalRepository{pool: pool}
}

func (r *PgBotPrincipalRepository) Save(ctx context.Context, p *entity.BotPrincipal) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO bot_principals(principal_id, name, scopes, sub_account_no)
		VALUES ($1,$2,$3,$4)`,
		p.PrincipalID, p.Name, p.Scopes, p.SubAccountNo)
	if err != nil {
		return err
	}
	return nil
}

func (r *PgBotPrincipalRepository) FindByID(ctx context.Context, principalID string) (*entity.BotPrincipal, error) {
	var p entity.BotPrincipal
	var revokedAt *time.Time
	err := r.pool.QueryRow(ctx, `SELECT principal_id, name, scopes, sub_account_no, revoked_at, created_at
		FROM bot_principals WHERE principal_id=$1`, principalID).Scan(
		&p.PrincipalID, &p.Name, &p.Scopes, &p.SubAccountNo, &revokedAt, &p.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, port.ErrBotPrincipalNotFound
		}
		return nil, err
	}
	p.RevokedAt = revokedAt
	return &p, nil
}

func (r *PgBotPrincipalRepository) Revoke(ctx context.Context, principalID string) error {
	tag, err := r.pool.Exec(ctx, `UPDATE bot_principals SET revoked_at=now()
		WHERE principal_id=$1 AND revoked_at IS NULL`, principalID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		// Không có dòng hoặc đã revoked: phân biệt để caller behavior đúng.
		if _, ferr := r.FindByID(ctx, principalID); ferr != nil {
			return ferr
		}
	}
	return nil
}
