package http

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/security"
	"fcom-trading-platform/internal/usecase/copy"
	"fcom-trading-platform/internal/usecase/order"
)

// TestCopyHandler_EndToEnd chứng minh AC-1/AC-4 qua HTTP paper: submit (PENDING
// giấu) → tự duyệt 403 → checker duyệt → bám → publish nở legs → settle
// chỉ-khi-lãi. Tái dùng harness bot_handler_test (fake ownership/token/post).
func TestCopyHandler_EndToEnd(t *testing.T) {
	stores := copy.NewMemStores()
	h, issuer, _ := newCopyHandlerRig(t, stores)
	mux := http.NewServeMux()
	h.Register(mux)
	maker := botToken(t, issuer, "9", InvestorRoleClaim)
	checker := botToken(t, issuer, "7", InvestorRoleClaim)
	followerA := botToken(t, issuer, "8", InvestorRoleClaim)

	w := botPost(t, mux, "/api/v1/trading/copy/masters", maker,
		`{"master_id":"M1","owner_sub_no":"045C000123-1","strategy_id":"GRID-ARITH","symbol":"ZLEK25"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("submit: %d %s", w.Code, w.Body.String())
	}
	w = botGet(t, mux, "/api/v1/trading/copy/masters", maker)
	var list struct {
		Data struct {
			Masters []map[string]any `json:"masters"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list.Data.Masters) != 0 {
		t.Fatalf("PENDING phải giấu, nhận %v", list.Data.Masters)
	}
	// Tự duyệt ⇒ 403.
	w = botPost(t, mux, "/api/v1/trading/copy/masters/M1/approve", maker, `{}`)
	if w.Code != http.StatusForbidden {
		t.Fatalf("tự duyệt phải 403, nhận %d %s", w.Code, w.Body.String())
	}
	w = botPost(t, mux, "/api/v1/trading/copy/masters/M1/approve", checker, `{}`)
	if w.Code != http.StatusOK {
		t.Fatalf("checker duyệt: %d %s", w.Code, w.Body.String())
	}
	w = botGet(t, mux, "/api/v1/trading/copy/masters", maker)
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil {
		t.Fatalf("list 2: %v", err)
	}
	if len(list.Data.Masters) != 1 {
		t.Fatalf("APPROVED phải discoverable, nhận %v", list.Data.Masters)
	}

	// Kẻ lạ bám sub người khác ⇒ 403.
	w = botPost(t, mux, "/api/v1/trading/copy/subscriptions", followerA,
		`{"master_id":"M1","follower_sub_no":"045C000126-1","mode":"RATIO","amount":"0.02","equity":"1000"}`)
	if w.Code != http.StatusForbidden {
		t.Fatalf("bám sub lạ phải 403, nhận %d", w.Code)
	}
	w = botPost(t, mux, "/api/v1/trading/copy/subscriptions", followerA,
		`{"master_id":"M1","follower_sub_no":"045C000124-1","mode":"RATIO","amount":"0.02","equity":"1000"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("subscribe A: %d %s", w.Code, w.Body.String())
	}
	followerB := botToken(t, issuer, "6", InvestorRoleClaim)
	w = botPost(t, mux, "/api/v1/trading/copy/subscriptions", followerB,
		`{"master_id":"M1","follower_sub_no":"045C000126-1","mode":"FIXED","amount":"3000","equity":"5000"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("subscribe B: %d %s", w.Code, w.Body.String())
	}

	w = botPost(t, mux, "/api/v1/trading/copy/publish", maker,
		`{"master_intent_id":"MI-1","master_id":"M1","owner_sub_no":"045C000123-1","contract_code":"ZLEK25","side":"BUY","master_lots":50,"master_price":"60","master_equity":"50000"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("publish: %d %s", w.Code, w.Body.String())
	}
	var pub struct {
		Data struct {
			Legs []struct {
				SubNo   string `json:"sub_no"`
				Lots    int64  `json:"lots"`
				Skipped bool   `json:"skipped"`
				Reason  string `json:"reason"`
			} `json:"legs"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &pub); err != nil {
		t.Fatalf("publish decode: %v", err)
	}
	bySub := map[string]int64{}
	for _, leg := range pub.Data.Legs {
		if leg.Skipped {
			t.Fatalf("leg %s skip: %s", leg.SubNo, leg.Reason)
		}
		bySub[leg.SubNo] = leg.Lots
	}
	if bySub["045C000124-1"] != 1 || bySub["045C000126-1"] != 50 {
		t.Fatalf("tỉ lệ sai: %+v", pub.Data.Legs)
	}

	// Settle lần 1 (HWM 0 → lãi 1200 ⇒ pay 120), lần 2 cùng net ⇒ pay 0.
	w = botPost(t, mux, "/api/v1/trading/copy/settle", followerA,
		`{"master_id":"M1","follower_sub_no":"045C000124-1","net":"1200"}`)
	var st struct {
		Data struct {
			Payout string `json:"payout"`
			NewHWM string `json:"new_hwm"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &st); err != nil {
		t.Fatalf("settle decode: %v", err)
	}
	if st.Data.Payout != "120.0000" || st.Data.NewHWM != "1200.0000" {
		t.Fatalf("settle 1 sai: %+v (%d)", st.Data, w.Code)
	}
	w = botPost(t, mux, "/api/v1/trading/copy/settle", followerA,
		`{"master_id":"M1","follower_sub_no":"045C000124-1","net":"1200"}`)
	if err := json.Unmarshal(w.Body.Bytes(), &st); err != nil {
		t.Fatalf("settle 2 decode: %v", err)
	}
	if st.Data.Payout != "0.0000" {
		t.Fatalf("không lãi mới phải pay 0, nhận %+v", st.Data)
	}

	// Leaderboard: master lãi (equity 1200 > HWM sau settle tay ở service —
	// ở đây sub.Equity vẫn 1000 từ subscribe nên score tính từ state hiện
	// tại) phải xuất hiện kèm score; PENDING giấu ở list nhưng leaderboard
	// chỉ liệt kê discoverable nên cùng tập.
	w = botGet(t, mux, "/api/v1/trading/copy/leaderboard", maker)
	if w.Code != http.StatusOK {
		t.Fatalf("leaderboard: %d %s", w.Code, w.Body.String())
	}
	var board struct {
		Data struct {
			Masters []map[string]any `json:"masters"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &board); err != nil {
		t.Fatalf("leaderboard decode: %v", err)
	}
	if len(board.Data.Masters) != 1 {
		t.Fatalf("leaderboard phải 1 master discoverable, nhận %v", board.Data.Masters)
	}
	if board.Data.Masters[0]["master_id"] != "M1" {
		t.Fatalf("leaderboard sai master: %v", board.Data.Masters[0])
	}
	if _, ok := board.Data.Masters[0]["score"]; !ok {
		t.Fatalf("leaderboard thiếu score: %v", board.Data.Masters[0])
	}
}

func newCopyHandlerRig(t *testing.T, stores *copy.MemStores) (*CopyHandler, *security.TokenIssuer, *inmemory.InMemoryOrderRepository) {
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
		&botAllowRisk{}, &botNoopGateway{}, botNopPublisher{})
	cancelUC := order.NewCancelOrderUseCase(orderRepo, &botNoopGateway{}, botNopPublisher{})
	svc := copy.NewCopyService(stores, stores, stores, placeUC, cancelUC, orderRepo,
		security.NewRBACGuard(nil), nil, 1, 1)
	issuer, err := security.NewTokenIssuer("copy-handler-test-secret-01")
	if err != nil {
		t.Fatalf("issuer: %v", err)
	}
	ownership := &botFakeOwnership{subs: map[string]int64{
		"045C000123-1": 9, "045C000124-1": 8, "045C000125-1": 7, "045C000126-1": 6,
	}}
	return NewCopyHandler(svc, ownership, issuer), issuer, orderRepo
}
