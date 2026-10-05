package main

import (
	"context"
	"strings"
	"testing"

	"fcom-trading-platform/internal/infrastructure/postgres"
	"fcom-trading-platform/internal/usecase/permission"
	migrationfiles "fcom-trading-platform/migrations"
)

// TestInvestorSeedConfigFromEnv_MissingVarsSkips: thiếu env ⇒ skip, không lỗi,
// không seed tài khoản mặc định (fail-closed — AC-4).
func TestInvestorSeedConfigFromEnv_MissingVarsSkips(t *testing.T) {
	t.Setenv("INVESTOR_DEV_USERNAME", "")
	t.Setenv("INVESTOR_DEV_PASSWORD", "")
	_, skip := investorSeedConfigFromEnv(true)
	if !skip {
		t.Fatal("thiếu env phải skip, không được seed")
	}
	_, skip = investorSeedConfigFromEnv(false)
	if !skip {
		t.Fatal("in-memory mode phải skip")
	}
	// ĐỦ biến ⇒ không skip. Không assert giá trị password — chỉ kiểm cờ.
	t.Setenv("INVESTOR_DEV_USERNAME", "cfg_check_user")
	t.Setenv("INVESTOR_DEV_PASSWORD", "Mat-khau-du-dai-01")
	cfg, skip := investorSeedConfigFromEnv(true)
	if skip {
		t.Fatal("đủ env thì không được skip")
	}
	if cfg.Username != "cfg_check_user" {
		t.Fatalf("username = %q", cfg.Username)
	}
	// Không bao giờ log password: kiểm bằng cách đọc mã — hàm này không log gì cả.
	// (Quy ước ghi ở đây để lần sau ai thêm log thì phải nhớ.)
}

// TestSeedInvestorDev_Postgres: tạo được, chạy lại không reset password,
// trên PostgreSQL thật.
func TestSeedInvestorDev_Postgres(t *testing.T) {
	cfg := postgres.ConfigFromEnv()
	if strings.TrimSpace(cfg.Host) == "" {
		t.Skip("DB_HOST chưa được đặt: bỏ qua kiểm chứng Postgres thật")
	}
	ctx := context.Background()
	pool, err := postgres.Connect(ctx, cfg)
	if err != nil {
		t.Fatalf("Connect error: %v", err)
	}
	t.Cleanup(func() { pool.Close() })
	if err := postgres.Migrate(ctx, pool, migrationfiles.FS); err != nil {
		t.Fatalf("Migrate error: %v", err)
	}

	const username = "uat14_seed_investor"
	_, _ = pool.Exec(ctx, `DELETE FROM users WHERE username = $1`, username)
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE username = $1`, username)
	})

	repo := postgres.NewPgInvestorAuthRepository(pool)
	seedCfg := investorSeedConfig{
		Username: username, Password: "Mat-khau-seed-01", Email: "uat14seed@fcom.vn",
	}

	seedInvestorDev(ctx, repo, seedCfg)
	got, err := repo.GetByUsername(ctx, username)
	if err != nil {
		t.Fatalf("GetByUsername sau seed: %v", err)
	}
	if !strings.HasPrefix(got.PasswordHash, "$2a$") && !strings.HasPrefix(got.PasswordHash, "$2b$") {
		t.Fatalf("password phải là bcrypt, nhận %q", got.PasswordHash)
	}
	ok, err := permission.NewBcryptPasswordHasher(0).VerifyPassword(ctx, got.PasswordHash, "Mat-khau-seed-01")
	if err != nil || !ok {
		t.Fatalf("bcrypt verify sau seed: ok=%v err=%v", ok, err)
	}

	// Đổi password tay rồi seed lại: phải giữ nguyên, không reset.
	custom, err := permission.NewBcryptPasswordHasher(0).HashPassword(ctx, "Mat-khau-khac-02")
	if err != nil {
		t.Fatalf("HashPassword error: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE users SET password_hash = $2 WHERE username = $1`, username, custom); err != nil {
		t.Fatalf("đổi password tay: %v", err)
	}
	seedInvestorDev(ctx, repo, seedCfg)
	kept, err := repo.GetByUsername(ctx, username)
	if err != nil {
		t.Fatalf("GetByUsername sau seed lại: %v", err)
	}
	if kept.PasswordHash != custom {
		t.Fatal("seed lần 2 reset password đã đổi tay — phải giữ nguyên")
	}
}
