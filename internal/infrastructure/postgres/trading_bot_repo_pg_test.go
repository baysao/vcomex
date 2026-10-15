package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	migrationfiles "fcom-trading-platform/migrations"
)

// requireTradingBotDB bỏ qua khi DB chưa được cấp. Cleanup chỉ xóa fixture TB16*,
// không đụng seed dev (Rule 07-20).
func requireTradingBotDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	cfg := ConfigFromEnv()
	if strings.TrimSpace(cfg.Host) == "" {
		t.Skip("DB_HOST chưa được đặt: bỏ qua kiểm chứng Postgres thật")
	}
	ctx := context.Background()
	pool, err := Connect(ctx, cfg)
	if err != nil {
		t.Fatalf("Không kết nối được Postgres đã cấu hình: %v", err)
	}
	t.Cleanup(func() { pool.Close() })
	if err := Migrate(ctx, pool, migrationfiles.FS); err != nil {
		t.Fatalf("Migrate error: %v", err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM trading_bot_fills WHERE instance_id LIKE 'TB16%'`); err != nil {
		t.Fatalf("cleanup fills error: %v", err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM trading_bot_instances WHERE id LIKE 'TB16%'`); err != nil {
		t.Fatalf("cleanup error: %v", err)
	}
	return pool
}

func gridParams(t *testing.T) json.RawMessage {
	t.Helper()
	return json.RawMessage(`{"lower":"70.00","upper":"90.00","n":10,"arithmetic":true,"capital":"1000.00","trailingUp":false,"takeProfitPct":"0","stopLossPct":"0","sellAllAtStop":false}`)
}

func newGridBot(t *testing.T, id string) *entity.TradingBot {
	t.Helper()
	b, err := entity.NewTradingBot(id, "SUB-TB16", entity.BotTypeFuturesGrid, "SI5COF27",
		"Neutral", 5, gridParams(t), decimal.NewFromInt(1000))
	if err != nil {
		t.Fatalf("NewTradingBot error: %v", err)
	}
	return b
}

