package reconcile

import (
	"context"
	"fmt"
	"testing"

	"fcom-trading-platform/internal/domain/entity"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReconcileEOD_AllBalanced(t *testing.T) {
	reconciler := NewEODReconciler()

	fcom := FComEODSnapshot{
		TradeDate: "2026-09-24",
		Cash: []CashRecord{
			{SubAccountNo: "045C000123-1", CashMXV: decimal.NewFromInt(200_000_000), InitialMarginRequired: decimal.NewFromInt(50_000_000), UsableMargin: decimal.NewFromInt(150_000_000), AFPercent: decimal.NewFromFloat(400)},
			{SubAccountNo: "045C000456-1", CashMXV: decimal.NewFromInt(100_000_000), InitialMarginRequired: decimal.NewFromInt(30_000_000), UsableMargin: decimal.NewFromInt(70_000_000), AFPercent: decimal.NewFromFloat(333.33)},
		},
		Positions: []PositionRecord{
			{SubAccountNo: "045C000123-1", ContractCode: "ZCEH26", LongVolume: 5, ShortVolume: 0, AvgCostPrice: decimal.NewFromFloat(450.25)},
		},
		Orders: []OrderRecord{
			{SubAccountNo: "045C000123-1", ContractCode: "ZCEH26", FilledQty: 5, FilledPrice: decimal.NewFromFloat(450.25)},
		},
	}

	// MXV data khớp 100%
	mxv := MXVEODSnapshot{
		TradeDate: "2026-09-24",
		Cash:      fcom.Cash,
		Positions: fcom.Positions,
		Orders:    fcom.Orders,
	}

	report, err := reconciler.ReconcileEOD(context.Background(), fcom, mxv)
	require.NoError(t, err)

	assert.Equal(t, entity.ReconciliationBalanced, report.OverallStatus)
	assert.Equal(t, TotalMXVCatalogs, len(report.Catalogs))
	assert.Equal(t, 0, report.TotalMismatch)
	assert.Empty(t, report.Alerts)

	// Verify all catalogs balanced
	for _, cat := range report.Catalogs {
		assert.Equal(t, entity.ReconciliationBalanced, cat.Status, "Catalog %d (%s) should be balanced", cat.CatalogID, cat.CatalogName)
	}
}

func TestReconcileEOD_TC_RISK_004_CashDiscrepancy(t *testing.T) {
	// TC_RISK_004: Lệch số dư tiền ký quỹ 50,000,000 VND trên tiểu khoản 045C000123-1
	reconciler := NewEODReconciler()

	fcom := FComEODSnapshot{
		TradeDate: "2026-09-24",
		Cash: []CashRecord{
			{SubAccountNo: "045C000123-1", CashMXV: decimal.NewFromInt(200_000_000), InitialMarginRequired: decimal.NewFromInt(50_000_000)},
		},
	}

	mxv := MXVEODSnapshot{
		TradeDate: "2026-09-24",
		Cash: []CashRecord{
			// Lệch 50M VND: MXV ghi 150M nhưng FCom ghi 200M
			{SubAccountNo: "045C000123-1", CashMXV: decimal.NewFromInt(150_000_000), InitialMarginRequired: decimal.NewFromInt(50_000_000)},
		},
	}

	report, err := reconciler.ReconcileEOD(context.Background(), fcom, mxv)
	require.NoError(t, err)

	assert.Equal(t, entity.ReconciliationUnbalanced, report.OverallStatus)
	assert.Greater(t, report.TotalMismatch, 0)

	// Verify cảnh báo đỏ
	require.NotEmpty(t, report.Alerts)
	foundCashAlert := false
	for _, alert := range report.Alerts {
		if contains(alert, "CẢNH BÁO: LỆCH SỐ DƯ") && contains(alert, "045C000123-1") {
			foundCashAlert = true
			break
		}
	}
	assert.True(t, foundCashAlert, "Must contain CẢNH BÁO: LỆCH SỐ DƯ for account 045C000123-1")

	// Verify chi tiết chênh lệch
	var cashCatalog *entity.CatalogReconciliation
	for i := range report.Catalogs {
		if report.Catalogs[i].CatalogID == CatalogCashHistory {
			cashCatalog = &report.Catalogs[i]
			break
		}
	}
	require.NotNil(t, cashCatalog)
	assert.Equal(t, entity.ReconciliationUnbalanced, cashCatalog.Status)
	require.NotEmpty(t, cashCatalog.Discrepancies)

	d := cashCatalog.Discrepancies[0]
	assert.Equal(t, "045C000123-1", d.SubAccountNo)
	assert.Equal(t, "cash_mxv", d.Field)
	assert.Equal(t, entity.DiscrepancyCash, d.Type)
	assert.True(t, d.Difference.Equal(decimal.NewFromInt(50_000_000)), "Difference should be 50M VND")
}

func TestReconcileEOD_PositionDiscrepancy(t *testing.T) {
	// Lệch vị thế mở 2 lot ZCEH26
	reconciler := NewEODReconciler()

	fcom := FComEODSnapshot{
		TradeDate: "2026-09-24",
		Positions: []PositionRecord{
			{SubAccountNo: "045C000123-1", ContractCode: "ZCEH26", LongVolume: 5, ShortVolume: 0},
		},
	}

	mxv := MXVEODSnapshot{
		TradeDate: "2026-09-24",
		Positions: []PositionRecord{
			{SubAccountNo: "045C000123-1", ContractCode: "ZCEH26", LongVolume: 3, ShortVolume: 0},
		},
	}

	report, err := reconciler.ReconcileEOD(context.Background(), fcom, mxv)
	require.NoError(t, err)

	assert.Equal(t, entity.ReconciliationUnbalanced, report.OverallStatus)

	foundPositionAlert := false
	for _, alert := range report.Alerts {
		if contains(alert, "CẢNH BÁO: LỆCH VỊ THẾ") && contains(alert, "ZCEH26") {
			foundPositionAlert = true
			break
		}
	}
	assert.True(t, foundPositionAlert, "Must contain CẢNH BÁO: LỆCH VỊ THẾ for ZCEH26")
}

func BenchmarkReconcileEOD_10000Records(b *testing.B) {
	reconciler := NewEODReconciler()

	// Tạo 10,000 bản ghi mô phỏng
	cash := make([]CashRecord, 10000)
	for i := range cash {
		cash[i] = CashRecord{
			SubAccountNo:          fmt.Sprintf("045C%06d-1", i),
			CashMXV:               decimal.NewFromInt(int64(100_000_000 + i*1000)),
			InitialMarginRequired: decimal.NewFromInt(int64(20_000_000 + i*500)),
			UsableMargin:          decimal.NewFromInt(int64(80_000_000 + i*500)),
			AFPercent:             decimal.NewFromFloat(400),
		}
	}

	fcom := FComEODSnapshot{TradeDate: "2026-09-24", Cash: cash}
	mxv := MXVEODSnapshot{TradeDate: "2026-09-24", Cash: cash}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = reconciler.ReconcileEOD(context.Background(), fcom, mxv)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchSubstring(s, substr)
}

func searchSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
