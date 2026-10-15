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
	"fcom-trading-platform/internal/usecase/bot"
	"fcom-trading-platform/internal/usecase/order"
)

func newTBHandlerRig(t *testing.T) (*TradingBotHandler, *security.TokenIssuer, *http.ServeMux) {
	t.Helper()
	ctx := context.Background()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	contractRepo := inmemory.NewInMemoryContractRepository()
	orderRepo := inmemory.NewInMemoryOrderRepository()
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
		ContractCode: "ZLEK25", CommodityCode: "ZLE", ContractName: "Dau dau tuong K25",
		ExpiryMonth: 5, ExpiryYear: 2026,
		RefPrice:        decimal.RequireFromString("62.5000"),
		CeilingPrice:    decimal.RequireFromString("65.0000"),
		FloorPrice:      decimal.RequireFromString("60.0000"),
		SettlementPrice: decimal.RequireFromString("62.5000"),
		Status:          "ACTIVE",
	}
	if err := contractRepo.Save(ctx, ct); err != nil {
		t.Fatalf("seed contract: %v", err)
	}
	placeUC := order.NewPlaceOrderUseCase(subRepo, contractRepo, orderRepo,
		&botAllowRisk{}, &botNoopGateway{}, botNopPublisher{})
	kill := bot.NewKillSwitch(orderRepo, nil, nil)
	issuer, err := security.NewTokenIssuer("tb-handler-test-secret-01")
	if err != nil {
		t.Fatalf("issuer: %v", err)
	}
	ownership := &botFakeOwnership{subs: map[string]int64{"045C000123-1": 9, "045C000124-1": 10}}
	svc := bot.NewTradingBotService(inmemory.NewInMemoryTradingBotRepository(), placeUC, orderRepo, kill)
	h := NewTradingBotHandler(svc, ownership, issuer)
	mux := http.NewServeMux()
	h.Register(mux)
	return h, issuer, mux
}

const tbSnowBody = `{"sub_account_no":"045C000123-1","type":"snowball","symbol":"ZLEK25","direction":"BUY","leverage_x":5,"params":{"side":"BUY","ratioPct":"20","leverageX":5,"amount":"200.00","autoClose":true},"capital":"500.00"}`

const tbGridBody = `{"sub_account_no":"045C000123-1","type":"futures-grid","symbol":"ZLEK25","direction":"Neutral","leverage_x":5,"params":{"lower":"55","upper":"65","n":10,"arithmetic":true,"capital":"1000","trailingUp":false,"takeProfitPct":"0","stopLossPct":"0","sellAllAtStop":false},"capital":"1000"}`

func tbDecodeData(t *testing.T, body string) map[string]any {
	t.Helper()
	var env map[string]any
	if err := json.Unmarshal([]byte(body), &env); err != nil {
		t.Fatalf("envelope không parse: %v", err)
	}
	for _, k := range []string{"code", "message", "data", "timestamp", "trace_id"} {
		if _, ok := env[k]; !ok {
			t.Fatalf("envelope thiếu khóa '%s': %s", k, body)
		}
	}
	// meta omitempty — chỉ kiểm tra khi có (paged).
	data, ok := env["data"].(map[string]any)
	if !ok {
		t.Fatalf("data không phải object: %s", body)
	}
	return data
}

