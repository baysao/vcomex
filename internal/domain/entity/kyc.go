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
	ID          int64     `json:"id"`
	CustomerID  string    `json:"customer_id"`
	DocType     DocType   `json:"doc_type"`
	DocNumber   string    `json:"doc_number"`
	IssueDate   time.Time `json:"issue_date"`
	IssuePlace  string    `json:"issue_place"`
	ExpiryDate  time.Time `json:"expiry_date"`
	FilePath    string    `json:"file_path"`
	Verified    bool      `json:"verified"`
	CreatedAt   time.Time `json:"created_at"`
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
	ID              int64     `json:"id"`
	CustomerID      string    `json:"customer_id"`
	IDNumber        string    `json:"id_number"`
	CustomerCodeRef string    `json:"customer_code_ref,omitempty"`
	FullName        string    `json:"full_name"`
	Relationship    string    `json:"relationship"`
	CreatedAt       time.Time `json:"created_at"`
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
