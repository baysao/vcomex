package entity

import (
	"time"

	"github.com/shopspring/decimal"
)

type AccountRiskLevel string

const (
	RiskLevelSafe       AccountRiskLevel = "SAFE"       // AF >= 100%
	RiskLevelWarning    AccountRiskLevel = "WARNING"    // 80% <= AF < 100%
	RiskLevelCallMargin AccountRiskLevel = "CALL_MARGIN" // 70% <= AF < 80%
	RiskLevelForceClose AccountRiskLevel = "FORCE_CLOSE" // AF < 70%
)

type ViolationType string

const (
	ViolationMXVCallMargin  ViolationType = "MXV_CALL_MARGIN"
	ViolationTVKDCallMargin ViolationType = "TVKD_CALL_MARGIN"
	ViolationMXVForceClose  ViolationType = "MXV_FORCE_CLOSE"
	ViolationTVKDForceClose ViolationType = "TVKD_FORCE_CLOSE"
)

type ViolationStatus string

const (
	ViolationStatusPending     ViolationStatus = "PENDING"
	ViolationStatusActionTaken ViolationStatus = "ACTION_TAKEN"
	ViolationStatusResolved    ViolationStatus = "RESOLVED"
)

type AccountRiskStatus struct {
	ID                string           `json:"id"`
	SubAccountID      string           `json:"sub_account_id"`
	CustomerID        string           `json:"customer_id"`
	CustomerName      string           `json:"customer_name"`
	TVKDBalance       decimal.Decimal  `json:"tvkd_balance"`
	MXVBalance        decimal.Decimal  `json:"mxv_balance"`
	TotalEquity       decimal.Decimal  `json:"total_equity"`
	RequiredMargin    decimal.Decimal  `json:"required_margin"`
	MaintenanceMargin decimal.Decimal  `json:"maintenance_margin"`
	AFRatio           decimal.Decimal  `json:"af_ratio"` // Ratio in percentage, e.g. 75.50
	Status            AccountRiskLevel `json:"status"`
	UpdatedAt         time.Time        `json:"updated_at"`
}

type MarginViolation struct {
	ID                string          `json:"id"`
	SubAccountID      string          `json:"sub_account_id"`
	CustomerName      string          `json:"customer_name"`
	ViolationType     ViolationType   `json:"violation_type"`
	AFRatioAtViolation decimal.Decimal `json:"af_ratio_at_violation"`
	Status            ViolationStatus `json:"status"`
	ActionTaken       *string         `json:"action_taken,omitempty"`
	ActionBy          *string         `json:"action_by,omitempty"`
	ActionAt          *time.Time      `json:"action_at,omitempty"`
	DetectedAt        time.Time       `json:"detected_at"`
}

func (v *MarginViolation) RequiresOrderCancel() bool {
	return v.ViolationType == ViolationMXVCallMargin || v.ViolationType == ViolationTVKDCallMargin
}

func (v *MarginViolation) RequiresForceClose() bool {
	return v.ViolationType == ViolationMXVForceClose || v.ViolationType == ViolationTVKDForceClose
}

type PendingOrderCancel struct {
	ID           string          `json:"id"`
	ViolationID  string          `json:"violation_id"`
	OrderID      string          `json:"order_id"`
	ContractCode string          `json:"contract_code"`
	Side         string          `json:"side"` // BUY/SELL
	RemainingQty decimal.Decimal `json:"remaining_qty"`
	Status       string          `json:"status"` // PENDING / CANCELLED / FAILED
}

type PositionForceClose struct {
	ID           string          `json:"id"`
	ViolationID  string          `json:"violation_id"`
	SubAccountID string          `json:"sub_account_id"`
	ContractCode string          `json:"contract_code"`
	LongQty      decimal.Decimal `json:"long_qty"`
	ShortQty     decimal.Decimal `json:"short_qty"`
	AvgCost      decimal.Decimal `json:"avg_cost"`
	Status       string          `json:"status"` // PENDING / CLOSED / FAILED
}
