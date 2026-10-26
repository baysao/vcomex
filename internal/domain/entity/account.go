package entity

import (
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

// CustomerType phân loại khách hàng
type CustomerType string

const (
	CustomerTypeIndividual   CustomerType = "INDIVIDUAL"   // Cá nhân
	CustomerTypeCorporate    CustomerType = "CORPORATE"    // Tổ chức / Doanh nghiệp
	CustomerTypeOrganization CustomerType = "ORGANIZATION" // Alias cho Doanh nghiệp
)

type CustomerStatus string

const (
	CustomerStatusPendingKYC CustomerStatus = "PENDING_KYC"
	CustomerStatusPending    CustomerStatus = "PENDING"
	CustomerStatusActive     CustomerStatus = "ACTIVE"
	CustomerStatusRejected   CustomerStatus = "REJECTED"
	CustomerStatusClosed     CustomerStatus = "CLOSED"
)

var (
	ErrInvalidCustomerName = errors.New("họ tên khách hàng không được để trống")
	ErrInvalidCustomerType = errors.New("loại khách hàng phải là INDIVIDUAL hoặc CORPORATE/ORGANIZATION")
	ErrInvalidIDNumber     = errors.New("số giấy tờ/mã số thuế không hợp lệ")
	ErrInvalidAge          = errors.New("khách hàng cá nhân phải từ 18 tuổi trở lên")
	ErrInvalidTaxCode      = errors.New("mã số thuế doanh nghiệp không được để trống")
	ErrInvalidEmail        = errors.New("địa chỉ email không hợp lệ")
	ErrInvalidStatusChange = errors.New("chuyển đổi trạng thái khách hàng không hợp lệ")
	ErrInvalidCallPIN      = errors.New("mã PIN gọi lệnh phải gồm đúng 6 chữ số")
)

var emailRe = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

// Customer đại diện cho hồ sơ định danh của khách hàng (HDSD 2.3)
type Customer struct {
	CustomerID      string       `db:"customer_id" json:"customer_id"`
	CustomerCode    string       `db:"customer_code" json:"customer_code,omitempty"`
	UserID          *int64       `db:"user_id" json:"user_id,omitempty"`
	FullName        string       `db:"full_name" json:"full_name"`
	CustomerType    CustomerType `db:"customer_type" json:"customer_type"`
	ResidentStatus  string       `db:"resident_status" json:"resident_status"` // DOMESTIC, FOREIGN
	IDType          string       `db:"id_type" json:"id_type"`                 // CCCD, CMND, PASSPORT, TAX_CODE
	IDNumber        string       `db:"id_number" json:"id_number"`
	IDIssueDate     *time.Time   `db:"id_issue_date" json:"id_issue_date,omitempty"`
	IDIssuePlace    string       `db:"id_issue_place" json:"id_issue_place,omitempty"`
	DOB             *time.Time   `db:"dob" json:"dob,omitempty"`
	Gender          string       `db:"gender" json:"gender"`
	Email           string       `db:"email" json:"email"`
	PhoneNumber     string       `db:"phone_number" json:"phone_number"`
	PhoneNumber2    string       `db:"phone_number2" json:"phone_number2,omitempty"`
	IntlName        string       `db:"intl_name" json:"intl_name,omitempty"`
	Address         string       `db:"address" json:"address,omitempty"`
	Province        string       `db:"province" json:"province,omitempty"`
	MailingAddress  string       `db:"mailing_address" json:"mailing_address,omitempty"`
	Nationality     string       `db:"nationality" json:"nationality,omitempty"`
	MaritalStatus   string       `db:"marital_status" json:"marital_status,omitempty"`
	TaxCode         string       `db:"tax_code" json:"tax_code,omitempty"`
	TaxWithholding  bool         `db:"tax_withholding" json:"tax_withholding"`
	CarebyGroupID   *string      `db:"careby_group_id" json:"careby_group_id,omitempty"`
	Description     string       `db:"description" json:"description,omitempty"`
	CustodyAccount  string       `db:"custody_account" json:"custody_account,omitempty"`
	CallPIN         string       `db:"call_pin" json:"-"`
	Status          string       `db:"status" json:"status"` // PENDING_KYC, ACTIVE, REJECTED, CLOSED
	IsOnlineTrading bool         `db:"is_online_trading" json:"is_online_trading"`
	IsCallTrading   bool         `db:"is_call_trading" json:"is_call_trading"`
	MakerID         int64        `db:"maker_id" json:"maker_id,omitempty"`
	CheckerID       int64        `db:"checker_id" json:"checker_id,omitempty"`
	ApprovedAt      *time.Time   `db:"approved_at" json:"approved_at,omitempty"`
	RejectedAt      *time.Time   `db:"rejected_at" json:"rejected_at,omitempty"`
	RejectReason    string       `db:"reject_reason" json:"reject_reason,omitempty"`
	CreatedAt       time.Time    `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time    `db:"updated_at" json:"updated_at"`
	VersionID       int64        `db:"version_id" json:"version_id"`
}

func (c *Customer) IsIndividual() bool {
	return c.CustomerType == CustomerTypeIndividual
}

func (c *Customer) IsCorporate() bool {
	return c.CustomerType == CustomerTypeCorporate || c.CustomerType == CustomerTypeOrganization
}

func (c *Customer) Validate() error {
	if strings.TrimSpace(c.FullName) == "" {
		return ErrInvalidCustomerName
	}
	if !c.IsIndividual() && !c.IsCorporate() {
		return ErrInvalidCustomerType
	}
	if strings.TrimSpace(c.IDNumber) == "" {
		return ErrInvalidIDNumber
	}
	if strings.TrimSpace(c.Email) == "" || !emailRe.MatchString(c.Email) {
		return ErrInvalidEmail
	}

	if c.IsIndividual() {
		if c.DOB == nil || c.DOB.IsZero() {
			return ErrInvalidAge
		}
		age := time.Now().Year() - c.DOB.Year()
		if time.Now().Before(c.DOB.AddDate(age, 0, 0)) {
			age--
		}
		if age < 18 {
			return ErrInvalidAge
		}
	} else if c.IsCorporate() {
		// Spec: MST bắt buộc khi Loại KH = Tổ chức (không còn cho phép thay bằng IDNumber).
		if strings.TrimSpace(c.TaxCode) == "" {
			return ErrInvalidTaxCode
		}
	}

	// Spec: nếu đăng ký GD qua điện thoại = Có thì PIN bắt buộc 6 chữ số.
	if c.IsCallTrading && !regexp.MustCompile(`^\d{6}$`).MatchString(c.CallPIN) {
		return ErrInvalidCallPIN
	}

	return nil
}

func (c *Customer) CanTransitionTo(targetStatus CustomerStatus) bool {
	st := CustomerStatus(c.Status)
	switch st {
	case CustomerStatusPendingKYC, CustomerStatusPending:
		return targetStatus == CustomerStatusActive || targetStatus == CustomerStatusRejected || targetStatus == CustomerStatusClosed
	case CustomerStatusActive:
		return targetStatus == CustomerStatusClosed
	case CustomerStatusRejected, CustomerStatusClosed:
		return false
	default:
		return false
	}
}

// TradingAccount đại diện cho tài khoản lưu ký chính tại TVKD và Sở MXV
type TradingAccount struct {
	AccountNumber    string    `db:"account_number" json:"account_number"` // 045C000123
	CustomerID       string    `db:"customer_id" json:"customer_id"`
	AccountStatus    string    `db:"account_status" json:"account_status"`         // PENDING, ACTIVE, SUSPENDED, CLOSED
	MXVAccountStatus string    `db:"mxv_account_status" json:"mxv_account_status"` // PENDING, ACTIVE, REJECTED
	CarebyGroupID    *int64    `db:"careby_group_id" json:"careby_group_id,omitempty"`
	CreatedAt        time.Time `db:"created_at" json:"created_at"`
	UpdatedAt        time.Time `db:"updated_at" json:"updated_at"`
}

// AccountType đại diện cho cấu hình loại hình tài khoản DTA/DMA
//
// Đọc bộ cột **`000001`** của bảng `account_types` (`account_type_id`,
// `margin_maintenance_ratio`, …) — dùng bởi miền ký quỹ/tài khoản.
// Phân hệ tham số Backoffice đọc bộ cột `09_09` qua
// `AccountTypeConfig` (`internal/domain/entity/product_config.go`). Cả hai bộ
// mô tả cùng một ngưỡng; xem `migrations/09_27_product_config_additive_
// columns.up.sql`.
//
// 09-27 (Rule #1): 3 trường tỷ lệ trước đây là `float64` — vi phạm strict rule
// "không float cho số tài chính" và không nhất quán với `entity/risk.go`
// (`AFRatio decimal.Decimal`). Ba tỷ lệ này quyết định ngưỡng gọi ký quỹ /
// buộc đóng nên là số tài chính theo đúng nghĩa của rule.
//
// Hệ quả JSON: `decimal.Decimal` marshal ra **chuỗi** (`"80.00"`), không phải
// số. Client nào hiển thị 3 trường này phải dùng formatter chuỗi, tuyệt đối
// không `Number(...)`.
type AccountType struct {
	AccountTypeID          string          `db:"account_type_id" json:"account_type_id"`
	AccountTypeName        string          `db:"account_type_name" json:"account_type_name"`
	Category               string          `db:"category" json:"category"` // M, T
	Nature                 string          `db:"nature" json:"nature"`     // SYSTEM, COMPLIANCE, NORMAL
	MarginMaintenanceRatio decimal.Decimal `db:"margin_maintenance_ratio" json:"margin_maintenance_ratio"`
	MarginCallPendingRatio decimal.Decimal `db:"margin_call_pending_ratio" json:"margin_call_pending_ratio"`
	ForceCloseRatio        decimal.Decimal `db:"force_close_ratio" json:"force_close_ratio"`
	TargetSubAccountType   string          `db:"target_sub_account_type" json:"target_sub_account_type"`
	Status                 string          `db:"status" json:"status"`
	CreatedAt              time.Time       `db:"created_at" json:"created_at"`
}

// AccountBankAccount đại diện cho tài khoản thụ hưởng ngân hàng của NĐT
type AccountBankAccount struct {
	BankAccountID   int64     `db:"bank_account_id" json:"bank_account_id"`
	AccountNumber   string    `db:"account_number" json:"account_number"`
	BankCode        string    `db:"bank_code" json:"bank_code"`
	BankName        string    `db:"bank_name" json:"bank_name"`
	BankBranch      string    `db:"bank_branch" json:"bank_branch,omitempty"`
	BankAccountNo   string    `db:"bank_account_no" json:"bank_account_no"`
	BankAccountName string    `db:"bank_account_name" json:"bank_account_name"`
	IsDefault       bool      `db:"is_default" json:"is_default"`
	CreatedAt       time.Time `db:"created_at" json:"created_at"`
}
