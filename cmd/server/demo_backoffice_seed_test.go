package main

import (
	"context"
	"strings"
	"testing"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/postgres"
	"fcom-trading-platform/internal/usecase/permission"
	migrationfiles "fcom-trading-platform/migrations"
)

func setDemoEnv(t *testing.T, makerUser, makerPass, checkerUser, checkerPass string) {
	t.Helper()
	t.Setenv("BACKOFFICE_DEMO_MAKER_USERNAME", makerUser)
	t.Setenv("BACKOFFICE_DEMO_MAKER_PASSWORD", makerPass)
	t.Setenv("BACKOFFICE_DEMO_CHECKER_USERNAME", checkerUser)
	t.Setenv("BACKOFFICE_DEMO_CHECKER_PASSWORD", checkerPass)
}

func TestDemoUserSeedConfigFromEnv_PostgresMode(t *testing.T) {
	setDemoEnv(t, "  demo_maker  ", "Mat-khau-du-manh-01", "demo_checker", "Mat-khau-du-manh-02")
	cfg, skip, err := demoUserSeedConfigFromEnv(true)
	if err != nil {
		t.Fatalf("demoUserSeedConfigFromEnv error: %v", err)
	}
	if skip {
		t.Fatal("Postgres mode khong duoc skip")
	}
	if cfg.MakerUsername != "demo_maker" || cfg.CheckerUsername != "demo_checker" {
		t.Fatalf("username sai: %+v", cfg)
	}
	if cfg.MakerPassword != "Mat-khau-du-manh-01" || cfg.CheckerPassword != "Mat-khau-du-manh-02" {
		t.Fatal("password phai giu nguyen de hash dung")
	}
	if cfg.MakerFullName != "demo_maker" || cfg.CheckerFullName != "demo_checker" {
		t.Fatalf("FullName phai default theo username, nhan %q / %q", cfg.MakerFullName, cfg.CheckerFullName)
	}
}

func TestDemoUserSeedConfigFromEnv_MissingVars(t *testing.T) {
	cases := map[string][4]string{
		"thieu maker username":   {"", "Mat-khau-du-manh-01", "demo_checker", "Mat-khau-du-manh-02"},
		"thieu maker password":   {"demo_maker", "", "demo_checker", "Mat-khau-du-manh-02"},
		"thieu checker username": {"demo_maker", "Mat-khau-du-manh-01", "", "Mat-khau-du-manh-02"},
		"thieu checker password": {"demo_maker", "Mat-khau-du-manh-01", "demo_checker", ""},
	}
	for name, env := range cases {
		t.Run(name, func(t *testing.T) {
			setDemoEnv(t, env[0], env[1], env[2], env[3])
			_, skip, err := demoUserSeedConfigFromEnv(true)
			if err != nil {
				t.Fatalf("thieu env khong duoc fail-fast, nhan loi: %v", err)
			}
			if !skip {
				t.Fatal("thieu env phai skip")
			}
		})
	}
}

func TestDemoUserSeedConfigFromEnv_ShortPassword(t *testing.T) {
	setDemoEnv(t, "demo_maker", "ngan01", "demo_checker", "Mat-khau-du-manh-02")
	_, _, err := demoUserSeedConfigFromEnv(true)
	if err == nil || !strings.Contains(err.Error(), "at least 8 characters") {
		t.Fatalf("mat khau ngan phai fail voi yeu cau do dai, nhan: %v", err)
	}
	if !strings.Contains(err.Error(), "BACKOFFICE_DEMO_MAKER_PASSWORD") {
		t.Fatalf("loi phai neu ten bien, nhan: %v", err)
	}
}

func TestDemoUserSeedConfigFromEnv_InMemoryModeSkips(t *testing.T) {
	setDemoEnv(t, "", "", "", "")
	_, skip, err := demoUserSeedConfigFromEnv(false)
	if err != nil {
		t.Fatalf("in-memory mode khong duoc loi: %v", err)
	}
	if !skip {
		t.Fatal("in-memory mode phai skip seed demo users")
	}
}

