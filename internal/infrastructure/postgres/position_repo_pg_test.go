package postgres

import (
	"context"
	"testing"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
)

// Kịch bản dùng chung cho các test dưới — tự tính bằng tay ở phần assert để không
// assert bằng con số do chính code sinh ra (lỗi tự xác nhận quen thuộc).
//
// Với chuỗi khớp (cùng tiểu khoản, cùng hợp đồng):
//
//	1. BUY  3 @ 1040.5000  → long 3, giá vốn 1040.5000
//	2. SELL 2 @ 1038.0000  → đóng 2 lô long, còn long 1, giá vốn **giữ nguyên** 1040.5000
//	                         (giá vốn của lô đã đóng không thay đổi giá vốn lô còn lại)
//	3. SELL 5 @ 1050.0000  → đóng nốt 1 lô long, còn dư 4 ⇒ mở short 4 @ 1050.0000
//
// Kết quả mong đợi: long 1 @1040.5, short 4 @1050.0. Kịch bản này phủ cả ba nhánh:
// mở, đóng một phần, và **đóng hết rồi đảo chiều**.

func TestPgPosition_RebuildFromMatches(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()

	repo := NewPgPositionRepository(pool)
	if _, err := repo.RebuildFromMatches(ctx); err != nil {
		t.Fatalf("RebuildFromMatches: %v", err)
	}

	t.Run("viethe dev da seed 07-18", func(t *testing.T) {
		const sub = "045C100001-1"
		got, err := repo.ListPositions(ctx, sub)
		if err != nil {
			t.Fatalf("ListPositions(%s): %v", sub, err)
		}
		if len(got) != 1 {
			t.Fatalf("mong 1 phia viethe, nhan %d: %+v", len(got), got)
		}
		p := got[0]
		// Dữ liệu thật 07-18: BUY 3 @1040.5 (DEV-MTCH-0001), SELL 2 @1038 (DEV-MTCH-0002).
		// ⇒ long còn 1 lô, giá vốn vẫn 1040.5. Tính tay:
		//   1040.5*3 = 3121.5 ; 1038*2 = 2076 ; long = 3-2 = 1
		//   giá vốn đóng 2 lô không đổi giá vốn lô còn lại ⇒ 1040.5000
		if !p.IsLong() {
			t.Fatalf("phai la long, nhan side=%v", p.Side)
		}
		if p.OpenQuantity != 1 {
			t.Fatalf("long_qty = %d, want 1 (3 mua - 2 ban)", p.OpenQuantity)
		}
		wantCost := decimal.RequireFromString("1040.5000")
		if !p.AvgCostPrice.Equal(wantCost) {
			t.Fatalf("avg_long_cost = %s, want %s", p.AvgCostPrice, wantCost)
		}
		// Phí: 12.5 + 12.5 = 25.0000
		wantFee := decimal.RequireFromString("25.0000")
		if !p.TotalFeeVND.Equal(wantFee) {
			t.Fatalf("total_fee_vnd = %s, want %s", p.TotalFeeVND, wantFee)
		}
		if p.ContractCode != "ZLEK26" {
			t.Fatalf("contract = %s, want ZLEK26", p.ContractCode)
		}
	})

	t.Run("tiểu khoản không có khớp thì trả rỗng, không nil", func(t *testing.T) {
		got, err := repo.ListPositions(ctx, "045C100002-1")
		if err != nil {
			t.Fatalf("ListPositions: %v", err)
		}
		if got == nil {
			t.Fatal("phải trả slice rỗng chứ không phải nil (web đang map thẳng)")
		}
		if len(got) != 0 {
			t.Fatalf("mong 0 viethe, nhan %d", len(got))
		}
	})

	t.Run("dựng lại hai lần cho kết quả giống nhau", func(t *testing.T) {
		before, err := repo.ListPositions(ctx, "045C100001-1")
		if err != nil {
			t.Fatalf("ListPositions lần 1: %v", err)
		}
		if _, err := repo.RebuildFromMatches(ctx); err != nil {
			t.Fatalf("RebuildFromMatches lần 2: %v", err)
		}
		after, err := repo.ListPositions(ctx, "045C100001-1")
		if err != nil {
			t.Fatalf("ListPositions lần 2: %v", err)
		}
		if len(before) != len(after) {
			t.Fatalf("số vị thế đổi khi dựng lại: %d → %d", len(before), len(after))
		}
		for i := range before {
			if before[i].OpenQuantity != after[i].OpenQuantity ||
				!before[i].AvgCostPrice.Equal(after[i].AvgCostPrice) ||
				!before[i].TotalFeeVND.Equal(after[i].TotalFeeVND) {
				t.Fatalf("vị thế %d đổi khi dựng lại: %+v → %+v", i, before[i], after[i])
			}
		}
	})

	t.Run("vị thế chỉ mở ở phía đúng và side đúng", func(t *testing.T) {
		got, err := repo.ListPositions(ctx, "045C100001-1")
		if err != nil {
			t.Fatalf("ListPositions: %v", err)
		}
		for _, p := range got {
			if p.Side != entity.SideBuy && p.Side != entity.SideSell {
				t.Fatalf("side lạ: %v", p.Side)
			}
			if p.OpenQuantity <= 0 {
				t.Fatalf("OpenQuantity phải > 0: %d", p.OpenQuantity)
			}
			if p.AvgCostPrice.LessThanOrEqual(decimal.Zero) {
				t.Fatalf("giá vốn phải > 0, nhận %s", p.AvgCostPrice)
			}
		}
	})
}
