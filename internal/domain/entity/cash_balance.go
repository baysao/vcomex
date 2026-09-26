package entity

import (
	"time"

	"github.com/shopspring/decimal"
)

// CashBalance đại diện cho cấu trúc chi tiết số dư và ký quỹ của SubAccount
type CashBalance struct {
	SubAccountID          int64           `db:"sub_account_id" json:"sub_account_id"`
	SubAccountNo          string          `db:"sub_account_no" json:"sub_account_no"`
	TVKDBalance           decimal.Decimal `db:"tvkd_balance" json:"tvkd_balance"`
	MXVBalance            decimal.Decimal `db:"mxv_balance" json:"mxv_balance"`
	PendingDepositMargin  decimal.Decimal `db:"pending_deposit_margin" json:"pending_deposit_margin"`
	PendingWithdrawalTVKD decimal.Decimal `db:"pending_withdrawal_tvkd" json:"pending_withdrawal_tvkd"`
	PendingWithdrawalMXV  decimal.Decimal `db:"pending_withdrawal_mxv" json:"pending_withdrawal_mxv"`
	PendingWithdrawalNH   decimal.Decimal `db:"pending_withdrawal_nh" json:"pending_withdrawal_nh"`
	UsableBalanceTVKD     decimal.Decimal `db:"usable_balance_tvkd" json:"usable_balance_tvkd"`
	UsableBalanceMXV      decimal.Decimal `db:"usable_balance_mxv" json:"usable_balance_mxv"`
	UpdatedAt             time.Time       `db:"updated_at" json:"updated_at"`
	VersionID             int32           `db:"version_id" json:"version_id"`
}

// CalculateUsableBalances tự động tính toán lại số dư có thể dùng tại TVKD và MXV
func (cb *CashBalance) CalculateUsableBalances() {
	// Usable TVKD = TVKDBalance - PendingWithdrawalTVKD - PendingWithdrawalNH
	cb.UsableBalanceTVKD = cb.TVKDBalance.Sub(cb.PendingWithdrawalTVKD).Sub(cb.PendingWithdrawalNH)
	if cb.UsableBalanceTVKD.IsNegative() {
		cb.UsableBalanceTVKD = decimal.Zero
	}

	// Usable MXV = MXVBalance - PendingWithdrawalMXV
	cb.UsableBalanceMXV = cb.MXVBalance.Sub(cb.PendingWithdrawalMXV)
	if cb.UsableBalanceMXV.IsNegative() {
		cb.UsableBalanceMXV = decimal.Zero
	}
}

// PositionCostBasis đại diện cho cấu trúc lưu trữ giá vốn của vị thế cho giao dịch DC05
type PositionCostBasis struct {
	CostBasisID  int64           `db:"cost_basis_id" json:"cost_basis_id"`
	SubAccountID int64           `db:"sub_account_id" json:"sub_account_id"`
	SubAccountNo string          `db:"sub_account_no" json:"sub_account_no"`
	ContractCode string          `db:"contract_code" json:"contract_code"`
	LongQty      int32           `db:"long_qty" json:"long_qty"`
	ShortQty     int32           `db:"short_qty" json:"short_qty"`
	AvgLongCost  decimal.Decimal `db:"avg_long_cost" json:"avg_long_cost"`
	AvgShortCost decimal.Decimal `db:"avg_short_cost" json:"avg_short_cost"`
	UpdatedAt    time.Time       `db:"updated_at" json:"updated_at"`
	VersionID    int32           `db:"version_id" json:"version_id"`
}
