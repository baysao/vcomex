package entity

import (
	"testing"
)

func TestNewBotPrincipal_Valid(t *testing.T) {
	p, err := NewBotPrincipal("bot-grid-01", "Grid SI5", "045C000123-1")
	if err != nil {
		t.Fatalf("NewBotPrincipal error: %v", err)
	}
	if p.Scopes != BotScopeTrade {
		t.Fatalf("scopes phải là trade-only, nhận %q", p.Scopes)
	}
	if p.IsRevoked() {
		t.Fatal("principal mới không được revoked")
	}
}

func TestNewBotPrincipal_EmptyRejected(t *testing.T) {
	for _, args := range [][3]string{
		{"", "Grid", "045C000123-1"},
		{"bot-1", "", "045C000123-1"},
		{"bot-1", "Grid", ""},
		{"  ", "Grid", "045C000123-1"},
	} {
		if _, err := NewBotPrincipal(args[0], args[1], args[2]); err == nil {
			t.Fatalf("phải từ chối %+v", args)
		}
	}
}

func TestBotPrincipal_RevokeIdempotent(t *testing.T) {
	p, err := NewBotPrincipal("bot-grid-01", "Grid SI5", "045C000123-1")
	if err != nil {
		t.Fatalf("NewBotPrincipal error: %v", err)
	}
	p.Revoke()
	p.Revoke()
	if !p.IsRevoked() {
		t.Fatal("sau Revoke phải revoked")
	}
}
