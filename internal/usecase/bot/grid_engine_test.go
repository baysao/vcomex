package bot_test

import (
	"context"
	"testing"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/usecase/bot"
	"fcom-trading-platform/internal/usecase/order"
)

func d2(s string) decimal.Decimal { return decimal.RequireFromString(s) }

func testGridCfg() bot.GridConfig {
	return bot.GridConfig{Symbol: "ZLEK26", Lower: d2("55"), Upper: d2("65"), N: 10,
		Capital: d2("1000"), FeeBps: d2("10"), SlippageBps: d2("2.5"), TargetBps: d2("10"), MinNotional: d2("5")}
}

func newGridRig(t *testing.T) (*inmemory.InMemoryOrderRepository, *order.PlaceOrderUseCase, *fakeGateway) {
	t.Helper()
	ctx := context.Background()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	contractRepo := inmemory.NewInMemoryContractRepository()
	orderRepo := inmemory.NewInMemoryOrderRepository()
	seedSubAndContract(t, ctx, subRepo, contractRepo)
	gw := &fakeGateway{}
	uc := order.NewPlaceOrderUseCase(subRepo, contractRepo, orderRepo,
		&MockRiskValidatorAlias{}, gw, fakePublisher{})
	return orderRepo, uc, gw
}

// TestGridEngine_LadderShape khóa hình ladder: entry 60 ⇒ 5 BUY dưới + 5 SELL
// trên, qty floor(100/giá), idempotency key GRID-Lxx.
func TestGridEngine_LadderShape(t *testing.T) {
	levels, err := bot.BuildLevels("GRID-1", testGridCfg(), d2("60"))
	if err != nil {
		t.Fatalf("BuildLevels: %v", err)
	}
	if len(levels) != 10 {
		t.Fatalf("phải 10 levels (bỏ mức ngang giá), nhận %d", len(levels))
	}
	buys, sells := 0, 0
	for _, lv := range levels {
		if lv.Side == bot.GridSideBuy {
			buys++
			if lv.Price.GreaterThanOrEqual(d2("60")) {
				t.Fatalf("BUY phải dưới entry, nhận %s", lv.Price)
			}
		} else {
			sells++
			if lv.Price.LessThanOrEqual(d2("60")) {
				t.Fatalf("SELL phải trên entry, nhận %s", lv.Price)
			}
		}
		if lv.Qty != 1 {
			t.Fatalf("qty floor(100/giá) phải 1, nhận %d ở %s", lv.Qty, lv.Price)
		}
	}
	if buys != 5 || sells != 5 {
		t.Fatalf("phải 5 BUY + 5 SELL, nhận %d/%d", buys, sells)
	}
	if levels[0].ClientOrderID != "GRID-1-L00" {
		t.Fatalf("key level phải GRID-1-Lxx, nhận %q", levels[0].ClientOrderID)
	}
}

// TestGridEngine_FillPairsOpposite chứng minh AC-2: fill BUY L04 (59) ⇒ SELL
// L05 (60) qty từ filled thực; sell đỉnh L10 ⇒ BUY L09.
func TestGridEngine_FillPairsOpposite(t *testing.T) {
	ctx := context.Background()
	orderRepo, placeUC, _ := newGridRig(t)
	eng, err := bot.NewGridEngine("GRID-1", testGridCfg(), "045C000123-1", placeUC, true, nil)
	if err != nil {
		t.Fatalf("NewGridEngine: %v", err)
	}
	// kill nil ⇒ CheckAllowed phải pass (nil-safe).
	if err := eng.PlaceLadder(ctx, d2("60")); err != nil {
		t.Fatalf("PlaceLadder: %v", err)
	}
	if len(eng.Levels()) != 10 {
		t.Fatalf("ladder phải 10, nhận %d", len(eng.Levels()))
	}

	// Paper: venue 0 call nhưng repo có 10 lệnh (mock gateway không đếm send —
	// đếm qua repo thay vì gateway).
	if err := eng.OnFill(ctx, "GRID-1-L04", 1); err != nil {
		t.Fatalf("OnFill BUY: %v", err)
	}
	opp, err := orderRepo.FindByClientOrderID(ctx, "GRID-1-L05-R")
	if err != nil {
		t.Fatalf("chân đối ứng SELL L05 phải tồn tại: %v", err)
	}
	if !opp.Price.Equal(d2("60")) || opp.Quantity != 1 {
		t.Fatalf("opposite sai: %+v", opp)
	}

	if err := eng.OnFill(ctx, "GRID-1-L10", 1); err != nil {
		t.Fatalf("OnFill SELL đỉnh: %v", err)
	}
	opp2, err := orderRepo.FindByClientOrderID(ctx, "GRID-1-L09-R")
	if err != nil {
		t.Fatalf("chân đối ứng BUY L09 phải tồn tại: %v", err)
	}
	if !opp2.Price.Equal(d2("64")) {
		t.Fatalf("BUY L09 giá phải 64, nhận %s", opp2.Price)
	}

	// Level lạ + qty 0 ⇒ lỗi rõ ràng, không đặt gì thêm.
	if err := eng.OnFill(ctx, "GRID-1-XX", 1); err == nil {
		t.Fatal("level lạ phải lỗi")
	}
	if err := eng.OnFill(ctx, "GRID-1-L04", 0); err == nil {
		t.Fatal("filledQty 0 phải lỗi")
	}
}

// TestGridEngine_HaltBlocksLadder: kill halted ⇒ PlaceLadder từ chối trước send.
func TestGridEngine_HaltBlocksLadder(t *testing.T) {
	ctx := context.Background()
	orderRepo, placeUC, _ := newGridRig(t)
	ks := bot.NewKillSwitch(orderRepo, nil, nil)
	eng, err := bot.NewGridEngine("GRID-1", testGridCfg(), "045C000123-1", placeUC, true, ks)
	if err != nil {
		t.Fatalf("NewGridEngine: %v", err)
	}
	if _, err := ks.Halt(ctx, "045C000123-1", "test"); err != nil {
		t.Fatalf("Halt: %v", err)
	}
	if err := eng.PlaceLadder(ctx, d2("60")); err == nil {
		t.Fatal("đang halt phải từ chối rải ladder")
	}
}
