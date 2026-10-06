package main

import (
	"context"
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/infrastructure/postgres"
)

// TestSeedMarketQuote_Postgres chứng minh seed dòng giá dev hoạt động và chạy lại
// không ghi đè (07-12 Task 2d).
//
// `seedMarketQuote` dùng `ON CONFLICT (contract_code) DO NOTHING` — khác với
// `seedMarketReference` (check-then-insert vì Save* có optimistic lock). Vì vậy
// vòng "chạy lại không nhân bản" ở đây là: gọi 2 lần, số dòng giữ nguyên VÀ giá
// đã sửa tay giữ nguyên (DO NOTHING, không DO UPDATE).
//
// 07-20 — dùng MÃ FIXTURE RIÊNG. Bản cũ sửa `last_price` của chính `devContract`
// rồi bỏ lại `1234.5678`, tức test làm hỏng giá dev mà không tự dọn. Nay tự tạo
// và tự xoá fixture riêng nên chạy test xong dữ liệu dev còn nguyên.
func TestSeedMarketQuote_Postgres(t *testing.T) {
	const (
		fixCommodity = "ZTQUOTE"
		fixContract  = "ZTQUOTEK26"
	)
	cfg := postgres.ConfigFromEnv()
	if strings.TrimSpace(cfg.Host) == "" {
		t.Skip("DB_HOST chưa được đặt: bỏ qua kiểm chứng Postgres thật")
	}
	ctx := context.Background()
	pool, err := postgres.Connect(ctx, cfg)
	if err != nil {
		t.Fatalf("Connect error: %v", err)
	}
	t.Cleanup(func() { pool.Close() })

	// Cần hợp đồng cho FK trước.
	repo := postgres.NewPgProductConfigRepository(pool)
	cleanupFixture := func() {
		if _, err := pool.Exec(ctx, `DELETE FROM contracts WHERE contract_code = $1`, fixContract); err != nil {
			t.Fatalf("cleanup fixture %s: %v", fixContract, err)
		}
		if _, err := pool.Exec(ctx, `DELETE FROM commodities WHERE commodity_code = $1`, fixCommodity); err != nil {
			t.Fatalf("cleanup fixture %s: %v", fixCommodity, err)
		}
	}
	cleanupFixture()
	t.Cleanup(cleanupFixture)
	seedMarketReference(ctx, repo, fixCommodity, fixContract)

	const code = fixContract

	if err := seedMarketQuote(ctx, pool, code); err != nil {
		t.Fatalf("seedMarketQuote lần 1: %v", err)
	}

	// Người vận hành sửa giá: chạy lại seed KHÔNG được ghi đè (DO NOTHING).
	const manual = "1234.5678"
	if _, err := pool.Exec(ctx,
		`UPDATE contract_quotes SET last_price = $2 WHERE contract_code = $1`, code, manual); err != nil {
		t.Fatalf("sửa giá tay: %v", err)
	}

	if err := seedMarketQuote(ctx, pool, code); err != nil {
		t.Fatalf("seedMarketQuote lần 2: %v", err)
	}

	var last string
	var n int
	err = pool.QueryRow(ctx,
		`SELECT last_price::text, count(*) OVER () FROM contract_quotes WHERE contract_code = $1`, code).Scan(&last, &n)
	if err != nil {
		t.Fatalf("đọc lại contract_quotes: %v", err)
	}
	if n != 1 {
		t.Fatalf("contract_quotes(%s) có %d dòng, want đúng 1 (không nhân bản)", code, n)
	}
	if !decimal.RequireFromString(last).Equal(decimal.RequireFromString(manual)) {
		t.Fatalf("giá đã sửa tay bị ghi đè: %s, want giữ nguyên %s", last, manual)
	}
}
