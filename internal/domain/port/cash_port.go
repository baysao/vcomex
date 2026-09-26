package port

import (
	"context"

	"fcom-trading-platform/internal/domain/entity"
)

type CashFilter struct {
	SubAccountNo string
	TransCode    entity.TransCode
	Status       entity.TransStatus
	Limit        int
	Offset       int
}

type CashRepository interface {
	CreateTransaction(ctx context.Context, tx *entity.CashTransaction) error
	GetTransaction(ctx context.Context, transID int64) (*entity.CashTransaction, error)
	ListTransactions(ctx context.Context, filter CashFilter) ([]*entity.CashTransaction, int, error)
	UpdateTransactionStatus(ctx context.Context, transID int64, status entity.TransStatus, checkerID string, rejectReason string) error

	GetBalance(ctx context.Context, subAccountNo string) (*entity.CashBalance, error)
	UpdateBalance(ctx context.Context, balance *entity.CashBalance) error

	GetPositionCostBasis(ctx context.Context, subAccountNo string, contractCode string) (*entity.PositionCostBasis, error)
	UpdatePositionCostBasis(ctx context.Context, cost *entity.PositionCostBasis) error
}
