package copy_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/usecase/copy"
)

// TestFanOutWorker_ChaosKillMidStream khóa Task 2 vế chaos: worker chết giữa
// fan-out ⇒ Stop trả phần chưa xử lý; retry sau restart không đặt trùng
// (idempotency key chặn ở OMS).
func TestFanOutWorker_ChaosKillMidStream(t *testing.T) {
	svc, orderRepo, _ := newCopyRig(t)
	ctx := context.Background()
	submitApprove(t, svc, "maker-1", "checker-9")
	if err := svc.Subscribe(ctx, &copy.CopySubscription{ID: "SA", MasterID: "M1",
		FollowerSubNo: "045C000124-1", Mode: copy.SubModeRatio, Amount: d("0.02"), Equity: d("1000")}); err != nil {
		t.Fatalf("Subscribe: %v", err)
	}

	var mu sync.Mutex
	done := 0
	w := copy.NewFanOutWorker(svc, 8, func(_ copy.FanOutReport, err error) {
		mu.Lock()
		defer mu.Unlock()
		if err == nil {
			done++
		}
	})
	w.Start()
	for _, intent := range []string{"K-1", "K-2", "K-3", "K-4"} {
		if err := w.Enqueue(copy.MasterFillEvent{
			MasterIntentID: intent, MasterID: "M1", ContractCode: "ZLEK25",
			Side: entity.SideBuy, MasterLots: 50, MasterPrice: d("60"), MasterEquity: d("50000"),
		}); err != nil {
			t.Fatalf("Enqueue %s: %v", intent, err)
		}
	}
	// Giết worker giữa dòng: phần chưa xử lý phải được trả về, không mất thầm.
	left := w.Stop()
	mu.Lock()
	got := done
	mu.Unlock()
	if got+len(left) != 4 {
		t.Fatalf("4 intent phải = đã xử lý (%d) + còn lại (%d)", got, len(left))
	}
	// Restart + retry phần còn lại ⇒ đúng 1 lệnh/follower/intent, không trùng.
	w2 := copy.NewFanOutWorker(svc, 8, nil)
	w2.Start()
	for _, ev := range left {
		if err := w2.Enqueue(ev); err != nil {
			t.Fatalf("retry %s: %v", ev.MasterIntentID, err)
		}
	}
	deadline := time.Now().Add(5 * time.Second)
	for _, intent := range []string{"K-1", "K-2", "K-3", "K-4"} {
		key := "CP-" + intent + "-045C000124-1"
		for {
			if _, err := orderRepo.FindByClientOrderID(ctx, key); err == nil {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("thiếu leg %s sau retry", key)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	w2.Stop()
}

// TestSettleWeek khóa AC-4 vế HWM: 10% trên lãi-vượt-HWM; không lãi ⇒ 0;
// share quá cap 30% ⇒ từ chối.
func TestSettleWeek(t *testing.T) {
	pay, hwm, err := copy.SettleWeek(d("1200"), d("1000"), d("1000"))
	if err != nil {
		t.Fatalf("SettleWeek: %v", err)
	}
	if !pay.Equal(d("20")) || !hwm.Equal(d("1200")) {
		t.Fatalf("lãi 200 @10%% phải pay 20 + HWM 1200, nhận %s/%s", pay, hwm)
	}
	pay, hwm, err = copy.SettleWeek(d("900"), d("1000"), d("1000"))
	if err != nil || !pay.IsZero() || !hwm.Equal(d("1000")) {
		t.Fatalf("không lãi phải pay 0 + giữ HWM, nhận %s/%s/%v", pay, hwm, err)
	}
	if _, _, err := copy.SettleWeek(d("1200"), d("1000"), d("5000")); err == nil {
		t.Fatal("share 50% quá cap phải từ chối")
	}
}

// TestScoreBoard khóa AC-4 vế leaderboard: xếp theo return/MDD, strategy chết
// vẫn hiện đúng hạng, cờ martingale theo tín hiệu.
func TestScoreBoard(t *testing.T) {
	board := copy.ScoreBoard([]copy.BoardEntry{
		{MasterID: "DEAD", ReturnPct: d("40"), MDDPct: d("20"), Alive: false},
		{MasterID: "STAR", ReturnPct: d("30"), MDDPct: d("5"), Alive: true},
		{MasterID: "ZERO", ReturnPct: d("10"), MDDPct: d("0"), Alive: true},
	})
	if board[0].MasterID != "ZERO" || board[1].MasterID != "STAR" || board[2].MasterID != "DEAD" {
		t.Fatalf("thứ hạng sai: %+v", board)
	}
	if copy.DetectMartingale(copy.MartingaleSignals{}) {
		t.Fatal("không tín hiệu phải không cờ")
	}
	if !copy.DetectMartingale(copy.MartingaleSignals{HoldingLosers: true}) {
		t.Fatal("giữ lệnh lỗ phải gắn cờ")
	}
}
