package copy_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"fcom-trading-platform/internal/infrastructure/postgres"
	"fcom-trading-platform/internal/usecase/copy"
	migrationfiles "fcom-trading-platform/migrations"
)

// TestPgCopyStore_RoundTrip chứng minh migration 16_05 khớp câu lệnh store
// trên PG thật. Fixture riêng (CP-SELFTEST-*), cuối test xóa đúng dòng mình tạo.
func TestPgCopyStore_RoundTrip(t *testing.T) {
	cfg := postgres.ConfigFromEnv()
	if strings.TrimSpace(cfg.Host) == "" {
		t.Skip("DB_HOST chưa được đặt: bỏ qua kiểm chứng Postgres thật")
	}
	ctx := context.Background()
	pool, err := postgres.Connect(ctx, cfg)
	if err != nil {
		t.Fatalf("Không kết nối được Postgres đã cấu hình: %v", err)
	}
	defer pool.Close()
	if err := postgres.Migrate(ctx, pool, migrationfiles.FS); err != nil {
		t.Fatalf("Migrate error: %v", err)
	}
	store := copy.NewPgCopyStore(pool)
	now := time.Now().UTC().Truncate(time.Microsecond)
	mid, sid := "CP-SELFTEST-M1", "CP-SELFTEST-S1"
	// Dọn fixture cũ trước (lần chạy trước có thể rớt giữa chừng) + cuối test.
	clean := func() {
		pool.Exec(ctx, `DELETE FROM copy_broadcasts WHERE master_id=$1`, mid)
		pool.Exec(ctx, `DELETE FROM copy_subscriptions WHERE master_id=$1`, mid)
		pool.Exec(ctx, `DELETE FROM copy_masters WHERE master_id=$1`, mid)
	}
	clean()
	t.Cleanup(clean)

	if err := store.SaveMaster(ctx, &copy.CopyMaster{ID: mid, OwnerSubNo: "045C100001-1",
		StrategyID: "GRID-ARITH", Symbol: "ZLEK25", Status: copy.MasterPending,
		MakerID: "maker-t", VersionID: 1, CreatedAt: now}); err != nil {
		t.Fatalf("SaveMaster: %v", err)
	}
	got, err := store.GetMaster(ctx, mid)
	if err != nil || got.Status != copy.MasterPending || got.MakerID != "maker-t" {
		t.Fatalf("GetMaster sai: %+v %v", got, err)
	}
	if err := store.SaveSub(ctx, &copy.CopySubscription{ID: sid, MasterID: mid,
		FollowerSubNo: "045C100002-1", Mode: copy.SubModeRatio, Amount: d("0.02"),
		Equity: d("1000"), MaxSlippageBps: d("50"), CslPct: d("10"),
		HWM: d("1000"), VersionID: 1, CreatedAt: now}); err != nil {
		t.Fatalf("SaveSub: %v", err)
	}
	if err := store.SaveSub(ctx, &copy.CopySubscription{ID: "CP-SELFTEST-DUP", MasterID: mid,
		FollowerSubNo: "045C100002-1", Mode: copy.SubModeFixed, Amount: d("50")}); err == nil {
		t.Fatal("trùng (master,follower) phải lỗi")
	}
	subs, err := store.ListActiveSubs(ctx, mid)
	if err != nil || len(subs) != 1 || subs[0].Equity.StringFixed(0) != "1000" {
		t.Fatalf("ListActiveSubs sai: %+v %v", subs, err)
	}
	if err := store.AppendBroadcast(ctx, copy.BroadcastRecord{MasterIntentID: "CP-SELFTEST-MI",
		MasterID: mid, FollowerSubNo: "045C100002-1", FollowerClientOrder: "CP-SELFTEST-LEG1",
		Side: "BUY", Quantity: 1, MasterPrice: d("60")}); err != nil {
		t.Fatalf("AppendBroadcast: %v", err)
	}
	rec, err := store.FindByFollowerOrder(ctx, "CP-SELFTEST-LEG1")
	if err != nil || rec.MasterIntentID != "CP-SELFTEST-MI" || rec.Quantity != 1 {
		t.Fatalf("FindByFollowerOrder sai: %+v %v", rec, err)
	}
	intents, err := store.ListByMasterIntent(ctx, "CP-SELFTEST-MI")
	if err != nil || len(intents) != 1 {
		t.Fatalf("ListByMasterIntent sai: %+v %v", intents, err)
	}
}
