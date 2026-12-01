package port

import (
	"context"

	"fcom-trading-platform/internal/domain/entity"
)

// SubAccountFilter: 09-69 — filter cho listing tiểu khoản kèm khách hàng.
type SubAccountFilter struct {
	SubAccountType *entity.SubAccountType
	Status         *string
	SearchQuery    string
	Offset         int
	Limit          int
}

// SubAccountRepository định nghĩa Driven Port tương tác CSDL cho tiểu khoản với khóa lạc quan (version_id)
type SubAccountRepository interface {
	FindBySubAccountNo(ctx context.Context, subAccountNo string) (*entity.SubAccount, error)
	Save(ctx context.Context, subAccount *entity.SubAccount) error
	UpdateBalanceWithVersion(ctx context.Context, subAccount *entity.SubAccount, expectedVersion int64) error
	// ListByCustomerID: 09-54 — GetCustomerDetail trả sub_accounts[] theo customer_id.
	ListByCustomerID(ctx context.Context, customerID string) ([]*entity.SubAccount, error)
	// 09-57: CRUD tiểu khoản cho tab Tiểu khoản (listing 18 cột + form lưới A/L/F/S).
	CreateSubAccount(ctx context.Context, subAccount *entity.SubAccount) error
	UpdateSubAccount(ctx context.Context, subAccount *entity.SubAccount, expectedVersion int64) error
	DeleteSubAccount(ctx context.Context, customerID, subAccountNo string) error
	// 09-69: listing tiểu khoản JOIN customers cho trang Nộp Sở MXV (15 cột).
	ListPagedWithCustomer(ctx context.Context, filter SubAccountFilter) ([]*entity.SubAccountWithCustomer, int, error)
}

// CashTransactionRepository định nghĩa Driven Port ghi nhận sổ cái nộp/rút tiền (DT01-DT62)
type CashTransactionRepository interface {
	Save(ctx context.Context, tx *entity.CashTransaction) error
	FindByID(ctx context.Context, transID int64) (*entity.CashTransaction, error)
	FindPendingApproval(ctx context.Context, limit int) ([]*entity.CashTransaction, error)
}
