package port

import (
	"context"

	"fcom-trading-platform/internal/domain/entity"
)

type CustomerFilter struct {
	Status       *entity.CustomerStatus
	CustomerType *entity.CustomerType
	SearchQuery  string
	Offset       int
	Limit        int
}

type CustomerRepository interface {
	Create(ctx context.Context, customer *entity.Customer) error
	GetByID(ctx context.Context, id string) (*entity.Customer, error)
	GetByCode(ctx context.Context, code string) (*entity.Customer, error)
	GetByIdNumber(ctx context.Context, idNumber string) (*entity.Customer, error)
	GetByCustodyAccount(ctx context.Context, custody string) (*entity.Customer, error)
	List(ctx context.Context, filter CustomerFilter) ([]*entity.Customer, int, error)
	Update(ctx context.Context, customer *entity.Customer) error
	UpdateStatus(ctx context.Context, id string, status entity.CustomerStatus, checkerID int64, reason string) error
	NextCustomerCode(ctx context.Context) (string, error)
	NextCustodyAccount(ctx context.Context) (string, error)

	AddDocument(ctx context.Context, doc *entity.KYCDocument) error
	GetDocumentsByCustomerID(ctx context.Context, customerID string) ([]*entity.KYCDocument, error)

	AddBankAccount(ctx context.Context, bank *entity.CustomerBankAccount) error
	GetBankAccountsByCustomerID(ctx context.Context, customerID string) ([]*entity.CustomerBankAccount, error)

	AddAuthorizedPerson(ctx context.Context, auth *entity.AuthorizedPerson) error
	GetAuthorizedPersonsByCustomerID(ctx context.Context, customerID string) ([]*entity.AuthorizedPerson, error)

	RegisterOnlineService(ctx context.Context, svc *entity.OnlineService) error
	GetOnlineServicesByCustomerID(ctx context.Context, customerID string) ([]*entity.OnlineService, error)

	RegisterCommodity(ctx context.Context, reg *entity.CommodityRegistration) error
	GetCommodityRegistrationsByCustomerID(ctx context.Context, customerID string) ([]*entity.CommodityRegistration, error)
	GetTradingTermsByCustomerID(ctx context.Context, customerID string) ([]*entity.TradingTerm, error)

	// 09-61: ghi chi tiết tab (Create + PUT full-replace — delete-all rồi insert lại).
	AddTradingTerm(ctx context.Context, term *entity.TradingTerm) error
	AddSmsEmail(ctx context.Context, sms *entity.SmsEmail) error
	DeleteDocumentsByCustomerID(ctx context.Context, customerID string) error
	DeleteBankAccountsByCustomerID(ctx context.Context, customerID string) error
	DeleteAuthorizedPersonsByCustomerID(ctx context.Context, customerID string) error
	DeleteCommodityRegistrationsByCustomerID(ctx context.Context, customerID string) error
	DeleteTradingTermsByCustomerID(ctx context.Context, customerID string) error
	DeleteSmsEmailsByCustomerID(ctx context.Context, customerID string) error

	// 09-54: chữ ký + SMS/Email — full CRUD sub-entity.
	AddSignature(ctx context.Context, sig *entity.CustomerSignature) error
	GetSignaturesByCustomerID(ctx context.Context, customerID string) ([]*entity.CustomerSignature, error)
	UpdateSignature(ctx context.Context, sig *entity.CustomerSignature) error
	DeleteSignature(ctx context.Context, customerID string, sigID int64) error

	AddSMSEmailReg(ctx context.Context, reg *entity.CustomerSMSEmailReg) error
	GetSMSEmailRegsByCustomerID(ctx context.Context, customerID string) ([]*entity.CustomerSMSEmailReg, error)
	GetSmsEmailsByCustomerID(ctx context.Context, customerID string) ([]*entity.SmsEmail, error)
	UpdateSMSEmailReg(ctx context.Context, reg *entity.CustomerSMSEmailReg) error
	DeleteSMSEmailReg(ctx context.Context, customerID string, regID int64) error

	/// 09-54: PUT/DELETE mở rộng cho 4 sub-resource cũ.
	UpdateBankAccount(ctx context.Context, bank *entity.CustomerBankAccount) error
	DeleteBankAccount(ctx context.Context, customerID string, bankID int64) error
	UpdateAuthorizedPerson(ctx context.Context, auth *entity.AuthorizedPerson) error
	DeleteAuthorizedPerson(ctx context.Context, customerID string, authID int64) error
	UpdateOnlineService(ctx context.Context, svc *entity.OnlineService) error
	DeleteOnlineService(ctx context.Context, customerID string, svcID int64) error
	UpdateCommodityRegistration(ctx context.Context, reg *entity.CommodityRegistration) error
	DeleteCommodityRegistration(ctx context.Context, customerID string, regID int64) error

	GetPendingKYCOlderThanDays(ctx context.Context, days int) ([]*entity.Customer, error)
}
