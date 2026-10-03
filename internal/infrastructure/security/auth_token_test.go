package security

import (
	"strings"
	"testing"
	"time"
)

func TestTokenIssuer_RoundTrip(t *testing.T) {
	issuer, err := NewTokenIssuer("test-secret-du-manh-01")
	if err != nil {
		t.Fatalf("NewTokenIssuer error: %v", err)
	}
	token, expiresAt, err := issuer.Issue("usr_01", "ADMIN", time.Hour)
	if err != nil {
		t.Fatalf("Issue error: %v", err)
	}
	if time.Until(expiresAt) <= 0 {
		t.Fatal("expiresAt phải trong tương lai")
	}
	userID, role, err := issuer.Verify(token)
	if err != nil {
		t.Fatalf("Verify error: %v", err)
	}
	if userID != "usr_01" || role != "ADMIN" {
		t.Fatalf("Verify = %q/%q", userID, role)
	}
}

func TestTokenIssuer_TamperedByteFails(t *testing.T) {
	issuer, _ := NewTokenIssuer("test-secret-du-manh-01")
	token, _, _ := issuer.Issue("usr_01", "ADMIN", time.Hour)
	tampered := token[:len(token)-2] + "xx"
	if _, _, err := issuer.Verify(tampered); err == nil {
		t.Fatal("token bị cạo sửa phải fail")
	}
}

func TestTokenIssuer_WrongSecretFails(t *testing.T) {
	a, _ := NewTokenIssuer("secret-A-du-manh")
	b, _ := NewTokenIssuer("secret-B-du-manh")
	token, _, _ := a.Issue("usr_01", "ADMIN", time.Hour)
	if _, _, err := b.Verify(token); err == nil {
		t.Fatal("secret khác phải fail")
	}
}

func TestTokenIssuer_ExpiredFails(t *testing.T) {
	issuer, _ := NewTokenIssuer("test-secret-du-manh-01")
	token, _, _ := issuer.Issue("usr_01", "ADMIN", time.Nanosecond)
	time.Sleep(5 * time.Millisecond)
	if _, _, err := issuer.Verify(token); err == nil ||
		!strings.Contains(err.Error(), "expired") {
		t.Fatalf("token hết hạn phải báo expired, nhận: %v", err)
	}
}

func TestTokenIssuer_EmptySecretRejected(t *testing.T) {
	if _, err := NewTokenIssuer(""); err == nil {
		t.Fatal("secret rỗng phải bị từ chối")
	}
	if _, _, err := issuer().Issue("", "ADMIN", time.Hour); err == nil {
		t.Fatal("userID rỗng phải bị từ chối")
	}
}

func issuer() *TokenIssuer {
	issuer, _ := NewTokenIssuer("test-secret-du-manh-01")
	return issuer
}

func TestTokenIssuerFromEnv_MissingFails(t *testing.T) {
	t.Setenv("BACKOFFICE_AUTH_SECRET", "")
	if _, err := NewTokenIssuerFromEnv(); err == nil {
		t.Fatal("thiếu env secret phải fail-closed")
	}
	t.Setenv("BACKOFFICE_AUTH_SECRET", "env-secret-du-manh")
	if _, err := NewTokenIssuerFromEnv(); err != nil {
		t.Fatalf("có env secret phải ok: %v", err)
	}
}
