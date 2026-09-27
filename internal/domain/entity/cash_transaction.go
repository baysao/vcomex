package entity

import (
	"fmt"
	"regexp"
	"time"

	"github.com/shopspring/decimal"
)

// TransCode định danh mã giao dịch tiền theo quy chuẩn PRD v2 & Backoffice HDSD 2.4
type TransCode string

const (
	// Luồng Nộp tiền
	TransCodeDT01 TransCode = "DT01" // Nộp tiền tại TVKD
	TransCodeDT02 TransCode = "DT02" // Lập YC Nộp tiền MXV
	TransCodeDT03 TransCode = "DT03" // Từ chối Nộp tiền MXV
	TransCodeDT04 TransCode = "DT04" // Hoàn tất Nộp tiền MXV

	// Luồng Rút tiền Ký quỹ MXV
	TransCodeDT31 TransCode = "DT31" // Lập YC Rút tiền MXV
	TransCodeDT32 TransCode = "DT32" // Từ chối Rút tiền MXV
	TransCodeDT33 TransCode = "DT33" // Hoàn tất Rút tiền MXV

	// Luồng Rút tiền Ngân hàng
	TransCodeDT60 TransCode = "DT60" // Lập YC Rút tiền NH
	TransCodeDT61 TransCode = "DT61" // Từ chối Rút tiền NH
	TransCodeDT62 TransCode = "DT62" // Hoàn tất Rút tiền NH

	// Giao dịch điều chỉnh thủ công
	TransCodeDC04 TransCode = "DC04" // Điều chỉnh Số dư Tài sản
	TransCodeDC05 TransCode = "DC05" // Cập nhật Giá vốn Vị thế

	// ── Phase 14: Vay Ký quỹ tại TVKD (mảng DT7x, chưa dùng trước đây) ──────────
	// Cố ý KHÔNG thêm các mã này vào IsDeposit()/IsWithdrawal(): đó là tiền HỆ
	// THỐNG đưa vào (nộp ký quỹ/rút về), không phải tiền khách hàng nộp — trộn
	// vào sẽ làm sai số liệu báo cáo DT.
	TransCodeDT70 TransCode = "DT70" // Giải ngân vay ký quỹ (CỘNG CashBalanceTVKD)
	TransCodeDT71 TransCode = "DT71" // Trả nợ vay ký quỹ — gốc (TRỪ CashBalanceTVKD)
	TransCodeDT72 TransCode = "DT72" // Trả lãi vay ký quỹ (TRỪ CashBalanceTVKD)
)

// TransStatus định danh trạng thái quy trình phê duyệt Maker-Checker
type TransStatus string

const (
	TransStatusPending         TransStatus = "PENDING"
	TransStatusPendingApproval TransStatus = "PENDING_APPROVAL"
	TransStatusApproved        TransStatus = "APPROVED"
	TransStatusRejected        TransStatus = "REJECTED"
	TransStatusCompleted       TransStatus = "COMPLETED"
)

type FeeType string

const (
	FeeTypeIn  FeeType = "IN"  // Trong (khấu trừ từ số tiền rút)
	FeeTypeOut FeeType = "OUT" // Ngoài (khấu trừ thêm ngoài số tiền rút)
)

var transCodeRegex = regexp.MustCompile(`^[D][TC][0-9]{2}$`)

// CashTransaction đại diện cho bản ghi sổ cái giao dịch tiền mặt và ký quỹ
type CashTransaction struct {
	TransID            int64           `db:"trans_id" json:"trans_id"`
	SubAccountNo       string          `db:"sub_account_no" json:"sub_account_no"`
	TransCode          TransCode       `db:"trans_code" json:"trans_code"`
	Status             TransStatus     `db:"status" json:"status"`
	Amount             decimal.Decimal `db:"amount" json:"amount"`
	FeeAmount          decimal.Decimal `db:"fee_amount" json:"fee_amount"`
	FeeType            FeeType         `db:"fee_type" json:"fee_type"`
	BeforeBalance      decimal.Decimal `db:"before_balance" json:"before_balance"`
	AfterBalance       decimal.Decimal `db:"after_balance" json:"after_balance"`
	BeneficiaryAccount string          `db:"beneficiary_account" json:"beneficiary_account,omitempty"`
	BeneficiaryBank    string          `db:"beneficiary_bank" json:"beneficiary_bank,omitempty"`
	BeneficiaryName    string          `db:"beneficiary_name" json:"beneficiary_name,omitempty"`
	RefTransactionID   *int64          `db:"reference_transaction_id" json:"reference_transaction_id,omitempty"`
	MakerID            string          `db:"maker_id" json:"maker_id"`
	CheckerID          *string         `db:"checker_id" json:"checker_id,omitempty"`
	BankRefNo          *string         `db:"bank_ref_no" json:"bank_ref_no,omitempty"`
	Description        string          `db:"description" json:"description,omitempty"`
	RejectReason       string          `db:"reject_reason" json:"reject_reason,omitempty"`
	CreatedAt          time.Time       `db:"created_at" json:"created_at"`
	ApprovedAt         *time.Time      `db:"approved_at" json:"approved_at,omitempty"`
	RejectedAt         *time.Time      `db:"rejected_at" json:"rejected_at,omitempty"`
}

// Validate kiểm tra tính toàn vẹn của giao dịch tiền
func (t *CashTransaction) Validate() error {
	if !t.Amount.IsPositive() {
		return fmt.Errorf("%w: amount=%s", ErrInvalidAmount, t.Amount)
	}
	if !transCodeRegex.MatchString(string(t.TransCode)) {
		return fmt.Errorf("%w: code=%s", ErrInvalidTransCode, t.TransCode)
	}
	if t.MakerID == "" {
		return fmt.Errorf("maker_id is required for financial audit trail")
	}
	return nil
}

// IsDeposit trả về true nếu là giao dịch nộp tiền
func (t *CashTransaction) IsDeposit() bool {
	return t.TransCode == TransCodeDT01 || t.TransCode == TransCodeDT02
}

// IsWithdrawal trả về true nếu là giao dịch rút tiền
func (t *CashTransaction) IsWithdrawal() bool {
	return t.TransCode == TransCodeDT31 || t.TransCode == TransCodeDT60
}

// IsAdjustment trả về true nếu là giao dịch điều chỉnh số dư/giá vốn
func (t *CashTransaction) IsAdjustment() bool {
	return t.TransCode == TransCodeDC04 || t.TransCode == TransCodeDC05
}

// CanTransitionTo kiểm tra chuyển đổi trạng thái giao dịch
func (t *CashTransaction) CanTransitionTo(next TransStatus) bool {
	switch t.Status {
	case TransStatusPending, TransStatusPendingApproval:
		return next == TransStatusApproved || next == TransStatusRejected || next == TransStatusCompleted
	case TransStatusApproved:
		return next == TransStatusCompleted || next == TransStatusRejected
	case TransStatusRejected, TransStatusCompleted:
		return false
	default:
		return false
	}
}
