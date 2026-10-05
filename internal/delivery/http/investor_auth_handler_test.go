package http

// Test của 07-14 cho investor_auth_handler: envelope §1.3 + mã ERR_INVESTOR_* +
// chống enumeration + response không lọt password_hash / two_factor_secret.

import (
	"context"
	"encoding/json"
	"errors"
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

// fakeInvestorStore là store trong bộ nhớ cho test — cùng vai trò với
// InMemPermissionRepository của auth_handler_test, nhưng cho bảng `users`.
type fakeInvestorStore struct {
	users map[string]*entity.User
}

func (f *fakeInvestorStore) GetByUsername(_ context.Context, username string) (*entity.User, error) {
	u, ok := f.users[username]
	if !ok {
		return nil, persistence.ErrInvestorNotFound
	}
	cp := *u
	return &cp, nil
}

func (f *fakeInvestorStore) TouchFailedLogin(_ context.Context, userID int64) (int, error) {
	for _, u := range f.users {
		if u.UserID == userID {
			u.FailedLoginCount++
			return u.FailedLoginCount, nil
		}
	}
	return 0, errors.New("user không tồn tại")
}

func (f *fakeInvestorStore) ResetFailedLogin(_ context.Context, userID int64) error {
	for _, u := range f.users {
		if u.UserID == userID {
			u.FailedLoginCount = 0
			return nil
		}
	}
	return errors.New("user không tồn tại")
}

func newInvestorAuthTestRig(t *testing.T) (*http.ServeMux, *fakeInvestorStore) {
	t.Helper()
	store := &fakeInvestorStore{users: map[string]*entity.User{}}

	ctx := t.Context()
	hash, err := permission.NewBcryptPasswordHasher(0).HashPassword(ctx, "Mat-khau-dung-01")
	if err != nil {
		t.Fatalf("HashPassword error: %v", err)
	}
	store.users["investor_api"] = &entity.User{
		UserID: 9001, Username: "investor_api", PasswordHash: hash,
		Email: "investor_api@fcom.vn", Status: entity.StatusActive,
	}
	store.users["investor_locked"] = &entity.User{
		UserID: 9002, Username: "investor_locked", PasswordHash: hash,
		Email: "investor_locked@fcom.vn", Status: entity.StatusLocked,
	}

	issuer, err := security.NewTokenIssuer("investor-test-secret-du-manh-01")
	if err != nil {
		t.Fatalf("NewTokenIssuer error: %v", err)
	}
	h := NewInvestorAuthHandler(store, permission.NewBcryptPasswordHasher(0), issuer, time.Hour)
	mux := http.NewServeMux()
	h.Register(mux)
	return mux, store
}

func doInvestorLogin(t *testing.T, mux *http.ServeMux, username, password string) *httptest.ResponseRecorder {
	t.Helper()
	body := `{"username":` + jsonString(username) + `,"password":` + jsonString(password) + `}`
	req := httptest.NewRequest("POST", "/api/v1/trading/auth/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	return rr
}

type investorLoginEnvelope struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Data    struct {
		User      map[string]any `json:"user"`
		Token     string         `json:"token"`
		ExpiresAt string         `json:"expires_at"`
	} `json:"data"`
}

func TestInvestorAuthHandler_LoginSuccessEnvelope(t *testing.T) {
	mux, _ := newInvestorAuthTestRig(t)
	rr := doInvestorLogin(t, mux, "investor_api", "Mat-khau-dung-01")
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}

	var env investorLoginEnvelope
	if err := json.Unmarshal(rr.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode envelope: %v", err)
	}
	// Envelope §1.3: khẳng định tên khoá (tiền lệ 14-06). Lưu ý `WriteSuccess` cho
	// response KHÔNG phân trang gồm code/message/data/timestamp/trace_id — không
	// có `meta` (chỉ `WritePaged` mới có). Bản đầu của test này bắt cả "meta" và
	// đỏ oan; PLAN 07-14 ghi "đủ 6 khoá" cho login cũng sai ở điểm này.
	var raw map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &raw); err != nil {
		t.Fatalf("decode raw: %v", err)
	}
	for _, k := range []string{"code", "message", "data", "timestamp", "trace_id"} {
		if _, ok := raw[k]; !ok {
			t.Errorf("envelope thiếu khoá %q", k)
		}
	}
	if env.Data.Token == "" {
		t.Fatal("thiếu token")
	}
	if env.Data.User["username"] != "investor_api" {
		t.Fatalf("user = %v, want investor_api", env.Data.User)
	}

	// Bí mật không được lọt ra response — 09-22 đã bắt kiểu rò này 1 lần với call_pin.
	for _, banned := range []string{"password_hash", "two_factor_secret"} {
		if _, ok := env.Data.User[banned]; ok {
			t.Errorf("response lọt %q — rò rỉ bí mật", banned)
		}
	}
}

