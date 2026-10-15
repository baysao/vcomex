package bot

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

func snowParams() json.RawMessage {
	return json.RawMessage(`{"side":"BUY","ratioPct":"20","leverageX":5,"amount":"200.00","autoClose":true}`)
}

func testSvc() *TradingBotService {
	return NewTradingBotService(inmemory.NewInMemoryTradingBotRepository(), nil, nil, nil)
}

func TestTradingBotService_Lifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testSvc()
	b, err := svc.Create(ctx, "SUB-TB21", entity.BotTypeSnowball, "SI5COF27", "BUY", 5, snowParams(), decimal.NewFromInt(500))
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}
	if b.Status != entity.BotStatusDraft || !b.Paper {
		t.Fatalf("mới tạo phải DRAFT paper: %+v", b)
	}
	if _, err := svc.Create(ctx, "SUB-TB21", entity.BotTypeSnowball, "SI5COF27", "BUY", 5,
		json.RawMessage(`{"side":"BUY","ratioPct":"20","leverageX":5,"amount":"50.00","autoClose":true}`),
		decimal.NewFromInt(500)); err == nil {
		t.Fatal("params min phải lỗi")
	}
	b, err = svc.Start(ctx, "SUB-TB21", b.ID, decimal.NewFromInt(80))
	if err != nil {
		t.Fatalf("Start error: %v", err)
	}
	if b.Status != entity.BotStatusRunning {
		t.Fatalf("sau Start phải RUNNING: %+v", b)
	}
	if _, err := svc.Start(ctx, "SUB-TB21", b.ID, decimal.NewFromInt(80)); err == nil {
		t.Fatal("start lần 2 phải WrongStatus")
	}
	if _, err := svc.Start(ctx, "SUB-KHAC", b.ID, decimal.NewFromInt(80)); err != ErrTradingBotForbidden {
		t.Fatalf("chủ khác phải Forbidden, nhận %v", err)
	}
	if _, err := svc.Pause(ctx, "SUB-TB21", b.ID); err != nil {
		t.Fatalf("Pause error: %v", err)
	}
	if _, err := svc.Resume(ctx, "SUB-TB21", b.ID); err != nil {
		t.Fatalf("Resume error: %v", err)
	}
	if err := svc.RecordFill(ctx, "SUB-TB21", b.ID, "BUY", "TB21F1", decimal.NewFromInt(81), decimal.NewFromInt(2)); err != nil {
		t.Fatalf("RecordFill error: %v", err)
	}
	if err := svc.RecordFill(ctx, "SUB-TB21", b.ID, "BUY", "TB21F1", decimal.NewFromInt(81), decimal.NewFromInt(2)); err != port.ErrTradingBotFillExists {
		t.Fatalf("trùng code phải ErrTradingBotFillExists, nhận %v", err)
	}
	fills, err := svc.Fills(ctx, "SUB-TB21", b.ID)
	if err != nil || len(fills) != 1 {
		t.Fatalf("Fills phải 1, nhận %d %v", len(fills), err)
	}
	if _, err := svc.Stop(ctx, "SUB-TB21", b.ID); err != nil {
		t.Fatalf("Stop error: %v", err)
	}
	if _, err := svc.Pause(ctx, "SUB-TB21", b.ID); err == nil {
		t.Fatal("pause sau stop phải WrongStatus")
	}
	list, err := svc.List(ctx, "SUB-TB21")
	if err != nil || len(list) != 1 || list[0].Status != entity.BotStatusStopped {
		t.Fatalf("List sai: %+v %v", list, err)
	}
}
