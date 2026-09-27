package entity

import (
	"fmt"
	"time"

	"github.com/shopspring/decimal"
)

// ==============================================================================
// Phase 14 - Margin Lending (Vay Ký quỹ, EPC-10)
// ==============================================================================
// LƯU Ý PHÂN BIỆT KHÁI NIỆM (đọc trước khi dùng):
//
//	`margin` trong hệ thống này = KÝ QUỸ / RỦI RO phía sàn MXV.
//	Phase 14 là TÍN DỤNG: TVKD là CHỦ NỢ của khách hàng.
//	Hai loại rủi ro này không được trộn — xem `14-05-PLAN.md`.
//
//	Lãi ở đây là LÃI VAY. Lãi tiền gửi (`CIINTACR`/`IMINTACR` theo HDSD) là khái
//	niệm KHÁC, thuộc phạm vi backlog, không nằm trong Phase 14.
// ==============================================================================

// DayCountBasis định nghĩa cơ số ngày tính lãi VAY.
// Cơ số thuộc về TỪNG SẢN PHẨM VAY, KHÔNG dùng `DMDAY` — `DMDAY` là cơ số của
// lãi tiền gửi theo HDSD và không tồn tại trong codebase hiện tại.
type DayCountBasis string

const (
	DayCountBasis30x360 DayCountBasis = "30/360"  // interest = principal × rate × days / 360
	DayCountBasisACT365 DayCountBasis = "ACT/365" // interest = principal × rate × days / 365
)

// Valid kiểm tra cơ số ngày có hợp lệ không
func (b DayCountBasis) Valid() bool {
	return b == DayCountBasis30x360 || b == DayCountBasisACT365
}

// RepaymentMethod định nghĩa phương thức trả nợ của sản phẩm vay
type RepaymentMethod string

const (
	RepaymentMethodBullet     RepaymentMethod = "BULLET"     // Trả gốc + lãi một lần cuối kỳ
	RepaymentMethodAmortizing RepaymentMethod = "AMORTIZING" // Trả dần theo kỳ
)

// LoanStatus định nghĩa vòng đời hồ sơ/hạn mức vay
type LoanStatus string

const (
	LoanStatusDraft           LoanStatus = "DRAFT"            // Vừa tạo, chưa trình duyệt
	LoanStatusPendingApproval LoanStatus = "PENDING_APPROVAL" // Chờ checker phê duyệt
	LoanStatusApproved        LoanStatus = "APPROVED"         // Đã duyệt, chờ giải ngân
	LoanStatusActive          LoanStatus = "ACTIVE"           // Đang giải ngân, có dư nợ
	LoanStatusSettled         LoanStatus = "SETTLED"          // Đã tất toán
	LoanStatusRejected        LoanStatus = "REJECTED"         // Bị từ chối
	LoanStatusDefaulted       LoanStatus = "DEFAULTED"        // Nợ xấu
)

// loanStatusTransitions bảng chuyển trạng thái hợp lệ của hồ sơ vay.
// Lưu ý: chỉ `APPROVED -> ACTIVE` xảy ra khi GIẢI NGÂN thành công, không phải
// lúc duyệt — nhằm bảo đảm không tồn tại hạn mức `ACTIVE` mà chưa có tiền thật.
var loanStatusTransitions = map[LoanStatus][]LoanStatus{
	LoanStatusDraft:           {LoanStatusPendingApproval, LoanStatusRejected},
	LoanStatusPendingApproval: {LoanStatusApproved, LoanStatusRejected},
	LoanStatusApproved:        {LoanStatusActive, LoanStatusRejected},
	LoanStatusActive:          {LoanStatusSettled, LoanStatusDefaulted},
	LoanStatusSettled:         {},
	LoanStatusRejected:        {},
	LoanStatusDefaulted:       {},
}

// IsTerminal trả về true nếu trạng thái là cuối cùng (không còn chuyển tiếp được)
func (s LoanStatus) IsTerminal() bool {
	return s == LoanStatusSettled || s == LoanStatusRejected || s == LoanStatusDefaulted
}

// CanTransitionTo kiểm tra có hợp lệ để chuyển từ trạng thái hiện tại sang trạng thái đích không
func (s LoanStatus) CanTransitionTo(next LoanStatus) bool {
	allowed, ok := loanStatusTransitions[s]
	if !ok {
		return false
	}
	for _, candidate := range allowed {
		if candidate == next {
			return true
		}
	}
	return false
}

