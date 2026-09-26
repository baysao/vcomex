package entity

import (
	"fmt"
	"time"

	"github.com/shopspring/decimal"
)

// BankTxStatus trạng thái chỉ lệnh ngân hàng (Bank Gateway — Phase 11, EPC-08)
type BankTxStatus string

const (
	// BankTxPending chỉ lệnh mới tạo, chưa gửi tới ngân hàng
	BankTxPending BankTxStatus = "PENDING"
	// BankTxSubmitted đã phát tới ngân hàng, đang chờ xác nhận (polling outbound)
	BankTxSubmitted BankTxStatus = "SUBMITTED"
	// BankTxSettled ngân hàng xác nhận chuyển khoản thành công — trạng thái terminal
	BankTxSettled BankTxStatus = "SETTLED"
	// BankTxFailed thất bại terminal — park, chờ can thiệp thủ công (không auto-reversal)
	BankTxFailed BankTxStatus = "FAILED"
)

// BankCode mã ngân hàng hỗ trợ — một interface, đổi ngân hàng là config swap
type BankCode string

const (
	BankCodeVCB    BankCode = "VCB"
	BankCodeBIDV   BankCode = "BIDV"
	BankCodeVPBank BankCode = "VPBank"
)

// BankInstruction một chỉ lệnh chuyển tiền ra ngân hàng.
// IdempotencyKey = "DT60-{trans_id}" — retry/restart dùng lại chỉ lệnh cũ, không double-post.
type BankInstruction struct {
	InstructionID      int64           `db:"instruction_id" json:"instruction_id"`
	IdempotencyKey     string          `db:"idempotency_key" json:"idempotency_key"`
	CashTransID        int64           `db:"cash_trans_id" json:"cash_trans_id"`
	SubAccountNo       string          `db:"sub_account_no" json:"sub_account_no"`
	Amount             decimal.Decimal `db:"amount" json:"amount"`
	BankCode           BankCode        `db:"bank_code" json:"bank_code"`
	BeneficiaryAccount string          `db:"beneficiary_account" json:"beneficiary_account"`
	BeneficiaryBank    string          `db:"beneficiary_bank" json:"beneficiary_bank"`
	BeneficiaryName    string          `db:"beneficiary_name" json:"beneficiary_name"`
	ProviderRef        *string         `db:"provider_ref" json:"provider_ref,omitempty"`
	BankRefNo          *string         `db:"bank_ref_no" json:"bank_ref_no,omitempty"`
	Status             BankTxStatus    `db:"status" json:"status"`
	Attempts           int             `db:"attempts" json:"attempts"`
	LastError          string          `db:"last_error" json:"last_error,omitempty"`
	CreatedAt          time.Time       `db:"created_at" json:"created_at"`
	UpdatedAt          time.Time       `db:"updated_at" json:"updated_at,omitempty"`
	SubmittedAt        *time.Time      `db:"submitted_at" json:"submitted_at,omitempty"`
	SettledAt          *time.Time      `db:"settled_at" json:"settled_at,omitempty"`
}

// Validate kiểm tra các bất biến cấu trúc của chỉ lệnh (Rule #1: Amount là decimal, không float)
func (i *BankInstruction) Validate() error {
	if !i.Amount.IsPositive() {
		return fmt.Errorf("%w: amount=%s", ErrInvalidAmount, i.Amount)
	}
	if i.IdempotencyKey == "" {
		return fmt.Errorf("idempotency_key is required for bank instruction")
	}
	if !isValidBankCode(i.BankCode) {
		return fmt.Errorf("invalid bank_code=%q: must be one of VCB, BIDV, VPBank", i.BankCode)
	}
	if i.Status == "" {
		return fmt.Errorf("bank instruction status is required")
	}
	if !isValidBankTxStatus(i.Status) {
		return fmt.Errorf("invalid bank instruction status=%q", i.Status)
	}
	return nil
}

// CanTransitionTo kiểm tra chuyển trạng thái hợp lệ.
// Chuỗi mong muốn: PENDING → SUBMITTED → SETTLED | FAILED; terminal bất biến.
func (i *BankInstruction) CanTransitionTo(next BankTxStatus) bool {
	switch i.Status {
	case BankTxPending:
		return next == BankTxSubmitted
	case BankTxSubmitted:
		return next == BankTxSettled || next == BankTxFailed
	case BankTxSettled, BankTxFailed:
		return false
	default:
		return false
	}
}

func isValidBankCode(code BankCode) bool {
	switch code {
	case BankCodeVCB, BankCodeBIDV, BankCodeVPBank:
		return true
	}
	return false
}

func isValidBankTxStatus(s BankTxStatus) bool {
	switch s {
	case BankTxPending, BankTxSubmitted, BankTxSettled, BankTxFailed:
		return true
	}
	return false
}
