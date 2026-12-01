package order_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/usecase/order"
)

func mustCondState(t *testing.T, reg *order.ConditionalRegistry, orderID int64) order.ConditionalState {
	st, ok := reg.State(orderID)
	require.True(t, ok)
	return st
}

func TestConditionalRegistry_StateMachine(t *testing.T) {
	reg := order.NewConditionalRegistry()

	ord := &entity.Order{OrderID: 1, ContractCode: "ZLEK26", Status: entity.OrderStatusPendingSend}
	require.NoError(t, reg.Arm(ord))
	assert.Equal(t, order.ConditionalArmed, mustCondState(t, reg, 1))

	// Arm trùng orderID → lỗi
	require.Error(t, reg.Arm(ord))

	// Snapshot theo contract
	arms := reg.ArmedByContract("ZLEK26")
	require.Len(t, arms, 1)
	assert.Empty(t, reg.ArmedByContract("OTHER"))

	// Exactly-once trigger: lần 2 trả false
	stored, ok := reg.MarkTriggered(1)
	require.True(t, ok)
	require.NotNil(t, stored)
	_, ok = reg.MarkTriggered(1)
	assert.False(t, ok)
	// Cancel trên lệnh đã TRIGGERED cũng false
	assert.False(t, reg.MarkCanceled(1))
	assert.Equal(t, order.ConditionalTriggered, mustCondState(t, reg, 1))

	// Path cancel
	ord2 := &entity.Order{OrderID: 2, ContractCode: "ZLEK26"}
	require.NoError(t, reg.Arm(ord2))
	assert.True(t, reg.MarkCanceled(2))
	assert.Equal(t, order.ConditionalCanceled, mustCondState(t, reg, 2))

	// Snapshot trả bản sao — mutate không ảnh hưởng registry
	ord3 := &entity.Order{OrderID: 3, ContractCode: "ZLEK26", Quantity: 5}
	require.NoError(t, reg.Arm(ord3))
	for _, s := range reg.ArmedByContract("ZLEK26") {
		if s.OrderID == 3 {
			s.Quantity = 999
		}
	}
	stored3, ok := reg.MarkTriggered(3)
	require.True(t, ok)
	assert.Equal(t, int64(5), stored3.Quantity)

	// Len theo dõi toàn bộ lệnh đã đăng ký
	assert.Equal(t, 3, reg.Len())
}
