package entity

import (
	"github.com/shopspring/decimal"
)

// MarginHealthStatus định danh trạng thái an toàn ký quỹ của tiểu khoản
type MarginHealthStatus string

const (
	MarginStatusSafe         MarginHealthStatus = "SAFE"                // Margin Ratio >= 100%
	MarginStatusWarning      MarginHealthStatus = "WARNING"             // 80% <= Margin Ratio < 100%
	MarginStatusCallMargin   MarginHealthStatus = "CALL_MARGIN"         // 70% <= Margin Ratio < 80%
	MarginStatusForceClose   MarginHealthStatus = "FORCE_CLOSE_PENDING" // Margin Ratio < 70%
)

// AccountEquity chứa các chỉ số tài sản ròng và ký quỹ được quy đổi về đồng tiền hạch toán (VND)
type AccountEquity struct {
	SubAccountNo             string          `json:"sub_account_no"`
	CashBalanceTVKD          decimal.Decimal `json:"cash_balance_tvkd"`
	CashBalanceMXV           decimal.Decimal `json:"cash_balance_mxv"`
	TotalUnrealizedPnLUSD    decimal.Decimal `json:"total_unrealized_pnl_usd"`
	ExchangeRateUSDVND       decimal.Decimal `json:"exchange_rate_usd_vnd"`
	TotalUnrealizedPnLVND    decimal.Decimal `json:"total_unrealized_pnl_vnd"`
	TotalEquityVND           decimal.Decimal `json:"total_equity_vnd"`
	TotalInitialMarginVND    decimal.Decimal `json:"total_initial_margin_vnd"`
	TotalMaintenanceMarginVND decimal.Decimal `json:"total_maintenance_margin_vnd"`
	UsableMarginVND          decimal.Decimal `json:"usable_margin_vnd"`
}

// MarginEvaluationResult chứa kết quả đánh giá tỷ lệ ký quỹ và trạng thái xử lý rủi ro
type MarginEvaluationResult struct {
	SubAccountNo    string             `json:"sub_account_no"`
	Equity          AccountEquity      `json:"equity"`
	MarginRatio     decimal.Decimal    `json:"margin_ratio"` // Tỷ lệ %: (TotalEquity / TotalMaintenanceMargin) * 100
	Status          MarginHealthStatus `json:"status"`
	CanOpenPosition bool               `json:"can_open_position"`
	CanWithdraw     bool               `json:"can_withdraw"`
}

// DetermineMarginStatus phân loại trạng thái ký quỹ dựa trên Margin Ratio %
func DetermineMarginStatus(marginRatio decimal.Decimal, hasPositions bool) MarginHealthStatus {
	// Nếu không có vị thế mở, tài khoản luôn ở trạng thái SAFE
	if !hasPositions {
		return MarginStatusSafe
	}

	hundred := decimal.NewFromInt(100)
	eighty := decimal.NewFromInt(80)
	seventy := decimal.NewFromInt(70)

	if marginRatio.GreaterThanOrEqual(hundred) {
		return MarginStatusSafe
	}
	if marginRatio.GreaterThanOrEqual(eighty) {
		return MarginStatusWarning
	}
	if marginRatio.GreaterThanOrEqual(seventy) {
		return MarginStatusCallMargin
	}
	return MarginStatusForceClose
}
