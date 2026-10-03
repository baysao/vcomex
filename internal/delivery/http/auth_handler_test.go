package http

// Test của 09-18 cho auth_handler: envelope §1.3 + mã ERR_AUTH_* + chống
// enumeration + response không lọt password_hash.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/persistence"
	"fcom-trading-platform/internal/infrastructure/security"
	"fcom-trading-platform/internal/usecase/permission"
)

func newAuthTestRig(t *testing.T) (*http.ServeMux, *security.TokenIssuer) {
	t.Helper()
	repo := persistence.NewInMemPermissionRepository()
	svc := permission.NewPermissionService(repo, nil)
	issuer, err := security.NewTokenIssuer("auth-test-secret-du-manh-01")
	if err != nil {
		t.Fatalf("NewTokenIssuer error: %v", err)
	}
	h := NewAuthHandler(svc, issuer, time.Hour)

	ctx := t.Context()
	user, err := svc.CreateUser(ctx, permission.CreateUserRequest{
		Username: "login_api", FullName: "Login Api", Email: "login_api@fcom.vn",
		Role: entity.UserRoleMaker, Status: entity.StatusActive,
	})
	if err != nil {
		t.Fatalf("CreateUser error: %v", err)
	}
	hash, err := permission.NewBcryptPasswordHasher(0).HashPassword(ctx, "Mat-khau-dung-01")
	if err != nil {
		t.Fatalf("HashPassword error: %v", err)
	}
	user.PasswordHash = hash
	if err := repo.UpdateUser(ctx, user); err != nil {
		t.Fatalf("UpdateUser error: %v", err)
	}

	locked, err := svc.CreateUser(ctx, permission.CreateUserRequest{
		Username: "login_locked", FullName: "Login Locked", Email: "login_locked@fcom.vn",
		Role: entity.UserRoleMaker, Status: entity.StatusLocked,
	})
	if err != nil {
		t.Fatalf("CreateUser locked error: %v", err)
	}
	locked.PasswordHash = hash
	if err := repo.UpdateUser(ctx, locked); err != nil {
		t.Fatalf("UpdateUser locked error: %v", err)
	}

	mux := http.NewServeMux()
	h.Register(mux)
	return mux, issuer
}

func doAuthLogin(t *testing.T, mux *http.ServeMux, username, password string) *httptest.ResponseRecorder {
	t.Helper()
	body := `{"username":` + jsonString(username) + `,"password":` + jsonString(password) + `}`
	req := httptest.NewRequest("POST", "/api/v1/backoffice/auth/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	return rr
}

func jsonString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func TestAuthHandler_LoginSuccessEnvelope(t *testing.T) {
	mux, issuer := newAuthTestRig(t)
	rr := doAuthLogin(t, mux, "login_api", "Mat-khau-dung-01")
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	var env struct {
		Code string `json:"code"`
		Data struct {
			User      map[string]any `json:"user"`
			Token     string         `json:"token"`
			ExpiresAt time.Time      `json:"expires_at"`
		} `json:"data"`
		TraceID string `json:"trace_id"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if env.Code != "SUCCESS" {
		t.Fatalf("code = %q", env.Code)
	}
	if _, leaked := env.Data.User["password_hash"]; leaked {
		t.Fatal("password_hash lọt ra response")
	}
	if env.Data.Token == "" {
		t.Fatal("thiếu token")
	}
	userID, role, err := issuer.Verify(env.Data.Token)
	if err != nil {
		t.Fatalf("token trả về phải verify được: %v", err)
	}
	if role != entity.UserRoleMaker || userID == "" {
		t.Fatalf("token identity sai: %q/%q", userID, role)
	}
}

func TestAuthHandler_WrongAndGhostIdentical401(t *testing.T) {
	mux, _ := newAuthTestRig(t)
	wrong := doAuthLogin(t, mux, "login_api", "sai-mat-khau")
	ghost := doAuthLogin(t, mux, "khong-ton-tai", "bat-ky-gi")
	for name, rr := range map[string]*httptest.ResponseRecorder{"wrong": wrong, "ghost": ghost} {
		if rr.Code != http.StatusUnauthorized {
			t.Fatalf("%s status = %d, body = %s", name, rr.Code, rr.Body.String())
		}
		var env struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		}
		if err := json.Unmarshal(rr.Body.Bytes(), &env); err != nil {
			t.Fatalf("%s decode error: %v", name, err)
		}
		if env.Code != ErrCodeAuthInvalidCredentials {
			t.Fatalf("%s code = %q", name, env.Code)
		}
	}
	var wMsg, gMsg string
	_ = json.Unmarshal(wrong.Body.Bytes(), &struct {
		Message *string `json:"message"`
	}{Message: &wMsg})
	_ = json.Unmarshal(ghost.Body.Bytes(), &struct {
		Message *string `json:"message"`
	}{Message: &gMsg})
	if wMsg != gMsg {
		t.Fatalf("message phải giống hệt nhau, nhận %q vs %q", wMsg, gMsg)
	}
}

func TestAuthHandler_Locked403(t *testing.T) {
	mux, _ := newAuthTestRig(t)
	rr := doAuthLogin(t, mux, "login_locked", "Mat-khau-dung-01")
	if rr.Code != http.StatusForbidden {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	var env struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if env.Code != ErrCodeAuthForbidden {
		t.Fatalf("code = %q", env.Code)
	}
}

func TestAuthHandler_Empty400(t *testing.T) {
	mux, _ := newAuthTestRig(t)
	rr := doAuthLogin(t, mux, "", "")
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
}
