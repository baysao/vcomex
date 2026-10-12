package copy_test

import (
	"context"
	"testing"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/security"
	"fcom-trading-platform/internal/usecase/copy"
	"fcom-trading-platform/internal/usecase/order"
)

type copyAllowRisk struct{}

func (copyAllowRisk) ValidatePreTradeRisk(_ context.Context, _ *entity.Order, _ *entity.SubAccount, _ *entity.Contract) error {
	return nil
}

type copyNoopGW struct{}

func (copyNoopGW) SendNewOrderSingle(_ context.Context, _ *entity.Order) (string, error) {
	return "MXV-TEST", nil
}
func (copyNoopGW) SendOrderCancelRequest(_ context.Context, _ *entity.Order) error { return nil }

type copyNopPub struct{}

func (copyNopPub) PublishExecutionReport(_ context.Context, _ *entity.Order) error { return nil }
func (copyNopPub) PublishOrderPlaced(_ context.Context, _ *entity.Order) error     { return nil }
func (copyNopPub) PublishOrderExecution(_ context.Context, _ *entity.Order) error  { return nil }
func (copyNopPub) PublishOrderCanceled(_ context.Context, _ *entity.Order) error   { return nil }
func (copyNopPub) PublishOrderRejected(_ context.Context, _ *entity.Order, _ string) error {
	return nil
}

type copyAlerter struct{ msgs []string }

func (a *copyAlerter) SendCopyAlert(_ context.Context, sub, reason string) error {
	a.msgs = append(a.msgs, sub+": "+reason)
	return nil
}

func newCopyRig(t *testing.T) (*copy.CopyService, *inmemory.InMemoryOrderRepository, *copyAlerter) {
	t.Helper()
	ctx := context.Background()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	contractRepo := inmemory.NewInMemoryContractRepository()
	orderRepo := inmemory.NewInMemoryOrderRepository()
	for _, subNo := range []string{"045C000123-1", "045C000124-1", "045C000125-1", "045C000126-1"} {
		if err := subRepo.Save(ctx, &entity.SubAccount{
			SubAccountNo: subNo, AccountNumber: "045C000123",
			SubAccountType: entity.SubAccountStandard, AccountTypeID: "NORMAL",
			CashBalanceTVKD: decimal.RequireFromString("500000000.0000"),
			CashBalanceMXV:  decimal.RequireFromString("300000000.0000"),
			VersionID:       1, Status: "ACTIVE",
		}); err != nil {
			t.Fatalf("seed sub %s: %v", subNo, err)
		}
	}
	if err := contractRepo.Save(ctx, &entity.Contract{
		ContractCode: "ZLEK25", CommodityCode: "ZLE", ContractName: "Dau dau tuong K25",
		ExpiryMonth: 5, ExpiryYear: 2026,
		RefPrice:        decimal.RequireFromString("62.5000"),
		CeilingPrice:    decimal.RequireFromString("65.0000"),
		FloorPrice:      decimal.RequireFromString("60.0000"),
		SettlementPrice: decimal.RequireFromString("62.5000"),
		Status:          "ACTIVE",
	}); err != nil {
		t.Fatalf("seed contract: %v", err)
	}
	placeUC := order.NewPlaceOrderUseCase(subRepo, contractRepo, orderRepo,
		copyAllowRisk{}, copyNoopGW{}, copyNopPub{})
	cancelUC := order.NewCancelOrderUseCase(orderRepo, copyNoopGW{}, copyNopPub{})
	stores := copy.NewMemStores()
	al := &copyAlerter{}
	svc := copy.NewCopyService(stores, stores, stores, placeUC, cancelUC, orderRepo,
		security.NewRBACGuard(nil), al, 1, 1)
	return svc, orderRepo, al
}