func TestInvestorAuthHandler_WrongPasswordEqualsUnknownUser(t *testing.T) {
	mux, _ := newInvestorAuthTestRig(t)

	badPass := doInvestorLogin(t, mux, "investor_api", "Mat-khau-sai-01")
	unknown := doInvestorLogin(t, mux, "khong-ton-tai", "Mat-khau-sai-01")

	if badPass.Code != http.StatusUnauthorized || unknown.Code != http.StatusUnauthorized {
		t.Fatalf("status sai pass = %d, sai user = %d; cả hai phải 401",
			badPass.Code, unknown.Code)
	}

	// Cả code lẫn message phải giống hệt — chênh một chữ là lộ user tồn tại.
	var e1, e2 struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(badPass.Body.Bytes(), &e1); err != nil {
		t.Fatalf("decode 1: %v", err)
	}
	if err := json.Unmarshal(unknown.Body.Bytes(), &e2); err != nil {
		t.Fatalf("decode 2: %v", err)
	}
	if e1.Code != e2.Code || e1.Message != e2.Message {
		t.Fatalf("sai pass (%q/%q) ≠ không tồn tại (%q/%q) — lộ user enumeration",
			e1.Code, e1.Message, e2.Code, e2.Message)
	}
	if e1.Code != ErrCodeInvestorInvalidCredentials {
		t.Fatalf("code = %q, want %q", e1.Code, ErrCodeInvestorInvalidCredentials)
	}
}

func TestInvestorAuthHandler_Locked403(t *testing.T) {
	mux, _ := newInvestorAuthTestRig(t)
	rr := doInvestorLogin(t, mux, "investor_locked", "Mat-khau-dung-01")
	if rr.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403; body=%s", rr.Code, rr.Body.String())
	}
	var e struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &e); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if e.Code != ErrCodeInvestorForbidden {
		t.Fatalf("code = %q, want %q", e.Code, ErrCodeInvestorForbidden)
	}
}

func TestInvestorAuthHandler_FailedCountRisesThenResets(t *testing.T) {
	mux, store := newInvestorAuthTestRig(t)
	u := store.users["investor_api"]

	doInvestorLogin(t, mux, "investor_api", "Mat-khau-sai-01")
	doInvestorLogin(t, mux, "investor_api", "Mat-khau-sai-02")
	if u.FailedLoginCount != 2 {
		t.Fatalf("sau 2 lần sai thì failed_login_count = %d, want 2", u.FailedLoginCount)
	}

	rr := doInvestorLogin(t, mux, "investor_api", "Mat-khau-dung-01")
	if rr.Code != http.StatusOK {
		t.Fatalf("đăng nhập đúng phải 200, nhận %d", rr.Code)
	}
	if u.FailedLoginCount != 0 {
		t.Fatalf("sau lần đúng thì failed_login_count = %d, want 0", u.FailedLoginCount)
	}
}

func TestInvestorAuthHandler_EmptyInput400(t *testing.T) {
	mux, _ := newInvestorAuthTestRig(t)
	rr := doInvestorLogin(t, mux, "", "")
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body=%s", rr.Code, rr.Body.String())
	}
}
