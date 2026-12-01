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

// TestBotPaperSmoke_EndToEnd chứng minh AC-4: principal → paper place → cancel
// → reconcile sạch → revoke → kill-switch, toàn paper, 1 lệnh chạy xuyên suốt.
func TestBotPaperSmoke_EndToEnd(t *testing.T) {
	ctx := context.Background()

	// 1. Principal bot trade-only.
	principals := inmemory.NewInMemoryBotPrincipalRepository()
	p, err := entity.NewBotPrincipal("bot-smoke-01", "Smoke Grid", "045C000123-1")
	if err != nil {
		t.Fatalf("NewBotPrincipal: %v", err)
	}
	if err := principals.Save(ctx, p); err != nil {
		t.Fatalf("Save principal: %v", err)
	}

	// 2. Hạ tầng paper: repos RAM + gateway đếm (0 call venue là khẳng định).
	subRepo := inmemory.NewInMemorySubAccountRepository()
	contractRepo := inmemory.NewInMemoryContractRepository()
	orderRepo := inmemory.NewInMemoryOrderRepository()
	gw := &fakeGateway{}
	seedSubAndContract(t, ctx, subRepo, contractRepo)

	placeUC := order.NewPlaceOrderUseCase(subRepo, contractRepo, orderRepo,
		&MockRiskValidatorAlias{}, gw, fakePublisher{})
	ks := bot.NewKillSwitch(orderRepo, order.NewCancelOrderUseCase(orderRepo, gw, fakePublisher{}), &fakeAlerter{})

	// 3. Paper place: venue 0 call, SENT/PAPER-.
	out, err := placeUC.Execute(ctx, order.PlaceOrderInput{
		OrderID: 99001, ClientOrderID: "CL-SMOKE-01",
		SubAccountNo: "045C000123-1", ContractCode: "ZLEK26",
		Side: entity.SideBuy, OrderType: entity.OrderTypeLO,
		Price: decimal.RequireFromString("62.5000"), Quantity: 1, Paper: true,
	})
	if err != nil {
		t.Fatalf("paper place: %v", err)
	}
	if out.Order.Status != entity.OrderStatusSent {
		t.Fatalf("paper phải SENT, nhận %s", out.Order.Status)
	}
	if gw.sends != 0 {
		t.Fatalf("paper không được gửi venue, đã %d sends", gw.sends)
	}

	// 4. Halt hủy lệnh mở + reconcile sạch (CancelOrderUseCase chỉ gửi FIX chứ
	// không persist — Halt tự chuyển trạng thái, xem kill_switch.go).
	res, err := ks.Halt(ctx, "045C000123-1", "smoke-end")
	if err != nil {
		t.Fatalf("halt: %v", err)
	}
	if res.Cancelled != 1 {
		t.Fatalf("halt phải hủy 1 lệnh mở, nhận %d", res.Cancelled)
	}
	pending, err := orderRepo.ListPendingBySubAccount(ctx, "045C000123-1")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(pending) != 0 {
		t.Fatalf("reconcile phải 0 pending, còn %d", len(pending))
	}

	// 5. Revoke principal ⇒ guard đọc thấy revoked.
	if err := principals.Revoke(ctx, "bot-smoke-01"); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	got, err := principals.FindByID(ctx, "bot-smoke-01")
	if err != nil || !got.IsRevoked() {
		t.Fatalf("sau revoke phải revoked: %+v/%v", got, err)
	}

	// 6. Kill-switch đã halt ở bước 4 ⇒ chặn entry (paper path cũng không lọt).
	if err := ks.CheckAllowed(); err == nil {
		t.Fatal("halt phải chặn entry")
	}
}

func seedSubAndContract(t *testing.T, ctx context.Context, subRepo *inmemory.InMemorySubAccountRepository, contractRepo *inmemory.InMemoryContractRepository) {
	t.Helper()
	sub := &entity.SubAccount{
		SubAccountNo: "045C000123-1", AccountNumber: "045C000123",
		SubAccountType: entity.SubAccountStandard, AccountTypeID: "NORMAL",
		CashBalanceTVKD: decimal.RequireFromString("500000000.0000"),
		CashBalanceMXV:  decimal.RequireFromString("300000000.0000"),
		VersionID:       1, Status: "ACTIVE",
	}
	if err := subRepo.Save(ctx, sub); err != nil {
		t.Fatalf("seed sub: %v", err)
	}
	ct := &entity.Contract{
		ContractCode: "ZLEK26", CommodityCode: "ZLE",
		ContractName: "Dầu đậu tương K25",
		ExpiryMonth:  5, ExpiryYear: 2026,
		RefPrice:        decimal.RequireFromString("62.5000"),
		CeilingPrice:    decimal.RequireFromString("65.0000"),
		FloorPrice:      decimal.RequireFromString("60.0000"),
		SettlementPrice: decimal.RequireFromString("62.5000"),
		Status:          "ACTIVE",
	}
	if err := contractRepo.Save(ctx, ct); err != nil {
		t.Fatalf("seed contract: %v", err)
	}
}

// MockRiskValidatorAlias trỏ về mock của package order_test? Không import được
// (test package) nên định nghĩa lại tối thiểu ở đây.
type MockRiskValidatorAlias struct{}

func (MockRiskValidatorAlias) ValidatePreTradeRisk(_ context.Context, _ *entity.Order, _ *entity.SubAccount, _ *entity.Contract) error {
	return nil
}
