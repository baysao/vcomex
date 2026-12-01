package entity

import (
	"fmt"
	"time"

	"github.com/shopspring/decimal"
)

// SubAccountType định danh loại tiểu khoản giao dịch phái sinh
type SubAccountType string

const (
	SubAccountStandard SubAccountType = "STANDARD" // Hợp đồng tương lai tiêu chuẩn
	SubAccountNano     SubAccountType = "NANO"     // Hợp đồng siêu nhỏ / Nano
	SubAccountLME      SubAccountType = "LME"      // Sàn giao dịch kim loại London (LME)
	SubAccountSpread   SubAccountType = "SPREAD"   // Giao dịch cặp chênh lệch giá (Spread)
)

// SubAccount đại diện cho tiểu khoản giao dịch phái sinh với cơ chế Khóa lạc quan (version_id)
type SubAccount struct {
	SubAccountNo        string          `db:"sub_account_no" json:"sub_account_no"` // Ví dụ: 045C000123-1
	AccountNumber       string          `db:"account_number" json:"account_number"`
	CustomerID          string          `db:"customer_id" json:"customer_id,omitempty"`
	AccountType         string          `db:"account_type" json:"account_type,omitempty"`         // MARGIN, TRADING
	AccountSubType      string          `db:"account_sub_type" json:"account_sub_type,omitempty"` // NORMAL, LME, SPREAD, NANO
	SubAccountType      SubAccountType  `db:"sub_account_type" json:"sub_account_type"`
	AccountTypeID       string          `db:"account_type_id" json:"account_type_id"`
	FeeSchemeID         *string         `db:"fee_scheme_id" json:"fee_scheme_id,omitempty"`
	CashBalanceTVKD     decimal.Decimal `db:"cash_balance_tvkd" json:"cash_balance_tvkd"`
	CashBalanceMXV      decimal.Decimal `db:"cash_balance_mxv" json:"cash_balance_mxv"`
	PendingDepositMXV   decimal.Decimal `db:"pending_deposit_mxv" json:"pending_deposit_mxv"`
	PendingWithdrawMXV  decimal.Decimal `db:"pending_withdraw_mxv" json:"pending_withdraw_mxv"`
	PendingWithdrawBank decimal.Decimal `db:"pending_withdraw_bank" json:"pending_withdraw_bank"`
	VersionID           int64           `db:"version_id" json:"version_id"`
	Status              string          `db:"status" json:"status"` // ACTIVE, LOCKED, CLOSED
	CreatedAt           time.Time       `db:"created_at" json:"created_at"`
	UpdatedAt           time.Time       `db:"updated_at" json:"updated_at"`

	// 09-57: cot nullable bo sung cho CRUD tieu khoan (listing 18 cot).
	// Moi field pointer/nullable de doc duong cu (row truoc migration) khong panic.
	MXVAccountTypeID    *string          `db:"mxv_account_type_id" json:"mxv_account_type_id,omitempty"`
	MXVSafeRatio        *decimal.Decimal `db:"mxv_safe_ratio" json:"mxv_safe_ratio,omitempty"`
	MXVLiquidationRatio *decimal.Decimal `db:"mxv_liquidation_ratio" json:"mxv_liquidation_ratio,omitempty"`
	MXVWarningRatio     *decimal.Decimal `db:"mxv_warning_ratio" json:"mxv_warning_ratio,omitempty"`
	SubAccountName      *string          `db:"sub_account_name" json:"sub_account_name,omitempty"`
	MarginGroup         *string          `db:"margin_group" json:"margin_group,omitempty"`
	LimitGroup          *string          `db:"limit_group" json:"limit_group,omitempty"`
	SafeRatio           *decimal.Decimal `db:"safe_ratio" json:"safe_ratio,omitempty"`
	WarningRatio        *decimal.Decimal `db:"warning_ratio" json:"warning_ratio,omitempty"`
	LiquidationRatio    *decimal.Decimal `db:"liquidation_ratio" json:"liquidation_ratio,omitempty"`
	ClosedAt            *time.Time       `db:"closed_at" json:"closed_at,omitempty"`
}

// DepositTVKD nộp tiền vào số dư TVKD và tăng version_id
func (s *SubAccount) DepositTVKD(amount decimal.Decimal) error {
	if !amount.IsPositive() {
		return fmt.Errorf("%w: amount=%s", ErrInvalidAmount, amount)
	}
	if s.Status != "ACTIVE" {
		return fmt.Errorf("%w: status=%s", ErrAccountLocked, s.Status)
	}
	s.CashBalanceTVKD = s.CashBalanceTVKD.Add(amount)
	s.VersionID++
	s.UpdatedAt = time.Now()
	return nil
}

