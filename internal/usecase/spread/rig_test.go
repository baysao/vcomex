package spread_test

import (
	"context"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/fix"
	"fcom-trading-platform/internal/infrastructure/risk"
	"fcom-trading-platform/internal/usecase/margin"
	"fcom-trading-platform/internal/usecase/order"
	"fcom-trading-platform/internal/usecase/spread"
)

type fx struct{ r decimal.Decimal }

func (m *fx) GetRate(context.Context, string, string) (decimal.Decimal, error) { return m.r, nil }

type md struct{ p decimal.Decimal }

func (m *md) GetLatestPrice(context.Context, string) (decimal.Decimal, error) { return m.p, nil }
func (m *md) GetPriceRange(context.Context, string) (decimal.Decimal, decimal.Decimal, error) {
	return decimal.Zero, decimal.Zero, nil
}

type commRepo struct{ c map[string]*entity.Commodity }

func (r *commRepo) FindByCode(_ context.Context, code string) (*entity.Commodity, error) {
	return r.c[code], nil
}
func (r *commRepo) Save(_ context.Context, commodity *entity.Commodity) error {
	r.c[commodity.CommodityCode] = commodity
	return nil
}

type nopEvents struct{}

func (nopEvents) PublishOrderPlaced(context.Context, *entity.Order) error           { return nil }
func (nopEvents) PublishOrderRejected(context.Context, *entity.Order, string) error { return nil }
func (nopEvents) PublishExecutionReport(context.Context, *entity.Order) error       { return nil }
func (nopEvents) PublishOrderExecution(context.Context, *entity.Order) error        { return nil }
func (nopEvents) PublishOrderCanceled(context.Context, *entity.Order) error         { return nil }

func rig(t *testing.T) (context.Context, *spread.SpreadManager, port.SpreadPairRepository, *inmemory.InMemoryOrderRepository) {
	ctx := context.Background()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	orderRepo := inmemory.NewInMemoryOrderRepository()
	posRepo := inmemory.NewInMemoryPositionRepository()
	contractRepo := inmemory.NewInMemoryContractRepository()

	_ = subRepo.Save(ctx, &entity.SubAccount{
		SubAccountNo: "045C000123-1", AccountNumber: "045C000123",
		CashBalanceMXV: decimal.NewFromInt(100_000_000), VersionID: 1,
		Status: "ACTIVE", CreatedAt: time.Now(), UpdatedAt: time.Now(),
	})
	_ = contractRepo.Save(ctx, &entity.Contract{ContractCode: "ZLEK26", CommodityCode: "ZCE", CeilingPrice: decimal.NewFromInt(1500), FloorPrice: decimal.NewFromInt(1300), RefPrice: decimal.NewFromInt(1400), Status: "ACTIVE"})
	_ = contractRepo.Save(ctx, &entity.Contract{ContractCode: "ZLEM26", CommodityCode: "ZCE", CeilingPrice: decimal.NewFromInt(1500), FloorPrice: decimal.NewFromInt(1300), RefPrice: decimal.NewFromInt(1400), Status: "ACTIVE"})

	cr := &commRepo{c: map[string]*entity.Commodity{"ZCE": {CommodityCode: "ZCE", InitialMarginOrig: decimal.NewFromInt(1200), Currency: "USD"}}}
	me := margin.NewMarginEngineService(subRepo, posRepo, &md{p: decimal.NewFromInt(1420)}, &fx{r: decimal.NewFromInt(25000)})
	rv := risk.NewPreTradeRiskEngine(me, cr, posRepo, &fx{r: decimal.NewFromInt(25000)}, 50, 100)
	placeUC := order.NewPlaceOrderUseCase(subRepo, contractRepo, orderRepo, rv, fix.NewQuickFIXGatewayAdapter("FCOM_TV045", "MXV_GW"), nopEvents{})

	pairRepo := inmemory.NewInMemorySpreadPairRepository()
	mgr := spread.NewSpreadManager(pairRepo, placeUC, orderRepo)
	return ctx, mgr, pairRepo, orderRepo
}

func seedActivePair(t *testing.T, ctx context.Context, pairRepo port.SpreadPairRepository) {
	p := &entity.SpreadPair{PairID: "P1", LegAContract: "ZLEK26", LegBContract: "ZLEM26",
		CorrelationRatio: decimal.RequireFromString("0.250000"), OffsetMethod: entity.SpreadOffsetSumDiscount,
		Status: entity.SpreadPairActive, MakerID: "M", CheckerID: "C"}
	if err := pairRepo.Save(ctx, p); err != nil {
		t.Fatalf("seed pair: %v", err)
	}
}
