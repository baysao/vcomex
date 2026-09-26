package entity

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOrder_LifecycleAndTransitions(t *testing.T) {
	price := decimal.RequireFromString("62.5000")
	ord, err := NewOrder(
		1001,
		"cl-ord-001",
		"045C000123-1",
		"ZLEK25",
		SideBuy,
		OrderTypeLO,
		price,
		10,
	)
	require.NoError(t, err)
	assert.Equal(t, OrderStatusPendingSend, ord.Status)
	assert.Equal(t, int64(10), ord.RemainingQuantity)
	assert.Equal(t, int64(0), ord.FilledQuantity)
	assert.False(t, ord.IsFinal())

	// MarkSent
	err = ord.MarkSent("MXV-ORD-999")
	require.NoError(t, err)
	assert.Equal(t, OrderStatusSent, ord.Status)
	assert.Equal(t, "MXV-ORD-999", *ord.MXVOrderID)

	// Partial fill 4 lots @ 62.50
	fill1Price := decimal.RequireFromString("62.5000")
	err = ord.ApplyFill(4, fill1Price)
	require.NoError(t, err)
	assert.Equal(t, OrderStatusPartialFilled, ord.Status)
	assert.Equal(t, int64(4), ord.FilledQuantity)
	assert.Equal(t, int64(6), ord.RemainingQuantity)
	assert.True(t, ord.AverageFillPrice.Equal(fill1Price))
	assert.False(t, ord.IsFinal())

	// Complete fill remaining 6 lots @ 62.60
	fill2Price := decimal.RequireFromString("62.6000")
	err = ord.ApplyFill(6, fill2Price)
	require.NoError(t, err)
	assert.Equal(t, OrderStatusFilled, ord.Status)
	assert.Equal(t, int64(10), ord.FilledQuantity)
	assert.Equal(t, int64(0), ord.RemainingQuantity)
	assert.True(t, ord.IsFinal())

	// (4*62.50 + 6*62.60) / 10 = (250 + 375.6) / 10 = 625.6 / 10 = 62.56
	expectedAvg := decimal.RequireFromString("62.5600")
	assert.True(t, ord.AverageFillPrice.Equal(expectedAvg))

	// Cannot fill or cancel after final
	err = ord.ApplyFill(1, fill2Price)
	assert.ErrorIs(t, err, ErrInvalidOrderStateTransition)

	err = ord.Cancel()
	assert.ErrorIs(t, err, ErrInvalidOrderStateTransition)
}

func TestOrder_ValidationInvariants(t *testing.T) {
	price := decimal.RequireFromString("62.5000")

	// Invalid quantity <= 0
	_, err := NewOrder(1, "cl-1", "sub-1", "ZLEK25", SideBuy, OrderTypeLO, price, 0)
	assert.ErrorIs(t, err, ErrInvalidOrderQuantity)

	// Invalid price for limit order
	_, err = NewOrder(1, "cl-1", "sub-1", "ZLEK25", SideBuy, OrderTypeLO, decimal.Zero, 5)
	assert.ErrorIs(t, err, ErrInvalidOrderPrice)

	// Rejection
	ord, err := NewOrder(2, "cl-2", "sub-1", "ZLEK25", SideSell, OrderTypeMKT, decimal.Zero, 5)
	require.NoError(t, err)
	err = ord.Reject("Pre-trade risk failed: margin insufficient")
	require.NoError(t, err)
	assert.Equal(t, OrderStatusRejected, ord.Status)
	assert.True(t, ord.IsFinal())
	assert.Equal(t, "Pre-trade risk failed: margin insufficient", *ord.RejectReason)
}

func TestOrder_SetConditional(t *testing.T) {
	// LO không hỗ trợ stop price
	lo, err := NewOrder(1, "cl-1", "sub-1", "ZLEK25", SideBuy, OrderTypeLO, decimal.NewFromInt(62), 5)
	require.NoError(t, err)
	err = lo.SetConditional(decimal.NewFromInt(60))
	assert.ErrorIs(t, err, ErrInvalidOrderStateTransition)

	// STP stop <= 0 → lỗi
	stp, err := NewOrder(2, "cl-2", "sub-1", "ZLEK25", SideBuy, OrderTypeSTP, decimal.Zero, 5)
	require.NoError(t, err)
	err = stp.SetConditional(decimal.Zero)
	assert.ErrorIs(t, err, ErrInvalidStopPrice)

	// STL Mua: price < stop → lỗi (ma trận §4)
	stlBuy, err := NewOrder(3, "cl-3", "sub-1", "ZLEK25", SideBuy, OrderTypeSTL, decimal.NewFromInt(45), 5)
	require.NoError(t, err)
	err = stlBuy.SetConditional(decimal.NewFromInt(47))
	assert.ErrorIs(t, err, ErrInvalidStopPrice)

	// STL Bán: price > stop → lỗi (ma trận §4)
	stlSell, err := NewOrder(4, "cl-4", "sub-1", "ZLEK25", SideSell, OrderTypeSTL, decimal.NewFromInt(45), 5)
	require.NoError(t, err)
	err = stlSell.SetConditional(decimal.NewFromInt(43))
	assert.ErrorIs(t, err, ErrInvalidStopPrice)

	// STP hợp lệ → StopPrice gán đúng
	stpOK, err := NewOrder(5, "cl-5", "sub-1", "ZLEK25", SideBuy, OrderTypeSTP, decimal.Zero, 5)
	require.NoError(t, err)
	require.NoError(t, stpOK.SetConditional(decimal.NewFromInt(47)))
	require.NotNil(t, stpOK.StopPrice)
	assert.True(t, stpOK.StopPrice.Equal(decimal.NewFromInt(47)))

	// STL Mua hợp lệ: price 48 >= stop 47
	stlOK, err := NewOrder(6, "cl-6", "sub-1", "ZLEK25", SideBuy, OrderTypeSTL, decimal.NewFromInt(48), 5)
	require.NoError(t, err)
	require.NoError(t, stlOK.SetConditional(decimal.NewFromInt(47)))
	require.NotNil(t, stlOK.StopPrice)
	assert.True(t, stlOK.StopPrice.Equal(decimal.NewFromInt(47)))
}
