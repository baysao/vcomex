package spread_test

import (
	"testing"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/usecase/spread"
)

func TestSpread_PlacePair_OK(t *testing.T) {
	ctx, mgr, pairRepo, _ := rig(t)
	seedActivePair(t, ctx, pairRepo)
	out, err := mgr.PlaceSpread(ctx, spread.PlaceSpreadInput{
		PairID: "P1", SubAccountNo: "045C000123-1", Paper: true,
		LegA: spread.SpreadLegInput{ContractCode: "ZLEK26", Side: entity.SideBuy, Price: decimal.NewFromInt(1400), Quantity: 2},
		LegB: spread.SpreadLegInput{ContractCode: "ZLEM26", Side: entity.SideSell, Price: decimal.NewFromInt(1410), Quantity: 2},
	})
	if err != nil {
		t.Fatalf("place: %v", err)
	}
	if out.Group.Status != spread.SpreadGroupDone || out.Group.LegA == nil || out.Group.LegB == nil {
		t.Fatalf("group state: %+v", out.Group)
	}
	if out.Group.LegA.Status != entity.OrderStatusSent || out.Group.LegB.Status != entity.OrderStatusSent {
		t.Fatalf("legs phai SENT paper: %s / %s", out.Group.LegA.Status, out.Group.LegB.Status)
	}
}

func TestSpread_RejectsInvalid(t *testing.T) {
	ctx, mgr, pairRepo, _ := rig(t)
	seedActivePair(t, ctx, pairRepo)
	if _, err := mgr.PlaceSpread(ctx, spread.PlaceSpreadInput{PairID: "P1", SubAccountNo: "045C000123-1", Paper: true,
		LegA: spread.SpreadLegInput{ContractCode: "ZLEK26", Side: entity.SideBuy, Price: decimal.NewFromInt(1400), Quantity: 2},
		LegB: spread.SpreadLegInput{ContractCode: "ZLEM26", Side: entity.SideBuy, Price: decimal.NewFromInt(1410), Quantity: 2}}); err == nil {
		t.Fatalf("cung side phai tu choi")
	}
	if _, err := mgr.PlaceSpread(ctx, spread.PlaceSpreadInput{PairID: "P1", SubAccountNo: "045C000123-1", Paper: true,
		LegA: spread.SpreadLegInput{ContractCode: "ZLEK26", Side: entity.SideBuy, Price: decimal.NewFromInt(1400), Quantity: 2},
		LegB: spread.SpreadLegInput{ContractCode: "ZLEK26", Side: entity.SideSell, Price: decimal.NewFromInt(1410), Quantity: 2}}); err == nil {
		t.Fatalf("cung contract phai tu choi")
	}
}

func TestSpread_RejectsNonActivePair(t *testing.T) {
	ctx, mgr, pairRepo, _ := rig(t)
	_ = pairRepo.Save(ctx, &entity.SpreadPair{PairID: "P2", LegAContract: "ZLEK26", LegBContract: "ZLEM26",
		CorrelationRatio: decimal.RequireFromString("0.250000"), OffsetMethod: entity.SpreadOffsetMaxLeg,
		Status: entity.SpreadPairPendingApproval, MakerID: "M", CheckerID: "C"})
	if _, err := mgr.PlaceSpread(ctx, spread.PlaceSpreadInput{PairID: "P2", SubAccountNo: "045C000123-1", Paper: true,
		LegA: spread.SpreadLegInput{ContractCode: "ZLEK26", Side: entity.SideBuy, Price: decimal.NewFromInt(1400), Quantity: 2},
		LegB: spread.SpreadLegInput{ContractCode: "ZLEM26", Side: entity.SideSell, Price: decimal.NewFromInt(1410), Quantity: 2}}); err == nil {
		t.Fatalf("pair khong ACTIVE phai tu choi truoc khi gui chan nao")
	}
}

func TestSpread_RollbackWhenLegBFails(t *testing.T) {
	ctx, mgr, pairRepo, _ := rig(t)
	seedActivePair(t, ctx, pairRepo)
	// Chan B contract khong ton tai -> that bai -> rollback chan A.
	_, err := mgr.PlaceSpread(ctx, spread.PlaceSpreadInput{PairID: "P1", SubAccountNo: "045C000123-1", Paper: true,
		LegA: spread.SpreadLegInput{ContractCode: "ZLEK26", Side: entity.SideBuy, Price: decimal.NewFromInt(1400), Quantity: 2},
		LegB: spread.SpreadLegInput{ContractCode: "NOPE-XX", Side: entity.SideSell, Price: decimal.NewFromInt(1410), Quantity: 2}})
	if err == nil {
		t.Fatalf("phai tra loi khi chan B that bai")
	}
	g, ok := mgr.Group(ctx, "SG-P1-1")
	if !ok {
		t.Fatalf("group phai ton tai de doi soat")
	}
	if g.Status != spread.SpreadGroupAborted {
		t.Fatalf("status phai ABORTED, got %s", g.Status)
	}
	if g.LegA != nil && g.LegA.Status != entity.OrderStatusCanceled {
		t.Fatalf("chan A phai CANCELED sau rollback, got %s", g.LegA.Status)
	}
}
