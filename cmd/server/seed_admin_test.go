package main

import (
	"context"
	"strings"
	"testing"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/persistence"
	"fcom-trading-platform/internal/infrastructure/postgres"
	"fcom-trading-platform/internal/usecase/permission"
	migrationfiles "fcom-trading-platform/migrations"
)

func setAdminEnv(t *testing.T, username, password, fullName string) {
	t.Helper()
	t.Setenv("BACKOFFICE_ADMIN_USERNAME", username)
	t.Setenv("BACKOFFICE_ADMIN_PASSWORD", password)
	t.Setenv("BACKOFFICE_ADMIN_FULL_NAME", fullName)
}

func TestAdminSeedConfigFromEnv_PostgresMode(t *testing.T) {
	setAdminEnv(t, "  root_admin  ", "Mat-khau-du-manh-01", "  Quản Trị Gốc  ")
	cfg, skip, err := adminSeedConfigFromEnv(true)
	if err != nil {
		t.Fatalf("adminSeedConfigFromEnv error: %v", err)
	}
	if skip {
		t.Fatal("Postgres mode không được skip")
	}
	if cfg.Username != "root_admin" || cfg.FullName != "Quản Trị Gốc" {
		t.Fatalf("trim/default sai: %+v", cfg)
	}
	if cfg.Password != "Mat-khau-du-manh-01" {
		t.Fatal("password phải giữ nguyên để hash đúng")
	}
}

func TestAdminSeedConfigFromEnv_FullNameDefaultsToUsername(t *testing.T) {
	setAdminEnv(t, "root_admin", "Mat-khau-du-manh-01", "")
	cfg, _, err := adminSeedConfigFromEnv(true)
	if err != nil {
		t.Fatalf("adminSeedConfigFromEnv error: %v", err)
	}
	if cfg.FullName != "root_admin" {
		t.Fatalf("FullName phải default theo username, nhận %q", cfg.FullName)
	}
}

func TestAdminSeedConfigFromEnv_MissingVars(t *testing.T) {
	cases := map[string][3]string{
		"missing username": {"", "Mat-khau-du-manh-01", ""},
		"missing password": {"root_admin", "", ""},
		"missing both":     {"", "", ""},
		"blank password":   {"root_admin", "   ", ""},
	}
	for name, env := range cases {
		t.Run(name, func(t *testing.T) {
			setAdminEnv(t, env[0], env[1], env[2])
			_, _, err := adminSeedConfigFromEnv(true)
			if err == nil {
				t.Fatal("thiếu env bắt buộc phải báo lỗi")
			}
			if !strings.Contains(err.Error(), "BACKOFFICE_ADMIN_") {
				t.Fatalf("lỗi phải nêu tên biến thiếu, nhận: %v", err)
			}
		})
	}
}

func TestAdminSeedConfigFromEnv_ShortPassword(t *testing.T) {
	setAdminEnv(t, "root_admin", "ngan01", "")
	_, _, err := adminSeedConfigFromEnv(true)
	if err == nil || !strings.Contains(err.Error(), "at least 8 characters") {
		t.Fatalf("password ngắn phải fail với yêu cầu độ dài, nhận: %v", err)
	}
}

func TestAdminSeedConfigFromEnv_InMemoryModeSkips(t *testing.T) {
	setAdminEnv(t, "", "", "")
	_, skip, err := adminSeedConfigFromEnv(false)
	if err != nil {
		t.Fatalf("in-memory mode không được lỗi: %v", err)
	}
	if !skip {
		t.Fatal("in-memory mode phải skip seed admin")
	}
}

// TestSeedPermissionAdmin_Postgres cần DB thật; SKIP khi DB_HOST unset.
func TestSeedPermissionAdmin_Postgres(t *testing.T) {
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
	for _, stmt := range []string{
		`DELETE FROM user_functional_groups`,
		`DELETE FROM user_permissions`,
		`DELETE FROM user_careby_groups`,
		`DELETE FROM backoffice_users`,
		`DELETE FROM functional_permissions`,
		`DELETE FROM functional_groups`,
	} {
		if _, err := pool.Exec(ctx, stmt); err != nil {
			t.Fatalf("cleanup %q error: %v", stmt, err)
		}
	}

	pgRepo := postgres.NewPgPermissionRepository(pool)
	// Dựng đúng wiring production: aggregate users-nhóm qua Postgres, phần còn
	// lại qua in-memory.
	svc := permission.NewPermissionService(
		persistence.NewCompositePermissionRepository(pgRepo, persistence.NewInMemPermissionRepository()),
		nil,
	)
	admin := adminSeedConfig{Username: "seed_admin", Password: "Mat-khau-du-manh-01", FullName: "Seed Admin"}

	seedPermissionAdmin(ctx, pgRepo, svc, admin)
	got, err := pgRepo.GetUserByUsername(ctx, admin.Username)
	if err != nil {
		t.Fatalf("GetUserByUsername error: %v", err)
	}
	if got.Role != entity.UserRoleAdmin || got.Status != entity.StatusActive {
		t.Fatalf("admin phải ADMIN/ACTIVE, nhận %+v", got)
	}
	if !strings.HasPrefix(got.PasswordHash, "$2a$") && !strings.HasPrefix(got.PasswordHash, "$2b$") {
		t.Fatalf("password phải là bcrypt, nhận %q", got.PasswordHash)
	}

	// Đổi hash tay rồi seed lại: phải giữ nguyên (không reset, không nhân bản).
	custom, err := permission.NewBcryptPasswordHasher(0).HashPassword(ctx, "Mat-khau-khac-02")
	if err != nil {
		t.Fatalf("HashPassword error: %v", err)
	}
	got.PasswordHash = custom
	if err := pgRepo.UpdateUser(ctx, got); err != nil {
		t.Fatalf("UpdateUser error: %v", err)
	}
	seedPermissionAdmin(ctx, pgRepo, svc, admin)
	kept, err := pgRepo.GetUserByUsername(ctx, admin.Username)
	if err != nil {
		t.Fatalf("GetUserByUsername error: %v", err)
	}
	if kept.PasswordHash != custom {
		t.Fatal("seed lại không được reset password đã đổi")
	}
	users, err := pgRepo.ListUsers(ctx)
	if err != nil {
		t.Fatalf("ListUsers error: %v", err)
	}
	count := 0
	for _, u := range users {
		if u.Username == admin.Username {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("phải đúng 1 admin, nhận %d", count)
	}
}
