package order_test

import (
	"context"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/fix"
	"fcom-trading-platform/internal/usecase/order"
)

// mock event publisher for order usecase tests
type mockEventPublisher struct {
	placed   []*entity.Order
	executed []*entity.Order
	canceled []*entity.Order
	rejected []*entity.Order
}

func (m *mockEventPublisher) PublishExecutionReport(_ context.Context, o *entity.Order) error {
	return nil
}

func (m *mockEventPublisher) PublishOrderPlaced(_ context.Context, o *entity.Order) error {
	m.placed = append(m.placed, o)
	return nil
}

func (m *mockEventPublisher) PublishOrderExecution(_ context.Context, o *entity.Order) error {
	m.executed = append(m.executed, o)
	return nil
}

func (m *mockEventPublisher) PublishOrderCanceled(_ context.Context, o *entity.Order) error {
	m.canceled = append(m.canceled, o)
	return nil
}

func (m *mockEventPublisher) PublishOrderRejected(_ context.Context, o *entity.Order, _ string) error {
	m.rejected = append(m.rejected, o)
	return nil
}

func TestCancelOrderUseCase_SuccessAndErrors(t *testing.T) {
	ctx := context.Background()
	orderRepo := inmemory.NewInMemoryOrderRepository()
	fixGateway := fix.NewQuickFIXGatewayAdapter("FCOM_TV045", "MXV_GW")
	eventPub := &mockEventPublisher{}

	uc := order.NewCancelOrderUseCase(orderRepo, fixGateway, eventPub)

	// Tạo lệnh ở trạng thái SENT
	ord, err := entity.NewOrder(
		9001,
		"ORD_CANCEL_ME",
		"045C000123-1",
		"ZCEZ24",
		entity.SideBuy,
		entity.OrderTypeLO,
		decimal.NewFromFloat(450.00),
		2,
	)
	require.NoError(t, err)
	require.NoError(t, ord.MarkSent("MXV_9999"))
	require.NoError(t, orderRepo.Save(ctx, ord))

	// 1. Hủy lệnh thành công bằng ClientOrderID
	canceledOrd, err := uc.Execute(ctx, order.CancelOrderInput{
		ClientOrderID: ord.ClientOrderID,
		SubAccountNo:  ord.SubAccountNo,
	})
	require.NoError(t, err)
	assert.Equal(t, ord.ClientOrderID, canceledOrd.ClientOrderID)

	// Kiểm tra điện FIX 35=F đã được tạo trong Gateway
	raw := fixGateway.GetSentRawMessage("CANCEL_" + ord.ClientOrderID)
	assert.NotEmpty(t, raw)
	assert.Contains(t, raw, "35=F|")
	assert.Contains(t, raw, "41=ORD_CANCEL_ME|")

	// 2. Lỗi: Order Not Found
	_, err = uc.Execute(ctx, order.CancelOrderInput{
		ClientOrderID: "NON_EXISTENT",
	})
	assert.ErrorIs(t, err, entity.ErrOrderNotFound)

	// 3. Lỗi: SubAccount Không khớp
	_, err = uc.Execute(ctx, order.CancelOrderInput{
		ClientOrderID: ord.ClientOrderID,
		SubAccountNo:  "WRONG_SUB_ACC",
	})
	assert.Error(t, err)

	// 4. Lỗi: Không thể hủy lệnh ở trạng thái FILLED
	filledOrd, err := entity.NewOrder(
		9002,
		"ORD_FILLED",
		"045C000123-1",
		"ZCEZ24",
		entity.SideBuy,
		entity.OrderTypeLO,
		decimal.NewFromFloat(450.00),
		1,
	)
	require.NoError(t, err)
	require.NoError(t, filledOrd.MarkSent("MXV_FILLED"))
	require.NoError(t, filledOrd.ApplyFill(1, decimal.NewFromFloat(450.00)))
	require.NoError(t, orderRepo.Save(ctx, filledOrd))

	_, err = uc.Execute(ctx, order.CancelOrderInput{
		ClientOrderID: filledOrd.ClientOrderID,
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cannot cancel order in status FILLED")

	// 5. Hủy bằng OrderID
	canceledByID, err := uc.Execute(ctx, order.CancelOrderInput{
		OrderID: ord.OrderID,
	})
	require.NoError(t, err)
	assert.Equal(t, ord.OrderID, canceledByID.OrderID)

	// 6. Lỗi: Thiếu cả OrderID và ClientOrderID
	_, err = uc.Execute(ctx, order.CancelOrderInput{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "must specify either ClientOrderID or OrderID")

	// 7. Hủy thành công khi lệnh ở trạng thái PARTIAL_FILLED
	partOrd, _ := entity.NewOrder(9003, "ORD_PART_CANCEL", "045C000123-1", "ZCEZ24", entity.SideBuy, entity.OrderTypeLO, decimal.NewFromFloat(450.00), 2)
	_ = partOrd.MarkSent("MXV_PART")
	_ = partOrd.ApplyFill(1, decimal.NewFromFloat(450.00))
	_ = orderRepo.Save(ctx, partOrd)

	canceledPart, err := uc.Execute(ctx, order.CancelOrderInput{ClientOrderID: partOrd.ClientOrderID})
	require.NoError(t, err)
	assert.Equal(t, partOrd.ClientOrderID, canceledPart.ClientOrderID)
}
