package order_test

import (
	"context"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/security"
	"fcom-trading-platform/internal/usecase/order"
)

func TestBrokerOrderService_PlaceAndApprove(t *testing.T) {
	orderRepo := inmemory.NewInMemoryOrderRepository()
	subAccRepo := inmemory.NewInMemorySubAccountRepository()
	rbacGuard := security.NewRBACGuard(nil)
	svc := order.NewBrokerOrderService(orderRepo, subAccRepo, rbacGuard)

	ctx := context.Background()

	// Seed sub account
	subAcc := &entity.SubAccount{
		SubAccountNo:  "045C000123-1",
		AccountNumber: "045C000123",
		CustomerID:    "CUST-001",
		Status:        "ACTIVE",
	}
	require.NoError(t, subAccRepo.Save(ctx, subAcc))

	// 1. Place Broker Order
	req := order.PlaceBrokerOrderRequest{
		SubAccountNo: "045C000123-1",
		CustomerID:   "CUST-001",
		Side:         entity.SideBuy,
		OrderType:    entity.TypeLO,
		ContractCode: "ZCEU26",
		Quantity:     10,
		Price:        decimal.NewFromFloat(650.00),
		TimeInForce:  entity.TIFDay,
		MakerID:      "1001",
	}

	ord, err := svc.PlaceBrokerOrder(ctx, req)
	require.NoError(t, err)
	assert.Equal(t, entity.OrderStatusPending, ord.Status)
	assert.Equal(t, "1001", ord.MakerID)

	// 2. Self-approval attempt (SoD fail)
	err = svc.ApproveBrokerOrder(ctx, ord.OrderID, "1001")
	assert.ErrorIs(t, err, entity.ErrUnauthorizedChecker)

	// 3. Approve by valid Checker (SoD pass)
	err = svc.ApproveBrokerOrder(ctx, ord.OrderID, "1002")
	require.NoError(t, err)

	updated, err := orderRepo.GetOrder(ctx, ord.OrderID)
	require.NoError(t, err)
	assert.Equal(t, entity.OrderStatusSent, updated.Status)
	assert.Equal(t, "1002", *updated.CheckerID)
}

func TestBrokerOrderService_CloseAndReversePosition(t *testing.T) {
	orderRepo := inmemory.NewInMemoryOrderRepository()
	subAccRepo := inmemory.NewInMemorySubAccountRepository()
	svc := order.NewBrokerOrderService(orderRepo, subAccRepo, nil)

	ctx := context.Background()

	// Close position
	closeReq := order.ClosePositionRequest{
		SubAccountNo: "045C000123-1",
		ContractCode: "ZCEU26",
		LongQty:      5,
		ShortQty:     0,
		MakerID:      "1001",
	}
	closure, err := svc.ClosePosition(ctx, closeReq)
	require.NoError(t, err)
	assert.Equal(t, "CLOSE", closure.ActionType)

	// Reverse position
	reverseReq := order.ReversePositionRequest{
		SubAccountNo: "045C000123-1",
		ContractCode: "ZCEU26",
		CurrentSide:  entity.SideBuy,
		CurrentQty:   5,
		TargetQty:    5,
		MakerID:      "1001",
	}
	revClosure, err := svc.ReversePosition(ctx, reverseReq)
	require.NoError(t, err)
	assert.Equal(t, "REVERSE", revClosure.ActionType)
}
