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
		`{"master_id":"M1","owner_sub_no":"045C000123-1","strategy_id":"GRID-ARITH","symbol":"ZLEK26"}`)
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
		`{"master_intent_id":"MI-1","master_id":"M1","owner_sub_no":"045C000123-1","contract_code":"ZLEK26","side":"BUY","master_lots":50,"master_price":"60","master_equity":"50000"}`)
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

// TestCopyHandler_MySubscriptions khóa AC-1 16-08 qua HTTP: đọc subs của
// follower + totals string + guard gộp 403 + 401/400.
func TestCopyHandler_MySubscriptions(t *testing.T) {
	stores := copy.NewMemStores()
	h, issuer, _ := newCopyHandlerRig(t, stores)
	mux := http.NewServeMux()
	h.Register(mux)
	maker := botToken(t, issuer, "9", InvestorRoleClaim)
	checker := botToken(t, issuer, "7", InvestorRoleClaim)
	followerA := botToken(t, issuer, "8", InvestorRoleClaim)

	w := botPost(t, mux, "/api/v1/trading/copy/masters", maker,
		`{"master_id":"M1","owner_sub_no":"045C000123-1","strategy_id":"S","symbol":"ZLEK26"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("submit: %d %s", w.Code, w.Body.String())
	}
	w = botPost(t, mux, "/api/v1/trading/copy/masters/M1/approve", checker, `{}`)
	if w.Code != http.StatusOK {
		t.Fatalf("approve: %d %s", w.Code, w.Body.String())
	}
	w = botPost(t, mux, "/api/v1/trading/copy/subscriptions", followerA,
		`{"master_id":"M1","follower_sub_no":"045C000124-1","mode":"RATIO","amount":"0.02","equity":"1000"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("subscribe: %d %s", w.Code, w.Body.String())
	}

	w = botGet(t, mux, "/api/v1/trading/copy/subscriptions?follower_sub_no=045C000124-1", followerA)
	if w.Code != http.StatusOK {
		t.Fatalf("my subs: %d %s", w.Code, w.Body.String())
	}
	var got struct {
		Data struct {
			Subs []struct {
				SubID    string `json:"sub_id"`
				MasterID string `json:"master_id"`
				Mode     string `json:"mode"`
				Amount   string `json:"amount"`
				Equity   string `json:"equity"`
			} `json:"subs"`
			Totals struct {
				Active      int    `json:"active"`
				Paused      int    `json:"paused"`
				EquityTotal string `json:"equity_total"`
				AmountTotal string `json:"amount_total"`
			} `json:"totals"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(got.Data.Subs) != 1 || got.Data.Subs[0].MasterID != "M1" || got.Data.Subs[0].Amount != "0.0200" {
		t.Fatalf("rows sai: %+v", got.Data.Subs)
	}
	if got.Data.Totals.Active != 1 || got.Data.Totals.Paused != 0 ||
		got.Data.Totals.EquityTotal != "1000.0000" || got.Data.Totals.AmountTotal != "0.0200" {
		t.Fatalf("totals sai: %+v", got.Data.Totals)
	}

	// Sub người khác ⇒ 403 (gộp enumeration, không 404 riêng).
	w = botGet(t, mux, "/api/v1/trading/copy/subscriptions?follower_sub_no=045C000126-1", followerA)
	if w.Code != http.StatusForbidden {
		t.Fatalf("sub lạ phải 403, nhận %d %s", w.Code, w.Body.String())
	}
	// Thiếu token ⇒ 401; thiếu param ⇒ 400.
	w = botGet(t, mux, "/api/v1/trading/copy/subscriptions?follower_sub_no=045C000124-1", "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("thiếu token phải 401, nhận %d", w.Code)
	}
	w = botGet(t, mux, "/api/v1/trading/copy/subscriptions", followerA)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("thiếu param phải 400, nhận %d %s", w.Code, w.Body.String())
	}
}

// TestCopyHandler_MasterProfile khóa AC-1/AC-2 16-11 qua HTTP: submit hồ sơ,
// validation 400, trùng 409, mine thấy PENDING, leaderboard giấu PRIVATE.
func TestCopyHandler_MasterProfile(t *testing.T) {
	stores := copy.NewMemStores()
	h, issuer, _ := newCopyHandlerRig(t, stores)
	mux := http.NewServeMux()
	h.Register(mux)
	maker := botToken(t, issuer, "9", InvestorRoleClaim)
	checker := botToken(t, issuer, "7", InvestorRoleClaim)

	w := botPost(t, mux, "/api/v1/trading/copy/masters", maker,
		`{"master_id":"MP1","owner_sub_no":"045C000123-1","strategy_id":"S","symbol":"ZLEK26","nickname":"ProTrader","intro":"day-trading","visibility":"PRIVATE"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("submit profile: %d %s", w.Code, w.Body.String())
	}
	w = botPost(t, mux, "/api/v1/trading/copy/masters", maker,
		`{"master_id":"MP2","owner_sub_no":"045C000123-1","symbol":"ZLEK26","nickname":"A"}`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("nickname 1 ký tự phải 400, nhận %d %s", w.Code, w.Body.String())
	}
	w = botPost(t, mux, "/api/v1/trading/copy/masters", maker,
		`{"master_id":"MP1","owner_sub_no":"045C000123-1","symbol":"ZLEK26"}`)
	if w.Code != http.StatusConflict {
		t.Fatalf("trùng phải 409, nhận %d %s", w.Code, w.Body.String())
	}

	// Mine của owner thấy PENDING + đủ shape-keys.
	w = botGet(t, mux, "/api/v1/trading/copy/masters/mine?owner_sub_no=045C000123-1", maker)
	if w.Code != http.StatusOK {
		t.Fatalf("mine: %d %s", w.Code, w.Body.String())
	}
	var mine struct {
		Data struct {
			Masters []map[string]any `json:"masters"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &mine); err != nil {
		t.Fatalf("mine decode: %v", err)
	}
	if len(mine.Data.Masters) != 1 {
		t.Fatalf("mine phải 1 (kể PENDING), nhận %v", mine.Data.Masters)
	}
	row := mine.Data.Masters[0]
	if row["nickname"] != "ProTrader" || row["visibility"] != "PRIVATE" || row["intro"] != "day-trading" {
		t.Fatalf("mine thiếu hồ sơ: %v", row)
	}
	// Sub lạ hỏi mine của người khác ⇒ 403.
	stranger := botToken(t, issuer, "8", InvestorRoleClaim)
	w = botGet(t, mux, "/api/v1/trading/copy/masters/mine?owner_sub_no=045C000123-1", stranger)
	if w.Code != http.StatusForbidden {
		t.Fatalf("mine lạ phải 403, nhận %d", w.Code)
	}

	// Duyệt xong PRIVATE vẫn vắng discovery + leaderboard.
	w = botPost(t, mux, "/api/v1/trading/copy/masters/MP1/approve", checker, `{}`)
	if w.Code != http.StatusOK {
		t.Fatalf("approve: %d %s", w.Code, w.Body.String())
	}
	w = botGet(t, mux, "/api/v1/trading/copy/leaderboard", maker)
	var board struct {
		Data struct {
			Masters []map[string]any `json:"masters"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &board); err != nil {
		t.Fatalf("board decode: %v", err)
	}
	if len(board.Data.Masters) != 0 {
		t.Fatalf("PRIVATE phải vắng leaderboard, nhận %v", board.Data.Masters)
	}
	// Bám trực tiếp bằng id vẫn 200 (id là lời mời).
	w = botPost(t, mux, "/api/v1/trading/copy/subscriptions", stranger,
		`{"master_id":"MP1","follower_sub_no":"045C000124-1","mode":"RATIO","amount":"0.01"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("bám PRIVATE phải 200, nhận %d %s", w.Code, w.Body.String())
	}
}

// TestCopyHandler_LeaderboardMetrics khóa AC-2 16-13 qua HTTP: 8 keys metric
// mới + zero-defaults + followers/AUM từ subs thật.
func TestCopyHandler_LeaderboardMetrics(t *testing.T) {
	stores := copy.NewMemStores()
	h, issuer, _ := newCopyHandlerRig(t, stores)
	mux := http.NewServeMux()
	h.Register(mux)
	maker := botToken(t, issuer, "9", InvestorRoleClaim)
	checker := botToken(t, issuer, "7", InvestorRoleClaim)
	followerA := botToken(t, issuer, "8", InvestorRoleClaim)

	w := botPost(t, mux, "/api/v1/trading/copy/masters", maker,
		`{"master_id":"M1","owner_sub_no":"045C000123-1","strategy_id":"S","symbol":"ZLEK26"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("submit: %d %s", w.Code, w.Body.String())
	}
	w = botPost(t, mux, "/api/v1/trading/copy/masters/M1/approve", checker, `{}`)
	if w.Code != http.StatusOK {
		t.Fatalf("approve: %d %s", w.Code, w.Body.String())
	}
	w = botPost(t, mux, "/api/v1/trading/copy/subscriptions", followerA,
		`{"master_id":"M1","follower_sub_no":"045C000124-1","mode":"RATIO","amount":"0.02","equity":"1000"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("subscribe: %d %s", w.Code, w.Body.String())
	}
	w = botGet(t, mux, "/api/v1/trading/copy/leaderboard", maker)
	var board struct {
		Data struct {
			Masters []map[string]any `json:"masters"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &board); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(board.Data.Masters) != 1 {
		t.Fatalf("phải 1 master, nhận %v", board.Data.Masters)
	}
	row := board.Data.Masters[0]
	for _, k := range []string{"realized_points_30d", "legs_30d", "volume_lots_30d",
		"active_days_30d", "win_rate_30d", "mdd_points_30d", "followers", "aum", "spark"} {
		if _, ok := row[k]; !ok {
			t.Fatalf("thiếu key %s: %v", k, row)
		}
	}
	if row["realized_points_30d"] != "0.0000" || row["legs_30d"] != float64(0) {
		t.Fatalf("master chưa fill phải zero: %v", row)
	}
	if row["followers"] != float64(1) || row["aum"] != "1000.0000" {
		t.Fatalf("followers/AUM sai: %v", row)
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
		&botAllowRisk{}, &botNoopGateway{}, botNopPublisher{})
	cancelUC := order.NewCancelOrderUseCase(orderRepo, &botNoopGateway{}, botNopPublisher{})
	svc := copy.NewCopyService(stores, stores, stores, stores, placeUC, cancelUC, orderRepo,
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
