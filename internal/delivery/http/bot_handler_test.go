package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/security"
	"fcom-trading-platform/internal/usecase/bot"
	"fcom-trading-platform/internal/usecase/order"
)

type botFakeOwnership struct {
	subs map[string]int64
}

func (f *botFakeOwnership) FindOwnershipBySubAccount(ctx context.Context, sub string) (*port.InvestorOwnershipRecord, error) {
	uid, ok := f.subs[sub]
	if !ok {
		return nil, port.ErrInvestorOwnershipNotFound
	}
	return &port.InvestorOwnershipRecord{UserID: uid, CustomerID: "CUS-1"}, nil
}

func newBotHandlerRig(t *testing.T) (*BotHandler, *security.TokenIssuer, *inmemory.InMemoryOrderRepository) {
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
		ContractCode: "ZLEK26", CommodityCode: "ZLE", ContractName: "Dầu đậu tương K25",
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
	issuer, err := security.NewTokenIssuer("bot-handler-test-secret-01")
	if err != nil {
		t.Fatalf("issuer: %v", err)
	}
	ownership := &botFakeOwnership{subs: map[string]int64{"045C000123-1": 9}}
	h := NewBotHandler(placeUC, orderRepo, kill, ownership, issuer)
	return h, issuer, orderRepo
}

type botAllowRisk struct{}

func (botAllowRisk) ValidatePreTradeRisk(_ context.Context, _ *entity.Order, _ *entity.SubAccount, _ *entity.Contract) error {
	return nil
}

type botNoopGateway struct{ calls int }

func (g *botNoopGateway) SendNewOrderSingle(ctx context.Context, ord *entity.Order) (string, error) {
	g.calls++
	return "MXV-TEST", nil
}

func (g *botNoopGateway) SendOrderCancelRequest(ctx context.Context, ord *entity.Order) error {
	return nil
}

type botNopPublisher struct{}

func (botNopPublisher) PublishExecutionReport(ctx context.Context, ord *entity.Order) error {
	return nil
}
func (botNopPublisher) PublishOrderPlaced(ctx context.Context, ord *entity.Order) error {
	return nil
}
func (botNopPublisher) PublishOrderExecution(ctx context.Context, ord *entity.Order) error {
	return nil
}
func (botNopPublisher) PublishOrderCanceled(ctx context.Context, ord *entity.Order) error {
	return nil
}
func (botNopPublisher) PublishOrderRejected(ctx context.Context, ord *entity.Order, reason string) error {
	return nil
}

func botToken(t *testing.T, issuer *security.TokenIssuer, uid, role string) string {
	t.Helper()
	tok, _, err := issuer.Issue(uid, role, time.Hour)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	return tok
}

func botPost(t *testing.T, mux *http.ServeMux, path, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	return w
}

func botGet(t *testing.T, mux *http.ServeMux, path, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	return w
}

const botGridBody = `{"grid_id":"GRID-H1","sub_account_no":"045C000123-1","symbol":"ZLEK26","lower":"55","upper":"65","n":10,"capital":"1000","fee_bps":"10","target_bps":"10","min_notional":"5","entry_price":"60"}`

