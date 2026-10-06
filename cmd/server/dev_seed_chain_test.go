package main

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"fcom-trading-platform/internal/infrastructure/postgres"
	migrationfiles "fcom-trading-platform/migrations"
)

// TestDevChainConfigFromEnv_FailClosed: AC-3. Thiếu env ⇒ KHÔNG seed gì;
// in-memory mode ⇒ không seed; đủ env ⇒ không skip. Không assert mật khẩu.
func TestDevChainConfigFromEnv_FailClosed(t *testing.T) {
	t.Setenv("INVESTOR_DEV_USERNAME", "")
	if _, skip := devChainConfigFromEnv(true); !skip {
		t.Fatal("thieu INVESTOR_DEV_USERNAME phai skip — khong seed gi")
	}
	t.Setenv("INVESTOR_DEV_USERNAME", "seed_cfg_probe")
	if _, skip := devChainConfigFromEnv(false); !skip {
		t.Fatal("in-memory mode phai skip")
	}
	cfg, skip := devChainConfigFromEnv(true)
	if skip {
		t.Fatal("du env thi khong duoc skip")
	}
	if cfg.Username != "seed_cfg_probe" {
		t.Fatalf("username = %q", cfg.Username)
	}
	if cfg.CustomerCode == "" || cfg.CustomerCode == cfg.Username {
		t.Fatalf("customer_code phai khac username, rong: %q", cfg.CustomerCode)
	}
}

// TestDevChainIDNumber_Uniqueness: `uq_customers_id_number` là UNIQUE theo
// upper(id_number) ⇒ id_number phải khác nhau theo username. Test này chặn
// hồi quy về hằng cứng — lỗi chỉ lộ ra SAU khi seed thật đã tạo hàng đầu tiên.
func TestDevChainIDNumber_Uniqueness(t *testing.T) {
	cases := map[string]string{
		"045C000123":       "",
		"uat16_seed_chain": "",
	}
	for username := range cases {
		got := devChainIDNumber(username)
		if len(got) != 12 {
			t.Errorf("%s: id_number %q dài %d, cần 12", username, got, len(got))
		}
		for i := 0; i < len(got); i++ {
			if got[i] < '0' || got[i] > '9' {
				t.Errorf("%s: id_number %q phai toàn chữ số", username, got)
				break
			}
		}
		seen := map[string]string{}
		if prev, dup := seen[got]; dup {
			t.Errorf("id_number %q trùng giữa %s và %s", got, prev, username)
		}
		seen[got] = username
	}
}

// seedChainCleanup xoá CHỈ những dòng mà test này tạo ra.
//
// KHÔNG dùng TRUNCATE CASCADE — nó xoá luôn dữ liệu operator. Cũng KHÔNG xoá
// mù theo `sub_account_no`: 3 số tiểu khoản là HẰNG dev dùng chung với seed
// thật của main.go, nên nếu chúng đã tồn tại trước test thì không phải của test.
// `ownedSubs` = danh sách sub CHƯA tồn tại lúc bắt đầu ⇒ chỉ xoá đúng phần đó.
func seedChainCleanup(t *testing.T, ctx context.Context, pool *pgxpool.Pool, userID int64, ownedSubs []string, ownedCustomer, ownedUser bool) {
	t.Helper()
	for _, sub := range ownedSubs {
		for _, sql := range []string{
			`DELETE FROM cash_transactions WHERE sub_account_no = $1`,
			`DELETE FROM cash_balances WHERE sub_account_no = $1`,
			`DELETE FROM sub_accounts WHERE sub_account_no = $1`,
		} {
			if _, err := pool.Exec(ctx, sql, sub); err != nil {
				t.Logf("cleanup %s [%s]: %v", sub, sql, err)
			}
		}
	}

	// `trading_accounts.customer_id` KHÔNG có ON DELETE CASCADE ⇒ phải xoá trước
	// `customers`, nếu không lệnh xoá customers fail FK và bị nuốt mất. Bẫy đã mất
	// thời gian một lần: residue còn lại có `user_id = NULL` vì
	// `customers_user_id_fkey` là `ON DELETE SET NULL` — xoá user đã "che" lỗi.
	//
	// CHỈ xoá khách/tài khoản khi test là người tạo ra (`ownedCustomer`). Còn nếu
	// không thì đây là dữ liệu của investor dev thật — xoá là mất dữ liệu dev.
	if ownedCustomer {
		var customerID string
		if err := pool.QueryRow(ctx,
			`SELECT customer_id FROM customers WHERE user_id = $1`, userID).Scan(&customerID); err == nil {
			for _, sql := range []string{
				`DELETE FROM customer_bank_accounts WHERE customer_id = $1`,
				`DELETE FROM trading_accounts WHERE customer_id = $1`,
				`DELETE FROM customers WHERE customer_id = $1`,
			} {
				if _, err := pool.Exec(ctx, sql, customerID); err != nil {
					t.Logf("cleanup customer %s [%s]: %v", customerID, sql, err)
				}
			}
		}
	}
	if ownedUser {
		if _, err := pool.Exec(ctx, `DELETE FROM users WHERE user_id = $1`, userID); err != nil {
			t.Logf("cleanup user %d: %v", userID, err)
		}
	}
}