// TestTradingBotParams_Validation chạy không cần DB: biên 5 loại + decimal-string strict.
func TestTradingBotParams_Validation(t *testing.T) {
	if _, err := entity.ParseBotParams(entity.BotTypeFuturesGrid, gridParams(t)); err != nil {
		t.Fatalf("grid hợp lệ phải pass: %v", err)
	}
	cases := []struct {
		name   string
		typ    entity.BotType
		raw    string
		errSub string
	}{
		{"grid N quá 500", entity.BotTypeFuturesGrid, `{"lower":"70.00","upper":"90.00","n":501,"arithmetic":true,"capital":"1000.00","trailingUp":false,"takeProfitPct":"0","stopLossPct":"0","sellAllAtStop":false}`, "2-500"},
		{"grid lower>=upper", entity.BotTypeFuturesGrid, `{"lower":"90.00","upper":"90.00","n":10,"arithmetic":true,"capital":"1000.00","trailingUp":false,"takeProfitPct":"0","stopLossPct":"0","sellAllAtStop":false}`, "lower < upper"},
		{"grid số thô", entity.BotTypeFuturesGrid, `{"lower":70.00,"upper":"90.00","n":10,"arithmetic":true,"capital":"1000.00","trailingUp":false,"takeProfitPct":"0","stopLossPct":"0","sellAllAtStop":false}`, "decimal string"},
		{"snowball min", entity.BotTypeSnowball, `{"side":"BUY","ratioPct":"20","leverageX":5,"amount":"100.00","autoClose":true}`, "108.12"},
		{"snowball side lạ", entity.BotTypeSnowball, `{"side":"HOLD","ratioPct":"20","leverageX":5,"amount":"200.00","autoClose":true}`, "BUY/SELL"},
		{"dca maxOrders", entity.BotTypeDCAFutures, `{"side":"LONG","stepDownPct":"0.5","profitPct":"1","leverageX":10,"baseMargin":"12.40","dcaMargin":"12.26","maxOrders":101,"autoMargin":false}`, "1-100"},
		{"arbitrage min", entity.BotTypeArbitrage, `{"amount":"200.00","useEntrySpread":true,"entrySpreadPct":"-0.1"}`, "202.50"},
		{"arbitrage spread dương", entity.BotTypeArbitrage, `{"amount":"300.00","useEntrySpread":true,"entrySpreadPct":"0.1"}`, "âm"},
		{"twap zero", entity.BotTypeTwapFutures, `{"hours":0,"minutes":0,"reduceOnly":false}`, "> 0"},
		{"loại lạ", entity.BotType("grid-spot"), `{}`, "lạ"},
	}
	for _, c := range cases {
		if _, err := entity.ParseBotParams(c.typ, json.RawMessage(c.raw)); err == nil {
			t.Fatalf("%s: phải lỗi", c.name)
		} else if !strings.Contains(err.Error(), c.errSub) {
			t.Fatalf("%s: lỗi phải chứa '%s', nhận '%v'", c.name, c.errSub, err)
		}
	}
	// 5 loại hợp lệ đều pass.
	valid := map[entity.BotType]string{
		entity.BotTypeSnowball:    `{"side":"SELL","ratioPct":"20","leverageX":5,"amount":"200.00","autoClose":true}`,
		entity.BotTypeDCAFutures:  `{"side":"SHORT","stepDownPct":"0.5","profitPct":"1","leverageX":10,"baseMargin":"12.40","dcaMargin":"12.26","maxOrders":8,"autoMargin":false}`,
		entity.BotTypeArbitrage:   `{"amount":"300.00","useEntrySpread":true,"entrySpreadPct":"-0.1"}`,
		entity.BotTypeTwapFutures: `{"hours":1,"minutes":0,"reduceOnly":false}`,
	}
	for typ, raw := range valid {
		if _, err := entity.ParseBotParams(typ, json.RawMessage(raw)); err != nil {
			t.Fatalf("%s hợp lệ phải pass: %v", typ, err)
		}
	}
}

func scenarioCRUD(t *testing.T, repo port.TradingBotRepository) {
	t.Helper()
	ctx := context.Background()
	b := newGridBot(t, "TB16CRUD")
	if err := repo.Save(ctx, b); err != nil {
		t.Fatalf("Save error: %v", err)
	}
	if err := repo.Save(ctx, b); !errors.Is(err, port.ErrTradingBotExists) {
		t.Fatalf("trùng id phải ErrTradingBotExists, nhận %v", err)
	}
	got, err := repo.FindByID(ctx, "TB16CRUD")
	if err != nil {
		t.Fatalf("FindByID error: %v", err)
	}
	if got.Status != entity.BotStatusDraft || !got.Paper || got.Version != 1 {
		t.Fatalf("mặc định sai: %+v", got)
	}
	if _, err := repo.FindByID(ctx, "TB16GHOST"); !errors.Is(err, port.ErrTradingBotNotFound) {
		t.Fatalf("id lạ phải NotFound, nhận %v", err)
	}
	if err := repo.UpdateStatus(ctx, "TB16CRUD", 999, entity.BotStatusRunning); !errors.Is(err, port.ErrTradingBotVersionConflict) {
		t.Fatalf("sai version phải conflict, nhận %v", err)
	}
	if err := repo.UpdateStatus(ctx, "TB16CRUD", 1, entity.BotStatusRunning); err != nil {
		t.Fatalf("UpdateStatus error: %v", err)
	}
	got, _ = repo.FindByID(ctx, "TB16CRUD")
	if got.Status != entity.BotStatusRunning || got.Version != 2 {
		t.Fatalf("sau update sai: %+v", got)
	}
	list, err := repo.ListByOwner(ctx, "SUB-TB16")
	if err != nil || len(list) != 1 {
		t.Fatalf("ListByOwner phải 1, nhận %d %v", len(list), err)
	}
	// Fills + idempotency code.
	fill := &port.TradingBotFill{InstanceID: "TB16CRUD", Code: "TB16FILL1", Side: "BUY",
		Price: decimal.NewFromInt(80), Qty: decimal.NewFromInt(1), Fee: decimal.Zero, Simulated: true}
	if err := repo.AppendFill(ctx, fill); err != nil {
		t.Fatalf("AppendFill error: %v", err)
	}
	if err := repo.AppendFill(ctx, fill); !errors.Is(err, port.ErrTradingBotFillExists) {
		t.Fatalf("trùng code phải ErrTradingBotFillExists, nhận %v", err)
	}
	fills, err := repo.ListFills(ctx, "TB16CRUD")
	if err != nil || len(fills) != 1 || fills[0].Code != "TB16FILL1" {
		t.Fatalf("ListFills sai: %+v %v", fills, err)
	}
}

