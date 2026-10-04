package http

// Test của 09-18 cho auth_handler: envelope §1.3 + mã ERR_AUTH_* + chống
// enumeration + response không lọt password_hash.

import (
	"context"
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

func newAuthTestRig(t *testing.T) (*http.ServeMux, *security.TokenIssuer, *persistence.InMemRevocationStore) {
	t.Helper()
	repo := persistence.NewInMemPermissionRepository()
	svc := permission.NewPermissionService(repo, nil)
	issuer, err := security.NewTokenIssuer("auth-test-secret-du-manh-01")
	if err != nil {
		t.Fatalf("NewTokenIssuer error: %v", err)
	}
	revoker := persistence.NewInMemRevocationStore()
	h := NewAuthHandler(svc, issuer, revoker, time.Hour)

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
	return mux, issuer, revoker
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
	mux, issuer, _ := newAuthTestRig(t)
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
	mux, _, _ := newAuthTestRig(t)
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
	mux, _, _ := newAuthTestRig(t)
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
	mux, _, _ := newAuthTestRig(t)
	rr := doAuthLogin(t, mux, "", "")
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
}

func doAuthLogout(t *testing.T, mux *http.ServeMux, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("POST", "/api/v1/backoffice/auth/logout", nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	return rr
}

func TestAuthHandler_LogoutRevokes(t *testing.T) {
	mux, issuer, revoker := newAuthTestRig(t)
	login := doAuthLogin(t, mux, "login_api", "Mat-khau-dung-01")
	var env struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(login.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if _, _, err := issuer.Verify(env.Data.Token); err != nil {
		t.Fatalf("token phải sống trước logout: %v", err)
	}
	rr := doAuthLogout(t, mux, env.Data.Token)
	if rr.Code != http.StatusOK {
		t.Fatalf("logout status = %d, body = %s", rr.Code, rr.Body.String())
	}
	var out struct {
		Data struct {
			Revoked bool `json:"revoked"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if !out.Data.Revoked {
		t.Fatal("response phải báo revoked=true")
	}
	// Store phải biết token này đã chết (middleware đọc đúng chỗ này).
	revoked, err := revoker.IsRevoked(context.Background(), security.HashToken(env.Data.Token))
	if err != nil {
		t.Fatalf("IsRevoked error: %v", err)
	}
	if !revoked {
		t.Fatal("token sau logout phải IsRevoked=true")
	}
	// Token đã revoke: verify chữ ký vẫn OK ở tầng issuer (revoke là tầng
	// store) — nhưng store phải biết. Kiểm tra qua logout lại với cùng token:
	// verify vẫn pass (chưa hết hạn) nên logout lần 2 vẫn 200 (idempotent).
	rr2 := doAuthLogout(t, mux, env.Data.Token)
	if rr2.Code != http.StatusOK {
		t.Fatalf("logout lại phải idempotent 200, nhận %d", rr2.Code)
	}
}

func TestAuthHandler_LogoutNoToken401(t *testing.T) {
	mux, _, _ := newAuthTestRig(t)
	rr := doAuthLogout(t, mux, "")
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("logout không token phải 401, nhận %d", rr.Code)
	}
	rr = doAuthLogout(t, mux, "token-gia-mao")
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("logout token giả phải 401, nhận %d", rr.Code)
	}
}