// LoanTxType định nghĩa loại bút toán trên sổ cái tín dụng
type LoanTxType string

const (
	LoanTxOrigination        LoanTxType = "ORIGINATION"         // Mở hồ sơ vay
	LoanTxDisbursement       LoanTxType = "DISBURSEMENT"        // Giải ngân (động tiền DT70)
	LoanTxRepaymentPrincipal LoanTxType = "REPAYMENT_PRINCIPAL" // Trả gốc (động tiền DT71)
	LoanTxRepaymentInterest  LoanTxType = "REPAYMENT_INTEREST"  // Trả lãi (động tiền DT72)
	LoanTxInterestAccrual    LoanTxType = "INTEREST_ACCRUAL"    // Ghi nhận lãi tích lũy (không động tiền)
	LoanTxEarlySettlement    LoanTxType = "EARLY_SETTLEMENT"    // Tất toán sớm toàn bộ gốc + lãi
	LoanTxBadDebtFlag        LoanTxType = "BAD_DEBT_FLAG"       // Gắn cờ nợ xấu
	LoanTxReversal           LoanTxType = "REVERSAL"            // Đảo bút toán
)

// IsCashMovement trả về true nếu bút toán này làm thay đổi số dư tiền thật.
// Chỉ các loại này mới cần dòng đối ứng trong `cash_transactions`.
func (t LoanTxType) IsCashMovement() bool {
	switch t {
	case LoanTxDisbursement, LoanTxRepaymentPrincipal, LoanTxRepaymentInterest, LoanTxEarlySettlement:
		return true
	default:
		return false
	}
}

