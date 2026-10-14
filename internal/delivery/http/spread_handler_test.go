package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/fix"
	"fcom-trading-platform/internal/infrastructure/risk"
	"fcom-trading-platform/internal/infrastructure/security"
	"fcom-trading-platform/internal/usecase/margin"
	"fcom-trading-platform/internal/usecase/order"
	"fcom-trading-platform/internal/usecase/spread"
)

type fxS struct{ r decimal.Decimal }

func (m *fxS) GetRate(context.Context, string, string) (decimal.Decimal, error) { return m.r, nil }

type mdS struct{ p decimal.Decimal }

func (m *mdS) GetLatestPrice(context.Context, string) (decimal.Decimal, error) { return m.p, nil }
func (m *mdS) GetPriceRange(context.Context, string) (decimal.Decimal, decimal.Decimal, error) {
	return decimal.Zero, decimal.Zero, nil
}

type commRepoS struct{ c map[string]*entity.Commodity }

func (r *commRepoS) FindByCode(_ context.Context, code string) (*entity.Commodity, error) {
	return r.c[code], nil
}
func (r *commRepoS) Save(_ context.Context, cm *entity.Commodity) error {
	r.c[cm.CommodityCode] = cm
	return nil
}

func spreadRig(t *testing.T) (*SpreadHandler, *http.ServeMux, *security.TokenIssuer, *inmemory.InMemorySpreadPairRepository) {
	t.Helper()
	ctx := context.Background()
	pairRepo := inmemory.NewInMemorySpreadPairRepository()
	apprRepo := inmemory.NewInMemorySpreadPairApprovalRepository()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	contractRepo := inmemory.NewInMemoryContractRepository()
	orderRepo := inmemory.NewInMemoryOrderRepository()
	posRepo := inmemory.NewInMemoryPositionRepository()
	for _, subNo := range []string{"045C000123-1", "045C000124-1"} {
		_ = subRepo.Save(ctx, &entity.SubAccount{SubAccountNo: subNo, AccountNumber: "045C000123",
			CashBalanceTVKD: decimal.RequireFromString("500000000.0000"), CashBalanceMXV: decimal.RequireFromString("300000000.0000"),
			VersionID: 1, Status: "ACTIVE"})
	}
	_ = contractRepo.Save(ctx, &entity.Contract{ContractCode: "ZLEK26", CommodityCode: "ZLE", RefPrice: decimal.NewFromInt(1400), CeilingPrice: decimal.NewFromInt(1500), FloorPrice: decimal.NewFromInt(1300), Status: "ACTIVE"})
	_ = contractRepo.Save(ctx, &entity.Contract{ContractCode: "ZLEM26", CommodityCode: "ZLE", RefPrice: decimal.NewFromInt(1400), CeilingPrice: decimal.NewFromInt(1500), FloorPrice: decimal.NewFromInt(1300), Status: "ACTIVE"})
	cr := &commRepoS{c: map[string]*entity.Commodity{"ZLE": {CommodityCode: "ZLE", InitialMarginOrig: decimal.NewFromInt(1200), Currency: "USD"}}}
	me := margin.NewMarginEngineService(subRepo, posRepo, &mdS{p: decimal.NewFromInt(1420)}, &fxS{r: decimal.NewFromInt(25000)})
	rv := risk.NewPreTradeRiskEngine(me, cr, posRepo, &fxS{r: decimal.NewFromInt(25000)}, 50, 100)
	placeUC := order.NewPlaceOrderUseCase(subRepo, contractRepo, orderRepo, rv, fix.NewQuickFIXGatewayAdapter("FCOM_TV045", "MXV_GW"), botNopPublisher{})
	mgr := spread.NewSpreadManager(pairRepo, placeUC, orderRepo)
	issuer, err := security.NewTokenIssuer("spread-handler-test-secret-01")
	if err != nil {
		t.Fatalf("issuer: %v", err)
	}
	own := &botFakeOwnership{subs: map[string]int64{"045C000123-1": 9, "045C000124-1": 8}}
	h := NewSpreadHandler(pairRepo, apprRepo, mgr, own, issuer)
	mux := http.NewServeMux()
	h.Register(mux)
	return h, mux, issuer, pairRepo
}

