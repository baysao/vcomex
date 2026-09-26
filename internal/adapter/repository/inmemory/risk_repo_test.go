package inmemory_test

import (
	"context"
	"testing"
	"time"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInMemoryRiskRepository_AccountRiskStatus(t *testing.T) {
	repo := inmemory.NewInMemoryRiskRepository()
	ctx := context.Background()

	status := &entity.AccountRiskStatus{
		ID:                "ars-101",
		SubAccountID:      "00010001-01",
		CustomerID:        "CUST1001",
		CustomerName:      "Nguyễn Văn A",
		TVKDBalance:       decimal.NewFromFloat(500000000),
		MXVBalance:        decimal.NewFromFloat(200000000),
		TotalEquity:       decimal.NewFromFloat(700000000),
		RequiredMargin:    decimal.NewFromFloat(900000000),
		MaintenanceMargin: decimal.NewFromFloat(800000000),
		AFRatio:           decimal.NewFromFloat(77.78),
		Status:            entity.RiskLevelCallMargin,
		UpdatedAt:         time.Now(),
	}

	err := repo.SaveAccountRiskStatus(ctx, status)
	require.NoError(t, err)

	fetched, err := repo.GetAccountRiskStatus(ctx, "00010001-01")
	require.NoError(t, err)
	assert.Equal(t, entity.RiskLevelCallMargin, fetched.Status)
	assert.Equal(t, "77.78", fetched.AFRatio.String())

	list, err := repo.ListAccountRiskStatus(ctx, "CALL_MARGIN")
	require.NoError(t, err)
	assert.Len(t, list, 1)
}

func TestInMemoryRiskRepository_MarginViolationsAndActions(t *testing.T) {
	repo := inmemory.NewInMemoryRiskRepository()
	ctx := context.Background()

	violation := &entity.MarginViolation{
		ID:                 "vio-901",
		SubAccountID:       "00010001-02",
		CustomerName:       "Trần Thị B",
		ViolationType:      entity.ViolationMXVForceClose,
		AFRatioAtViolation: decimal.NewFromFloat(68.50),
		Status:             entity.ViolationStatusPending,
		DetectedAt:         time.Now(),
	}

	err := repo.CreateMarginViolation(ctx, violation)
	require.NoError(t, err)

	pfc := &entity.PositionForceClose{
		ID:           "pfc-1",
		ViolationID:  "vio-901",
		SubAccountID: "00010001-02",
		ContractCode: "ZCEU26",
		LongQty:      decimal.NewFromFloat(10),
		ShortQty:     decimal.Zero,
		AvgCost:      decimal.NewFromFloat(450),
		Status:       "PENDING",
	}
	err = repo.AddPositionForceClose(ctx, pfc)
	require.NoError(t, err)

	positions, err := repo.ListPositionsForViolation(ctx, "vio-901")
	require.NoError(t, err)
	assert.Len(t, positions, 1)
	assert.Equal(t, "ZCEU26", positions[0].ContractCode)
}