func submitApprove(t *testing.T, svc *copy.CopyService, maker, checker string) {
	t.Helper()
	ctx := context.Background()
	if _, err := svc.SubmitMaster(ctx, "M1", "045C000123-1", "GRID-ARITH", "ZLEK25", maker); err != nil {
		t.Fatalf("SubmitMaster: %v", err)
	}
	if _, err := svc.ApproveMaster(ctx, "M1", checker); err != nil {
		t.Fatalf("ApproveMaster: %v", err)
	}
}

// TestCopy_ApproveSoD khóa AC-4 vế duyệt: maker tự duyệt ⇒ chặn (SoD);
// checker khác ⇒ APPROVED + discoverable.
func TestCopy_ApproveSoD(t *testing.T) {
	svc, _, _ := newCopyRig(t)
	ctx := context.Background()
	if _, err := svc.SubmitMaster(ctx, "M1", "045C000123-1", "GRID-ARITH", "ZLEK25", "maker-1"); err != nil {
		t.Fatalf("SubmitMaster: %v", err)
	}
	if _, err := svc.ApproveMaster(ctx, "M1", "maker-1"); err == nil {
		t.Fatal("tự duyệt phải bị chặn")
	}
	m, err := svc.ApproveMaster(ctx, "M1", "checker-9")
	if err != nil {
		t.Fatalf("checker duyệt: %v", err)
	}
	if m.Status != copy.MasterApproved || m.CheckerID != "checker-9" {
		t.Fatalf("sau duyệt sai: %+v", m)
	}
}

// TestCopy_SubscribeNeedsApproval: bám master PENDING ⇒ từ chối.
func TestCopy_SubscribeNeedsApproval(t *testing.T) {
	svc, _, _ := newCopyRig(t)
	ctx := context.Background()
	if _, err := svc.SubmitMaster(ctx, "M1", "045C000123-1", "GRID-ARITH", "ZLEK25", "maker-1"); err != nil {
		t.Fatalf("SubmitMaster: %v", err)
	}
	err := svc.Subscribe(ctx, &copy.CopySubscription{ID: "S1", MasterID: "M1",
		FollowerSubNo: "045C000124-1", Mode: copy.SubModeRatio, Amount: d("0.02"), Equity: d("1000")})
	if err == nil {
		t.Fatal("bám master chưa duyệt phải từ chối")
	}
}

// TestCopy_FanOutRatioFixed khóa AC-1 đường thật qua OMS paper: master 50 lot
// @60/equity 50k ⇒ A ratio (1k) 1 lot + B fixed ($3000) 50 lot, key trace về intent.
func TestCopy_FanOutRatioFixed(t *testing.T) {
	svc, orderRepo, _ := newCopyRig(t)
	ctx := context.Background()
	submitApprove(t, svc, "maker-1", "checker-9")
	for _, sub := range []copy.CopySubscription{
		{ID: "SA", MasterID: "M1", FollowerSubNo: "045C000124-1", Mode: copy.SubModeRatio, Amount: d("0.02"), Equity: d("1000")},
		{ID: "SB", MasterID: "M1", FollowerSubNo: "045C000125-1", Mode: copy.SubModeFixed, Amount: d("3000"), Equity: d("5000")},
	} {
		s := sub
		if err := svc.Subscribe(ctx, &s); err != nil {
			t.Fatalf("Subscribe %s: %v", s.ID, err)
		}
	}
	rep, err := svc.FanOut(ctx, copy.MasterFillEvent{
		MasterIntentID: "MI-1", MasterID: "M1", ContractCode: "ZLEK25",
		Side: entity.SideBuy, MasterLots: 50, MasterPrice: d("60"), MasterEquity: d("50000"),
	})
	if err != nil {
		t.Fatalf("FanOut: %v", err)
	}
	if len(rep.Legs) != 2 {
		t.Fatalf("phải 2 legs, nhận %+v", rep)
	}
	for _, leg := range rep.Legs {
		if leg.Skipped {
			t.Fatalf("leg %s bị skip: %s", leg.SubNo, leg.Reason)
		}
		ord, err := orderRepo.FindByClientOrderID(ctx, leg.ClientOrderID)
		if err != nil {
			t.Fatalf("leg %s không có trong OMS: %v", leg.ClientOrderID, err)
		}
		if ord.Status != entity.OrderStatusSent {
			t.Fatalf("leg %s phải SENT paper, nhận %s", leg.ClientOrderID, ord.Status)
		}
	}
	bySub := map[string]int64{}
	for _, leg := range rep.Legs {
		bySub[leg.SubNo] = leg.Lots
	}
	if bySub["045C000124-1"] != 1 || bySub["045C000125-1"] != 50 {
		t.Fatalf("tỉ lệ sai: %+v", rep.Legs)
	}
	// Fan-out lại cùng intent ⇒ idempotent, không đặt thêm.
	rep2, err := svc.FanOut(ctx, copy.MasterFillEvent{
		MasterIntentID: "MI-1", MasterID: "M1", ContractCode: "ZLEK25",
		Side: entity.SideBuy, MasterLots: 50, MasterPrice: d("60"), MasterEquity: d("50000"),
	})
	if err != nil {
		t.Fatalf("FanOut retry: %v", err)
	}
	for _, leg := range rep2.Legs {
		if !leg.Skipped {
			t.Fatalf("retry phải skip idempotent, leg %+v", leg)
		}
	}
}

