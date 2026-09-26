package persistence

import (
	"context"
	"testing"

	"fcom-trading-platform/internal/domain/entity"

	"github.com/shopspring/decimal"
)

func TestInMemoryProductConfigRepository_CRUD(t *testing.T) {
	repo := NewInMemoryProductConfigRepository()
	ctx := context.Background()

	// 1. System Parameters
	param := &entity.SystemParameter{
		ParamKey:   "HOSTATUS",
		ParamValue: "OPEN",
		DataType:   "ENUM",
		Category:   "SYSTEM",
	}
	if err := repo.SaveSystemParam(ctx, param); err != nil {
		t.Fatalf("failed to save system param: %v", err)
	}
	if param.VersionID != 1 {
		t.Errorf("expected version_id 1, got %d", param.VersionID)
	}

	gotParam, err := repo.GetSystemParam(ctx, "HOSTATUS")
	if err != nil || gotParam.ParamValue != "OPEN" {
		t.Fatalf("unexpected system param: %v, %v", gotParam, err)
	}

	// 2. Commodities & FX
	comm := &entity.CommodityConfig{
		CommodityCode:          "SILF",
		CommodityName:          "Bạc (Silver)",
		CommodityGroup:         "METALS",
		Exchange:               "COMEX",
		MarginOriginalCurrency: decimal.NewFromFloat(5000),
		CurrencyCode:           "USD",
		Status:                 "ACTIVE",
	}
	if err := repo.SaveCommodity(ctx, comm); err != nil {
		t.Fatalf("failed to save commodity: %v", err)
	}

	// 3. Approval Transactions
	tx := &entity.ApprovalTransaction{
		ID:         "TX-9999-001",
		TransCode:  "9999",
		EntityType: "COMMODITY",
		EntityID:   "SILF",
		NewData:    `{"commodity_code":"SILF"}`,
		Status:     "PENDING",
		MakerID:    "1001",
	}
	if err := repo.SaveApprovalTransaction(ctx, tx); err != nil {
		t.Fatalf("failed to save approval tx: %v", err)
	}

	pending, err := repo.ListPendingApprovalTransactions(ctx)
	if err != nil || len(pending) != 1 {
		t.Fatalf("expected 1 pending tx, got %d (err %v)", len(pending), err)
	}
}

func TestInMemoryProductConfigRepository_OptimisticLocking(t *testing.T) {
	repo := NewInMemoryProductConfigRepository()
	ctx := context.Background()

	rate := &entity.CurrencyExchangeRate{
		CurrencyCode: "USD",
		ExchangeRate: decimal.NewFromFloat(25450),
	}
	_ = repo.SaveFXRate(ctx, rate) // VersionID becomes 1

	// Concurrent modification simulation with stale version_id 0
	staleRate := &entity.CurrencyExchangeRate{
		CurrencyCode: "USD",
		ExchangeRate: decimal.NewFromFloat(25500),
		VersionID:    0,
	}

	err := repo.SaveFXRate(ctx, staleRate)
	if err != ErrOptimisticLocking {
		t.Errorf("expected ErrOptimisticLocking, got %v", err)
	}
}
