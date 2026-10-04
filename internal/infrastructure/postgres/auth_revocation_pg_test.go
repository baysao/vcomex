package postgres

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	migrationfiles "fcom-trading-platform/migrations"
)

// requireRevocationDB bỏ qua khi DB chưa được cấp (mẫu permission_repo_pg_test).
func requireRevocationDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	cfg := ConfigFromEnv()
	if strings.TrimSpace(cfg.Host) == "" {
		t.Skip("DB_HOST chưa được đặt: bỏ qua kiểm chứng Postgres thật")
	}
	ctx := context.Background()
	pool, err := Connect(ctx, cfg)
	if err != nil {
		t.Fatalf("Không kết nối được Postgres đã cấu hình: %v", err)
	}
	t.Cleanup(func() { pool.Close() })
	if err := Migrate(ctx, pool, migrationfiles.FS); err != nil {
		t.Fatalf("Migrate error: %v", err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM revoked_tokens`); err != nil {
		t.Fatalf("cleanup error: %v", err)
	}
	return pool
}

func TestPgRevocationStore_RoundTrip(t *testing.T) {
	pool := requireRevocationDB(t)
	ctx := context.Background()
	repo := NewPgRevocationStore(pool)

	if got, err := repo.IsRevoked(ctx, "hash-chua-co"); err != nil || got {
		t.Fatalf("hash lạ phải false, nhận %v/%v", got, err)
	}
	exp := time.Now().UTC().Add(time.Hour)
	if err := repo.Revoke(ctx, "hash-bi-thu-hoi", exp); err != nil {
		t.Fatalf("Revoke error: %v", err)
	}
	if got, err := repo.IsRevoked(ctx, "hash-bi-thu-hoi"); err != nil || !got {
		t.Fatalf("vừa revoke phải true, nhận %v/%v", got, err)
	}
	// Revoke lại idempotent (upsert theo PK).
	if err := repo.Revoke(ctx, "hash-bi-thu-hoi", exp); err != nil {
		t.Fatalf("Revoke lần 2 error: %v", err)
	}
}

func TestPgRevocationStore_ExpiredIgnoredAndPurged(t *testing.T) {
	pool := requireRevocationDB(t)
	ctx := context.Background()
	repo := NewPgRevocationStore(pool)

	past := time.Now().UTC().Add(-time.Minute)
	if err := repo.Revoke(ctx, "hash-da-het-han", past); err != nil {
		t.Fatalf("Revoke error: %v", err)
	}
	// Hết hạn coi như không revoke (token đã chết tự nhiên).
	if got, err := repo.IsRevoked(ctx, "hash-da-het-han"); err != nil || got {
		t.Fatalf("hash hết hạn phải false, nhận %v/%v", got, err)
	}
	if err := repo.PurgeExpired(ctx); err != nil {
		t.Fatalf("PurgeExpired error: %v", err)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM revoked_tokens`).Scan(&count); err != nil {
		t.Fatalf("count error: %v", err)
	}
	if count != 0 {
		t.Fatalf("purge phải dọn sạch, còn %d", count)
	}
}
