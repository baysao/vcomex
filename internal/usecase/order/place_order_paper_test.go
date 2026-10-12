package order_test

import (
	"context"
	"strings"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/usecase/order"
)

// TestPlaceOrder_PaperSkipsVenue chứng minh AC-1: paper chặn venue nhưng vẫn đi
// hết vòng đời SENT (fill/cancel test được), mxv_order_id mang tiền tố PAPER-.
func TestPlaceOrder_PaperSkipsVenue(t *testing.T) {
	subAccountRepo, contractRepo, orderRepo := setupTestEnvironment(t)
	riskValidator := &MockRiskValidator{shouldFail: false}
	fixGateway := &MockFIXGateway{}
	eventPublisher := &MockEventPublisher{}

	uc := order.NewPlaceOrderUseCase(
		subAccountRepo,
		contractRepo,
		orderRepo,
		riskValidator,
		fixGateway,
		eventPublisher,
	)

	input := order.PlaceOrderInput{
		OrderID:       888002,
		ClientOrderID: "CL-PAPER-001",
		SubAccountNo:  "045C000123-1",
		ContractCode:  "ZLEK25",
		Side:          entity.SideBuy,
		OrderType:     entity.OrderTypeLO,
		Price:         decimal.RequireFromString("62.5000"),
		Quantity:      2,
		Paper:         true,
	}

	output, err := uc.Execute(context.Background(), input)
	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Order)

	// Venue KHÔNG được chạm: 0 call.
	assert.Empty(t, fixGateway.sentOrders, "paper không được gửi điện FIX nào")

	// Vòng đời vẫn SENT để fill/cancel test được, id phân biệt rõ.
	assert.Equal(t, entity.OrderStatusSent, output.Order.Status)
	require.NotNil(t, output.Order.MXVOrderID)
	assert.True(t, strings.HasPrefix(*output.Order.MXVOrderID, "PAPER-"),
		"mxv_order_id paper phải tiền tố PAPER-, nhận %q", *output.Order.MXVOrderID)

	// Persist + event như live.
	saved, err := orderRepo.FindByID(context.Background(), 888002)
	require.NoError(t, err)
	assert.Equal(t, entity.OrderStatusSent, saved.Status)
	assert.Len(t, eventPublisher.placedEvents, 1)
}

// TestPlaceOrder_NonPaperDefaultUnchanged khóa hành vi cũ: không khai Paper ⇒
// vẫn gửi venue như trước (bẫy hồi quy cho flag mới).
func TestPlaceOrder_NonPaperDefaultUnchanged(t *testing.T) {
	subAccountRepo, contractRepo, orderRepo := setupTestEnvironment(t)
	fixGateway := &MockFIXGateway{}

	uc := order.NewPlaceOrderUseCase(
		subAccountRepo,
		contractRepo,
		orderRepo,
		&MockRiskValidator{shouldFail: false},
		fixGateway,
		&MockEventPublisher{},
	)

	input := order.PlaceOrderInput{
		OrderID:       888003,
		ClientOrderID: "CL-LIVE-001",
		SubAccountNo:  "045C000123-1",
		ContractCode:  "ZLEK25",
		Side:          entity.SideBuy,
		OrderType:     entity.OrderTypeLO,
		Price:         decimal.RequireFromString("62.5000"),
		Quantity:      2,
	}

	output, err := uc.Execute(context.Background(), input)
	require.NoError(t, err)
	assert.Len(t, fixGateway.sentOrders, 1, "mặc định (Paper=false) phải gửi venue")
	assert.Equal(t, "MXV-EXEC-123456", *output.Order.MXVOrderID)
}
