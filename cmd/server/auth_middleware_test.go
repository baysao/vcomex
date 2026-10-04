package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"fcom-trading-platform/internal/infrastructure/persistence"
	"fcom-trading-platform/internal/infrastructure/security"
)

func newMiddlewareTestRig(t *testing.T) (http.Handler, *security.TokenIssuer, *persistence.InMemRevocationStore) {
	t.Helper()
	issuer, err := security.NewTokenIssuer("middleware-test-secret-du-manh")
	if err != nil {
		t.Fatalf("NewTokenIssuer error: %v", err)
	}
	revoker := persistence.NewInMemRevocationStore()
	inner := http.NewServeMux()
	inner.HandleFunc("/api/v1/backoffice/users", func(w http.ResponseWriter, r *http.Request) {
		actor := security.ActorFromContext(r.Context())
		_, _ = w.Write([]byte(`{"actor":"` + actor.UserID + `"}`))
	})
	inner.HandleFunc("/health/liveness", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	return requireBackofficeAuth(issuer, revoker, inner), issuer, revoker
}

func TestRequireBackofficeAuth_PublicPassthrough(t *testing.T) {
	h, _, _ := newMiddlewareTestRig(t)
	req := httptest.NewRequest("GET", "/health/liveness", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("public route phải đi thẳng, nhận %d", rr.Code)
	}
}

func TestRequireBackofficeAuth_MissingToken401Envelope(t *testing.T) {
	h, _, _ := newMiddlewareTestRig(t)
	req := httptest.NewRequest("GET", "/api/v1/backoffice/users", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("thiếu token phải 401, nhận %d", rr.Code)
	}
	var env struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &env); err != nil {
		t.Fatalf("401 phải là envelope JSON, không phải text thuần: %v", err)
	}
	if env.Code == "" {
		t.Fatal("envelope thiếu code")
	}
}

func TestRequireBackofficeAuth_ValidTokenPassesActor(t *testing.T) {
	h, issuer, _ := newMiddlewareTestRig(t)
	token, _, err := issuer.Issue("usr_mw_01", "ADMIN", time.Hour)
	if err != nil {
		t.Fatalf("Issue error: %v", err)
	}
	req := httptest.NewRequest("GET", "/api/v1/backoffice/users", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("token đúng phải đi qua, nhận %d: %s", rr.Code, rr.Body.String())
	}
	if rr.Body.String() != `{"actor":"usr_mw_01"}` {
		t.Fatalf("actor từ token không tới được handler, nhận %s", rr.Body.String())
	}
}

func TestRequireBackofficeAuth_RevokedToken401(t *testing.T) {
	h, issuer, revoker := newMiddlewareTestRig(t)
	token, _, err := issuer.Issue("usr_mw_02", "ADMIN", time.Hour)
	if err != nil {
		t.Fatalf("Issue error: %v", err)
	}
	if err := revoker.Revoke(context.Background(), security.HashToken(token), time.Now().UTC().Add(time.Hour)); err != nil {
		t.Fatalf("Revoke error: %v", err)
	}
	req := httptest.NewRequest("GET", "/api/v1/backoffice/users", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("token đã revoke phải 401, nhận %d", rr.Code)
	}
}

func TestRequireBackofficeAuth_TamperedToken401(t *testing.T) {
	h, issuer, _ := newMiddlewareTestRig(t)
	token, _, _ := issuer.Issue("usr_mw_01", "ADMIN", time.Hour)
	req := httptest.NewRequest("GET", "/api/v1/backoffice/users", nil)
	req.Header.Set("Authorization", "Bearer "+token+"tampered")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("token giả phải 401, nhận %d", rr.Code)
	}
}
