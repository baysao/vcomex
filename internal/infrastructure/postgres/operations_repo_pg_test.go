package postgres

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
)

// ops0924Prefix danh dau row thuoc test nay.
const ops0924Prefix = "OPS24"

func decOps(s string) decimal.Decimal { return decimal.RequireFromString(s) }

// TestPgOperationsRepository_RoundTrip ghi doc 10 method tren PG that.
func TestPgOperationsRepository_RoundTrip(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	tag := fmt.Sprintf("%d", time.Now().UnixNano()%1000000)
	t.Cleanup(func() {
		for _, stmt := range []string{
			`DELETE FROM reconciliation_results WHERE sub_account_no LIKE '` + ops0924Prefix + `%'`,
			`DELETE FROM mxv_requests WHERE sub_account_no LIKE '` + ops0924Prefix + `%'`,
			`DELETE FROM after_hours_orders WHERE sub_account_no LIKE '` + ops0924Prefix + `%'`,
			`DELETE FROM eod_batch_log WHERE step_name LIKE '` + ops0924Prefix + `%'`,
		} {
			_, _ = pool.Exec(ctx, stmt)
		}
	})

	ram := inmemory.NewInMemoryOperationsRepository()
	pg := NewPgOperationsRepository(pool)

	// SystemStatus: hang MAIN seed tu 000007, dong mo qua entity guard.
	s, err := pg.GetSystemStatus(ctx)
	if err != nil {
		t.Fatalf("pg system status: %v", err)
	}
	if s.ID != "MAIN" {
		t.Fatalf("system id = %q, want MAIN", s.ID)
	}
	rs, err := ram.GetSystemStatus(ctx)
	if err != nil {
		t.Fatalf("ram system status: %v", err)
	}
	if s.Status != rs.Status {
		t.Fatalf("pg status %q != ram status %q on fresh DB", s.Status, rs.Status)
	}

	// AfterHours: ghi + loc theo status.
	sub := ops0924Prefix + tag
	ah := &entity.AfterHoursOrder{
		OriginalOrderID: ops0924Prefix + "O" + tag, SubAccountNo: sub,
		ContractCode: "VN30F2601", Side: entity.SideBuy, Quantity: 3,
		Price: decOps("1500.0000"), OrderType: entity.OrderTypeLO, Status: "QUEUED",
	}
	if err := pg.CreateAfterHoursOrder(ctx, ah); err != nil {
		t.Fatalf("pg after hours: %v", err)
	}
	if ah.ID == 0 {
		t.Fatalf("after hours ID must write back")
	}
	list, err := pg.ListAfterHoursOrders(ctx, "QUEUED")
	if err != nil || len(list) == 0 {
		t.Fatalf("pg list after hours: %v n=%d", err, len(list))
	}

	// EOD batch: mo → dong → list theo ngay.
	bd := time.Now().Truncate(24 * time.Hour)
	batch := &entity.EODBatchLog{
		BatchDate: bd, StepName: ops0924Prefix + tag, Status: "STARTED",
	}
	if err := pg.CreateEODBatchLog(ctx, batch); err != nil {
		t.Fatalf("pg eod create: %v", err)
	}
	if batch.ID == 0 {
		t.Fatalf("batch ID must write back")
	}
	now := time.Now()
	batch.Status = "COMPLETED"
	batch.CompletedAt = &now
	batch.RecordsProcessed = 42
	if err := pg.UpdateEODBatchLog(ctx, batch); err != nil {
		t.Fatalf("pg eod update: %v", err)
	}
	batches, err := pg.ListEODBatchLogs(ctx, bd.Format("2006-01-02"))
	if err != nil || len(batches) == 0 {
		t.Fatalf("pg list eod: %v n=%d", err, len(batches))
	}

	// MXV query log + request: ghi doc duoc.
	ql := &entity.MXVQueryLog{
		QueryType: "CATALOG_10_CASH_BALANCES", RequestedBy: "admin1",
		Status: "COMPLETED", ResponseTimeMs: 120, RecordsReceived: 7,
	}
	if err := pg.CreateMXVQueryLog(ctx, ql); err != nil {
		t.Fatalf("pg query log: %v", err)
	}
	if ql.ID == 0 {
		t.Fatalf("query log ID must write back")
	}
	mr := &entity.MXVRequest{
		RequestCode: ops0924Prefix + "R" + tag, SubAccountNo: sub,
		AccountNumber: "045C100001", QuantityAmount: decOps("100.0000"),
		Description: "test", Status: "PENDING", CreatedBy: "admin1",
	}
	if err := pg.CreateMXVRequest(ctx, mr); err != nil {
		t.Fatalf("pg mxv request: %v", err)
	}
	mrs, err := pg.ListMXVRequests(ctx, sub)
	if err != nil || len(mrs) == 0 {
		t.Fatalf("pg list mxv: %v n=%d", err, len(mrs))
	}

	// Reconciliation: luu + loc theo loai.
	rr := &entity.ReconciliationResult{
		BatchDate: bd, ReconciliationType: entity.ReconTypeCash,
		SubAccountNo: sub,
		FcomValue:    decOps("100.0000"), MxvValue: decOps("100.0000"),
		Difference: decOps("0.0000"), Status: entity.ReconStatusBalanced,
	}
	if err := pg.SaveReconciliationResult(ctx, rr); err != nil {
		t.Fatalf("pg recon save: %v", err)
	}
	if rr.ID == 0 {
		t.Fatalf("recon ID must write back")
	}
	rrs, err := pg.ListReconciliationResults(ctx, entity.ReconTypeCash, sub)
	if err != nil || len(rrs) == 0 {
		t.Fatalf("pg list recon: %v n=%d", err, len(rrs))
	}
	if !rrs[0].Difference.Equal(decOps("0.0000")) {
		t.Fatalf("difference mismatch: %s", rrs[0].Difference.String())
	}
}