// WithdrawTVKD rút tiền mặt từ số dư TVKD (yêu cầu số dư đủ và dương)
func (s *SubAccount) WithdrawTVKD(amount decimal.Decimal) error {
	if !amount.IsPositive() {
		return fmt.Errorf("%w: amount=%s", ErrInvalidAmount, amount)
	}
	if s.Status != "ACTIVE" {
		return fmt.Errorf("%w: status=%s", ErrAccountLocked, s.Status)
	}
	if s.CashBalanceTVKD.LessThan(amount) {
		return fmt.Errorf("%w: available=%s, requested=%s", ErrInsufficientBalance, s.CashBalanceTVKD, amount)
	}
	s.CashBalanceTVKD = s.CashBalanceTVKD.Sub(amount)
	s.VersionID++
	s.UpdatedAt = time.Now()
	return nil
}

// TransferToPendingMXV tạm khóa tiền TVKD để chờ nộp lên ký quỹ Sở MXV (DT02)
func (s *SubAccount) TransferToPendingMXV(amount decimal.Decimal) error {
	if !amount.IsPositive() {
		return fmt.Errorf("%w: amount=%s", ErrInvalidAmount, amount)
	}
	if s.Status != "ACTIVE" {
		return fmt.Errorf("%w: status=%s", ErrAccountLocked, s.Status)
	}
	if s.CashBalanceTVKD.LessThan(amount) {
		return fmt.Errorf("%w: available=%s, requested=%s", ErrInsufficientBalance, s.CashBalanceTVKD, amount)
	}
	s.CashBalanceTVKD = s.CashBalanceTVKD.Sub(amount)
	s.PendingDepositMXV = s.PendingDepositMXV.Add(amount)
	s.VersionID++
	s.UpdatedAt = time.Now()
	return nil
}

// ConfirmDepositMXV xác nhận hoàn tất nộp ký quỹ lên Sở MXV (DT04)
func (s *SubAccount) ConfirmDepositMXV(amount decimal.Decimal) error {
	if !amount.IsPositive() {
		return fmt.Errorf("%w: amount=%s", ErrInvalidAmount, amount)
	}
	if s.PendingDepositMXV.LessThan(amount) {
		return fmt.Errorf("%w: pending=%s, confirm=%s", ErrInsufficientBalance, s.PendingDepositMXV, amount)
	}
	s.PendingDepositMXV = s.PendingDepositMXV.Sub(amount)
	s.CashBalanceMXV = s.CashBalanceMXV.Add(amount)
	s.VersionID++
	s.UpdatedAt = time.Now()
	return nil
}

// RejectDepositMXV từ chối nộp ký quỹ lên MXV, hoàn trả tiền về số dư TVKD (DT03)
func (s *SubAccount) RejectDepositMXV(amount decimal.Decimal) error {
	if !amount.IsPositive() {
		return fmt.Errorf("%w: amount=%s", ErrInvalidAmount, amount)
	}
	if s.PendingDepositMXV.LessThan(amount) {
		return fmt.Errorf("%w: pending=%s, reject=%s", ErrInsufficientBalance, s.PendingDepositMXV, amount)
	}
	s.PendingDepositMXV = s.PendingDepositMXV.Sub(amount)
	s.CashBalanceTVKD = s.CashBalanceTVKD.Add(amount)
	s.VersionID++
	s.UpdatedAt = time.Now()
	return nil
}

// TransferToPendingWithdrawMXV lập yêu cầu rút ký quỹ từ MXV về TVKD (DT31)
func (s *SubAccount) TransferToPendingWithdrawMXV(amount decimal.Decimal) error {
	if !amount.IsPositive() {
		return fmt.Errorf("%w: amount=%s", ErrInvalidAmount, amount)
	}
	if s.Status != "ACTIVE" {
		return fmt.Errorf("%w: status=%s", ErrAccountLocked, s.Status)
	}
	if s.CashBalanceMXV.LessThan(amount) {
		return fmt.Errorf("%w: available_mxv=%s, requested=%s", ErrInsufficientBalance, s.CashBalanceMXV, amount)
	}
	s.CashBalanceMXV = s.CashBalanceMXV.Sub(amount)
	s.PendingWithdrawMXV = s.PendingWithdrawMXV.Add(amount)
	s.VersionID++
	s.UpdatedAt = time.Now()
	return nil
}