// LoanProduct là cấu hình sản phẩm vay (bảng tra cứu tham chiếu cho loan_facilities)
type LoanProduct struct {
	AnnualRate      decimal.Decimal `db:"annual_rate" json:"annual_rate"`   // Lãi suất năm dạng phân số: 0.12 = 12%/năm
	MinAmount       decimal.Decimal `db:"min_amount" json:"min_amount"`     // Hạn mức tối thiểu
	MaxAmount       decimal.Decimal `db:"max_amount" json:"max_amount"`     // Hạn mức tối đa
	TenorDays       int             `db:"tenor_days" json:"tenor_days"`     // Kỳ hạn (ngày)
	ProductCode     string          `db:"product_code" json:"product_code"` // VAY_KQ01...
	ProductName     string          `db:"product_name" json:"product_name"`
	DayCountBasis   DayCountBasis   `db:"day_count_basis" json:"day_count_basis"`   // 30/360 | ACT/365
	RepaymentMethod RepaymentMethod `db:"repayment_method" json:"repayment_method"` // BULLET | AMORTIZING
	Status          string          `db:"status" json:"status"`
	MakerID         string          `db:"maker_id" json:"maker_id"`
	CheckerID       *string         `db:"checker_id" json:"checker_id,omitempty"`
	VersionID       int64           `db:"version_id" json:"version_id"`
	CreatedAt       time.Time       `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time       `db:"updated_at" json:"updated_at"`
}

// Validate kiểm tra tính hợp lệ của cấu hình sản phẩm vay
func (p *LoanProduct) Validate() error {
	if p.ProductCode == "" {
		return fmt.Errorf("loan product: %w", ErrLoanProductNotFound)
	}
	if p.ProductName == "" {
		return fmt.Errorf("loan product %s: product name is required", p.ProductCode)
	}
	if !p.AnnualRate.IsPositive() {
		return fmt.Errorf("loan product %s: annual rate must be strictly positive", p.ProductCode)
	}
	if p.TenorDays <= 0 {
		return fmt.Errorf("loan product %s: tenor days must be strictly positive", p.ProductCode)
	}
	if p.MinAmount.IsNegative() {
		return fmt.Errorf("loan product %s: min amount must not be negative", p.ProductCode)
	}
	if p.MaxAmount.LessThan(p.MinAmount) {
		return fmt.Errorf("loan product %s: max amount must be greater than or equal to min amount", p.ProductCode)
	}
	if !p.DayCountBasis.Valid() {
		return fmt.Errorf("loan product %s: %w (got %q)", p.ProductCode, ErrInvalidDayCountBasis, p.DayCountBasis)
	}
	if p.RepaymentMethod != RepaymentMethodBullet && p.RepaymentMethod != RepaymentMethodAmortizing {
		return fmt.Errorf("loan product %s: %w (got %q)", p.ProductCode, ErrInvalidRepaymentMethod, p.RepaymentMethod)
	}
	if p.MakerID == "" {
		return fmt.Errorf("loan product %s: maker id is required", p.ProductCode)
	}
	return nil
}

// LoanFacility là hồ sơ/hạn mức vay của một tiểu khoản
type LoanFacility struct {
	ApprovedAmount       decimal.Decimal  `db:"approved_amount" json:"approved_amount"`             // Hạn mức được duyệt
	DisbursedAmount      decimal.Decimal  `db:"disbursed_amount" json:"disbursed_amount"`           // Đã giải ngân
	OutstandingPrincipal decimal.Decimal  `db:"outstanding_principal" json:"outstanding_principal"` // Gốc còn lại
	AccruedInterest      decimal.Decimal  `db:"accrued_interest" json:"accrued_interest"`           // Lãi tích lũy chưa trả
	RateSnapshot         *decimal.Decimal `db:"rate_snapshot" json:"rate_snapshot,omitempty"`       // Chốt lúc duyệt
	OriginationDate      *time.Time       `db:"origination_date" json:"origination_date,omitempty"`
	DueDate              *time.Time       `db:"due_date" json:"due_date,omitempty"`
	FacilityID           string           `db:"facility_id" json:"facility_id"`
	SubAccountNo         string           `db:"sub_account_no" json:"sub_account_no"`
	ProductCode          string           `db:"product_code" json:"product_code"`
	DayCountSnapshot     *DayCountBasis   `db:"day_count_snapshot" json:"day_count_snapshot,omitempty"` // Chốt lúc duyệt
	Status               LoanStatus       `db:"status" json:"status"`
	MakerID              string           `db:"maker_id" json:"maker_id"`
	CheckerID            *string          `db:"checker_id" json:"checker_id,omitempty"`
	VersionID            int64            `db:"version_id" json:"version_id"`
	CreatedAt            time.Time        `db:"created_at" json:"created_at"`
	UpdatedAt            time.Time        `db:"updated_at" json:"updated_at"`
}

// Validate kiểm tra tính hợp lệ của hồ sơ vay (không kiểm tra luật nghiệp vụ — thuộc 14-02)
func (f *LoanFacility) Validate() error {
	if f.FacilityID == "" {
		return fmt.Errorf("loan facility: %w", ErrLoanFacilityNotFound)
	}
	if f.SubAccountNo == "" {
		return fmt.Errorf("loan facility %s: sub account no is required", f.FacilityID)
	}
	if f.ProductCode == "" {
		return fmt.Errorf("loan facility %s: product code is required", f.FacilityID)
	}
	if f.ApprovedAmount.IsNegative() || f.DisbursedAmount.IsNegative() ||
		f.OutstandingPrincipal.IsNegative() || f.AccruedInterest.IsNegative() {
		return fmt.Errorf("loan facility %s: %w (balances must not be negative)", f.FacilityID, ErrInvalidAmount)
	}
	if f.DisbursedAmount.GreaterThan(f.ApprovedAmount) {
		return fmt.Errorf("loan facility %s: disbursed amount exceeds approved amount", f.FacilityID)
	}
	if _, ok := loanStatusTransitions[f.Status]; !ok {
		return fmt.Errorf("loan facility %s: %w (unknown status %q)", f.FacilityID, ErrInvalidLoanStateTransition, f.Status)
	}
	if f.DayCountSnapshot != nil && !f.DayCountSnapshot.Valid() {
		return fmt.Errorf("loan facility %s: %w (got %q)", f.FacilityID, ErrInvalidDayCountBasis, *f.DayCountSnapshot)
	}
	if f.MakerID == "" {
		return fmt.Errorf("loan facility %s: maker id is required", f.FacilityID)
	}
	if f.VersionID <= 0 {
		return fmt.Errorf("loan facility %s: version id must be strictly positive", f.FacilityID)
	}
	return nil
}

// LoanTransaction là một bút toán trên sổ cái tín dụng
type LoanTransaction struct {
	LoanTxID       int64           `db:"loan_tx_id" json:"loan_tx_id"`
	Amount         decimal.Decimal `db:"amount" json:"amount"`                   // Số tiền chính
	BalanceBefore  decimal.Decimal `db:"balance_before" json:"balance_before"`   // Gốc còn lại trước
	BalanceAfter   decimal.Decimal `db:"balance_after" json:"balance_after"`     // Gốc còn lại sau
	InterestAmount decimal.Decimal `db:"interest_amount" json:"interest_amount"` // Phần lãi
	RefCashTransID *int64          `db:"ref_cash_trans_id" json:"ref_cash_trans_id,omitempty"`
	FacilityID     string          `db:"facility_id" json:"facility_id"`
	SubAccountNo   string          `db:"sub_account_no" json:"sub_account_no"`
	TxType         LoanTxType      `db:"tx_type" json:"tx_type"`
	TradeDate      time.Time       `db:"trade_date" json:"trade_date"`
	MakerID        string          `db:"maker_id" json:"maker_id"`
	CheckerID      *string         `db:"checker_id" json:"checker_id,omitempty"`
	CreatedAt      time.Time       `db:"created_at" json:"created_at"`
}

// Validate kiểm tra tính hợp lệ của bút toán tín dụng
func (t *LoanTransaction) Validate() error {
	if t.FacilityID == "" {
		return fmt.Errorf("loan transaction: %w", ErrLoanFacilityNotFound)
	}
	if t.SubAccountNo == "" {
		return fmt.Errorf("loan transaction on facility %s: sub account no is required", t.FacilityID)
	}
	if t.TxType == "" {
		return fmt.Errorf("loan transaction on facility %s: tx type is required", t.FacilityID)
	}
	if t.Amount.IsNegative() || t.InterestAmount.IsNegative() {
		return fmt.Errorf("loan transaction on facility %s: %w (amounts must not be negative)", t.FacilityID, ErrInvalidAmount)
	}
	if t.BalanceBefore.IsNegative() || t.BalanceAfter.IsNegative() {
		return fmt.Errorf("loan transaction on facility %s: %w (balances must not be negative)", t.FacilityID, ErrInvalidAmount)
	}
	if t.TradeDate.IsZero() {
		return fmt.Errorf("loan transaction on facility %s: trade date is required", t.FacilityID)
	}
	if t.MakerID == "" {
		return fmt.Errorf("loan transaction on facility %s: maker id is required", t.FacilityID)
	}
	return nil
}

// LoanInterestAccrual là bản ghi lãi tích lũy của một kỳ (một ngày giao dịch)
// Ràng buộc (facility_id, trade_date) là DUY NHẤT ở cả schema (uq_loan_accrual_facility_date)
// lẫn repository — đây là bảo đảm idempotency mà EC-3 nghiệm thu.
type LoanInterestAccrual struct {
	AccrualID      int64           `db:"accrual_id" json:"accrual_id"`
	DaysCounted    int             `db:"days_counted" json:"days_counted"`       // Số ngày tính lãi (> 0)
	Principal      decimal.Decimal `db:"principal" json:"principal"`             // Gốc tính lãi
	AnnualRate     decimal.Decimal `db:"annual_rate" json:"annual_rate"`         // Lãi suất đã áp dụng
	InterestAmount decimal.Decimal `db:"interest_amount" json:"interest_amount"` // Lãi tính được
	FacilityID     string          `db:"facility_id" json:"facility_id"`
	TradeDate      time.Time       `db:"trade_date" json:"trade_date"`
	DayCountBasis  DayCountBasis   `db:"day_count_basis" json:"day_count_basis"`
	CreatedAt      time.Time       `db:"created_at" json:"created_at"`
}

// Validate kiểm tra tính hợp lệ của bản ghi lãi tích lũy
func (a *LoanInterestAccrual) Validate() error {
	if a.FacilityID == "" {
		return fmt.Errorf("loan accrual: %w", ErrLoanFacilityNotFound)
	}
	if a.DaysCounted <= 0 {
		return fmt.Errorf("loan accrual on facility %s: days counted must be strictly positive", a.FacilityID)
	}
	if a.Principal.IsNegative() {
		return fmt.Errorf("loan accrual on facility %s: %w (principal must not be negative)", a.FacilityID, ErrInvalidAmount)
	}
	if a.AnnualRate.IsNegative() {
		return fmt.Errorf("loan accrual on facility %s: annual rate must not be negative", a.FacilityID)
	}
	if a.InterestAmount.IsNegative() {
		return fmt.Errorf("loan accrual on facility %s: %w (interest must not be negative)", a.FacilityID, ErrInvalidAmount)
	}
	if a.TradeDate.IsZero() {
		return fmt.Errorf("loan accrual on facility %s: trade date is required", a.FacilityID)
	}
	if !a.DayCountBasis.Valid() {
		return fmt.Errorf("loan accrual on facility %s: %w (got %q)", a.FacilityID, ErrInvalidDayCountBasis, a.DayCountBasis)
	}
	return nil
}
