package postgres

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	migrationfiles "fcom-trading-platform/migrations"
)

// requireBotPrincipalDB bỏ qua khi DB chưa được cấp (mẫu permission_repo_pg_test).
func requireBotPrincipalDB(t *testing.T) *pgxpool.Pool {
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
	if _, err := pool.Exec(ctx, `DELETE FROM bot_principals`); err != nil {
		t.Fatalf("cleanup error: %v", err)
	}
	return pool
}

func TestPgBotPrincipal_RoundTrip(t *testing.T) {
	pool := requireBotPrincipalDB(t)
	ctx := context.Background()
	repo := NewPgBotPrincipalRepository(pool)

	p, err := entity.NewBotPrincipal("bot-pg-01", "Grid SI5 PG", "045C000123-1")
	if err != nil {
		t.Fatalf("NewBotPrincipal error: %v", err)
	}
	if err := repo.Save(ctx, p); err != nil {
		t.Fatalf("Save error: %v", err)
	}

	got, err := repo.FindByID(ctx, "bot-pg-01")
	if err != nil {
		t.Fatalf("FindByID error: %v", err)
	}
	if got.Name != "Grid SI5 PG" || got.SubAccountNo != "045C000123-1" || got.Scopes != entity.BotScopeTrade {
		t.Fatalf("đọc lại sai: %+v", got)
	}
	if got.IsRevoked() {
		t.Fatal("mới tạo không được revoked")
	}

	// Trùng id/name ⇒ lỗi, không ghi đè.
	dup, _ := entity.NewBotPrincipal("bot-pg-01", "Grid Khac", "045C000123-1")
	if err := repo.Save(ctx, dup); err == nil {
		t.Fatal("trùng id phải lỗi")
	}
	dupName, _ := entity.NewBotPrincipal("bot-pg-02", "Grid SI5 PG", "045C000123-1")
	if err := repo.Save(ctx, dupName); err == nil {
		t.Fatal("trùng name phải lỗi")
	}

	// Revoke ⇒ guard đọc thấy revoked; không có ⇒ NotFound.
	if err := repo.Revoke(ctx, "bot-pg-01"); err != nil {
		t.Fatalf("Revoke error: %v", err)
	}
	got, err = repo.FindByID(ctx, "bot-pg-01")
	if err != nil {
		t.Fatalf("FindByID sau revoke error: %v", err)
	}
	if !got.IsRevoked() {
		t.Fatal("sau Revoke phải revoked")
	}
	if _, err := repo.FindByID(ctx, "bot-ghost"); !errors.Is(err, port.ErrBotPrincipalNotFound) {
		t.Fatalf("id lạ phải NotFound, nhận %v", err)
	}
}

func TestPgBotPrincipal_MigrationDownUp(t *testing.T) {
	pool := requireBotPrincipalDB(t)
	ctx := context.Background()
	// Chạy đúng nội dung down.sql (không DROP tay) rồi khôi phục bằng cách xóa
	// ledger + Migrate lại — vì runner bỏ qua file đã có trong ledger.
	down, err := migrationfiles.FS.ReadFile("16_01_bot_principal.down.sql")
	if err != nil {
		t.Fatalf("đọc down.sql: %v", err)
	}
	if _, err := pool.Exec(ctx, string(down)); err != nil {
		t.Fatalf("down error: %v", err)
	}
	var gone bool
	if err := pool.QueryRow(ctx, `SELECT NOT EXISTS(
		SELECT 1 FROM information_schema.tables WHERE table_name='bot_principals'
	)`).Scan(&gone); err != nil || !gone {
		t.Fatalf("down phải xóa bảng: %v", gone)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM schema_migrations WHERE version='16_01_bot_principal.up.sql'`); err != nil {
		t.Fatalf("xóa ledger error: %v", err)
	}
	if err := Migrate(ctx, pool, migrationfiles.FS); err != nil {
		t.Fatalf("up lại error: %v", err)
	}
	var exists bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS(
		SELECT 1 FROM information_schema.tables WHERE table_name='bot_principals'
	)`).Scan(&exists); err != nil || !exists {
		t.Fatalf("bảng phải tồn tại sau up lại: %v", exists)
	}
}