func TestSpreadHandler_SubmitSelfApprove_403(t *testing.T) {
	_, mux, issuer, _ := spreadRig(t)
	maker := botToken(t, issuer, "9", InvestorRoleClaim)
	body := `{"pair_id":"PS1","leg_a_contract":"ZLEK26","leg_b_contract":"ZLEM26","correlation_ratio":"0.250000","offset_method":"SUM_DISCOUNT","sub_account_no":"045C000123-1"}`
	w := botPost(t, mux, "/api/v1/trading/spread/pairs", maker, body)
	if w.Code != http.StatusOK {
		t.Fatalf("submit: %d %s", w.Code, w.Body.String())
	}
	w = botPost(t, mux, "/api/v1/trading/spread/pairs/approve", maker, `{"pair_id":"PS1","sub_account_no":"045C000123-1"}`)
	if w.Code != http.StatusForbidden {
		t.Fatalf("tự duyệt phải 403, got %d %s", w.Code, w.Body.String())
	}
}

func TestSpreadHandler_ApproveByOther_OK(t *testing.T) {
	_, mux, issuer, _ := spreadRig(t)
	maker := botToken(t, issuer, "9", InvestorRoleClaim)
	checker := botToken(t, issuer, "8", InvestorRoleClaim)
	body := `{"pair_id":"PS2","leg_a_contract":"ZLEK26","leg_b_contract":"ZLEM26","correlation_ratio":"0.250000","offset_method":"MAX_LEG","sub_account_no":"045C000123-1"}`
	if w := botPost(t, mux, "/api/v1/trading/spread/pairs", maker, body); w.Code != http.StatusOK {
		t.Fatalf("submit: %d %s", w.Code, w.Body.String())
	}
	w := botPost(t, mux, "/api/v1/trading/spread/pairs/approve", checker, `{"pair_id":"PS2","sub_account_no":"045C000124-1"}`)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "ACTIVE") {
		t.Fatalf("checker duyệt: %d %s", w.Code, w.Body.String())
	}
}

func TestSpreadHandler_OffsetAndList(t *testing.T) {
	_, mux, issuer, pairRepo := spreadRig(t)
	tok := botToken(t, issuer, "9", InvestorRoleClaim)
	_ = pairRepo.Save(context.Background(), &entity.SpreadPair{PairID: "PX", LegAContract: "A", LegBContract: "B",
		CorrelationRatio: decimal.RequireFromString("0.250000"), OffsetMethod: entity.SpreadOffsetSumDiscount,
		Status: entity.SpreadPairActive, MakerID: "1", CheckerID: "2"})
	w := botPost(t, mux, "/api/v1/trading/spread/offset", tok, `{"pair_id":"PX","im_a":"500.0000","im_b":"300.0000"}`)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "600.0000") {
		t.Fatalf("offset: %d %s", w.Code, w.Body.String())
	}
	w = botGet(t, mux, "/api/v1/trading/spread/pairs", tok)
	var list struct {
		Data struct {
			Pairs []map[string]any `json:"pairs"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil || len(list.Data.Pairs) != 1 {
		t.Fatalf("list: %d %v %s", w.Code, err, w.Body.String())
	}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/trading/spread/pairs", nil)
	w2 := httptest.NewRecorder()
	mux.ServeHTTP(w2, req)
	if w2.Code != http.StatusUnauthorized {
		t.Fatalf("no-token phải 401, got %d", w2.Code)
	}
}

func TestSpreadHandler_PlaceSpread_Rollback_422(t *testing.T) {
	_, mux, issuer, pairRepo := spreadRig(t)
	tok := botToken(t, issuer, "9", InvestorRoleClaim)
	_ = pairRepo.Save(context.Background(), &entity.SpreadPair{PairID: "PZ", LegAContract: "ZLEK26", LegBContract: "ZLEM26",
		CorrelationRatio: decimal.RequireFromString("0.250000"), OffsetMethod: entity.SpreadOffsetMaxLeg,
		Status: entity.SpreadPairActive, MakerID: "1", CheckerID: "2"})
	body := `{"pair_id":"PZ","sub_account_no":"045C000123-1","leg_a":{"contract_code":"ZLEK26","side":"BUY","price":"1400","quantity":2},"leg_b":{"contract_code":"NOPE-XX","side":"SELL","price":"1410","quantity":2}}`
	w := botPost(t, mux, "/api/v1/trading/spread/orders", tok, body)
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("rollback phải 422, got %d %s", w.Code, w.Body.String())
	}
}
