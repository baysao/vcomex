package bot_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/postgres"
	"fcom-trading-platform/internal/usecase/bot"
	migrationfiles "fcom-trading-platform/migrations"
)

// TestBacktestStore_PGRoundTrip chứng minh migration 16_04 khớp đúng câu lệnh
// của store trên PG thật (bảng từng không tồn tại — store mù nếu chỉ test RAM).
// Fixture riêng (strategy BT-SELFTEST-*), cuối test xóa đúng dòng mình tạo.
func TestBacktestStore_PGRoundTrip(t *testing.T) {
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

	store := bot.NewBacktestStore(pool)
	now := time.Now().UTC().Truncate(time.Microsecond) // PG giữ microsecond
	runID, err := store.SaveRun(ctx, bot.BacktestRun{
		StrategyID: "BT-SELFTEST-16-04", SubAccountNo: "045C100001-1",
		Symbol: "TST", Timeframe: "1h",
		StartedAt: now, EndedAt: now,
		ConfigJSON: []byte(`{"fee":"0.001"}`), ResultJSON: []byte(`{"verdict":"FAIL"}`),
		VersionID: 1,
	})
	if err != nil {
		t.Fatalf("SaveRun: %v", err)
	}
	t.Cleanup(func() {
		pool.Exec(ctx, `DELETE FROM backtest_fills WHERE run_id=$1`, runID)
		pool.Exec(ctx, `DELETE FROM backtest_runs WHERE id=$1`, runID)
	})

	fills := []bot.BacktestFill{
		{RunID: runID, BarIndex: 0, OrderID: "B1", Side: entity.SideBuy,
			Quantity: decimal.RequireFromString("1.6949"), Price: decimal.NewFromInt(59),
			Fee: decimal.RequireFromString("0.1000"), FilledAt: now, VersionID: 1},
		{RunID: runID, BarIndex: 1, OrderID: "S1", Side: entity.SideSell,
			Quantity: decimal.RequireFromString("1.6949"), Price: decimal.NewFromInt(60),
			Fee: decimal.RequireFromString("0.1017"), FilledAt: now, VersionID: 1},
	}
	if err := store.SaveFills(ctx, fills); err != nil {
		t.Fatalf("SaveFills: %v", err)
	}

	got, err := store.GetRunByID(ctx, runID)
	if err != nil || got == nil {
		t.Fatalf("GetRunByID: %v %+v", err, got)
	}
	if got.StrategyID != "BT-SELFTEST-16-04" || !strings.Contains(string(got.ConfigJSON), `"0.001"`) {
		t.Fatalf("đọc lại run sai: %+v", got)
	}

	gotFills, err := store.ListFillsByRun(ctx, runID)
	if err != nil || len(gotFills) != 2 {
		t.Fatalf("ListFillsByRun: %v (nhận %d)", err, len(gotFills))
	}
	if gotFills[0].Side != entity.SideBuy || !gotFills[1].Quantity.Equal(decimal.RequireFromString("1.6949")) {
		t.Fatalf("fill đọc lại sai: %+v", gotFills)
	}

	runs, err := store.ListRunsByStrategy(ctx, "BT-SELFTEST-16-04", 10)
	if err != nil || len(runs) == 0 || runs[0].ID != runID {
		t.Fatalf("ListRunsByStrategy: %v (nhận %d)", err, len(runs))
	}
}
