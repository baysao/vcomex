package bot_test

import (
	"context"
	"testing"
	"time"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/usecase/bot"
)

// TestSupervisor_BlockedReasons: kill halt và daily halt đều chặn qua một cửa.
func TestSupervisor_BlockedReasons(t *testing.T) {
	ctx := context.Background()
	sup := bot.NewSupervisor(nil, nil, nil)
	if err := sup.TradingBlocked(); err != nil {
		t.Fatalf("trống phải cho trade, nhận %v", err)
	}

	ks := bot.NewKillSwitch(inmemory.NewInMemoryOrderRepository(), nil, nil)
	sup2 := bot.NewSupervisor(nil, ks, nil)
	if _, err := ks.Halt(ctx, "sub", "test"); err != nil {
		t.Fatalf("Halt: %v", err)
	}
	if err := sup2.TradingBlocked(); err == nil {
		t.Fatal("kill halt phải chặn")
	}
	snap := sup2.Snapshot()
	if !snap.Halted || snap.HaltReason != "test" {
		t.Fatalf("snapshot phải halted+reason, nhận %+v", snap)
	}

	guard := bot.NewDailyLossGuard(d("5"))
	guard.Observe("2026-10-12", d("10000"))
	guard.Observe("2026-10-12", d("9000"))
	sup3 := bot.NewSupervisor(nil, nil, guard)
	if err := sup3.TradingBlocked(); err == nil {
		t.Fatal("daily halt phải chặn")
	}
	if snap := sup3.Snapshot(); !snap.DailyHalted || snap.DailyHaltDay != "2026-10-12" {
		t.Fatalf("snapshot phải daily halt, nhận %+v", snap)
	}
}

// TestSupervisor_HeartbeatStale: chưa beat ⇒ stale; beat mới ⇒ fresh.
func TestSupervisor_HeartbeatStale(t *testing.T) {
	sup := bot.NewSupervisor(nil, nil, nil)
	now := time.Now()
	if !sup.HeartbeatStale(now, time.Minute) {
		t.Fatal("chưa beat phải stale (fail-closed)")
	}
	sup.Beat(now)
	if sup.HeartbeatStale(now.Add(30*time.Second), time.Minute) {
		t.Fatal("beat mới phải fresh")
	}
	if !sup.HeartbeatStale(now.Add(61*time.Second), time.Minute) {
		t.Fatal("quá hạn phải stale")
	}
}

// TestReconcileLoop_RunsUntilCancel: loop chạy vòng đầu ngay + lặp, dừng khi
// ctx hủy; mỗi vòng Beat + lưu báo cáo vào supervisor.
func TestReconcileLoop_RunsUntilCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	repo := inmemory.NewInMemoryOrderRepository()
	venue := &fakeVenue{opens: nil}
	rec := bot.NewReconciler(repo, venue)
	sup := bot.NewSupervisor(repo, nil, nil)
	loop := bot.NewReconcileLoop(rec, sup, 20*time.Millisecond)

	var reports int
	done := make(chan struct{})
	go func() {
		loop.Run(ctx, "045C000123-1", func(bot.ReconcileReport, error) { reports++ })
		close(done)
	}()
	time.Sleep(120 * time.Millisecond)
	cancel()
	<-done
	if reports < 2 {
		t.Fatalf("phải ≥2 vòng (đầu + lặp), nhận %d", reports)
	}
	snap := sup.Snapshot()
	if !snap.HasReport {
		t.Fatal("supervisor phải lưu báo cáo cuối")
	}
}

// TestSummarizeFillsToday_Cashflow: 1 BUY 100 + 1 SELL 101.5 + fee 0.2 ⇒ net 1.3.
func TestSummarizeFillsToday_Cashflow(t *testing.T) {
	buys := []bot.MatchLeg{{Qty: d("1"), Price: d("100")}}
	sells := []bot.MatchLeg{{Qty: d("1"), Price: d("101.5")}}
	cf := bot.SummarizeFillsToday(buys, sells, d("0.2"))
	if cf.Matched != 2 {
		t.Fatalf("matched phải 2, nhận %d", cf.Matched)
	}
	if !cf.Net.Equal(d("1.3")) {
		t.Fatalf("net phải 1.3, nhận %s", cf.Net)
	}
	if !cf.Fees.Equal(d("0.2")) {
		t.Fatalf("fees phải 0.2, nhận %s", cf.Fees)
	}
}

// TestGridEngine_CapsBlockLadder: caps thấp hơn capital ⇒ PlaceLadder bị chặn
// trước venue (AC-1 venue-zero-call ở tầng engine).
func TestGridEngine_CapsBlockLadder(t *testing.T) {
	ctx := context.Background()
	orderRepo, placeUC, gw := newGridRig(t)
	_ = gw
	eng, err := bot.NewGridEngine("GRID-CAP", testGridCfg(), "045C000123-1", placeUC, true, nil)
	if err != nil {
		t.Fatalf("NewGridEngine: %v", err)
	}
	eng.SetRisk(&bot.BotRiskLimits{MaxBotNotional: d("500")}, nil)
	if err := eng.PlaceLadder(ctx, d("60")); err == nil {
		t.Fatal("capital 1000 > cap 500 phải bị chặn trước venue")
	}
	pending, err := orderRepo.ListPendingBySubAccount(ctx, "045C000123-1")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(pending) != 0 {
		t.Fatalf("bị chặn ⇒ 0 lệnh, còn %d", len(pending))
	}
}
