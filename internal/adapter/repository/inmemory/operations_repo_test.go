package inmemory_test

import (
	"context"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
)

func TestInMemoryOperationsRepository(t *testing.T) {
	ctx := context.Background()
	repo := inmemory.NewInMemoryOperationsRepository()

	// Test Get & Update System Status
	status, err := repo.GetSystemStatus(ctx)
	require.NoError(t, err)
	assert.Equal(t, entity.SystemStateOpen, status.Status)

	err = status.CloseSystem("ADMIN01")
	require.NoError(t, err)
	err = repo.UpdateSystemStatus(ctx, status)
	require.NoError(t, err)

	statusUpdated, err := repo.GetSystemStatus(ctx)
	require.NoError(t, err)
	assert.Equal(t, entity.SystemStateClosed, statusUpdated.Status)
	assert.Equal(t, "ADMIN01", *statusUpdated.ClosedBy)

	// Test After Hours Order
	afterOrder := &entity.AfterHoursOrder{
		OriginalOrderID: "ORD-100",
		SubAccountNo:    "SA-001",
		ContractCode:    "ZCEZ26",
		Side:            entity.SideBuy,
		Quantity:        5,
		Price:           decimal.NewFromFloat(1250.50),
		OrderType:       entity.OrderTypeLO,
		Status:          "QUEUED",
	}
	err = repo.CreateAfterHoursOrder(ctx, afterOrder)
	require.NoError(t, err)
	assert.Greater(t, afterOrder.ID, int64(0))

	orders, err := repo.ListAfterHoursOrders(ctx, "QUEUED")
	require.NoError(t, err)
	assert.Len(t, orders, 1)

	// Test Reconciliation Results
	recon := &entity.ReconciliationResult{
		ReconciliationType: entity.ReconTypeCash,
		SubAccountNo:       "SA-001",
		FcomValue:          decimal.NewFromFloat(1000000),
		MxvValue:           decimal.NewFromFloat(1000000),
		Difference:         decimal.Zero,
		Status:             entity.ReconStatusBalanced,
	}
	err = repo.SaveReconciliationResult(ctx, recon)
	require.NoError(t, err)

	recons, err := repo.ListReconciliationResults(ctx, entity.ReconTypeCash, "SA-001")
	require.NoError(t, err)
	assert.Len(t, recons, 1)
	assert.Equal(t, entity.ReconStatusBalanced, recons[0].Status)
}
