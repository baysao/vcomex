package copy_test

import (
	"context"
	"strings"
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
		ContractCode: "ZLEK26", CommodityCode: "ZLE", ContractName: "Dau dau tuong K25",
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
	svc := copy.NewCopyService(stores, stores, stores, stores, placeUC, cancelUC, orderRepo,
		security.NewRBACGuard(nil), al, 1, 1)
	return svc, orderRepo, al
}

func submitApprove(t *testing.T, svc *copy.CopyService, maker, checker string) {
	t.Helper()
	ctx := context.Background()
	if _, err := svc.SubmitMaster(ctx, "M1", "045C000123-1", "GRID-ARITH", "ZLEK26", maker); err != nil {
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
	if _, err := svc.SubmitMaster(ctx, "M1", "045C000123-1", "GRID-ARITH", "ZLEK26", "maker-1"); err != nil {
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

// TestCopy_ListFollowerSubs khóa AC-1 16-08: rows của follower + totals
// decimal + paused đếm riêng + detached giấu + follower lạ rỗng.
func TestCopy_ListFollowerSubs(t *testing.T) {
	ctx := context.Background()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	contractRepo := inmemory.NewInMemoryContractRepository()
	orderRepo := inmemory.NewInMemoryOrderRepository()
	for _, subNo := range []string{"045C000123-1", "045C000124-1"} {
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
	placeUC := order.NewPlaceOrderUseCase(subRepo, contractRepo, orderRepo,
		copyAllowRisk{}, copyNoopGW{}, copyNopPub{})
	cancelUC := order.NewCancelOrderUseCase(orderRepo, copyNoopGW{}, copyNopPub{})
	stores := copy.NewMemStores()
	svc := copy.NewCopyService(stores, stores, stores, stores, placeUC, cancelUC, orderRepo,
		security.NewRBACGuard(nil), &copyAlerter{}, 1, 1)
	submitApprove(t, svc, "maker-1", "checker-9")
	if _, err := svc.SubmitMaster(ctx, "M2", "045C000123-1", "GRID-ARITH", "ZLEK26", "maker-1"); err != nil {
		t.Fatalf("SubmitMaster M2: %v", err)
	}
	if _, err := svc.ApproveMaster(ctx, "M2", "checker-9"); err != nil {
		t.Fatalf("ApproveMaster M2: %v", err)
	}
	sub := func(id, master, follower, mode, amount, equity string) {
		t.Helper()
		if err := svc.Subscribe(ctx, &copy.CopySubscription{ID: id, MasterID: master,
			FollowerSubNo: follower, Mode: copy.SubMode(mode),
			Amount: d(amount), Equity: d(equity)}); err != nil {
			t.Fatalf("Subscribe %s: %v", id, err)
		}
	}
	sub("S1", "M1", "045C000124-1", "RATIO", "0.02", "1000")
	sub("S2", "M2", "045C000124-1", "FIXED", "50", "2000")

	pause := func(id string, paused, detached bool) {
		t.Helper()
		s, err := stores.GetSub(ctx, id)
		if err != nil {
			t.Fatalf("GetSub %s: %v", id, err)
		}
		s.Paused, s.Detached = paused, detached
		if err := stores.UpdateSub(ctx, s); err != nil {
			t.Fatalf("UpdateSub %s: %v", id, err)
		}
	}
	pause("S2", true, false)

	rows, totals, err := svc.ListFollowerSubs(ctx, "045C000124-1")
	if err != nil {
		t.Fatalf("ListFollowerSubs: %v", err)
	}
	if len(rows) != 2 || totals.Active != 1 || totals.Paused != 1 {
		t.Fatalf("1 active + 1 paused kỳ vọng, nhận rows=%d totals=%+v", len(rows), totals)
	}
	if totals.EquityTotal.StringFixed(4) != "3000.0000" || totals.AmountTotal.StringFixed(4) != "50.0200" {
		t.Fatalf("totals sai: %+v", totals)
	}

	pause("S2", false, true)
	rows, totals, err = svc.ListFollowerSubs(ctx, "045C000124-1")
	if err != nil {
		t.Fatalf("sau detach: %v", err)
	}
	if len(rows) != 1 || totals.Active != 1 || totals.Paused != 0 {
		t.Fatalf("detach phải giấu, nhận rows=%d totals=%+v", len(rows), totals)
	}

	rows, totals, err = svc.ListFollowerSubs(ctx, "045C000125-9")
	if err != nil {
		t.Fatalf("follower lạ: %v", err)
	}
	if len(rows) != 0 || totals.Active != 0 || !totals.EquityTotal.IsZero() {
		t.Fatalf("follower lạ phải rỗng, nhận rows=%d totals=%+v", len(rows), totals)
	}
}

// TestCopy_SubscribeNeedsApproval: bám master PENDING ⇒ từ chối.
func TestCopy_SubscribeNeedsApproval(t *testing.T) {
	svc, _, _ := newCopyRig(t)
	ctx := context.Background()
	if _, err := svc.SubmitMaster(ctx, "M1", "045C000123-1", "GRID-ARITH", "ZLEK26", "maker-1"); err != nil {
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
		MasterIntentID: "MI-1", MasterID: "M1", ContractCode: "ZLEK26",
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
		MasterIntentID: "MI-1", MasterID: "M1", ContractCode: "ZLEK26",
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
		MasterIntentID: "MI-1", MasterID: "M1", ContractCode: "ZLEK26",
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
		MasterIntentID: "MI-2", MasterID: "M1", ContractCode: "ZLEK26",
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
		MasterIntentID: "MI-1", MasterID: "M1", ContractCode: "ZLEK26",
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
		MasterIntentID: "MI-3", MasterID: "M1", ContractCode: "ZLEK26",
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
	if _, err := svc.SubmitMaster(ctx, "M2", "045C000123-1", "GRID-ARITH", "ZLEK26", "maker-1"); err != nil {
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

// TestCopy_FIFORealizedPoints khóa AC-1 16-13: BUY 10 @1000, BUY 10 @1010,
// SELL 15 @1020 → realized 250 điểm, open còn 5 @1010; publish-lại không double.
func TestCopy_FIFORealizedPoints(t *testing.T) {
	svc, _, _ := newCopyRig(t)
	ctx := context.Background()
	submitApprove(t, svc, "maker-1", "checker-9")
	fill := func(intent, side string, lots int64, price string) {
		t.Helper()
		if _, err := svc.FanOut(ctx, copy.MasterFillEvent{MasterIntentID: intent,
			MasterID: "M1", ContractCode: "ZLEK26", Side: entity.OrderSide(side),
			MasterLots: lots, MasterPrice: d(price), MasterEquity: d("50000")}); err != nil {
			t.Fatalf("FanOut %s: %v", intent, err)
		}
	}
	fill("I1", "BUY", 10, "1000")
	fill("I2", "BUY", 10, "1010")
	fill("I3", "SELL", 15, "1020")
	mm, err := svc.MasterMetrics(ctx, "M1", 30)
	if err != nil {
		t.Fatalf("MasterMetrics: %v", err)
	}
	if mm.RealizedPoints.StringFixed(4) != "250.0000" {
		t.Fatalf("realized phải 250 điểm, nhận %s", mm.RealizedPoints.StringFixed(4))
	}
	if mm.Legs != 3 || mm.VolumeLots != 35 || mm.ActiveDays != 1 {
		t.Fatalf("legs/volume/days sai: %+v", mm)
	}
	if len(mm.Spark) != 1 || mm.Spark[0].StringFixed(4) != "250.0000" {
		t.Fatalf("spark sai: %+v", mm.Spark)
	}
	// Publish-lại I3: legs idempotent + realized không double.
	fill("I3", "SELL", 15, "1020")
	mm, err = svc.MasterMetrics(ctx, "M1", 30)
	if err != nil {
		t.Fatalf("metrics 2: %v", err)
	}
	if mm.RealizedPoints.StringFixed(4) != "250.0000" {
		t.Fatalf("publish-lại double-count: %s", mm.RealizedPoints.StringFixed(4))
	}
	// Master trống: zero-keys.
	mm, err = svc.MasterMetrics(ctx, "M9", 30)
	if err != nil || !mm.RealizedPoints.IsZero() || len(mm.Spark) != 0 || mm.Followers != 0 {
		t.Fatalf("master trống phải zero, nhận %+v %v", mm, err)
	}
}

// TestCopy_MasterProfile khóa AC-1/AC-2 16-11: validation + PRIVATE vắng
// discovery nhưng bám được + update maker-only + mine thấy PENDING.
func TestCopy_MasterProfile(t *testing.T) {
	svc, _, _ := newCopyRig(t)
	ctx := context.Background()
	bad := []struct {
		name, nick, intro, vis string
	}{
		{"nick-1-ký-tự", "A", "", ""},
		{"nick-33", "012345678901234567890123456789012", "", ""},
		{"intro-501", "Ok", strings.Repeat("x", 501), ""},
		{"vis-lạ", "Ok", "", "HIDDEN"},
	}
	for _, c := range bad {
		if _, err := svc.SubmitMasterProfile(ctx, "MX-"+c.name, "045C000123-1", "S", "ZLEK26",
			c.nick, c.intro, copy.MasterVisibility(c.vis), "maker-1"); err == nil {
			t.Fatalf("%s phải 400-validation", c.name)
		}
	}
	m, err := svc.SubmitMasterProfile(ctx, "MP1", "045C000123-1", "S", "ZLEK26",
		"ProTrader", "day-trading SI", copy.MasterPrivate, "maker-1")
	if err != nil {
		t.Fatalf("submit PRIVATE: %v", err)
	}
	if m.Status != copy.MasterPending || m.Visibility != copy.MasterPrivate {
		t.Fatalf("submit sai: %+v", m)
	}
	if _, err := svc.ApproveMaster(ctx, "MP1", "checker-9"); err != nil {
		t.Fatalf("approve: %v", err)
	}
	disc, err := svc.ListDiscoverable(ctx)
	if err != nil {
		t.Fatalf("discoverable: %v", err)
	}
	for _, v := range disc {
		if v.ID == "MP1" {
			t.Fatalf("PRIVATE phải vắng discovery")
		}
	}
	// PRIVATE + APPROVED vẫn bám được (id là lời mời).
	if err := svc.Subscribe(ctx, &copy.CopySubscription{ID: "SP1", MasterID: "MP1",
		FollowerSubNo: "045C000124-1", Mode: copy.SubModeRatio, Amount: d("0.01")}); err != nil {
		t.Fatalf("bám PRIVATE: %v", err)
	}
	// Update: maker được, người khác không.
	if _, err := svc.UpdateMasterProfile(ctx, "MP1", "maker-1", "Pro2", "", copy.MasterPublic); err != nil {
		t.Fatalf("maker update: %v", err)
	}
	if _, err := svc.UpdateMasterProfile(ctx, "MP1", "checker-9", "Hijack", "", copy.MasterPublic); err == nil {
		t.Fatal("người khác sửa hồ sơ phải chặn")
	}
	// Mine: owner thấy PENDING của mình.
	if _, err := svc.SubmitMaster(ctx, "MP2", "045C000123-1", "S", "ZLEK26", "maker-1"); err != nil {
		t.Fatalf("submit MP2: %v", err)
	}
	mine, err := svc.ListOwnerMasters(ctx, "045C000123-1")
	if err != nil {
		t.Fatalf("mine: %v", err)
	}
	seen := map[string]bool{}
	for _, v := range mine {
		seen[v.ID] = true
	}
	if !seen["MP1"] || !seen["MP2"] {
		t.Fatalf("mine thiếu: %+v", mine)
	}
	mine, err = svc.ListOwnerMasters(ctx, "045C000124-1")
	if err != nil || len(mine) != 0 {
		t.Fatalf("owner khác phải rỗng, nhận %+v %v", mine, err)
	}
}
