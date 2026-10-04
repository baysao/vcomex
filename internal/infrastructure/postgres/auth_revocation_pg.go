package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"fcom-trading-platform/internal/infrastructure/persistence"
)

var _ persistence.TokenRevocationStore = (*PgRevocationStore)(nil)

// PgRevocationStore lưu denylist token đã logout trong Postgres để thu hồi
// sống sót restart. Chỉ lưu SHA-256 hash, không bao giờ token thô.
type PgRevocationStore struct {
	pool *pgxpool.Pool
}

// NewPgRevocationStore khởi tạo store từ pool đã Ping.
func NewPgRevocationStore(pool *pgxpool.Pool) *PgRevocationStore {
	return &PgRevocationStore{pool: pool}
}

func (r *PgRevocationStore) Revoke(ctx context.Context, tokenHash string, expiresAt time.Time) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO revoked_tokens(token_hash, expires_at)
		VALUES ($1,$2)
		ON CONFLICT (token_hash) DO UPDATE SET expires_at=EXCLUDED.expires_at`,
		tokenHash, expiresAt.UTC())
	return err
}

func (r *PgRevocationStore) IsRevoked(ctx context.Context, tokenHash string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS(
		SELECT 1 FROM revoked_tokens WHERE token_hash=$1 AND expires_at > now()
	)`, tokenHash).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func (r *PgRevocationStore) PurgeExpired(ctx context.Context) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM revoked_tokens WHERE expires_at <= now()`)
	return err
}