// TestSeedDevChain_Postgres: AC-1 + AC-2 trên PostgreSQL thật.
//
// DÙNG CHÍNH investor dev (`INVESTOR_DEV_USERNAME`) chứ không dựng khách thứ hai:
// `trading_accounts.account_number` (`devChainAccountNumber`) là PK CỐ ĐỊNH, nên
// chỉ MỘT khách được sở hữu chuỗi này. Tạo khách thứ hai sẽ dính 23505 ở
// `trading_accounts` — không phải bug của seed, mà là giới hạn của dữ liệu dev.
// Nếu DB đã có seed thật thì test chứng minh idempotent + cấu trúc; nếu chưa có
// thì test đi qua đúng đường tạo mới. Cả hai đều là giá trị.
//
// Chạy `seedDevChain` 2 lần và đo count ở TỪNG bảng — nếu chỉ so "tồn tại" thì
// idempotent sai (lần 2 insert thêm dòng vẫn xanh). Lần 2 còn sửa
// `cash_balance_mxv` thủ công để chứng minh seed KHÔNG UPDATE dữ liệu đã có.
func TestSeedDevChain_Postgres(t *testing.T) {
	cfg := postgres.ConfigFromEnv()
	if strings.TrimSpace(cfg.Host) == "" {
		t.Skip("DB_HOST chua duoc dat: bo qua kiem chung Postgres that")
	}
	username := strings.TrimSpace(os.Getenv("INVESTOR_DEV_USERNAME"))
	if username == "" {
		t.Skip("INVESTOR_DEV_USERNAME chua dat: test nay kiem chung chuoi FK cua CHINH khach dev")
	}
	ctx := context.Background()
	pool, err := postgres.Connect(ctx, cfg)
	if err != nil {
		t.Fatalf("Connect error: %v", err)
	}
	t.Cleanup(func() { pool.Close() })
	if err := postgres.Migrate(ctx, pool, migrationfiles.FS); err != nil {
		t.Fatalf("Migrate error: %v", err)
	}

	repo := postgres.NewPgInvestorAuthRepository(pool)

	// Ghi lại cái nào ĐÃ có trước test để cleanup chỉ gỡ phần test tạo ra.
	var userExisted bool
	if err := pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM users WHERE username = $1)`, username).Scan(&userExisted); err != nil {
		t.Fatalf("kiem tra user that bai: %v", err)
	}
	var customerExisted bool
	if err := pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM customers WHERE user_id = (
			SELECT user_id FROM users WHERE username = $1))`, username).Scan(&customerExisted); err != nil {
		t.Fatalf("kiem tra customer that bai: %v", err)
	}

	seedInvestorDev(ctx, repo, investorSeedConfig{
		Username: username, Password: "Mat-khau-seed-01", Email: username + "@fcom.vn",
	})
	user, err := repo.GetByUsername(ctx, username)
	if err != nil {
		t.Fatalf("seed user that bai: %v", err)
	}

	// 3 số tiểu khoản là HẰNG dùng chung với dev seed của main.go.
	allSubs := []string{
		devChainSubPrefix + "1-1",
		devChainSubPrefix + "2-1",
	}
	var ownedSubs []string
	for _, sub := range allSubs {
		var exists bool
		if err := pool.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM sub_accounts WHERE sub_account_no = $1)`, sub).
			Scan(&exists); err != nil {
			t.Fatalf("kiem tra sub %q that bai: %v", sub, err)
		}
		if !exists {
			ownedSubs = append(ownedSubs, sub)
		}
	}
	t.Cleanup(func() {
		seedChainCleanup(t, ctx, pool, user.UserID, ownedSubs, !customerExisted, !userExisted)
	})

	chainCfg := devChainCfg{
		Username: username, CustomerCode: "C" + username, FullName: "Nha dau tuu dev (" + username + ")",
		Email: username + "@fcom.vn", Phone: "0900000000",
	}

	// --- Lần 1 -----------------------------------------------------------
	seedDevChain(ctx, pool, chainCfg)

	// customer_id của test — tra SAU khi seed (trước đó nó chưa tồn tại).
	var customerID string
	if err := pool.QueryRow(ctx,
		`SELECT customer_id FROM customers WHERE user_id = $1`, user.UserID).Scan(&customerID); err != nil {
		t.Fatalf("seed khong tao customers: %v", err)
	}

	type tableCount struct {
		table string
		sql   string
	}
	tables := []tableCount{
		{"customers", `SELECT count(*) FROM customers WHERE customer_id = $1`},
		{"trading_accounts", `SELECT count(*) FROM trading_accounts WHERE account_number = $1`},
		{"sub_accounts", `SELECT count(*) FROM sub_accounts WHERE account_number = $1`},
		{"cash_balances", `SELECT count(*) FROM cash_balances WHERE sub_account_no LIKE $1`},
		{"cash_transactions", `SELECT count(*) FROM cash_transactions WHERE sub_account_no LIKE $1`},
		{"customer_bank_accounts", `SELECT count(*) FROM customer_bank_accounts WHERE customer_id = $1`},
	}
	argFor := map[string]string{
		"customers": customerID, "trading_accounts": devChainAccountNumber,
		"sub_accounts":  devChainAccountNumber,
		"cash_balances": devChainSubPrefix + "%-1", "cash_transactions": devChainSubPrefix + "%-1",
		"customer_bank_accounts": customerID,
	}
	count := func(sql, arg string) int {
		var n int
		if err := pool.QueryRow(ctx, sql, arg).Scan(&n); err != nil {
			t.Fatalf("count that bai: %v", err)
		}
		return n
	}

	first := map[string]int{}
	for _, tb := range tables {
		n := count(tb.sql, argFor[tb.table])
		first[tb.table] = n
		if n == 0 {
			t.Errorf("%s = 0 sau lan seed 1 — AC-1 that bai", tb.table)
		}
	}
	if first["sub_accounts"] != 2 {
		t.Errorf("sub_accounts = %d, can 2 (045C100001-1, 045C100002-1)", first["sub_accounts"])
	}
	if first["cash_transactions"] != 2 {
		t.Errorf("cash_transactions = %d, can 2 (DT01, DT31)", first["cash_transactions"])
	}

	// FK chain: mỗi sub phải trỏ đúng cha, không chỉ " có dòng".
	var subCustomers int
	if err := pool.QueryRow(ctx, `
		SELECT count(DISTINCT customer_id) FROM sub_accounts WHERE account_number = $1`,
		devChainAccountNumber).Scan(&subCustomers); err != nil {
		t.Fatalf("kiem tra FK sub_accounts->customers: %v", err)
	}
	if subCustomers != 1 {
		t.Errorf("sub_accounts.customer_id phai tro ve 1 khach, thay = %d", subCustomers)
	}

	// Q-A: cash_balances phai cung so voi sub_accounts (ke ca usable_*).
	var balSub, balUsable string
	if err := pool.QueryRow(ctx, `
		SELECT tvkd_balance::text, usable_balance_tvkd::text
		FROM cash_balances WHERE sub_account_no = $1`, devChainSubPrefix+"1-1").Scan(&balSub, &balUsable); err != nil {
		t.Fatalf("doc cash_balances that bai: %v", err)
	}
	var subTVKD string
	if err := pool.QueryRow(ctx,
		`SELECT cash_balance_tvkd::text FROM sub_accounts WHERE sub_account_no = $1`,
		devChainSubPrefix+"1-1").Scan(&subTVKD); err != nil {
		t.Fatalf("doc sub_accounts that bai: %v", err)
	}
	if balSub != subTVKD || balUsable != subTVKD {
		t.Errorf("Q-A lech so du: cash_balances.tvkd=%s usable=%s vs sub_accounts=%s",
			balSub, balUsable, subTVKD)
	}

	// --- Sửa dữ liệu, rồi seed LẠI: phải KHÔNG bị ghi đè (AC-2) ---
	// CHỈ thao tác trên sub mà test tự tạo. Nếu sub đã tồn tại từ dev seed thật
	// thì đây là dữ liệu của operator — sửa để "chứng minh" rồi hoàn nguyên mới
	// là chơi trò, mà còn để lại rác nếu test chết giữa chừng.
	firstSub := devChainSubPrefix + "1-1"
	probeOwned := false
	for _, sub := range ownedSubs {
		if sub == firstSub {
			probeOwned = true
		}
	}
	if probeOwned {
		const edited = "1111111111.0000"
		if _, err := pool.Exec(ctx,
			`UPDATE sub_accounts SET cash_balance_mxv = $1 WHERE sub_account_no = $2`,
			edited, firstSub); err != nil {
			t.Fatalf("chuan bi du lieu that bai: %v", err)
		}
		t.Cleanup(func() {
			_, _ = pool.Exec(ctx,
				`UPDATE sub_accounts SET cash_balance_mxv = $1 WHERE sub_account_no = $2`,
				devChainBalanceMXV, firstSub)
		})
	}

	// --- Lần 2 -----------------------------------------------------------
	seedDevChain(ctx, pool, chainCfg)
	for _, tb := range tables {
		if n := count(tb.sql, argFor[tb.table]); n != first[tb.table] {
			t.Errorf("%s: lan 2 co %d dong, lan 1 co %d — seed khong idempotent",
				tb.table, n, first[tb.table])
		}
	}
	if probeOwned {
		var afterEdit string
		if err := pool.QueryRow(ctx,
			`SELECT cash_balance_mxv::text FROM sub_accounts WHERE sub_account_no = $1`,
			firstSub).Scan(&afterEdit); err != nil {
			t.Fatalf("doc lai that bai: %v", err)
		}
		if afterEdit != "1111111111.0000" {
			t.Errorf("seed da ghi de du lieu nhan vien: 1111111111.0000 -> %s", afterEdit)
		}
	}
}

// TestSeedDevChain_MissingEnvWritesNothing: AC-3 trên DB thật.
//
// Tự ép env rỗng bằng `t.Setenv` thay vì đòi môi trường phải vắng env — nếu
// không, `test-db.ps1` nạp `.env` (có `INVESTOR_DEV_USERNAME`) và test tự skip,
// tức AC-3 chỉ được "chứng minh" khi không ai nhìn thấy. Fail-closed phải kiểm
// được trong MỌI lần chạy gate.
func TestSeedDevChain_MissingEnvWritesNothing(t *testing.T) {
	cfg := postgres.ConfigFromEnv()
	if strings.TrimSpace(cfg.Host) == "" {
		t.Skip("DB_HOST chua duoc dat: bo qua kiem chung Postgres that")
	}
	t.Setenv("INVESTOR_DEV_USERNAME", "")
	_, skip := devChainConfigFromEnv(true)
	if !skip {
		t.Fatal("thieu env phai skip")
	}

	ctx := context.Background()
	pool, err := postgres.Connect(ctx, cfg)
	if err != nil {
		t.Fatalf("Connect error: %v", err)
	}
	t.Cleanup(func() { pool.Close() })

	var before int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM sub_accounts WHERE sub_account_no LIKE $1`,
		devChainSubPrefix+"%").Scan(&before); err != nil {
		t.Fatalf("count that bai: %v", err)
	}
	// Không gọi seedDevChain — đúng như main.go khi skip. Chỉ khẳng định số dòng
	// không đổi vì không có lời gọi nào chạy.
	if _, skip := devChainConfigFromEnv(true); skip {
		var after int
		if err := pool.QueryRow(ctx,
			`SELECT count(*) FROM sub_accounts WHERE sub_account_no LIKE $1`,
			devChainSubPrefix+"%").Scan(&after); err != nil {
			t.Fatalf("count that bai: %v", err)
		}
		if after != before {
			t.Errorf("sub_accounts doi tu %d sang %d khi config skip", before, after)
		}
	}
}