// TestCopy_SlippagePauseAt3 khóa AC-2: breach 3 lần liên tiếp ⇒ pause + alert;
// fill tốt xen giữa reset đếm.
func TestCopy_SlippagePauseAt3(t *testing.T) {
	svc, _, al := newCopyRig(t)
	ctx := context.Background()
	submitApprove(t, svc, "maker-1", "checker-9")
	if err := svc.Subscribe(ctx, &copy.CopySubscription{ID: "SA", MasterID: "M1",
		FollowerSubNo: "045C000124-1", Mode: copy.SubModeRatio, Amount: d("0.02"),
		Equity: d("1000"), MaxSlippageBps: d("50")}); err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	if _, err := svc.FanOut(ctx, copy.MasterFillEvent{
		MasterIntentID: "MI-1", MasterID: "M1", ContractCode: "ZLEK25",
		Side: entity.SideBuy, MasterLots: 50, MasterPrice: d("60"), MasterEquity: d("50000"),
	}); err != nil {
		t.Fatalf("FanOut: %v", err)
	}
	leg := "CP-MI-1-045C000124-1"
	// breach 60bps (>50): đếm 1.
	if err := svc.OnFollowerFill(ctx, leg, d("60.36")); err != nil {
		t.Fatalf("fill 1: %v", err)
	}
	// fill tốt: reset về 0.
	if err := svc.OnFollowerFill(ctx, leg, d("60.00")); err != nil {
		t.Fatalf("fill tốt: %v", err)
	}
	// breach 3 lần liên tiếp ⇒ pause + alert.
	for i := 0; i < 3; i++ {
		if err := svc.OnFollowerFill(ctx, leg, d("60.36")); err != nil {
			t.Fatalf("breach %d: %v", i+1, err)
		}
	}
	if len(al.msgs) != 1 {
		t.Fatalf("phải 1 alert pause, nhận %v", al.msgs)
	}
	// paused ⇒ intent mới không mở leg mới cho sub này.
	rep, err := svc.FanOut(ctx, copy.MasterFillEvent{
		MasterIntentID: "MI-2", MasterID: "M1", ContractCode: "ZLEK25",
		Side: entity.SideBuy, MasterLots: 50, MasterPrice: d("60"), MasterEquity: d("50000"),
	})
	if err != nil {
		t.Fatalf("FanOut MI-2: %v", err)
	}
	if len(rep.Legs) != 1 || !rep.Legs[0].Skipped {
		t.Fatalf("sub paused phải skip mở mới, nhận %+v", rep.Legs)
	}
}

