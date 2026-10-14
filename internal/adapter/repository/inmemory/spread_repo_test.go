package inmemory

import (
	"context"
	"testing"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
)

func mkSpreadPair(id, a, b string) *entity.SpreadPair {
	return &entity.SpreadPair{
		PairID: id, LegAContract: a, LegBContract: b,
		CorrelationRatio: decimal.RequireFromString("0.250000"),
		OffsetMethod:     entity.SpreadOffsetSumDiscount,
		Status:           entity.SpreadPairDraft,
		MakerID:          "MAKER-1", CheckerID: "CHECKER-1",
	}
}

func TestSpread_SaveAndRead(t *testing.T) {
	ctx := context.Background()
	r := NewInMemorySpreadPairRepository()
	if err := r.Save(ctx, mkSpreadPair("P1", "ZLEK25", "ZLEK26")); err != nil {
		t.Fatalf("save: %v", err)
	}
	got, err := r.GetByID(ctx, "P1")
	if err != nil || got.LegAContract != "ZLEK25" {
		t.Fatalf("read back: %+v %v", got, err)
	}
	byLegs, err := r.GetByLegs(ctx, "ZLEK25", "ZLEK26")
	if err != nil || byLegs.PairID != "P1" {
		t.Fatalf("read by legs: %+v %v", byLegs, err)
	}
}

func TestSpread_RejectsBadInput(t *testing.T) {
	ctx := context.Background()
	r := NewInMemorySpreadPairRepository()
	bad := mkSpreadPair("P2", "ZLEK25", "ZLEK25")
	if err := r.Save(ctx, bad); err == nil {
		t.Fatalf("legs trung phai tu choi")
	}
	badRho := mkSpreadPair("P3", "ZLEK25", "ZLEK26")
	badRho.CorrelationRatio = decimal.RequireFromString("1.500000")
	if err := r.Save(ctx, badRho); err == nil {
		t.Fatalf("rho 1.5 phai tu choi")
	}
	ok := mkSpreadPair("P4", "ZLEK25", "ZLEK26")
	if err := r.Save(ctx, ok); err != nil {
		t.Fatalf("save P4: %v", err)
	}
	dup := mkSpreadPair("P5", "ZLEK25", "ZLEK26")
	if err := r.Save(ctx, dup); err == nil {
		t.Fatalf("cap trung phai tu choi")
	}
}

func TestSpread_UpdateWithVersion(t *testing.T) {
	ctx := context.Background()
	r := NewInMemorySpreadPairRepository()
	if err := r.Save(ctx, mkSpreadPair("P6", "A1", "B1")); err != nil {
		t.Fatalf("save: %v", err)
	}
	cur, _ := r.GetByID(ctx, "P6")
	stale := *cur
	stale.Status = entity.SpreadPairActive
	if err := r.UpdateWithVersion(ctx, &stale, cur.VersionID+99); err == nil {
		t.Fatalf("sai version phai conflict")
	}
	after, _ := r.GetByID(ctx, "P6")
	if after.Status != entity.SpreadPairDraft {
		t.Fatalf("ban ghi da bi ghi de khi conflict: %s", after.Status)
	}
	if err := r.UpdateWithVersion(ctx, &stale, cur.VersionID); err != nil {
		t.Fatalf("dung version: %v", err)
	}
	after2, _ := r.GetByID(ctx, "P6")
	if after2.VersionID != cur.VersionID+1 || after2.Status != entity.SpreadPairActive {
		t.Fatalf("update that bai: %+v", after2)
	}
}

func TestSpread_ListActiveOnly(t *testing.T) {
	ctx := context.Background()
	r := NewInMemorySpreadPairRepository()
	draft := mkSpreadPair("P7", "A7", "B7")
	if err := r.Save(ctx, draft); err != nil {
		t.Fatalf("save: %v", err)
	}
	active := mkSpreadPair("P8", "A8", "B8")
	active.Status = entity.SpreadPairActive
	if err := r.Save(ctx, active); err != nil {
		t.Fatalf("save: %v", err)
	}
	rows, err := r.ListActive(ctx)
	if err != nil || len(rows) != 1 || rows[0].PairID != "P8" {
		t.Fatalf("ListActive: %+v %v", rows, err)
	}
}

func TestSpread_ApprovalRoundTrip(t *testing.T) {
	ctx := context.Background()
	r := NewInMemorySpreadPairApprovalRepository()
	if err := r.Save(ctx, &entity.SpreadPairApproval{PairID: "P1", Action: "CREATE", MakerID: "M", CheckerID: "C"}); err != nil {
		t.Fatalf("save approval: %v", err)
	}
	rows, err := r.ListByPair(ctx, "P1")
	if err != nil || len(rows) != 1 || rows[0].ApprovalID <= 0 {
		t.Fatalf("ListByPair: %+v %v", rows, err)
	}
}
