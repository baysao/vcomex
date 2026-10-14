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

// TestPgCopyStore_MasterProfile chứng minh migration 16_11 khớp store trên PG
// thật: profile persist + PRIVATE vắng discoverable + owner thấy PENDING.
func TestPgCopyStore_MasterProfile(t *testing.T) {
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
	mid := "CP-PROF-M1"
	now := time.Now().UTC().Truncate(time.Microsecond)
	clean := func() {
		pool.Exec(ctx, `DELETE FROM copy_subscriptions WHERE master_id=$1`, mid)
		pool.Exec(ctx, `DELETE FROM copy_masters WHERE master_id=$1`, mid)
	}
	clean()
	t.Cleanup(clean)

	if err := store.SaveMaster(ctx, &copy.CopyMaster{ID: mid, OwnerSubNo: "045C100001-1",
		StrategyID: "S", Symbol: "ZLEK25", Status: copy.MasterPending,
		Nickname: "ProTrader", Intro: "day-trading SI", Visibility: copy.MasterPrivate,
		MakerID: "maker-t", VersionID: 1, CreatedAt: now}); err != nil {
		t.Fatalf("SaveMaster: %v", err)
	}
	got, err := store.GetMaster(ctx, mid)
	if err != nil || got.Nickname != "ProTrader" || got.Intro != "day-trading SI" ||
		got.Visibility != copy.MasterPrivate {
		t.Fatalf("profile sai: %+v %v", got, err)
	}
	disc, err := store.ListDiscoverableMasters(ctx)
	if err != nil {
		t.Fatalf("discoverable: %v", err)
	}
	for _, m := range disc {
		if m.ID == mid {
			t.Fatalf("PRIVATE phải vắng discoverable")
		}
	}
	mine, err := store.ListOwnerMasters(ctx, "045C100001-1")
	if err != nil {
		t.Fatalf("owner: %v", err)
	}
	found := false
	for _, m := range mine {
		if m.ID == mid && m.Status == copy.MasterPending {
			found = true
		}
	}
	if !found {
		t.Fatalf("owner phải thấy PENDING của mình: %+v", mine)
	}
}

// TestPgCopyStore_MasterFills chứng minh ledger 16-13 trên PG thật: fills +
// FIFO-marks + realized + snaps (fixture riêng CP-FILL-*).
func TestPgCopyStore_MasterFills(t *testing.T) {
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
	mid := "CP-FILL-M1"
	clean := func() {
		pool.Exec(ctx, `DELETE FROM master_equity_snaps WHERE master_id=$1`, mid)
		pool.Exec(ctx, `DELETE FROM master_realized WHERE master_id=$1`, mid)
		pool.Exec(ctx, `DELETE FROM master_fills WHERE master_id=$1`, mid)
		pool.Exec(ctx, `DELETE FROM copy_masters WHERE master_id=$1`, mid)
	}
	clean()
	t.Cleanup(clean)

	if err := store.SaveMaster(ctx, &copy.CopyMaster{ID: mid, OwnerSubNo: "045C100001-1",
		StrategyID: "S", Symbol: "ZLEK25", Status: copy.MasterApproved,
		MakerID: "m", VersionID: 1, CreatedAt: time.Now().UTC().Truncate(time.Microsecond)}); err != nil {
		t.Fatalf("SaveMaster: %v", err)
	}
	if err := store.AppendFill(ctx, copy.MasterFill{IntentID: "CP-FILL-I1", MasterID: mid,
		Symbol: "ZLEK25", Side: "BUY", QtyLots: 10, Price: d("1000")}); err != nil {
		t.Fatalf("AppendFill: %v", err)
	}
	opens, err := store.ListOpenFills(ctx, mid, "ZLEK25")
	if err != nil || len(opens) != 1 || opens[0].MatchedLots != 0 {
		t.Fatalf("opens sai: %+v %v", opens, err)
	}
	if err := store.MarkFillMatched(ctx, "CP-FILL-I1", 4); err != nil {
		t.Fatalf("MarkFillMatched: %v", err)
	}
	opens, err = store.ListOpenFills(ctx, mid, "ZLEK25")
	if err != nil || len(opens) != 1 || opens[0].MatchedLots != 4 {
		t.Fatalf("opens sau mark sai: %+v %v", opens, err)
	}
	if err := store.AppendRealized(ctx, copy.MasterRealized{MasterID: mid, Symbol: "ZLEK25",
		CloseIntent: "C1", OpenIntent: "CP-FILL-I1", Points: d("40"), Lots: 4}); err != nil {
		t.Fatalf("AppendRealized: %v", err)
	}
	recs, err := store.ListRealizedSince(ctx, mid, time.Now().UTC().Add(-time.Hour))
	if err != nil || len(recs) != 1 || recs[0].Points.StringFixed(0) != "40" {
		t.Fatalf("realized sai: %+v %v", recs, err)
	}
	if err := store.UpsertSnap(ctx, copy.MasterEquitySnap{MasterID: mid, Day: "2026-10-13", CumPoints: d("40")}); err != nil {
		t.Fatalf("UpsertSnap: %v", err)
	}
	snaps, err := store.ListSnaps(ctx, mid, 30)
	if err != nil || len(snaps) != 1 || snaps[0].Day != "2026-10-13" {
		t.Fatalf("snaps sai: %+v %v", snaps, err)
	}
}
