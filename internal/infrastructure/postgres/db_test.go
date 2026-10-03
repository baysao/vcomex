package postgres

import (
	"strings"
	"testing"
)

func TestNormalizePort(t *testing.T) {
	cases := map[string]string{
		"":       "5432",
		"5432":   "5432",
		" 5433 ": "5433",
		"0":      "5432",
		"5432x":  "5432",
		"99999":  "99999",
	}
	for input, want := range cases {
		if got := normalizePort(input); got != want {
			t.Fatalf("normalizePort(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestPoolConfig(t *testing.T) {
	cfg, err := poolConfig(Config{
		Host:     " postgres ",
		Port:     "5433",
		User:     " fcom ",
		Password: "secret password",
		Database: " fcom ",
		SSLMode:  "disable",
	})
	if err != nil {
		t.Fatalf("poolConfig error: %v", err)
	}
	if cfg.ConnConfig.Host != "postgres" || cfg.ConnConfig.Port != 5433 ||
		cfg.ConnConfig.User != "fcom" || cfg.ConnConfig.Database != "fcom" {
		t.Fatalf("poolConfig bóc sai DSN: %+v", cfg.ConnConfig)
	}
	if strings.Contains(cfg.ConnString(), "secret password") {
		t.Fatal("connection string không được chứa password thật")
	}

	if _, err := poolConfig(Config{}); err == nil {
		t.Fatal("thiếu DB_HOST phải báo lỗi trước khi chạm mạng")
	}
}

func TestConfigFromEnv(t *testing.T) {
	t.Setenv("DB_HOST", " postgres ")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("DB_USER", " fcom ")
	t.Setenv("DB_PASSWORD", " secret ")
	t.Setenv("DB_NAME", " fcom ")
	t.Setenv("DB_SSLMODE", "require")

	cfg := ConfigFromEnv()
	if cfg.Host != "postgres" || cfg.Port != "5433" || cfg.User != "fcom" || cfg.Database != "fcom" || cfg.SSLMode != "require" {
		t.Fatalf("ConfigFromEnv bóc sai env: %+v", cfg)
	}
	if cfg.Password != " secret " {
		t.Fatalf("password phải giữ nguyên để xác thực đúng")
	}
}