// TestBotHandler_CreateStopResumeGet chứng minh AC-3/AC-4 stimuli: tạo (rải
// ladder paper) → stop → resume → status đọc đúng, guard chặn kẻ lạ.
func TestBotHandler_CreateStopResumeGet(t *testing.T) {
	h, issuer, orderRepo := newBotHandlerRig(t)
	mux := http.NewServeMux()
	h.Register(mux)
	investor := botToken(t, issuer, "9", InvestorRoleClaim)

	w := botPost(t, mux, "/api/v1/trading/bots/grid", investor, botGridBody)
	if w.Code != http.StatusOK {
		t.Fatalf("create phải 200, nhận %d: %s", w.Code, w.Body.String())
	}
	var created map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create: %v", err)
	}

	// Paper: repo có 10 lệnh, venue 0 call (noop gateway đếm — assert qua repo).
	pending, err := orderRepo.ListPendingBySubAccount(context.Background(), "045C000123-1")
	if err != nil || len(pending) != 10 {
		t.Fatalf("ladder phải 10 lệnh paper, nhận %d/%v", len(pending), err)
	}

	w = botPost(t, mux, "/api/v1/trading/bots/grid/GRID-H1/stop", investor, `{}`)
	if w.Code != http.StatusOK {
		t.Fatalf("stop phải 200, nhận %d: %s", w.Code, w.Body.String())
	}
	w = botGet(t, mux, "/api/v1/trading/bots/grid/GRID-H1", investor)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"paused":true`) {
		t.Fatalf("status phải paused=true, nhận %d: %s", w.Code, w.Body.String())
	}
	w = botPost(t, mux, "/api/v1/trading/bots/grid/GRID-H1/resume", investor, `{}`)
	if w.Code != http.StatusOK {
		t.Fatalf("resume phải 200, nhận %d: %s", w.Code, w.Body.String())
	}

	// Kẻ lạ (sub khác / token sai role) bị chặn.
	other := botToken(t, issuer, "7", InvestorRoleClaim)
	w = botGet(t, mux, "/api/v1/trading/bots/grid/GRID-H1", other)
	if w.Code == http.StatusOK {
		t.Fatal("token user khác phải bị chặn (ownership)")
	}
	w = botGet(t, mux, "/api/v1/trading/bots/grid/NOPE", investor)
	if w.Code != http.StatusNotFound {
		t.Fatalf("grid lạ phải 404, nhận %d", w.Code)
	}
}

// TestBotHandler_SupervisionFields chứng minh AC-4 stimuli: supervision trả
// đủ trường đúng envelope; kill giữa phiên hiện halted.
func TestBotHandler_SupervisionFields(t *testing.T) {
	h, issuer, _ := newBotHandlerRig(t)
	mux := http.NewServeMux()
	h.Register(mux)
	investor := botToken(t, issuer, "9", InvestorRoleClaim)

	w := botPost(t, mux, "/api/v1/trading/bots/grid", investor, botGridBody)
	if w.Code != http.StatusOK {
		t.Fatalf("create phải 200, nhận %d: %s", w.Code, w.Body.String())
	}
	w = botGet(t, mux, "/api/v1/trading/bots/grid/GRID-H1/supervision", investor)
	if w.Code != http.StatusOK {
		t.Fatalf("supervision phải 200, nhận %d: %s", w.Code, w.Body.String())
	}
	body := w.Body.String()
	for _, k := range []string{`"halted":false`, `"daily_halted":false`, `"fills_today":0`, `"paper_pnl_cashflow":"0.0000"`, `"has":false`, `"paused":false`} {
		if !strings.Contains(body, k) {
			t.Fatalf("thiếu trường %s trong %s", k, body)
		}
	}
}

// TestBotHandler_CreateRejectsBadConfig: bleed config ⇒ 400, không tạo gì.
func TestBotHandler_CreateRejectsBadConfig(t *testing.T) {
	h, issuer, _ := newBotHandlerRig(t)
	mux := http.NewServeMux()
	h.Register(mux)
	investor := botToken(t, issuer, "9", InvestorRoleClaim)

	bad := `{"grid_id":"GRID-BAD","sub_account_no":"045C000123-1","symbol":"ZLEK26","lower":"57","upper":"63","n":50,"capital":"1000","fee_bps":"10","target_bps":"10","min_notional":"5","entry_price":"60"}`
	w := botPost(t, mux, "/api/v1/trading/bots/grid", investor, bad)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("config bleed phải 400, nhận %d: %s", w.Code, w.Body.String())
	}
	w = botGet(t, mux, "/api/v1/trading/bots/grid/GRID-BAD", investor)
	if w.Code != http.StatusNotFound {
		t.Fatal("config lỗi không được lưu engine")
	}
}
