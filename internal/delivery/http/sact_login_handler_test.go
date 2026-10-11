// 07-35 — test "Login as SACT" bằng fake (không PG, không SACT thật).
// Chứng minh: login ok ⇒ token INVESTOR + không trùng dòng; sai ⇒ 401 không
// ghi user; demo ⇒ 400; response không lọt password/token SACT.

package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/security"
)

// fakeSACTVerifier giả SACT gateway: đúng pass ⇒ token; sai ⇒ SACTAuthError;
// demo ⇒ SACTAuthError mang chữ "live" để handler map 400.
type fakeSACTVerifier struct {
	pass string
}

func (f *fakeSACTVerifier) Login(_ context.Context, username, password string) (*port.SACTTokens, *port.SACTUserInfo, error) {
	u := strings.ToUpper(strings.TrimSpace(username))
	if strings.HasPrefix(u, "DEMO") || strings.HasPrefix(u, "CA") {
		return nil, nil, &port.SACTAuthError{EM: "Chỉ hỗ trợ tài khoản SACT live (không hỗ trợ DEMO/CA)"}
	}
	if password != f.pass {
		return nil, nil, &port.SACTAuthError{EC: -107, EM: "Tên đăng nhập hoặc mật khẩu không đúng"}
	}
	return &port.SACTTokens{AccessToken: "sact-access", RefreshToken: "sact-refresh", ExpiresAt: time.Now().Add(24 * time.Hour)},
		&port.SACTUserInfo{Username: username, Fullname: "SACT " + username, CustodyCD: username, Role: "C"}, nil
}

func (f *fakeSACTVerifier) Refresh(_ context.Context, _, _ string) (*port.SACTTokens, error) {
	return nil, errors.New("không dùng trong login")
}

func (f *fakeSACTVerifier) TradeAccountID(_ context.Context, _, username string) string {
	return username
}

func (f *fakeSACTVerifier) AssetBalance(_ context.Context, _, _, _ string) (decimal.Decimal, bool) {
	return decimal.Zero, false
}

// fakeSACTUserStore giả bảng users: upsert giữ password_hash cũ.
type fakeSACTUserStore struct {
	users map[string]*entity.User
	next  int64
}

func (f *fakeSACTUserStore) GetByUsername(_ context.Context, username string) (*entity.User, error) {
	if u, ok := f.users[username]; ok {
		cp := *u
		return &cp, nil
	}
	return nil, errors.New("không có")
}

func (f *fakeSACTUserStore) UpsertSACTUser(_ context.Context, username, email, phone string) (*entity.User, error) {
	if u, ok := f.users[username]; ok {
		cp := *u
		return &cp, nil
	}
	f.next++
	u := &entity.User{UserID: f.next, Username: username, PasswordHash: "SACT-EXTERNAL", Email: email, Status: entity.StatusActive}
	f.users[username] = u
	cp := *u
	return &cp, nil
}

func (f *fakeSACTUserStore) UpsertSACTUserWithCredentials(_ context.Context, username, email, phone, accessToken, refreshToken string, expiry time.Time, accountID string) (*entity.User, error) {
	if u, ok := f.users[username]; ok {
		cp := *u
		return &cp, nil
	}
	f.next++
	u := &entity.User{UserID: f.next, Username: username, PasswordHash: "SACT-EXTERNAL", Email: email, Status: entity.StatusActive}
	f.users[username] = u
	cp := *u
	return &cp, nil
}

func newSACTLoginRig(t *testing.T) (*SACTLoginHandler, *fakeSACTUserStore, *security.TokenIssuer) {
	t.Helper()
	issuer, err := security.NewTokenIssuer("sact-login-test-secret-03")
	if err != nil {
		t.Fatal(err)
	}
	store := &fakeSACTUserStore{users: map[string]*entity.User{}, next: 100}
	return NewSACTLoginHandler(&fakeSACTVerifier{pass: "mat-khau-dung"}, store, issuer, time.Hour), store, issuer
}

func doSACTLogin(t *testing.T, h *SACTLoginHandler, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("POST", "/api/v1/trading/auth/login-sact", strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.Login(rec, req)
	return rec
}

func TestSACTLogin_ThanhCong_CapToken(t *testing.T) {
	h, store, issuer := newSACTLoginRig(t)
	rec := doSACTLogin(t, h, `{"username":"002C222002","password":"mat-khau-dung"}`)
	if rec.Code != 200 {
		t.Fatalf("cần 200, được %d (%s)", rec.Code, rec.Body.String())
	}
	var env investorLoginEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("envelope: %v", err)
	}
	if env.Data.Token == "" {
		t.Fatal("thiếu token INVESTOR")
	}
	if _, _, err := issuer.Verify(env.Data.Token); err != nil {
		t.Fatalf("token không verify được: %v", err)
	}
	if len(store.users) != 1 {
		t.Fatalf("phải đúng 1 dòng user, được %d", len(store.users))
	}
	// Login lần 2 cùng user ⇒ không thêm dòng.
	rec2 := doSACTLogin(t, h, `{"username":"002C222002","password":"mat-khau-dung"}`)
	if rec2.Code != 200 || len(store.users) != 1 {
		t.Fatalf("re-login phải 200 + không trùng dòng: %d (%s)", rec2.Code, rec2.Body.String())
	}
	// Response không lọt password SACT hay token SACT.
	if strings.Contains(rec.Body.String(), "mat-khau-dung") || strings.Contains(rec.Body.String(), "sact-access") {
		t.Error("response lọt secret SACT")
	}
}

func TestSACTLogin_SaiMatKhau_401KhongGhiUser(t *testing.T) {
	h, store, _ := newSACTLoginRig(t)
	rec := doSACTLogin(t, h, `{"username":"002C222002","password":"sai"}`)
	if rec.Code != 401 || envelopeCode(t, rec) != ErrCodeInvestorInvalidCredentials {
		t.Fatalf("sai pass phải 401/002, được %d/%q", rec.Code, envelopeCode(t, rec))
	}
	if len(store.users) != 0 {
		t.Error("sai credential mà vẫn ghi user")
	}
}

func TestSACTLogin_Demo_400(t *testing.T) {
	h, _, _ := newSACTLoginRig(t)
	for _, u := range []string{"DEMO0000005", "CA123"} {
		rec := doSACTLogin(t, h, `{"username":"`+u+`","password":"x"}`)
		if rec.Code != 400 {
			t.Errorf("username %q phải 400 live-only, được %d", u, rec.Code)
		}
	}
}

func TestSACTLogin_GiuPasswordHashCu(t *testing.T) {
	h, store, _ := newSACTLoginRig(t)
	store.users["002C222002"] = &entity.User{UserID: 7, Username: "002C222002", PasswordHash: "bcrypt-that-cua-fcom", Status: entity.StatusActive}
	rec := doSACTLogin(t, h, `{"username":"002C222002","password":"mat-khau-dung"}`)
	if rec.Code != 200 {
		t.Fatalf("cần 200, được %d", rec.Code)
	}
	if store.users["002C222002"].PasswordHash != "bcrypt-that-cua-fcom" {
		t.Error("login SACT đè mất password FCom — login FCom sẽ chết")
	}
}
