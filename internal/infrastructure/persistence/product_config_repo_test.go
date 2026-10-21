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

// 09-32: DeleteSystemParam — đúng/sai version, xoá thật, xoá lần 2 là NotFound.
func TestInMemoryProductConfigRepository_DeleteSystemParam(t *testing.T) {
	repo := NewInMemoryProductConfigRepository()
	ctx := context.Background()

	// Chưa có dòng ⇒ NotFound.
	if err := repo.DeleteSystemParam(ctx, "ZTST_DEL_X", 1); err != ErrProductConfigNotFound {
		t.Fatalf("xoá khoá thiếu: err = %v, want ErrProductConfigNotFound", err)
	}

	p := &entity.SystemParameter{
		ParamKey: "ZTST_DEL_X", ParamValue: "1", DataType: "STRING",
		Category: "SYSTEM",
	}
	if err := repo.SaveSystemParam(ctx, p); err != nil {
		t.Fatalf("save: %v", err)
	}

	// Version lệch ⇒ OptimisticLocking, dòng còn nguyên.
	if err := repo.DeleteSystemParam(ctx, "ZTST_DEL_X", 99); err != ErrOptimisticLocking {
		t.Fatalf("xoá version lệch: err = %v, want ErrOptimisticLocking", err)
	}
	if got, err := repo.GetSystemParam(ctx, "ZTST_DEL_X"); err != nil || got.ParamValue != "1" {
		t.Fatalf("dòng phải còn sau bản xoá lỗi lệch version: %+v err=%v", got, err)
	}

	// Version đúng ⇒ xoá thật.
	if err := repo.DeleteSystemParam(ctx, "ZTST_DEL_X", 1); err != nil {
		t.Fatalf("xoá đúng version: %v", err)
	}
	if _, err := repo.GetSystemParam(ctx, "ZTST_DEL_X"); err != ErrProductConfigNotFound {
		t.Fatalf("sau xoá Get: err = %v, want ErrProductConfigNotFound", err)
	}

	// Xoá lần 2 ⇒ NotFound (không panic, không đổi gì).
	if err := repo.DeleteSystemParam(ctx, "ZTST_DEL_X", 1); err != ErrProductConfigNotFound {
		t.Fatalf("xoá lần 2: err = %v, want ErrProductConfigNotFound", err)
	}
}

// 09-33: DeleteFXRate — đúng/sai version, xoá thật, xoá lần 2 là NotFound.
func TestInMemoryProductConfigRepository_DeleteFXRate(t *testing.T) {
	repo := NewInMemoryProductConfigRepository()
	ctx := context.Background()

	// Chưa có dòng ⇒ NotFound.
	if err := repo.DeleteFXRate(ctx, "ZTST_FX", 1); err != ErrProductConfigNotFound {
		t.Fatalf("xoá khoá thiếu: err = %v, want ErrProductConfigNotFound", err)
	}

	rate := &entity.CurrencyExchangeRate{
		CurrencyCode: "ZTST_FX",
		ExchangeRate: decimal.NewFromFloat(25400),
		BuyRate:      decimal.NewFromFloat(25350),
		SellRate:     decimal.NewFromFloat(25450),
		Status:       "ACTIVE",
	}
	if err := repo.SaveFXRate(ctx, rate); err != nil {
		t.Fatalf("save: %v", err)
	}

	// Version lệch ⇒ OptimisticLocking, dòng còn nguyên.
	if err := repo.DeleteFXRate(ctx, "ZTST_FX", 99); err != ErrOptimisticLocking {
		t.Fatalf("xoá version lệch: err = %v, want ErrOptimisticLocking", err)
	}
	if _, err := repo.GetFXRate(ctx, "ZTST_FX"); err != nil {
		t.Fatalf("dòng phải còn sau bản xoá lỗi lệch version: %v", err)
	}

	// Version đúng ⇒ xoá thật.
	if err := repo.DeleteFXRate(ctx, "ZTST_FX", 1); err != nil {
		t.Fatalf("xoá đúng version: %v", err)
	}
	if _, err := repo.GetFXRate(ctx, "ZTST_FX"); err != ErrProductConfigNotFound {
		t.Fatalf("sau xoá Get: err = %v, want ErrProductConfigNotFound", err)
	}

	// Xoá lần 2 ⇒ NotFound.
	if err := repo.DeleteFXRate(ctx, "ZTST_FX", 1); err != ErrProductConfigNotFound {
		t.Fatalf("xoá lần 2: err = %v, want ErrProductConfigNotFound", err)
	}
}

// 09-36: DeleteTradingMember - dùng/sai version, xoá thật, xoá lần 2 NotFound.
func TestInMemoryProductConfigRepository_DeleteTradingMember(t *testing.T) {
	repo := NewInMemoryProductConfigRepository()
	ctx := context.Background()

	// Chưa có dòng => NotFound.
	if err := repo.DeleteTradingMember(ctx, "ZTST_TM", 1); err != ErrProductConfigNotFound {
		t.Fatalf("xoá khoá thiếu: err = %v, want ErrProductConfigNotFound", err)
	}

	m := &entity.TradingMember{
		ID: "ZTST_TM", MemberCode: "ZTST_TM", MemberType: "TRADING_MEMBER",
		CompanyName: "Cty Test", Status: "ACTIVE",
	}
	if err := repo.SaveTradingMember(ctx, m); err != nil {
		t.Fatalf("save: %v", err)
	}
	// Sai version => OptimisticLocking, dòng còn nguyên.
	if err := repo.DeleteTradingMember(ctx, "ZTST_TM", 99); err != ErrOptimisticLocking {
		t.Fatalf("xoá version lệch: err = %v, want ErrOptimisticLocking", err)
	}
	if _, err := repo.GetTradingMember(ctx, "ZTST_TM"); err != nil {
		t.Fatalf("dòng phải còn sau xoá sai version: %v", err)
	}
	// Đúng version => xoá thật.
	if err := repo.DeleteTradingMember(ctx, "ZTST_TM", 1); err != nil {
		t.Fatalf("xoá: %v", err)
	}
	list, err := repo.ListTradingMembers(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 0 {
		t.Fatalf("phải còn 0 dòng, thực tế %d", len(list))
	}
}
