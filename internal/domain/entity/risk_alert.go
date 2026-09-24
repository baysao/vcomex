package entity

import (
	"time"

	"github.com/shopspring/decimal"
)

// AlertChannel xác định các kênh phát thông báo rủi ro đa phương tiện
type AlertChannel string

const (
	ChannelSMS        AlertChannel = "SMS"
	ChannelPush       AlertChannel = "PUSH"
	ChannelEmail      AlertChannel = "EMAIL"
	ChannelBackoffice AlertChannel = "BACKOFFICE"
)

// RiskAlertEvent đại diện cho một sự kiện cảnh báo vi phạm tỷ lệ ký quỹ được phát sinh
type RiskAlertEvent struct {
	AlertID      string             `json:"alert_id"`
	SubAccountNo string             `json:"sub_account_no"`
	Status       MarginHealthStatus `json:"status"`
	MarginRatio  decimal.Decimal    `json:"margin_ratio"`
	TotalEquity  decimal.Decimal    `json:"total_equity_vnd"`
	RequiredMM   decimal.Decimal    `json:"required_mm_vnd"`
	Message      string             `json:"message"`
	ChannelsSent []AlertChannel     `json:"channels_sent"`
	CreatedAt    time.Time          `json:"created_at"`
}

// LiquidationRecord lưu vết lịch sử phiên cưỡng chế đóng vị thế tự động (Auto Force Close)
type LiquidationRecord struct {
	LiquidationID         string          `json:"liquidation_id"`
	SubAccountNo          string          `json:"sub_account_no"`
	TriggerMarginRatio    decimal.Decimal `json:"trigger_margin_ratio"`
	CancelledOrdersCount  int             `json:"cancelled_orders_count"`
	GeneratedOrderIDs     []int64         `json:"generated_order_ids"`
	ClosedPositionsCount  int             `json:"closed_positions_count"`
	ExecutionDurationMs   int64           `json:"execution_duration_ms"`
	Success               bool            `json:"success"`
	ErrorMessage          string          `json:"error_message,omitempty"`
	CreatedAt             time.Time       `json:"created_at"`
}
