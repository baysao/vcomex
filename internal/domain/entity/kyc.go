package entity

import (
	"time"
)

type DocType string

const (
	DocTypeCCCD            DocType = "CCCD"
	DocTypePassport        DocType = "PASSPORT"
	DocTypeBusinessLicense DocType = "BUSINESS_LICENSE"
	DocTypeOther           DocType = "OTHER"
)

type KYCDocument struct {
	ID         int64     `json:"id"`
	CustomerID string    `json:"customer_id"`
	DocType    DocType   `json:"doc_type"`
	DocNumber  string    `json:"doc_number"`
	IssueDate  time.Time `json:"issue_date"`
	IssuePlace string    `json:"issue_place"`
	ExpiryDate time.Time `json:"expiry_date"`
	FilePath   string    `json:"file_path"`
	Verified   bool      `json:"verified"`
	CreatedAt  time.Time `json:"created_at"`
}

type CustomerBankAccount struct {
	ID            int64     `json:"id"`
	CustomerID    string    `json:"customer_id"`
	AccountNumber string    `json:"account_number"`
	AccountHolder string    `json:"account_holder"`
	BankCode      string    `json:"bank_code"`
	BankName      string    `json:"bank_name"`
	IsDefault     bool      `json:"is_default"`
	CreatedAt     time.Time `json:"created_at"`
}

type AuthorizedPerson struct {
	ID              int64  `json:"id"`
	CustomerID      string `json:"customer_id"`
	IDNumber        string `json:"id_number"`
	CustomerCodeRef string `json:"customer_code_ref,omitempty"`
	FullName        string `json:"full_name"`
	Relationship    string `json:"relationship"`
	// 09-54: 6 field mới + version_id — nullable-safe (pointer → JSON null an toàn).
	PhoneNumber   string     `json:"phone_number,omitempty"`
	Address       string     `json:"address,omitempty"`
	IDIssuePlace  string     `json:"id_issue_place,omitempty"`
	IDIssueDate   *time.Time `json:"id_issue_date,omitempty"`
	EffectiveDate *time.Time `json:"effective_date,omitempty"`
	ExpiryDate    *time.Time `json:"expiry_date,omitempty"`
	VersionID     int64      `json:"version_id"`
	CreatedAt     time.Time  `json:"created_at"`
}

type OnlineService struct {
	ID           int64     `json:"id"`
	CustomerID   string    `json:"customer_id"`
	ServiceType  string    `json:"service_type"` // TRADING, DEPOSIT, WITHDRAW, STATEMENT
	AuthMethod   string    `json:"auth_method"`  // PIN, OTP, BIOMETRIC
	Status       string    `json:"status"`       // ACTIVE, INACTIVE
	RegisteredAt time.Time `json:"registered_at"`
}

type CommodityRegistration struct {
	ID             int64     `json:"id"`
	CustomerID     string    `json:"customer_id"`
	CommodityGroup string    `json:"commodity_group"` // NONG_SAN, KIM_LOAI, NGUYEN_LIEU, NANG_LUONG
	CommodityCode  string    `json:"commodity_code"`  // ZCE, CLE, QT, ALL
	RegisteredAt   time.Time `json:"registered_at"`
}

// CustomerSignature — ảnh chữ ký upload lên disk, lưu URL (09-54).
type CustomerSignature struct {
	ID         int64     `json:"id"`
	CustomerID string    `json:"customer_id"`
	ImageURL   string    `json:"image_url"`
	Status     string    `json:"status"` // ACTIVE, DELETED (soft-delete D3)
	VersionID  int64     `json:"version_id"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// CustomerSMSEmailReg — đăng ký nhận SMS/Email theo message_templates (09-54).
type CustomerSMSEmailReg struct {
	ID           int64     `json:"id"`
	CustomerID   string    `json:"customer_id"`
	TemplateCode string    `json:"template_code"`
	TemplateName string    `json:"template_name"`
	Channel      string    `json:"channel"` // SMS, EMAIL
	Period       string    `json:"period"`  // Thang, Quy, Nam
	HasFee       bool      `json:"has_fee"`
	Status       string    `json:"status"` // ACTIVE, DELETED
	VersionID    int64     `json:"version_id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
