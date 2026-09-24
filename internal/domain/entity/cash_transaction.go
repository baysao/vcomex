package entity

import (
	"fmt"
	"regexp"
	"time"

	"github.com/shopspring/decimal"
)

// TransCode định danh mã giao dịch tiền theo quy chuẩn PRD v2 & Backoffice 9999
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
)

// TransStatus định danh trạng thái quy trình phê duyệt Maker-Checker
type TransStatus string

const (
	TransStatusPending          TransStatus = "PENDING"
	TransStatusPendingApproval  TransStatus = "PENDING_APPROVAL"
	TransStatusApproved         TransStatus = "APPROVED"
	TransStatusRejected         TransStatus = "REJECTED"
	TransStatusCompleted        TransStatus = "COMPLETED"
)

var transCodeRegex = regexp.MustCompile(`^[D][TC][0-9]{2}$`)

// CashTransaction đại diện cho bản ghi sổ cái giao dịch tiền mặt và ký quỹ
type CashTransaction struct {
	TransID       int64           `db:"trans_id" json:"trans_id"`
	SubAccountNo  string          `db:"sub_account_no" json:"sub_account_no"`
	TransCode     TransCode       `db:"trans_code" json:"trans_code"`
	Status        TransStatus     `db:"status" json:"status"`
	Amount        decimal.Decimal `db:"amount" json:"amount"`
	FeeAmount     decimal.Decimal `db:"fee_amount" json:"fee_amount"`
	BeforeBalance decimal.Decimal `db:"before_balance" json:"before_balance"`
	AfterBalance  decimal.Decimal `db:"after_balance" json:"after_balance"`
	MakerID       string          `db:"maker_id" json:"maker_id"`
	CheckerID     *string         `db:"checker_id" json:"checker_id,omitempty"`
	BankRefNo     *string         `db:"bank_ref_no" json:"bank_ref_no,omitempty"`
	Description   string          `db:"description" json:"description,omitempty"`
	CreatedAt     time.Time       `db:"created_at" json:"created_at"`
	ApprovedAt    *time.Time      `db:"approved_at" json:"approved_at,omitempty"`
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
