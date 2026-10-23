package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/postgres"
	"fcom-trading-platform/internal/usecase/permission"
)

// ---------------------------------------------------------------------------
// 09-49 — seed 2 tài khoản demo Backoffice: MAKER + CHECKER.
//
// VÌ SAO CẦN: dev DB chỉ có `admin` (ADMIN) + `gdv_an` (MAKER, mật khẩu random
// sinh tự động nên không đăng nhập được) ⇒ KHÔNG có user rank-2 ⇒ nhánh
// happy-path "Checker duyệt GD" của account-types (09-47/09-48) chưa từng
// chạy thật, chỉ chứng minh được nhánh lỗi (self-approve ⇒ 403 SEV-1).
//
// Mẫu copy từ `seedPermissionAdmin` (main.go): create-if-missing, không reset
// mật khẩu nếu user đã tồn tại, không bao giờ log plaintext.
//
// KHÔNG phải dữ liệu sản xuất: chỉ là tài khoản dev cho môi trường local.
// ---------------------------------------------------------------------------

// demoUserSeedConfig — cấu hình 2 tài khoản demo MAKER + CHECKER.
type demoUserSeedConfig struct {
	MakerUsername   string
	MakerPassword   string
	MakerFullName   string
	CheckerUsername string
	CheckerPassword string
	CheckerFullName string
}

// demoUserSeedConfigFromEnv đọc BACKOFFICE_DEMO_MAKER_* và
// BACKOFFICE_DEMO_CHECKER_*.
//
// dbMode=false (in-memory) ⇒ skip=true.
//
// Thiếu username HOẶC password của bất kỳ user nào ⇒ skip=true (không lỗi):
// thiếu env nghĩa là "không có dữ liệu demo", không phải cấu hình sai.
// Cùng tinh thần với INVESTOR_DEV_*.
//
// Password < 8 ký tự ⇒ error (fail-FAST), copy hành vi BACKOFFICE_ADMIN_PASSWORD.
//
// FullName trống ⇒ default = username.
//
// KHÔNG bao giờ trả về/log plaintext password ngoài giá trị đọc từ env.
func demoUserSeedConfigFromEnv(dbMode bool) (cfg demoUserSeedConfig, skip bool, err error) {
	if !dbMode {
		return demoUserSeedConfig{}, true, nil
	}

	read := func(prefix string) (username, password, fullName string) {
		username = strings.TrimSpace(os.Getenv("BACKOFFICE_DEMO_" + prefix + "_USERNAME"))
		password = os.Getenv("BACKOFFICE_DEMO_" + prefix + "_PASSWORD")
		fullName = strings.TrimSpace(os.Getenv("BACKOFFICE_DEMO_" + prefix + "_FULL_NAME"))
		return username, password, fullName
	}

	cfg.MakerUsername, cfg.MakerPassword, cfg.MakerFullName = read("MAKER")
	cfg.CheckerUsername, cfg.CheckerPassword, cfg.CheckerFullName = read("CHECKER")

	// Thiếu bất kỳ biến nào ⇒ skip, không lỗi. Nhưng nếu mật khẩu CÓ mặt mà
	// quá ngắn ⇒ lỗi cấu hình thật ⇒ fail-fast.
	for _, v := range []struct {
		label    string
		username string
		password string
	}{
		{"BACKOFFICE_DEMO_MAKER", cfg.MakerUsername, cfg.MakerPassword},
		{"BACKOFFICE_DEMO_CHECKER", cfg.CheckerUsername, cfg.CheckerPassword},
	} {
		if v.username == "" || strings.TrimSpace(v.password) == "" {
			log.Printf("demo backoffice users: thieu env (%s_USERNAME hoac %s_PASSWORD) — bo qua, khong seed", v.label, v.label)
			return demoUserSeedConfig{}, true, nil
		}
		if len([]rune(v.password)) < 8 {
			return demoUserSeedConfig{}, false, fmt.Errorf("%s_PASSWORD must be at least 8 characters", v.label)
		}
	}

	if cfg.MakerFullName == "" {
		cfg.MakerFullName = cfg.MakerUsername
	}
	if cfg.CheckerFullName == "" {
		cfg.CheckerFullName = cfg.CheckerUsername
	}
	return cfg, false, nil
}

// seedDemoBackofficeUsers tạo 2 user demo nếu chưa có.
//
// Idempotent: user đã tồn tại ⇒ KHÔNG reset mật khẩu (giữ nguyên hash do
// người dùng đổi qua API), chỉ log "already exists".
//
// `svc.CreateUser` không nhận mật khẩu (tự sinh random) ⇒ bắt buộc băm
// bcrypt rồi ghi đè hash qua UpdateUser, y hệt `seedPermissionAdmin`.
func seedDemoBackofficeUsers(ctx context.Context, pgRepo *postgres.PgPermissionRepository, svc *permission.PermissionService, cfg demoUserSeedConfig) {
	users := []struct {
		username string
		password string
		fullName string
		role     string
	}{
		{cfg.MakerUsername, cfg.MakerPassword, cfg.MakerFullName, entity.UserRoleMaker},
		{cfg.CheckerUsername, cfg.CheckerPassword, cfg.CheckerFullName, entity.UserRoleChecker},
	}

	for _, u := range users {
		existing, err := pgRepo.GetUserByUsername(ctx, u.username)
		if err == nil {
			log.Printf("demo backoffice seed: %q already exists (role=%s) — skipping (password untouched)", u.username, existing.Role)
			continue
		}
		if !strings.Contains(err.Error(), "not found") {
			log.Fatalf("demo backoffice seed: cannot check user %q: %v", u.username, err)
		}

		created, err := svc.CreateUser(ctx, permission.CreateUserRequest{
			Username:  u.username,
			FullName:  u.fullName,
			Email:     u.username + "@fcom.local",
			Role:      u.role,
			Status:    entity.StatusActive,
			CreatorID: "BOOTSTRAP",
		})
		if err != nil {
			log.Fatalf("demo backoffice seed: cannot create user %q: %v", u.username, err)
		}

		hash, err := permission.NewBcryptPasswordHasher(0).HashPassword(ctx, u.password)
		if err != nil {
			log.Fatalf("demo backoffice seed: cannot hash password for %q: %v", u.username, err)
		}
		created.PasswordHash = hash
		if err := pgRepo.UpdateUser(ctx, created); err != nil {
			log.Fatalf("demo backoffice seed: cannot store password hash for %q: %v", u.username, err)
		}
		log.Printf("demo backoffice seed: %q created (role=%s)", u.username, u.role)
	}
}
