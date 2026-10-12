package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/security"
)

func newBotGuardRig(t *testing.T) (*inmemory.InMemoryBotPrincipalRepository, *security.TokenIssuer) {
	t.Helper()
	repo := inmemory.NewInMemoryBotPrincipalRepository()
	issuer, err := security.NewTokenIssuer("bot-guard-test-secret-du-manh-01")
	if err != nil {
		t.Fatalf("NewTokenIssuer error: %v", err)
	}
	return repo, issuer
}

func seedBotPrincipal(t *testing.T, repo *inmemory.InMemoryBotPrincipalRepository, id, name, sub string) {
	t.Helper()
	p, err := entity.NewBotPrincipal(id, name, sub)
	if err != nil {
		t.Fatalf("NewBotPrincipal error: %v", err)
	}
	if err := repo.Save(context.Background(), p); err != nil {
		t.Fatalf("Save error: %v", err)
	}
}

func TestAuthorizeBot_OK(t *testing.T) {
	repo, issuer := newBotGuardRig(t)
	seedBotPrincipal(t, repo, "bot-01", "Grid SI5", "045C000123-1")
	token, _, err := issuer.Issue("bot-01", BotRoleClaim, time.Hour)
	if err != nil {
		t.Fatalf("Issue error: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/trading/bot/ping", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	got, ok := authorizeBot(w, req, repo, issuer, subAccountNo{SubAccountNo: "045C000123-1"})
	if !ok {
		t.Fatalf("guard phải pass, body=%s", w.Body.String())
	}
	if got.PrincipalID != "bot-01" || got.SubNo != "045C000123-1" {
		t.Fatalf("ctx sai: %+v", got)
	}
}

func TestAuthorizeBot_WrongRoleRejected(t *testing.T) {
	repo, issuer := newBotGuardRig(t)
	token, _, err := issuer.Issue("user-9", "INVESTOR", time.Hour)
	if err != nil {
		t.Fatalf("Issue error: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/trading/bot/ping", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	if _, ok := authorizeBot(w, req, repo, issuer, subAccountNo{SubAccountNo: "045C000123-1"}); ok {
		t.Fatal("token INVESTOR phải bị từ chối ở guard bot")
	}
	if w.Code != http.StatusForbidden {
		t.Fatalf("phải 403, nhận %d", w.Code)
	}
}

func TestAuthorizeBot_RevokedAndMismatchMerged403(t *testing.T) {
	repo, issuer := newBotGuardRig(t)
	seedBotPrincipal(t, repo, "bot-01", "Grid SI5", "045C000123-1")
	seedBotPrincipal(t, repo, "bot-02", "Grid SI6", "045C000123-1")
	if err := repo.Revoke(context.Background(), "bot-02"); err != nil {
		t.Fatalf("Revoke error: %v", err)
	}

	cases := []struct {
		name      string
		principID string
		sub       string
	}{
		{"revoked", "bot-02", "045C000123-1"},
		{"sub lệch", "bot-01", "045C000456-1"},
		{"không tồn tại", "bot-ghost", "045C000123-1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			token, _, err := issuer.Issue(tc.principID, BotRoleClaim, time.Hour)
			if err != nil {
				t.Fatalf("Issue error: %v", err)
			}
			req := httptest.NewRequest(http.MethodPost, "/api/v1/trading/bot/ping", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			w := httptest.NewRecorder()
			if _, ok := authorizeBot(w, req, repo, issuer, subAccountNo{SubAccountNo: tc.sub}); ok {
				t.Fatal("phải bị từ chối")
			}
			if w.Code != http.StatusForbidden {
				t.Fatalf("cả 3 trường hợp phải cùng 403 (chống enumeration), nhận %d", w.Code)
			}
			if strings.Contains(w.Body.String(), tc.principID) {
				t.Fatal("response không được lộ principal id")
			}
		})
	}
}

func TestAuthorizeBot_MissingBearer401(t *testing.T) {
	repo, issuer := newBotGuardRig(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/trading/bot/ping", nil)
	w := httptest.NewRecorder()
	if _, ok := authorizeBot(w, req, repo, issuer, subAccountNo{SubAccountNo: "045C000123-1"}); ok {
		t.Fatal("thiếu bearer phải bị từ chối")
	}
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("phải 401, nhận %d", w.Code)
	}
}
