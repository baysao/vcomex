package reconcile

import (
	"context"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

// TestReconcileEOD_TC_RISK_004_OnPGData chay bo doi chieu voi snapshot dung
// tu PG that (cash_balances + order_matches tren PG) thay vi fixture RAM
// (AC-3). Thuat toan doi chieu KHONG doi — chi doi nguon du lieu dau vao.
func TestReconcileEOD_TC_RISK_004_OnPGData(t *testing.T) {
	pool := requireReconcilePostgres(t)
	ctx := context.Background()
	sub := "R24001-1"

	// Doc so du that tu PG (cash_balances.mxv_balance) lam FCom snapshot.
	var mxvBal decimal.Decimal
	if err := pool.QueryRow(ctx,
		`SELECT mxv_balance FROM cash_balances WHERE sub_account_no = $1`, sub,
	).Scan(&mxvBal); err != nil {
		t.Fatalf("read pg cash_balances: %v", err)
	}

	// Doc khop that tu PG (order_matches) lam FCom order snapshot.
	rows, err := pool.Query(ctx,
		`SELECT contract_code, sum(quantity), max(price) FROM order_matches WHERE sub_account_no = $1 GROUP BY contract_code`, sub)
	if err != nil {
		t.Fatalf("read pg order_matches: %v", err)
	}
	defer rows.Close()
	var fcomOrders []OrderRecord
	for rows.Next() {
		var rec OrderRecord
		rec.SubAccountNo = sub
		if err := rows.Scan(&rec.ContractCode, &rec.FilledQty, &rec.FilledPrice); err != nil {
			t.Fatalf("scan pg match: %v", err)
		}
		fcomOrders = append(fcomOrders, rec)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows pg match: %v", err)
	}

	reconciler := NewEODReconciler()
	fcom := FComEODSnapshot{
		TradeDate: "2026-10-04",
		Cash: []CashRecord{
			{SubAccountNo: sub, CashMXV: mxvBal,
				InitialMarginRequired: decimal.NewFromInt(50_000_000),
				UsableMargin:          decimal.NewFromInt(150_000_000),
				AFPercent:             decimal.NewFromFloat(400)},
		},
		Orders: fcomOrders,
	}
	// MXV khop 100% voi PG ⇒ BALANCED.
	mxv := MXVEODSnapshot{TradeDate: "2026-10-04", Cash: fcom.Cash, Orders: fcomOrders}
	report, err := reconciler.ReconcileEOD(ctx, fcom, mxv)
	require.NoError(t, err)
	require.Equal(t, "RECONCILED_BALANCED", string(report.OverallStatus))

	// Ca am: MXV lech 50M so voi PG ⇒ UNBALANCED + canh bao do (giong
	// TC_RISK_004 goc nhung nguon FCom la du lieu PG that).
	mxvBad := MXVEODSnapshot{
		TradeDate: "2026-10-04",
		Cash: []CashRecord{
			{SubAccountNo: sub, CashMXV: mxvBal.Sub(decimal.NewFromInt(50_000_000)),
				InitialMarginRequired: decimal.NewFromInt(50_000_000)},
		},
		Orders: fcomOrders,
	}
	reportBad, err := reconciler.ReconcileEOD(ctx, fcom, mxvBad)
	require.NoError(t, err)
	require.Equal(t, "UNBALANCED", string(reportBad.OverallStatus))
	require.NotEmpty(t, reportBad.Alerts)
}
