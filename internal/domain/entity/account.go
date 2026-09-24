package entity

import "time"

// CustomerType phân loại khách hàng
type CustomerType string

const (
	CustomerTypeIndividual   CustomerType = "INDIVIDUAL"   // Cá nhân
	CustomerTypeOrganization CustomerType = "ORGANIZATION" // Tổ chức / Doanh nghiệp
)

// Customer đại diện cho hồ sơ định danh của khách hàng
type Customer struct {
	CustomerID      string       `db:"customer_id" json:"customer_id"`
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
	Address         string       `db:"address" json:"address,omitempty"`
	TaxCode         string       `db:"tax_code" json:"tax_code,omitempty"`
	CallPIN         string       `db:"call_pin" json:"-"`
	Status          string       `db:"status" json:"status"` // PENDING, ACTIVE, REJECTED, CLOSED
	IsOnlineTrading bool         `db:"is_online_trading" json:"is_online_trading"`
	IsCallTrading   bool         `db:"is_call_trading" json:"is_call_trading"`
	CreatedAt       time.Time    `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time    `db:"updated_at" json:"updated_at"`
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
type AccountType struct {
	AccountTypeID          string    `db:"account_type_id" json:"account_type_id"`
	AccountTypeName        string    `db:"account_type_name" json:"account_type_name"`
	Category               string    `db:"category" json:"category"` // M, T
	Nature                 string    `db:"nature" json:"nature"`     // SYSTEM, COMPLIANCE, NORMAL
	MarginMaintenanceRatio float64   `db:"margin_maintenance_ratio" json:"margin_maintenance_ratio"`
	MarginCallPendingRatio float64   `db:"margin_call_pending_ratio" json:"margin_call_pending_ratio"`
	ForceCloseRatio        float64   `db:"force_close_ratio" json:"force_close_ratio"`
	TargetSubAccountType   string    `db:"target_sub_account_type" json:"target_sub_account_type"`
	Status                 string    `db:"status" json:"status"`
	CreatedAt              time.Time `db:"created_at" json:"created_at"`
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
