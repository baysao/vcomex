package operations_test

import (
	"context"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/usecase/operations"
)

func TestOperationsService_SystemOpenClose(t *testing.T) {
	ctx := context.Background()
	opsRepo := inmemory.NewInMemoryOperationsRepository()
	service := operations.NewOperationsService(opsRepo, nil)

	// Close system
	status, err := service.CloseSystem(ctx, "ADMIN01")
	require.NoError(t, err)
	assert.Equal(t, entity.SystemStateClosed, status.Status)
	assert.Equal(t, "ADMIN01", *status.ClosedBy)

	// Open system
	statusOpened, err := service.OpenSystem(ctx, "ADMIN01")
	require.NoError(t, err)
	assert.Equal(t, entity.SystemStateOpen, statusOpened.Status)
	assert.Equal(t, "ADMIN01", *statusOpened.OpenedBy)
}

func TestOperationsService_AfterHoursOrder(t *testing.T) {
	ctx := context.Background()
	opsRepo := inmemory.NewInMemoryOperationsRepository()
	service := operations.NewOperationsService(opsRepo, nil)

	req := operations.QueueAfterHoursRequest{
		OriginalOrderID: "ORD-999",
		SubAccountNo:    "00010001-01",
		ContractCode:    "ZCEZ26",
		Side:            entity.SideBuy,
		Quantity:        10,
		Price:           decimal.NewFromFloat(1200.0),
		OrderType:       entity.OrderTypeLO,
	}

	// Should fail when system is OPEN
	_, err := service.QueueAfterHoursOrder(ctx, req)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "closed")

	// Close system and retry
	_, err = service.CloseSystem(ctx, "ADMIN01")
	require.NoError(t, err)

	afterOrder, err := service.QueueAfterHoursOrder(ctx, req)
	require.NoError(t, err)
	assert.Equal(t, "QUEUED", afterOrder.Status)
}

func TestOperationsService_EODBatchAndReconciliation(t *testing.T) {
	ctx := context.Background()
	opsRepo := inmemory.NewInMemoryOperationsRepository()
	service := operations.NewOperationsService(opsRepo, nil)

	// Run EOD batch
	status, err := service.RunEODBatch(ctx, "ADMIN01")
	require.NoError(t, err)
	assert.Equal(t, entity.EODStatusCompleted, status.EODStatus)

	// Verify 3-tab reconciliation results populated
	recons, err := service.GetReconciliationResults(ctx, entity.ReconTypeCash, "00010001-01")
	require.NoError(t, err)
	assert.Len(t, recons, 1)
	assert.Equal(t, entity.ReconStatusBalanced, recons[0].Status)
}

func TestOperationsService_MXVQuery(t *testing.T) {
	ctx := context.Background()
	opsRepo := inmemory.NewInMemoryOperationsRepository()
	service := operations.NewOperationsService(opsRepo, nil)

	// Query 1 catalog
	log, err := service.QueryMXVCatalog(ctx, entity.MXVCatalogAccountList, "ADMIN01")
	require.NoError(t, err)
	assert.Equal(t, "COMPLETED", log.Status)
	assert.Equal(t, 120, log.RecordsReceived)

	// Query all 13 catalogs
	logs, err := service.QueryAllMXVCatalogs(ctx, "ADMIN01")
	require.NoError(t, err)
	assert.Len(t, logs, 13)
}
