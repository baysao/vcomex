package main

import (
	"context"
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/infrastructure/postgres"
	migrationfiles "fcom-trading-platform/migrations"
)

// TestSeedMarketReference_Postgres chứng minh seed dữ liệu tham chiếu hoạt động
// trên PostgreSQL thật và **chạy lại không nhân bản** (07-11 Task 2).
//
// Vì sao cần test này: `commodities`/`contracts` rỗng 0 dòng thì mọi màn hình
// đều trống, mà "màn trống" thì `tsc` + `next build` vẫn xanh — chỉ chạy thật mới
// bắt được (bài học 09-24: đường ghi chưa từng bấm thì không ai thấy).
//
// SKIP khi DB_HOST unset — cùng quy ước với TestSeedPermissionAdmin_Postgres.
//
// 07-20 — MÃ FIXTURE RIÊNG, không dùng `devCommodity`/`devContract`. Bản cũ xoá
// đúng cặp mã dev để có điểm xuất phát sạch; vì `test-db.ps1` chạy sau mỗi lần
// restart backend, chạy test là **xoá sạch market watch của dev** (tái hiện trên
// PG thật: restart → commodities/contracts/quotes = 1/1/1, chạy test → 0/0/0).
// Nay chỉ dọn fixture nên chạy test xong dữ liệu dev vẫn nguyên.
func TestSeedMarketReference_Postgres(t *testing.T) {
	const (
		fixCommodity = "ZTSTST"
		fixContract  = "ZTSTSTK26"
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

	// Chạy qua runner thật (`postgres.Migrate`) chứ không psql tay: như vậy cũng
	// chứng minh `07_market_data_quotes.up.sql` được runner nhặt và chạy được.
	if err := postgres.Migrate(ctx, pool, migrationfiles.FS); err != nil {
		t.Fatalf("Migrate error: %v", err)
	}

	// Dọn FIXTURE để test có điểm xuất phát xác định. `contract_quotes` có FK
	// ON DELETE CASCADE nên xoá contract là dòng giá đi theo.
	//
	// KHÔNG được chạm `devCommodity`/`devContract`: đó là dữ liệu mà market watch
	// dev và WS giá đọc. `TestXoaDungLieuDevLaDauLieuChung` chặn tái phạm.
	cleanupFixture := func() {
		for _, stmt := range []string{
			`DELETE FROM contracts WHERE contract_code = '` + fixContract + `'`,
			`DELETE FROM commodities WHERE commodity_code = '` + fixCommodity + `'`,
		} {
			if _, err := pool.Exec(ctx, stmt); err != nil {
				t.Fatalf("cleanup %q error: %v", stmt, err)
			}
		}
	}
	cleanupFixture()
	t.Cleanup(cleanupFixture)

	repo := postgres.NewPgProductConfigRepository(pool)

	// --- Lần 1: có dữ liệu mới ---
	seedMarketReference(ctx, repo, fixCommodity, fixContract)

	comm, err := repo.GetCommodity(ctx, fixCommodity)
	if err != nil {
		t.Fatalf("GetCommodity(%s) sau seed: %v", fixCommodity, err)
	}
	// CHECK của `commodities`: min_price_step > 0 và initial_margin_orig > 0.
	if !comm.MinTickStep.GreaterThan(decimal.Zero) {
		t.Fatalf("min_tick_step phải > 0 (CHECK chung), nhận %s", comm.MinTickStep)
	}
	if !comm.MarginOriginalCurrency.GreaterThan(decimal.Zero) {
		t.Fatalf("margin_original_currency phải > 0 (CHECK chung), nhận %s", comm.MarginOriginalCurrency)
	}

	contract, err := repo.GetContract(ctx, fixContract)
	if err != nil {
		t.Fatalf("GetContract(%s) sau seed: %v", fixContract, err)
	}
	// D1 (2026-10-05): `reference_price` là cột chuẩn — khẳng định đúng cột này
	// mang giá trị, không phải `ref_price`.
	if !contract.ReferencePrice.Equal(decimal.RequireFromString("1040.5000")) {
		t.Fatalf("reference_price = %s, want 1040.5000", contract.ReferencePrice)
	}
	if !contract.CeilingPrice.Equal(decimal.RequireFromString("1450.0000")) {
		t.Fatalf("ceiling_price = %s, want 1450.0000", contract.CeilingPrice)
	}
	if !contract.FloorPrice.Equal(decimal.RequireFromString("650.0000")) {
		t.Fatalf("floor_price = %s, want 650.0000", contract.FloorPrice)
	}
	if !contract.SettlementPrice.Equal(decimal.RequireFromString("1040.5000")) {
		t.Fatalf("settlement_price = %s, want 1040.5000", contract.SettlementPrice)
	}

	commBefore := len(mustListCommodities(t, repo))
	contractsBefore := len(mustListContracts(t, repo))

	// --- Lần 2: phải là no-op, không nhân bản ---
	seedMarketReference(ctx, repo, fixCommodity, fixContract)

	if got := len(mustListCommodities(t, repo)); got != commBefore {
		t.Fatalf("commodities nhân bản khi seed lại: %d → %d", commBefore, got)
	}
	if got := len(mustListContracts(t, repo)); got != contractsBefore {
		t.Fatalf("contracts nhân bản khi seed lại: %d → %d", contractsBefore, got)
	}

	// Bảng giá phải tồn tại sau khi chạy migration (07-11 Task 1).
	var quotesTableExists bool
	err = pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM information_schema.tables
		                WHERE table_schema='public' AND table_name='contract_quotes')`).Scan(&quotesTableExists)
	if err != nil {
		t.Fatalf("kiểm tra contract_quotes: %v", err)
	}
	if !quotesTableExists {
		t.Fatal("contract_quotes phải tồn tại sau Migrate")
	}
}

func mustListCommodities(t *testing.T, repo *postgres.PgProductConfigRepository) []string {
	t.Helper()
	list, err := repo.ListCommodities(context.Background())
	if err != nil {
		t.Fatalf("ListCommodities: %v", err)
	}
	codes := make([]string, 0, len(list))
	for _, c := range list {
		codes = append(codes, c.CommodityCode)
	}
	return codes
}

func mustListContracts(t *testing.T, repo *postgres.PgProductConfigRepository) []string {
	t.Helper()
	list, err := repo.ListContracts(context.Background(), "")
	if err != nil {
		t.Fatalf("ListContracts: %v", err)
	}
	codes := make([]string, 0, len(list))
	for _, c := range list {
		codes = append(codes, c.ContractCode)
	}
	return codes
}
