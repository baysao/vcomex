package param

import (
	"context"
	"testing"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/persistence"
	"fcom-trading-platform/internal/infrastructure/security"

	"github.com/shopspring/decimal"
)

func setupTestService() (*ProductConfigService, *persistence.InMemoryProductConfigRepository) {
	repo := persistence.NewInMemoryProductConfigRepository()
	guard := security.NewRBACGuard(nil)
	svc := NewProductConfigService(repo, guard)
	return svc, repo
}

func TestProductConfigService_CreateAndApproveCommodity_GD9999(t *testing.T) {
	svc, repo := setupTestService()
	ctx := context.Background()

	makerActor := security.Actor{UserID: "1001", Role: "ROLE_MAKER"}
	checkerActor := security.Actor{UserID: "1002", Role: "ROLE_CHECKER"}

	// 1. Maker submits GD 9999 request for Commodity SILF
	commReq := entity.CommodityConfig{
		CommodityCode:          "SILF",
		CommodityName:          "Bạc (Silver)",
		CommodityGroup:         "METALS",
		Exchange:               "COMEX",
		MarginOriginalCurrency: decimal.NewFromFloat(5000),
		CurrencyCode:           "USD",
		MakerID:                makerActor.UserID,
	}

	tx, err := svc.SubmitApprovalTransaction(ctx, entity.TransCodeAdd, "COMMODITY", "SILF", nil, commReq, makerActor)
	if err != nil {
		t.Fatalf("failed to submit GD 9999: %v", err)
	}

	// Verify pending queue
	pending, err := svc.GetPendingApprovalQueue(ctx)
	if err != nil || len(pending) != 1 {
		t.Fatalf("expected 1 pending GD 9999, got %d", len(pending))
	}

	// 2. SoD Breach Test: Maker 1001 attempts to approve own GD 9999
	err = svc.ApproveTransaction(ctx, tx.ID, makerActor)
	if err != ErrSoDViolation {
		t.Fatalf("expected ErrSoDViolation when Maker approves own GD 9999, got: %v", err)
	}

	// 3. Checker 1002 approves GD 9999
	err = svc.ApproveTransaction(ctx, tx.ID, checkerActor)
	if err != nil {
		t.Fatalf("checker approval failed: %v", err)
	}

	// 4. Verify Commodity is now ACTIVE in repository
	comm, err := repo.GetCommodity(ctx, "SILF")
	if err != nil {
		t.Fatalf("commodity SILF not found in repo: %v", err)
	}
	if comm.Status != "ACTIVE" {
		t.Errorf("expected status ACTIVE, got %s", comm.Status)
	}
	if comm.CheckerID != "1002" {
		t.Errorf("expected checker_id 1002, got %s", comm.CheckerID)
	}
}

func TestProductConfigService_FXRateRecalculatesCommodityVNDMargin(t *testing.T) {
	svc, repo := setupTestService()
	ctx := context.Background()

	maker := security.Actor{UserID: "1001"}
	checker := security.Actor{UserID: "1002"}

	// Pre-create Commodity with USD margin = $5,000
	_ = repo.SaveCommodity(ctx, &entity.CommodityConfig{
		CommodityCode:          "ZLE",
		MarginOriginalCurrency: decimal.NewFromFloat(5000),
		CurrencyCode:           "USD",
		Status:                 "ACTIVE",
	})

	// Submit and approve FX Rate update: 1 USD = 25,500 VND
	fxReq := entity.CurrencyExchangeRate{
		CurrencyCode: "USD",
		ExchangeRate: decimal.NewFromFloat(25500),
		MakerID:      maker.UserID,
	}

	tx, _ := svc.SubmitApprovalTransaction(ctx, entity.TransCodeEdit, "FX_RATE", "USD", nil, fxReq, maker)
	_ = svc.ApproveTransaction(ctx, tx.ID, checker)

	// Verify ZLE VND Margin updated to 5000 * 25500 = 127,500,000 VND
	comm, err := repo.GetCommodity(ctx, "ZLE")
	if err != nil {
		t.Fatalf("failed to fetch commodity: %v", err)
	}

	expectedVND := decimal.NewFromFloat(127500000)
	if !comm.MarginVND.Equal(expectedVND) {
		t.Errorf("expected MarginVND %s, got %s", expectedVND.String(), comm.MarginVND.String())
	}
}

func TestProductConfigService_HierarchyValidation(t *testing.T) {
	svc, _ := setupTestService()

	accType := &entity.AccountTypeConfig{
		Nature: entity.NatureCompliance,
	}
	basket := &entity.MarginRatioBasket{
		Nature: entity.NatureSystem,
	}

	err := svc.ValidateProductPackageHierarchy(accType, basket, nil)
	if err == nil {
		t.Errorf("expected error for Compliance account using System basket, got nil")
	}
}