// TestSeedDemoBackofficeUsers_Postgres can DB that; SKIP khi DB_HOST unset.
//
// QUAN TRONG: KHONG xoa sach `backoffice_users` (Shared Dev Seed Rule) - dung
// fixture rieng `ztstdemo_*` va chi xoa dung 2 dong do.
func TestSeedDemoBackofficeUsers_Postgres(t *testing.T) {
	cfg := postgres.ConfigFromEnv()
	if strings.TrimSpace(cfg.Host) == "" {
		t.Skip("DB_HOST chua duoc dat: bo qua kiem chung Postgres that")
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

	const makerUser = "ztstdemo_maker"
	const checkerUser = "ztstdemo_checker"
	const makerPass = "Mat-khau-du-manh-01"
	const checkerPass = "Mat-khau-du-manh-02"

	cleanup := func() {
		for _, u := range []string{makerUser, checkerUser} {
			if _, err := pool.Exec(ctx, `DELETE FROM backoffice_users WHERE username = $1`, u); err != nil {
				t.Fatalf("cleanup %q error: %v", u, err)
			}
		}
	}
	cleanup()
	t.Cleanup(cleanup)

	pgRepo := postgres.NewPgPermissionRepository(pool)
	svc := permission.NewPermissionService(pgRepo, nil)
	seedCfg := demoUserSeedConfig{
		MakerUsername: makerUser, MakerPassword: makerPass, MakerFullName: "Demo Maker",
		CheckerUsername: checkerUser, CheckerPassword: checkerPass, CheckerFullName: "Demo Checker",
	}

	seedDemoBackofficeUsers(ctx, pgRepo, svc, seedCfg)

	maker, err := pgRepo.GetUserByUsername(ctx, makerUser)
	if err != nil {
		t.Fatalf("GetUserByUsername(maker) error: %v", err)
	}
	checker, err := pgRepo.GetUserByUsername(ctx, checkerUser)
	if err != nil {
		t.Fatalf("GetUserByUsername(checker) error: %v", err)
	}
	if maker.Role != entity.UserRoleMaker || checker.Role != entity.UserRoleChecker {
		t.Fatalf("role sai: maker=%q checker=%q", maker.Role, checker.Role)
	}
	if maker.Status != entity.StatusActive || checker.Status != entity.StatusActive {
		t.Fatalf("status phai ACTIVE: %q / %q", maker.Status, checker.Status)
	}
	for _, u := range []*entity.BackofficeUser{maker, checker} {
		if !strings.HasPrefix(u.PasswordHash, "$2a$") && !strings.HasPrefix(u.PasswordHash, "$2b$") {
			t.Fatalf("password phai la bcrypt, nhan %q", u.PasswordHash)
		}
		if !strings.Contains(u.Email, "@") {
			t.Fatalf("email khong hop le: %q", u.Email)
		}
	}

	// Dang nhap duoc bang mat khau dung, sai mat khau bi tu choi.
	if _, err := svc.Authenticate(ctx, makerUser, makerPass); err != nil {
		t.Fatalf("Authenticate(maker) error: %v", err)
	}
	if _, err := svc.Authenticate(ctx, checkerUser, checkerPass); err != nil {
		t.Fatalf("Authenticate(checker) error: %v", err)
	}
	if _, err := svc.Authenticate(ctx, makerUser, "Mat-khau-sai-99"); err == nil {
		t.Fatal("sai mat khau phai bi tu choi")
	}

	// Idempotent: seed lai khong tao ban sao va KHONG reset mat khau.
	hashBefore := maker.PasswordHash
	seedDemoBackofficeUsers(ctx, pgRepo, svc, seedCfg)
	makerAfter, err := pgRepo.GetUserByUsername(ctx, makerUser)
	if err != nil {
		t.Fatalf("GetUserByUsername(maker) error: %v", err)
	}
	if makerAfter.PasswordHash != hashBefore {
		t.Fatal("seed lai khong duoc reset mat khau da doi")
	}
	users, err := pgRepo.ListUsers(ctx)
	if err != nil {
		t.Fatalf("ListUsers error: %v", err)
	}
	makerCount, checkerCount := 0, 0
	for _, u := range users {
		if u.Username == makerUser {
			makerCount++
		}
		if u.Username == checkerUser {
			checkerCount++
		}
	}
	if makerCount != 1 || checkerCount != 1 {
		t.Fatalf("phai co dung 1 user moi, nhan maker=%d checker=%d", makerCount, checkerCount)
	}
}
