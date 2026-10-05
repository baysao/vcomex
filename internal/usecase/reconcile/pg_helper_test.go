package reconcile

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"fcom-trading-platform/internal/infrastructure/postgres"
	migrationfiles "fcom-trading-platform/migrations"
)

// recon0924Sub là tiểu khoản seed cho test đối chiếu trên PG thật.
const recon0924Sub = "R24001-1"

// requireReconcilePostgres nối Postgres thật (AC-3): bỏ qua khi DB_HOST chưa
// đặt, nhưng FAIL khi DB đã cấu hình mà không kết nối được — đúng ngữ nghĩa
// của postgres.requirePostgres (permission_repo_pg_test.go). Seed chuỗi FK
// customers → trading_accounts → sub_accounts → cash_balances với số dư
// mxv_balance để test đọc làm FCom snapshot.
func requireReconcilePostgres(t *testing.T) *pgxpool.Pool {
	t.Helper()
	cfg := postgres.ConfigFromEnv()
	if strings.TrimSpace(cfg.Host) == "" {
		t.Skip("DB_HOST chưa được đặt: bỏ qua kiểm chứng đối chiếu EOD trên Postgres thật")
	}
	ctx := context.Background()
	pool, err := postgres.Connect(ctx, cfg)
	if err != nil {
		t.Fatalf("Không kết nối được Postgres đã cấu hình: %v", err)
	}
	t.Cleanup(func() { pool.Close() })

	if err := postgres.Migrate(ctx, pool, migrationfiles.FS); err != nil {
		t.Fatalf("Migrate error: %v", err)
	}

	custID := "RECON24C"
	tradingAcc := "RECON24T"
	idNum := "RECON24ID" + fmt.Sprintf("%d", time.Now().UnixNano()%1000000)
	for _, stmt := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO customers
			(customer_id, full_name, customer_type, id_type, id_number, email, phone_number)
			VALUES ($1,'Recon Test','INDIVIDUAL','CCCD',$2,$3,'0900000002')
			ON CONFLICT (customer_id) DO NOTHING`,
			[]any{custID, idNum, "recon24@fcom.local"}},
		{`INSERT INTO trading_accounts (account_number, customer_id)
			VALUES ($1,$2) ON CONFLICT (account_number) DO NOTHING`,
			[]any{tradingAcc, custID}},
		{`INSERT INTO sub_accounts (sub_account_no, account_number, sub_account_type)
			VALUES ($1,$2,'STANDARD') ON CONFLICT (sub_account_no) DO NOTHING`,
			[]any{recon0924Sub, tradingAcc}},
		// Số dư PG: 200M mxv — đúng như fixture TC_RISK_004 gốc.
		{`INSERT INTO cash_balances (sub_account_no, mxv_balance)
			VALUES ($1,'200000000.0000') ON CONFLICT (sub_account_no) DO NOTHING`,
			[]any{recon0924Sub}},
	} {
		if _, err := pool.Exec(ctx, stmt.sql, stmt.args...); err != nil {
			t.Fatalf("seed recon chain error: %v", err)
		}
	}
	t.Cleanup(func() {
		for _, sql := range []string{
			`DELETE FROM cash_balances WHERE sub_account_no = $1`,
			`DELETE FROM sub_accounts WHERE sub_account_no = $1`,
			`DELETE FROM trading_accounts WHERE account_number = $1`,
			`DELETE FROM customers WHERE customer_id = $1`,
		} {
			_, _ = pool.Exec(context.Background(), sql, recon0924Sub)
		}
		_, _ = pool.Exec(context.Background(), `DELETE FROM trading_accounts WHERE account_number = $1`, tradingAcc)
		_, _ = pool.Exec(context.Background(), `DELETE FROM customers WHERE customer_id = $1`, custID)
	})
	return pool
}