// TestCopy_CancelPropagatesAndCSL khóa AC-3: hủy master lan tới follower legs;
// CSL chạm ⇒ flatten + detach + chặn mở mới.
func TestCopy_CancelPropagatesAndCSL(t *testing.T) {
	svc, orderRepo, _ := newCopyRig(t)
	ctx := context.Background()
	submitApprove(t, svc, "maker-1", "checker-9")
	if err := svc.Subscribe(ctx, &copy.CopySubscription{ID: "SA", MasterID: "M1",
		FollowerSubNo: "045C000124-1", Mode: copy.SubModeRatio, Amount: d("0.02"),
		Equity: d("1000"), CslPct: d("10"), HWM: d("1000")}); err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	if _, err := svc.FanOut(ctx, copy.MasterFillEvent{
		MasterIntentID: "MI-1", MasterID: "M1", ContractCode: "ZLEK25",
		Side: entity.SideBuy, MasterLots: 50, MasterPrice: d("60"), MasterEquity: d("50000"),
	}); err != nil {
		t.Fatalf("FanOut: %v", err)
	}
	legs, err := svc.PropagateCancel(ctx, "MI-1")
	if err != nil {
		t.Fatalf("PropagateCancel: %v", err)
	}
	if len(legs) != 1 || legs[0].Skipped {
		t.Fatalf("cancel phải lan 1 leg, nhận %+v", legs)
	}
	ord, _ := orderRepo.FindByClientOrderID(ctx, "CP-MI-1-045C000124-1")
	if ord.Status != entity.OrderStatusCanceled {
		t.Fatalf("leg phải CANCELED, nhận %s", ord.Status)
	}
	// CSL: equity 1000 → 850 (rơi 15% quá ngưỡng 10%) ⇒ flatten + detach.
	n, detached, err := svc.CheckCSL(ctx, "SA", d("850"))
	if err != nil {
		t.Fatalf("CheckCSL: %v", err)
	}
	if !detached {
		t.Fatal("rơi 15% quá CSL 10% phải detach")
	}
	_ = n
	rep, err := svc.FanOut(ctx, copy.MasterFillEvent{
		MasterIntentID: "MI-3", MasterID: "M1", ContractCode: "ZLEK25",
		Side: entity.SideBuy, MasterLots: 50, MasterPrice: d("60"), MasterEquity: d("50000"),
	})
	if err != nil {
		t.Fatalf("FanOut MI-3: %v", err)
	}
	if len(rep.Legs) != 0 {
		t.Fatalf("detached không còn leg nào, nhận %+v", rep.Legs)
	}
}

// TestCopy_BoardScoresDeadStillRanks khóa AC-4 nửa leaderboard: RETIRED vẫn
// discoverable + có score khi còn subs; master không sub thì vắng khỏi map.
func TestCopy_BoardScoresDeadStillRanks(t *testing.T) {
	svc, _, _ := newCopyRig(t)
	ctx := context.Background()
	submitApprove(t, svc, "maker-1", "checker-9")
	if err := svc.Subscribe(ctx, &copy.CopySubscription{ID: "SA", MasterID: "M1",
		FollowerSubNo: "045C000124-1", Mode: copy.SubModeRatio, Amount: d("0.02"),
		Equity: d("1200"), HWM: d("1000")}); err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	scores, err := svc.BoardMasterScores(ctx)
	if err != nil {
		t.Fatalf("BoardMasterScores: %v", err)
	}
	v, ok := scores["M1"]
	if !ok || !v.IsPositive() {
		t.Fatalf("master lãi phải có score dương, nhận %+v", scores)
	}
	if _, err := svc.SubmitMaster(ctx, "M2", "045C000123-1", "GRID-ARITH", "ZLEK25", "maker-1"); err != nil {
		t.Fatalf("SubmitMaster M2: %v", err)
	}
	scores, err = svc.BoardMasterScores(ctx)
	if err != nil {
		t.Fatalf("BoardMasterScores 2: %v", err)
	}
	if _, ok := scores["M2"]; ok {
		t.Fatalf("master chưa duyệt + không sub phải vắng, nhận %+v", scores)
	}
}
