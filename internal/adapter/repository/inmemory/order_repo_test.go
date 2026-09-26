package inmemory_test

import (
	"context"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

func TestInMemoryOrderRepository_CRUD(t *testing.T) {
	repo := inmemory.NewInMemoryOrderRepository()
	ctx := context.Background()

	order := &entity.BrokerOrder{
		OrderID:      "ORD-1001",
		SubAccountNo: "045C000123-1",
		CustomerID:   "CUST-001",
		Side:         entity.SideBuy,
		OrderType:    entity.TypeLO,
		ContractCode: "ZCEU26",
		Quantity:     5,
		Price:        decimal.NewFromFloat(650.25),
		TimeInForce:  entity.TIFDay,
		Status:       entity.OrderStatusPending,
		MakerID:      "1001",
	}

	// Create
	err := repo.CreateOrder(ctx, order)
	require.NoError(t, err)

	// Get
	found, err := repo.GetOrder(ctx, "ORD-1001")
	require.NoError(t, err)
	assert.Equal(t, order.SubAccountNo, found.SubAccountNo)
	assert.Equal(t, entity.OrderStatusPending, found.Status)

	// Update Status
	err = repo.UpdateOrderStatus(ctx, "ORD-1001", entity.OrderStatusApproved, "1002", "")
	require.NoError(t, err)

	updated, _ := repo.GetOrder(ctx, "ORD-1001")
	assert.Equal(t, entity.OrderStatusApproved, updated.Status)
	assert.Equal(t, "1002", *updated.CheckerID)

	// List
	list, total, err := repo.ListOrders(ctx, port.OrderFilter{SubAccountNo: "045C000123-1"})
	require.NoError(t, err)
	assert.Equal(t, 1, total)
	assert.Len(t, list, 1)
}
