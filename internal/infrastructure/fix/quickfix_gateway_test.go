package fix_test

import (
	"context"
	"strings"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/fix"
)

func TestQuickFIXGatewayAdapter_SendNewOrderSingle_35D(t *testing.T) {
	ctx := context.Background()
	gateway := fix.NewQuickFIXGatewayAdapter("FCOM_TV045", "MXV_GW")

	ord, err := entity.NewOrder(
		1001,
		"ORD_20260924_001",
		"045C000123-1",
		"ZCEZ24",
		entity.SideBuy,
		entity.OrderTypeLO,
		decimal.NewFromFloat(450.25),
		2,
	)
	require.NoError(t, err)

	raw, err := gateway.SendNewOrderSingle(ctx, ord)
	require.NoError(t, err)

	// Kiểm tra các Tag chuẩn FIX 4.4
	assert.True(t, strings.Contains(raw, "8=FIX.4.4|"))
	assert.True(t, strings.Contains(raw, "35=D|"))
	assert.True(t, strings.Contains(raw, "49=FCOM_TV045|"))
	assert.True(t, strings.Contains(raw, "56=MXV_GW|"))
	assert.True(t, strings.Contains(raw, "11=ORD_20260924_001|"))
	assert.True(t, strings.Contains(raw, "55=ZCEZ24|"))
	assert.True(t, strings.Contains(raw, "54=1|")) // 1 = Buy
	assert.True(t, strings.Contains(raw, "38=2|"))
	assert.True(t, strings.Contains(raw, "40=2|")) // 2 = Limit
	assert.True(t, strings.Contains(raw, "44=450.25|"))
	assert.True(t, strings.Contains(raw, "1=045C000123-1|"))

	// Tra cứu lại từ internal cache
	cached := gateway.GetSentRawMessage(ord.ClientOrderID)
	assert.Equal(t, raw, cached)
}

func TestQuickFIXGatewayAdapter_SendOrderCancelRequest_35F(t *testing.T) {
	ctx := context.Background()
	gateway := fix.NewQuickFIXGatewayAdapter("FCOM_TV045", "MXV_GW")

	ord, err := entity.NewOrder(
		1002,
		"ORD_TO_CANCEL",
		"045C000123-1",
		"CLEV24",
		entity.SideSell,
		entity.OrderTypeLO,
		decimal.NewFromFloat(75.50),
		5,
	)
	require.NoError(t, err)

	err = gateway.SendOrderCancelRequest(ctx, ord)
	require.NoError(t, err)

	cancelClOrdID := "CANCEL_ORD_TO_CANCEL"
	raw := gateway.GetSentRawMessage(cancelClOrdID)
	require.NotEmpty(t, raw)

	assert.True(t, strings.Contains(raw, "35=F|"))
	assert.True(t, strings.Contains(raw, "41=ORD_TO_CANCEL|"))
	assert.True(t, strings.Contains(raw, "11=CANCEL_ORD_TO_CANCEL|"))
	assert.True(t, strings.Contains(raw, "54=2|")) // 2 = Sell
	assert.True(t, strings.Contains(raw, "38=5|"))
}

func TestQuickFIXGatewayAdapter_ParseExecutionReport_35_8(t *testing.T) {
	// Kịch bản 1: Parse Execution Report - New (Vào sổ lệnh)
	rawNew := "8=FIX.4.4|35=8|49=MXV_GW|56=FCOM_TV045|37=MXV_99182|11=ORD_001|17=EXEC_001|150=0|39=0|55=ZCEZ24|54=1|38=2|44=450.00|151=2|14=0|58=Order Accepted|"
	report, err := fix.ParseExecutionReport(rawNew)
	require.NoError(t, err)
	assert.Equal(t, "MXV_99182", report.OrderID)
	assert.Equal(t, "ORD_001", report.ClOrdID)
	assert.Equal(t, "0", report.OrdStatus)
	assert.Equal(t, "0", report.ExecType)
	assert.Equal(t, "ZCEZ24", report.Symbol)
	assert.Equal(t, entity.SideBuy, report.Side)

	// Kịch bản 2: Parse Execution Report - Filled (Khớp toàn bộ)
	rawFill := fix.BuildExecutionReportString(
		"MXV_99182", "ORD_001", "", "EXEC_002", "2", "2", "ZCEZ24",
		entity.SideBuy, decimal.NewFromFloat(450.00), 2, 2, decimal.NewFromFloat(450.00), "Trade Executed",
	)
	reportFill, err := fix.ParseExecutionReport(rawFill)
	require.NoError(t, err)
	assert.Equal(t, "2", reportFill.OrdStatus)
	assert.Equal(t, "2", reportFill.ExecType)
	assert.True(t, reportFill.LastPx.Equal(decimal.NewFromFloat(450.00)))
	assert.Equal(t, int64(2), reportFill.LastQty)
	assert.Equal(t, int64(2), reportFill.CumQty)

	// Kịch bản 3: Parse Execution Report - Canceled (Đã hủy)
	rawCancel := fix.BuildExecutionReportString(
		"MXV_99182", "CANCEL_001", "ORD_001", "EXEC_003", "4", "4", "ZCEZ24",
		entity.SideBuy, decimal.Zero, 0, 0, decimal.Zero, "Order Canceled",
	)
	reportCancel, err := fix.ParseExecutionReport(rawCancel)
	require.NoError(t, err)
	assert.Equal(t, "4", reportCancel.OrdStatus)
	assert.Equal(t, "ORD_001", reportCancel.OrigClOrdID)

	// Kịch bản 4: Invalid MsgType (Không phải 35=8)
	_, err = fix.ParseExecutionReport("8=FIX.4.4|35=0|108=30|")
	assert.Error(t, err)
}
