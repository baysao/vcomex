package postgres

import (
	"context"
	"errors"
	"net"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Config chứa thông tin kết nối PostgreSQL đọc từ môi trường.
type Config struct {
	Host     string
	Port     string
	User     string
	Password string
	Database string
	SSLMode  string
}

// ConfigFromEnv đọc DB_HOST/DB_PORT/DB_USER/DB_PASSWORD/DB_NAME/DB_SSLMODE.
// Các giá trị mặc định khớp hạ tầng compose hiện có; password không có mặc định.
func ConfigFromEnv() Config {
	return Config{
		Host:     envOr("DB_HOST", ""),
		Port:     envOr("DB_PORT", "5432"),
		User:     envOr("DB_USER", ""),
		Password: os.Getenv("DB_PASSWORD"),
		Database: envOr("DB_NAME", ""),
		SSLMode:  envOr("DB_SSLMODE", "disable"),
	}
}

func envOr(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func poolConfig(cfg Config) (*pgxpool.Config, error) {
	if strings.TrimSpace(cfg.Host) == "" {
		return nil, errors.New("postgres: DB_HOST is required")
	}
	if strings.TrimSpace(cfg.Database) == "" {
		return nil, errors.New("postgres: DB_NAME is required")
	}
	if strings.TrimSpace(cfg.User) == "" {
		return nil, errors.New("postgres: DB_USER is required")
	}

	// sslmode là tuỳ chọn kết nối của pgx, không phải tham số runtime của
	// PostgreSQL. Dựng DSN rồi để ParseConfig dịch sang TLS cho đúng.
	endpoint := &url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(strings.TrimSpace(cfg.User), cfg.Password),
		Host:     net.JoinHostPort(strings.TrimSpace(cfg.Host), normalizePort(cfg.Port)),
		Path:     "/" + strings.TrimSpace(cfg.Database),
		RawQuery: url.Values{"sslmode": {cfg.SSLMode}}.Encode(),
	}
	poolCfg, err := pgxpool.ParseConfig(endpoint.String())
	if err != nil {
		return nil, err
	}
	poolCfg.ConnConfig.ConnectTimeout = 5 * time.Second
	poolCfg.ConnConfig.RuntimeParams["application_name"] = "fcom-trading-platform"
	poolCfg.MaxConns = 8
	return poolCfg, nil
}

// Connect mở pool pgx và ping kiểm tra kết nối ngay.
// Lỗi kết nối được trả về cho caller để fail fast; không log password ở đây.
func Connect(ctx context.Context, cfg Config) (*pgxpool.Pool, error) {
	poolCfg, err := poolConfig(cfg)
	if err != nil {
		return nil, err
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, err
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

func normalizePort(raw string) string {
	port := strings.TrimSpace(raw)
	if port == "" {
		return "5432"
	}
	for _, r := range port {
		if r < '0' || r > '9' {
			return "5432"
		}
	}
	if port == "0" {
		return "5432"
	}
	return port
}
