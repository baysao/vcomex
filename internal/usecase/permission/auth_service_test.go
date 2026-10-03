package permission

import (
	"context"
	"strings"
	"testing"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/persistence"
	"fcom-trading-platform/internal/infrastructure/security"
)

func newAuthTestService() (*PermissionService, context.Context) {
	repo := persistence.NewInMemPermissionRepository()
	svc := NewPermissionService(repo, security.NewRBACGuard(nil))
	return svc, context.Background()
}

func seedAuthUser(t *testing.T, svc *PermissionService, ctx context.Context, username, role, status string) {
	t.Helper()
	user, err := svc.CreateUser(ctx, CreateUserRequest{
		Username: username, FullName: username, Email: username + "@fcom.vn",
		Role: role, Status: status,
	})
	if err != nil {
		t.Fatalf("CreateUser error: %v", err)
	}
	// CreateUser sinh password ngẫu nhiên — đặt lại password đã biết để test.
	hash, err := NewBcryptPasswordHasher(0).HashPassword(ctx, "Mat-khau-dung-01")
	if err != nil {
		t.Fatalf("HashPassword error: %v", err)
	}
	user.PasswordHash = hash
	// Ghi thẳng qua repo của service để qua đúng đường UpdateUser.
	if err := svc.repo.UpdateUser(ctx, user); err != nil {
		t.Fatalf("UpdateUser error: %v", err)
	}
}

func TestPermissionService_AuthenticateSuccess(t *testing.T) {
	svc, ctx := newAuthTestService()
	seedAuthUser(t, svc, ctx, "login_ok", entity.UserRoleMaker, entity.StatusActive)

	got, err := svc.Authenticate(ctx, "login_ok", "Mat-khau-dung-01")
	if err != nil {
		t.Fatalf("Authenticate error: %v", err)
	}
	if got.Username != "login_ok" {
		t.Fatalf("Authenticate username = %q", got.Username)
	}
	if got.LastLoginAt == nil {
		t.Fatal("Authenticate phải cập nhật LastLoginAt")
	}
}

func TestPermissionService_AuthenticateWrongPasswordHidesExistence(t *testing.T) {
	svc, ctx := newAuthTestService()
	seedAuthUser(t, svc, ctx, "login_hide", entity.UserRoleMaker, entity.StatusActive)

	errWrong := func() error {
		_, err := svc.Authenticate(ctx, "login_hide", "sai-mat-khau")
		return err
	}()
	errGhost := func() error {
		_, err := svc.Authenticate(ctx, "khong-ton-tai", "bat-ky-gi")
		return err
	}()
	if errWrong == nil || errGhost == nil {
		t.Fatal("sai password và user lạ đều phải lỗi")
	}
	if errWrong.Error() != errGhost.Error() {
		t.Fatalf("message phải GIỐNG HỆT nhau để chống enumeration, nhận %q vs %q", errWrong, errGhost)
	}
}

func TestPermissionService_AuthenticateInactiveLocked(t *testing.T) {
	svc, ctx := newAuthTestService()
	seedAuthUser(t, svc, ctx, "login_off", entity.UserRoleMaker, entity.StatusInactive)
	seedAuthUser(t, svc, ctx, "login_lock", entity.UserRoleMaker, entity.StatusLocked)

	for _, username := range []string{"login_off", "login_lock"} {
		_, err := svc.Authenticate(ctx, username, "Mat-khau-dung-01")
		if err == nil || !strings.Contains(err.Error(), "not ACTIVE") {
			t.Fatalf("%s phải báo not ACTIVE, nhận: %v", username, err)
		}
	}
}

func TestPermissionService_AuthenticateEmptyInput(t *testing.T) {
	svc, ctx := newAuthTestService()
	if _, err := svc.Authenticate(ctx, "", "x"); err == nil ||
		!strings.Contains(err.Error(), "invalid request") {
		t.Fatalf("username rỗng phải invalid request, nhận: %v", err)
	}
	if _, err := svc.Authenticate(ctx, "x", ""); err == nil ||
		!strings.Contains(err.Error(), "invalid request") {
		t.Fatalf("password rỗng phải invalid request, nhận: %v", err)
	}
}
