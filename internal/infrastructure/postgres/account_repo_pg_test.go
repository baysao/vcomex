package postgres

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
)

// sub57Prefix đánh dấu row thuộc test 09-57. Cleanup scope theo thứ tự FK
// ngược: sub_accounts → trading_accounts → customers.
const sub57Prefix = "SUB57"

func seedSub57(t *testing.T, pool *pgxpool.Pool, tag string) (custID, tradingAcc, subNo string) {
	t.Helper()
	ctx := context.Background()
	idNum := "SUB57ID" + tag + fmt.Sprintf("%d", time.Now().UnixNano()%1000000)
	custID = sub57Prefix + "C" + tag
	tradingAcc = sub57Prefix + "T" + tag
	subNo = tradingAcc + "-1"
	if _, err := pool.Exec(ctx, `INSERT INTO customers
		(customer_id, full_name, customer_type, id_type, id_number, email, phone_number)
		VALUES ($1,'Sub57 Test','INDIVIDUAL','CCCD',$2,$3,'0900000002')
		ON CONFLICT (customer_id) DO NOTHING`,
		custID, idNum, "sub57"+tag+fmt.Sprintf("%d", time.Now().UnixNano()%1000000)+"@fcom.local"); err != nil {
		t.Fatalf("seed customer error: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO trading_accounts (account_number, customer_id)
		VALUES ($1,$2) ON CONFLICT (account_number) DO NOTHING`, tradingAcc, custID); err != nil {
		t.Fatalf("seed trading account error: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO sub_accounts (sub_account_no, account_number, sub_account_type, customer_id)
		VALUES ($1,$2,'STANDARD',$3) ON CONFLICT (sub_account_no) DO NOTHING`, subNo, tradingAcc, custID); err != nil {
		t.Fatalf("seed sub account error: %v", err)
	}
	return custID, tradingAcc, subNo
}

func cleanSub57Scope(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	for _, stmt := range []string{
		`DELETE FROM sub_accounts WHERE sub_account_no LIKE '` + sub57Prefix + `%'`,
		`DELETE FROM trading_accounts WHERE account_number LIKE '` + sub57Prefix + `%'`,
		`DELETE FROM customers WHERE customer_id LIKE '` + sub57Prefix + `%'`,
	} {
		if _, err := pool.Exec(ctx, stmt); err != nil {
			t.Fatalf("cleanup %q error: %v", stmt, err)
		}
	}
}

// TestPgSubAccountRepo_NullNewColumnsRoundTrip (AC-6): row cũ trước migration
// 09_39 (11 cột mới NULL) phải đọc được — scan vào field pointer trả nil, không
// panic. Sau đó CreateSubAccount ghi đủ 11 cột, Find/List đọc lại khớp tuyệt
// đối. NULL → pointer nil là đường quan trọng nhất: decimal.Decimal không
// zero-value được, scan NULL vào non-pointer sẽ panic.
func TestPgSubAccountRepo_NullNewColumnsRoundTrip(t *testing.T) {
	pool := requirePostgres(t)
	cleanSub57Scope(t, pool)
	custID, _, subNo := seedSub57(t, pool, "A")
	t.Cleanup(func() { cleanSub57Scope(t, pool) })

	ctx := context.Background()
	repo := NewPgSubAccountRepository(pool)

	// Row vừa seed chỉ có 3 cột bắt buộc → 11 cột mới toàn NULL.
	got, err := repo.FindBySubAccountNo(ctx, subNo)
	if err != nil {
		t.Fatalf("FindBySubAccountNo null-row: %v", err)
	}
	if got.MXVAccountTypeID != nil || got.SubAccountName != nil ||
		got.MarginGroup != nil || got.LimitGroup != nil || got.ClosedAt != nil {
		t.Fatalf("null-row string/time pointers must be nil: %+v", got)
	}
	if got.MXVSafeRatio != nil || got.MXVLiquidationRatio != nil || got.MXVWarningRatio != nil ||
		got.SafeRatio != nil || got.WarningRatio != nil || got.LiquidationRatio != nil {
		t.Fatalf("null-row decimal pointers must be nil: %+v", got)
	}
	if got.Status != "ACTIVE" || got.VersionID != 1 {
		t.Fatalf("null-row status/version: %s/%d", got.Status, got.VersionID)
	}

	list, err := repo.ListByCustomerID(ctx, custID)
	if err != nil {
		t.Fatalf("ListByCustomerID null-row: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("ListByCustomerID null-row: got %d rows, want 1", len(list))
	}

	// Ghi đủ 11 cột qua CreateSubAccount (upsert) rồi đọc lại khớp tuyệt đối.
	name := "TK sub57"
	group, limit := "MG57", "LG57"
	mxvID := "MXV57"
	created := &entity.SubAccount{
		SubAccountNo:        subNo,
		AccountNumber:       list[0].AccountNumber,
		SubAccountType:      entity.SubAccountStandard,
		Status:              "ACTIVE",
		VersionID:           1,
		MXVAccountTypeID:    &mxvID,
		SubAccountName:      &name,
		MarginGroup:         &group,
		LimitGroup:          &limit,
		MXVSafeRatio:        decPtr("0.4000"),
		MXVLiquidationRatio: decPtr("0.3000"),
		MXVWarningRatio:     decPtr("0.3500"),
		SafeRatio:           decPtr("0.2500"),
		WarningRatio:        decPtr("0.2000"),
		LiquidationRatio:    decPtr("0.1500"),
	}
	if err := repo.CreateSubAccount(ctx, created); err != nil {
		t.Fatalf("CreateSubAccount with values: %v", err)
	}
	round, err := repo.FindBySubAccountNo(ctx, subNo)
	if err != nil {
		t.Fatalf("FindBySubAccountNo after create: %v", err)
	}
	if round.SubAccountName == nil || *round.SubAccountName != name {
		t.Fatalf("sub_account_name: got %v, want %q", round.SubAccountName, name)
	}
	if round.MXVAccountTypeID == nil || *round.MXVAccountTypeID != mxvID {
		t.Fatalf("mxv_account_type_id: got %v, want %q", round.MXVAccountTypeID, mxvID)
	}
	if round.SafeRatio == nil || !round.SafeRatio.Equal(decimal.RequireFromString("0.2500")) {
		t.Fatalf("safe_ratio: got %v", round.SafeRatio)
	}
	if round.MXVWarningRatio == nil || !round.MXVWarningRatio.Equal(decimal.RequireFromString("0.3500")) {
		t.Fatalf("mxv_warning_ratio: got %v", round.MXVWarningRatio)
	}
	if round.ClosedAt != nil {
		t.Fatalf("closed_at must stay nil (chỉ DeleteSubAccount mới set): %v", round.ClosedAt)
	}
}

func decPtr(s string) *decimal.Decimal {
	d := decimal.RequireFromString(s)
	return &d
}