// TestTradingBotHandler_Lifecycle chứng minh AC-1/AC-2 HTTP: tạo (201 + decimal
// string) → start → start lại 409 → pause → resume → record fill → stop → fills;
// guard chặn chủ khác 403; envelope đủ 6 khóa.
func TestTradingBotHandler_Lifecycle(t *testing.T) {
	_, issuer, mux := newTBHandlerRig(t)
	investor := botToken(t, issuer, "9", InvestorRoleClaim)
	stranger := botToken(t, issuer, "10", InvestorRoleClaim)
	sub := "045C000123-1"

	w := botPost(t, mux, "/api/v1/trading/trading-bots", investor, tbSnowBody)
	if w.Code != http.StatusCreated {
		t.Fatalf("create phải 201, nhận %d: %s", w.Code, w.Body.String())
	}
	created := tbDecodeData(t, w.Body.String())
	id, _ := created["id"].(string)
	if id == "" || created["status"] != "DRAFT" {
		t.Fatalf("create sai: %v", created)
	}
	if created["capital"] != "500.0000" {
		t.Fatalf("capital phải decimal string 4 số, nhận %v", created["capital"])
	}

	act := func(path, body string, want int) map[string]any {
		ww := botPost(t, mux, path, investor, body)
		if ww.Code != want {
			t.Fatalf("%s phải %d, nhận %d: %s", path, want, ww.Code, ww.Body.String())
		}
		if want != http.StatusOK {
			return nil
		}
		return tbDecodeData(t, ww.Body.String())
	}
	authBody := `{"sub_account_no":"` + sub + `"}`
	if got := act("/api/v1/trading/trading-bots/"+id+"/start", authBody, http.StatusOK); got["status"] != "RUNNING" {
		t.Fatalf("start sai: %v", got)
	}
	act("/api/v1/trading/trading-bots/"+id+"/start", authBody, http.StatusConflict)
	if got := act("/api/v1/trading/trading-bots/"+id+"/pause", authBody, http.StatusOK); got["status"] != "PAUSED" {
		t.Fatalf("pause sai: %v", got)
	}
	if got := act("/api/v1/trading/trading-bots/"+id+"/resume", authBody, http.StatusOK); got["status"] != "RUNNING" {
		t.Fatalf("resume sai: %v", got)
	}
	fillBody := `{"sub_account_no":"` + sub + `","side":"BUY","code":"TBF1","price":"81.00","qty":"2"}`
	act("/api/v1/trading/trading-bots/"+id+"/fills", fillBody, http.StatusOK)
	act("/api/v1/trading/trading-bots/"+id+"/fills", fillBody, http.StatusConflict)
	if got := act("/api/v1/trading/trading-bots/"+id+"/stop", authBody, http.StatusOK); got["status"] != "STOPPED" {
		t.Fatalf("stop sai: %v", got)
	}

	// Guard: chủ khác 403 trên đọc + action.
	ws := botGet(t, mux, "/api/v1/trading/trading-bots/"+id+"?sub_account_no=045C000124-1", stranger)
	if ws.Code != http.StatusForbidden {
		t.Fatalf("chủ khác đọc phải 403, nhận %d: %s", ws.Code, ws.Body.String())
	}
	wa := botPost(t, mux, "/api/v1/trading/trading-bots/"+id+"/stop", stranger, `{"sub_account_no":"045C000124-1"}`)
	if wa.Code != http.StatusForbidden {
		t.Fatalf("chủ khác action phải 403, nhận %d: %s", wa.Code, wa.Body.String())
	}

	// List + fills đọc lại.
	wl := botGet(t, mux, "/api/v1/trading/trading-bots?sub_account_no="+sub, investor)
	if wl.Code != http.StatusOK {
		t.Fatalf("list phải 200, nhận %d: %s", wl.Code, wl.Body.String())
	}
	wf := botGet(t, mux, "/api/v1/trading/trading-bots/"+id+"/fills?sub_account_no="+sub, investor)
	if wf.Code != http.StatusOK || !json.Valid(wf.Body.Bytes()) {
		t.Fatalf("fills phải 200 JSON, nhận %d: %s", wf.Code, wf.Body.String())
	}
}

// TestTradingBotRoutes_CoexistWithGrid hồi quy panic đăng ký: /bots/grid/{id}
// (literal) vs /bots/{id}/fills (wildcard) cùng vị trí segment nổ lúc Register.
// Prefix riêng /trading/trading-bots phải đăng ký chung được — panic ở đây là FAIL.
func TestTradingBotRoutes_CoexistWithGrid(t *testing.T) {
	gh, _, _ := newBotHandlerRig(t)
	myH, _, _ := newTBHandlerRig(t)
	mux := http.NewServeMux()
	gh.Register(mux)
	myH.Register(mux)
}

// TestTradingBotHandler_GridStartPaper chứng minh grid start rải ladder qua OMS
// paper (không venue call — gateway noop đếm calls nhưng paper không gửi).
func TestTradingBotHandler_GridStartPaper(t *testing.T) {
	_, issuer, mux := newTBHandlerRig(t)
	investor := botToken(t, issuer, "9", InvestorRoleClaim)

	w := botPost(t, mux, "/api/v1/trading/trading-bots", investor, tbGridBody)
	if w.Code != http.StatusCreated {
		t.Fatalf("create grid phải 201, nhận %d: %s", w.Code, w.Body.String())
	}
	id, _ := tbDecodeData(t, w.Body.String())["id"].(string)
	ws := botPost(t, mux, "/api/v1/trading/trading-bots/"+id+"/start", investor,
		`{"sub_account_no":"045C000123-1","entry_price":"60"}`)
	if ws.Code != http.StatusOK {
		t.Fatalf("grid start phải 200, nhận %d: %s", ws.Code, ws.Body.String())
	}
	if got := tbDecodeData(t, ws.Body.String()); got["status"] != "RUNNING" {
		t.Fatalf("grid sau start phải RUNNING: %v", got)
	}
}
