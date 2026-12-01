package bot_test

import (
	"context"
	"testing"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/usecase/bot"
	"fcom-trading-platform/internal/usecase/order"
)

type fakeGateway struct {
	cancels int
	sends   int
}

func (f *fakeGateway) SendNewOrderSingle(ctx context.Context, ord *entity.Order) (string, error) {
	f.sends++
	return "MXV-1", nil
}

func (f *fakeGateway) SendOrderCancelRequest(ctx context.Context, ord *entity.Order) error {
	f.cancels++
	return nil
}

type fakePublisher struct{}

func (fakePublisher) PublishExecutionReport(ctx context.Context, ord *entity.Order) error {
	return nil
}

func (fakePublisher) PublishOrderPlaced(ctx context.Context, ord *entity.Order) error {
	return nil
}

func (fakePublisher) PublishOrderExecution(ctx context.Context, ord *entity.Order) error {
	return nil
}

func (fakePublisher) PublishOrderCanceled(ctx context.Context, ord *entity.Order) error {
	return nil
}

func (fakePublisher) PublishOrderRejected(ctx context.Context, ord *entity.Order, reason string) error {
	return nil
}

type fakeAlerter struct {
	calls int
	last  string
}

func (f *fakeAlerter) SendHaltAlert(ctx context.Context, sub, reason string, cancelled int) error {
	f.calls++
	f.last = reason
	return nil
}

func seedSentOrder(t *testing.T, repo *inmemory.InMemoryOrderRepository, id int64, cid, sub string) {
	t.Helper()
	ord, err := entity.NewOrder(id, cid, sub, "ZLEK26", entity.SideBuy, entity.OrderTypeLO,
		decimal.RequireFromString("62.5000"), 1)
	if err != nil {
		t.Fatalf("NewOrder error: %v", err)
	}
	if err := ord.MarkSent("MXV-" + cid); err != nil {
		t.Fatalf("MarkSent error: %v", err)
	}
	if err := repo.Save(context.Background(), ord); err != nil {
		t.Fatalf("Save error: %v", err)
	}
}

// TestKillSwitch_HaltCancelsAll chứng minh AC-2: 3 lệnh mở ⇒ halt ⇒ 0 còn chờ,
// alert bắn, entry mới bị chặn tới Release tay.
func TestKillSwitch_HaltCancelsAll(t *testing.T) {
	ctx := context.Background()
	orderRepo := inmemory.NewInMemoryOrderRepository()
	gw := &fakeGateway{}
	cancelUC := order.NewCancelOrderUseCase(orderRepo, gw, fakePublisher{})
	alerter := &fakeAlerter{}
	ks := bot.NewKillSwitch(orderRepo, cancelUC, alerter)

	seedSentOrder(t, orderRepo, 901, "CL-KS-1", "045C000123-1")
	seedSentOrder(t, orderRepo, 902, "CL-KS-2", "045C000123-1")
	seedSentOrder(t, orderRepo, 903, "CL-KS-3", "045C000123-1")

	if err := ks.CheckAllowed(); err != nil {
		t.Fatalf("chưa halt phải cho qua, nhận %v", err)
	}
	res, err := ks.Halt(ctx, "045C000123-1", "daily-loss")
	if err != nil {
		t.Fatalf("Halt error: %v", err)
	}
	if res.Cancelled != 3 {
		t.Fatalf("phải hủy 3 lệnh, nhận %d", res.Cancelled)
	}
	if gw.cancels != 3 {
		t.Fatalf("gateway phải nhận 3 cancel, nhận %d", gw.cancels)
	}
	if alerter.calls != 1 || alerter.last != "daily-loss" {
		t.Fatalf("alert phải bắn 1 lần đúng lý do, nhận %+v", alerter)
	}
	if !ks.IsHalted() {
		t.Fatal("phải halted")
	}
	if err := ks.CheckAllowed(); err == nil {
		t.Fatal("đang halt phải chặn entry")
	}

	pending, err := orderRepo.ListPendingBySubAccount(ctx, "045C000123-1")
	if err != nil {
		t.Fatalf("list error: %v", err)
	}
	if len(pending) != 0 {
		t.Fatalf("phải 0 lệnh chờ, còn %d", len(pending))
	}

	// Release tay ⇒ trade lại được.
	ks.Release()
	if ks.IsHalted() {
		t.Fatal("sau Release phải hết halt")
	}
	if err := ks.CheckAllowed(); err != nil {
		t.Fatalf("sau Release phải cho qua, nhận %v", err)
	}
	if ks.Reason() != "" {
		t.Fatal("sau Release reason phải rỗng")
	}
}

// TestKillSwitch_HaltEmptyStillHalts: không lệnh mở vẫn halt (chặn entry) —
// halt là trạng thái, không phụ thuộc có gì để hủy.
func TestKillSwitch_HaltEmptyStillHalts(t *testing.T) {
	ctx := context.Background()
	orderRepo := inmemory.NewInMemoryOrderRepository()
	ks := bot.NewKillSwitch(orderRepo,
		order.NewCancelOrderUseCase(orderRepo, &fakeGateway{}, fakePublisher{}),
		&fakeAlerter{})

	res, err := ks.Halt(ctx, "045C000123-1", "manual")
	if err != nil {
		t.Fatalf("Halt error: %v", err)
	}
	if res.Cancelled != 0 {
		t.Fatalf("không lệnh thì cancelled=0, nhận %d", res.Cancelled)
	}
	if !ks.IsHalted() || ks.CheckAllowed() == nil {
		t.Fatal("vẫn phải halted + chặn entry")
	}
}
