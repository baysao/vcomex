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

// mockCommodityRepoForOrder mocks port.CommodityRepository
type mockCommodityRepoForOrder struct {
	commodities map[string]*entity.Commodity
}

func (m *mockCommodityRepoForOrder) FindByCode(_ context.Context, code string) (*entity.Commodity, error) {
	c, ok := m.commodities[code]
	if !ok {
		return nil, entity.ErrOrderNotFound
	}
	return c, nil
}

func (m *mockCommodityRepoForOrder) Save(_ context.Context, c *entity.Commodity) error {
	m.commodities[c.CommodityCode] = c
	return nil
}

func TestExecutionReportHandler_AllStatuses(t *testing.T) {
	ctx := context.Background()
	orderRepo := inmemory.NewInMemoryOrderRepository()
	positionRepo := inmemory.NewInMemoryPositionRepository()
	subAccountRepo := inmemory.NewInMemorySubAccountRepository()
	contractRepo := inmemory.NewInMemoryContractRepository()
	eventPublisher := &mockEventPublisher{}

	commRepo := &mockCommodityRepoForOrder{
		commodities: map[string]*entity.Commodity{
			"ZCE": {
				CommodityCode:     "ZCE",
				CommodityName:     "Ngô CBOT",
				InitialMarginOrig: decimal.NewFromInt(1000),
			},
		},
	}

	contract := &entity.Contract{
		ContractCode:  "ZCEZ24",
		CommodityCode: "ZCE",
		Status:        "ACTIVE",
	}
	require.NoError(t, contractRepo.Save(ctx, contract))

	handler := order.NewExecutionReportHandler(
		orderRepo,
		positionRepo,
		subAccountRepo,
		contractRepo,
		commRepo,
		eventPublisher,
	)

	// Tạo Order ở trạng thái SENT
	ord, err := entity.NewOrder(
		8001,
		"ORD_EXEC_TEST",
		"045C000123-1",
		"ZCEZ24",
		entity.SideBuy,
		entity.OrderTypeLO,
		decimal.NewFromFloat(450.00),
		2,
	)
	require.NoError(t, err)
	require.NoError(t, ord.MarkSent("TEMP_MXV"))
	require.NoError(t, orderRepo.Save(ctx, ord))

	// 1. Test OrdStatus = "0" (New - Vào sổ)
	err = handler.HandleExecutionReport(ctx, &fix.ExecutionReportDTO{
		ClOrdID:   ord.ClientOrderID,
		OrderID:   "MXV_REAL_001",
		OrdStatus: "0",
	})
	require.NoError(t, err)
	savedOrd, _ := orderRepo.FindByClientOrderID(ctx, ord.ClientOrderID)
	assert.Equal(t, "MXV_REAL_001", *savedOrd.MXVOrderID)

	// 2. Test OrdStatus = "2" (Filled - Khớp lệnh 100%)
	err = handler.HandleExecutionReport(ctx, &fix.ExecutionReportDTO{
		ClOrdID:   ord.ClientOrderID,
		OrderID:   "MXV_REAL_001",
		OrdStatus: "2",
		LastQty:   2,
		LastPx:    decimal.NewFromFloat(450.00),
		CumQty:    2,
		AvgPx:     decimal.NewFromFloat(450.00),
	})
	require.NoError(t, err)

	filledOrd, _ := orderRepo.FindByClientOrderID(ctx, ord.ClientOrderID)
	assert.Equal(t, entity.OrderStatusFilled, filledOrd.Status)
	assert.Equal(t, int64(2), filledOrd.FilledQuantity)
	assert.Equal(t, int64(0), filledOrd.RemainingQuantity)

	// Kiểm tra vị thế Position được tự động mở
	pos, err := positionRepo.FindByContract(ctx, ord.SubAccountNo, ord.ContractCode)
	require.NoError(t, err)
	require.NotNil(t, pos)
	assert.Equal(t, int64(2), pos.OpenQuantity)
	assert.Equal(t, entity.SideBuy, pos.Side)
	assert.True(t, pos.AvgCostPrice.Equal(decimal.NewFromFloat(450.00)))

	// 3. Test OrdStatus = "4" (Canceled)
	cancelOrd, err := entity.NewOrder(8002, "ORD_TO_BE_CANCELED", "045C000123-1", "ZCEZ24",
		entity.SideSell, entity.OrderTypeLO, decimal.NewFromFloat(460.00), 1)
	require.NoError(t, err)
	require.NoError(t, cancelOrd.MarkSent("MXV_CANCEL_TEST"))
	require.NoError(t, orderRepo.Save(ctx, cancelOrd))

	err = handler.HandleExecutionReport(ctx, &fix.ExecutionReportDTO{
		OrigClOrdID: cancelOrd.ClientOrderID,
		OrdStatus:   "4",
	})
	require.NoError(t, err)
	savedCanceled, _ := orderRepo.FindByClientOrderID(ctx, cancelOrd.ClientOrderID)
	assert.Equal(t, entity.OrderStatusCanceled, savedCanceled.Status)

	// 4. Test OrdStatus = "8" (Rejected)
	rejOrd, err := entity.NewOrder(8003, "ORD_TO_BE_REJECTED", "045C000123-1", "ZCEZ24",
		entity.SideBuy, entity.OrderTypeLO, decimal.NewFromFloat(450.00), 1)
	require.NoError(t, err)
	require.NoError(t, rejOrd.MarkSent("MXV_REJ"))
	require.NoError(t, orderRepo.Save(ctx, rejOrd))

	err = handler.HandleExecutionReport(ctx, &fix.ExecutionReportDTO{
		ClOrdID:   rejOrd.ClientOrderID,
		OrdStatus: "8",
		Text:      "Trading session closed",
	})
	require.NoError(t, err)
	savedRej, _ := orderRepo.FindByClientOrderID(ctx, rejOrd.ClientOrderID)
	assert.Equal(t, entity.OrderStatusRejected, savedRej.Status)
	assert.Contains(t, *savedRej.RejectReason, "Trading session closed")

	// 5. Test cùng chiều: Mua thêm vào vị thế Long đang có
	buyMoreOrd, _ := entity.NewOrder(8004, "ORD_BUY_MORE", "045C000123-1", "ZCEZ24",
		entity.SideBuy, entity.OrderTypeLO, decimal.NewFromFloat(460.00), 1)
	_ = buyMoreOrd.MarkSent("MXV_BUY_MORE")
	_ = orderRepo.Save(ctx, buyMoreOrd)

	err = handler.HandleExecutionReport(ctx, &fix.ExecutionReportDTO{
		ClOrdID:      buyMoreOrd.ClientOrderID,
		OrdStatus:    "2",
		LastQty:      1,
		LastPx:       decimal.NewFromFloat(460.00),
		CumQty:       1,
		AvgPx:        decimal.NewFromFloat(460.00),
		ExecID:       "EXEC_BUY_MORE",
		OrderID:      "MXV_BUY_MORE",
	})
	require.NoError(t, err)
	posUpdated, _ := positionRepo.FindByContract(ctx, buyMoreOrd.SubAccountNo, buyMoreOrd.ContractCode)
	assert.Equal(t, int64(3), posUpdated.OpenQuantity) // 2 cũ + 1 mới

	// 6. Test ngược chiều: Bán 1 lot đóng bớt vị thế Long
	sellPartOrd, _ := entity.NewOrder(8005, "ORD_SELL_PART", "045C000123-1", "ZCEZ24",
		entity.SideSell, entity.OrderTypeLO, decimal.NewFromFloat(455.00), 1)
	_ = sellPartOrd.MarkSent("MXV_SELL_PART")
	_ = orderRepo.Save(ctx, sellPartOrd)

	err = handler.HandleExecutionReport(ctx, &fix.ExecutionReportDTO{
		ClOrdID:      sellPartOrd.ClientOrderID,
		OrdStatus:    "2",
		LastQty:      1,
		LastPx:       decimal.NewFromFloat(455.00),
		CumQty:       1,
		AvgPx:        decimal.NewFromFloat(455.00),
		ExecID:       "EXEC_SELL_PART",
		OrderID:      "MXV_SELL_PART",
	})
	require.NoError(t, err)
	posReduced, _ := positionRepo.FindByContract(ctx, sellPartOrd.SubAccountNo, sellPartOrd.ContractCode)
	assert.Equal(t, int64(2), posReduced.OpenQuantity) // 3 - 1 = 2

	// 7. Test ngược chiều: Bán 2 lot tất toán toàn bộ vị thế Long
	sellCloseOrd, _ := entity.NewOrder(8006, "ORD_SELL_CLOSE", "045C000123-1", "ZCEZ24",
		entity.SideSell, entity.OrderTypeLO, decimal.NewFromFloat(455.00), 2)
	_ = sellCloseOrd.MarkSent("MXV_SELL_CLOSE")
	_ = orderRepo.Save(ctx, sellCloseOrd)

	err = handler.HandleExecutionReport(ctx, &fix.ExecutionReportDTO{
		ClOrdID:      sellCloseOrd.ClientOrderID,
		OrdStatus:    "2",
		LastQty:      2,
		LastPx:       decimal.NewFromFloat(455.00),
		CumQty:       2,
		AvgPx:        decimal.NewFromFloat(455.00),
		ExecID:       "EXEC_SELL_CLOSE",
		OrderID:      "MXV_SELL_CLOSE",
	})
	require.NoError(t, err)
	posClosed, _ := positionRepo.FindByContract(ctx, sellCloseOrd.SubAccountNo, sellCloseOrd.ContractCode)
	assert.Equal(t, int64(0), posClosed.OpenQuantity)

	// 8. Lỗi: Order not found
	err = handler.HandleExecutionReport(ctx, &fix.ExecutionReportDTO{
		ClOrdID:   "UNKNOWN_ORD",
		OrdStatus: "2",
	})
	assert.ErrorIs(t, err, entity.ErrOrderNotFound)

	// 9. Lỗi: Unhandled OrdStatus
	err = handler.HandleExecutionReport(ctx, &fix.ExecutionReportDTO{
		ClOrdID:   buyMoreOrd.ClientOrderID,
		OrdStatus: "99",
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported OrdStatus")
}