// RejectWithdrawMXV từ chối rút ký quỹ MXV, hoàn trả lại số dư ký quỹ MXV (DT32)
func (s *SubAccount) RejectWithdrawMXV(amount decimal.Decimal) error {
	if !amount.IsPositive() {
		return fmt.Errorf("%w: amount=%s", ErrInvalidAmount, amount)
	}
	if s.PendingWithdrawMXV.LessThan(amount) {
		return fmt.Errorf("%w: pending_withdraw=%s, reject=%s", ErrInsufficientBalance, s.PendingWithdrawMXV, amount)
	}
	s.PendingWithdrawMXV = s.PendingWithdrawMXV.Sub(amount)
	s.CashBalanceMXV = s.CashBalanceMXV.Add(amount)
	s.VersionID++
	s.UpdatedAt = time.Now()
	return nil
}

// ConfirmWithdrawMXV xác nhận hoàn tất rút tiền ký quỹ MXV về số dư TVKD (DT33)
func (s *SubAccount) ConfirmWithdrawMXV(amount decimal.Decimal) error {
	if !amount.IsPositive() {
		return fmt.Errorf("%w: amount=%s", ErrInvalidAmount, amount)
	}
	if s.PendingWithdrawMXV.LessThan(amount) {
		return fmt.Errorf("%w: pending_withdraw=%s, confirm=%s", ErrInsufficientBalance, s.PendingWithdrawMXV, amount)
	}
	s.PendingWithdrawMXV = s.PendingWithdrawMXV.Sub(amount)
	s.CashBalanceTVKD = s.CashBalanceTVKD.Add(amount)
	s.VersionID++
	s.UpdatedAt = time.Now()
	return nil
}

// TransferToPendingWithdrawBank lập yêu cầu rút tiền TVKD ra Ngân hàng (DT60)
func (s *SubAccount) TransferToPendingWithdrawBank(amount decimal.Decimal) error {
	if !amount.IsPositive() {
		return fmt.Errorf("%w: amount=%s", ErrInvalidAmount, amount)
	}
	if s.Status != "ACTIVE" {
		return fmt.Errorf("%w: status=%s", ErrAccountLocked, s.Status)
	}
	if s.CashBalanceTVKD.LessThan(amount) {
		return fmt.Errorf("%w: available_tvkd=%s, requested=%s", ErrInsufficientBalance, s.CashBalanceTVKD, amount)
	}
	s.CashBalanceTVKD = s.CashBalanceTVKD.Sub(amount)
	s.PendingWithdrawBank = s.PendingWithdrawBank.Add(amount)
	s.VersionID++
	s.UpdatedAt = time.Now()
	return nil
}

// RejectWithdrawBank từ chối rút tiền ra ngân hàng, hoàn lại số dư TVKD (DT61)
func (s *SubAccount) RejectWithdrawBank(amount decimal.Decimal) error {
	if !amount.IsPositive() {
		return fmt.Errorf("%w: amount=%s", ErrInvalidAmount, amount)
	}
	if s.PendingWithdrawBank.LessThan(amount) {
		return fmt.Errorf("%w: pending_bank=%s, reject=%s", ErrInsufficientBalance, s.PendingWithdrawBank, amount)
	}
	s.PendingWithdrawBank = s.PendingWithdrawBank.Sub(amount)
	s.CashBalanceTVKD = s.CashBalanceTVKD.Add(amount)
	s.VersionID++
	s.UpdatedAt = time.Now()
	return nil
}

// ConfirmWithdrawBank xác nhận chuyển khoản ngân hàng thành công (DT62)
func (s *SubAccount) ConfirmWithdrawBank(amount decimal.Decimal) error {
	if !amount.IsPositive() {
		return fmt.Errorf("%w: amount=%s", ErrInvalidAmount, amount)
	}
	if s.PendingWithdrawBank.LessThan(amount) {
		return fmt.Errorf("%w: pending_bank=%s, confirm=%s", ErrInsufficientBalance, s.PendingWithdrawBank, amount)
	}
	s.PendingWithdrawBank = s.PendingWithdrawBank.Sub(amount)
	s.VersionID++
	s.UpdatedAt = time.Now()
	return nil
}

// CheckVersion xác thực version_id trước khi thực thi truy vấn UPDATE
func (s *SubAccount) CheckVersion(expected int64) error {
	if s.VersionID != expected {
		return fmt.Errorf("%w: current=%d, expected=%d", ErrOptimisticLockConflict, s.VersionID, expected)
	}
	return nil
}

// SubAccountWithCustomer: 09-69 — DTO listing tiểu khoản kèm thông tin khách
// hàng cho trang Nộp Sở MXV (15 cột theo mockup HDSD §2.3.2).
type SubAccountWithCustomer struct {
	SubAccount
	CustomerCode   string `json:"customer_code"`
	FullName       string `json:"full_name"`
	CustomerType   string `json:"customer_type"`
	CustomerStatus string `json:"customer_status"`
	IDNumber       string `json:"id_number"`
}