func TestPgTradingBot_CRUD(t *testing.T) {
	pool := requireTradingBotDB(t)
	scenarioCRUD(t, NewPgTradingBotRepository(pool))
}

// TestTradingBot_ParityWithRAM chạy cùng scenario trên RAM và so trạng thái cuối
// với PG (status/version/số fills) — parity RAM vs PG.
func TestTradingBot_ParityWithRAM(t *testing.T) {
	pool := requireTradingBotDB(t)
	ctx := context.Background()
	pg := NewPgTradingBotRepository(pool)
	ram := inmemory.NewInMemoryTradingBotRepository()
	scenarioCRUD(t, pg)
	scenarioCRUD(t, ram)
	gotPG, err := pg.FindByID(ctx, "TB16CRUD")
	if err != nil {
		t.Fatalf("PG FindByID: %v", err)
	}
	gotRAM, err := ram.FindByID(ctx, "TB16CRUD")
	if err != nil {
		t.Fatalf("RAM FindByID: %v", err)
	}
	if gotPG.Status != gotRAM.Status || gotPG.Version != gotRAM.Version {
		t.Fatalf("parity sai: PG %+v vs RAM %+v", gotPG, gotRAM)
	}
	fPG, _ := pg.ListFills(ctx, "TB16CRUD")
	fRAM, _ := ram.ListFills(ctx, "TB16CRUD")
	if len(fPG) != 1 || len(fRAM) != 1 {
		t.Fatalf("fills parity sai: PG %d vs RAM %d", len(fPG), len(fRAM))
	}
}

func TestPgTradingBot_MigrationDownUp(t *testing.T) {
	pool := requireTradingBotDB(t)
	ctx := context.Background()
	down, err := migrationfiles.FS.ReadFile("16_20_trading_bots.down.sql")
	if err != nil {
		t.Fatalf("đọc down.sql: %v", err)
	}
	if _, err := pool.Exec(ctx, string(down)); err != nil {
		t.Fatalf("down error: %v", err)
	}
	var gone bool
	if err := pool.QueryRow(ctx, `SELECT NOT EXISTS(
		SELECT 1 FROM information_schema.tables WHERE table_name='trading_bot_instances'
	)`).Scan(&gone); err != nil || !gone {
		t.Fatalf("down phải xóa bảng: %v", gone)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM schema_migrations WHERE version='16_20_trading_bots.up.sql'`); err != nil {
		t.Fatalf("xóa ledger error: %v", err)
	}
	if err := Migrate(ctx, pool, migrationfiles.FS); err != nil {
		t.Fatalf("up lại error: %v", err)
	}
	var exists bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS(
		SELECT 1 FROM information_schema.tables WHERE table_name='trading_bot_fills'
	)`).Scan(&exists); err != nil || !exists {
		t.Fatalf("bảng fills phải tồn tại sau up lại: %v", exists)
	}
}
