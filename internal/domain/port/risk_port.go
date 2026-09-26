package port

import (
	"context"
	"time"

	"fcom-trading-platform/internal/domain/entity"
	"github.com/shopspring/decimal"
)

type PriceTick struct {
	ContractCode string          `json:"contract_code"`
	Price        decimal.Decimal `json:"price"`
	Timestamp    time.Time       `json:"timestamp"`
}

type AlertNotifierPort interface {
	SendRiskAlert(ctx context.Context, event *entity.RiskAlertEvent) error
}

type MarketDataStreamPort interface {
	SubscribeTicks(ctx context.Context) (<-chan PriceTick, error)
}

type PositionQueryPort interface {
	ListAccountsWithPositionsInContract(ctx context.Context, contractCode string) ([]string, error)
}

type RiskRepository interface {
	SaveAccountRiskStatus(ctx context.Context, status *entity.AccountRiskStatus) error
	GetAccountRiskStatus(ctx context.Context, subAccountID string) (*entity.AccountRiskStatus, error)
	ListAccountRiskStatus(ctx context.Context, riskLevel string) ([]*entity.AccountRiskStatus, error)

	CreateMarginViolation(ctx context.Context, violation *entity.MarginViolation) error
	GetMarginViolation(ctx context.Context, id string) (*entity.MarginViolation, error)
	ListMarginViolations(ctx context.Context, vType entity.ViolationType, status string) ([]*entity.MarginViolation, error)
	UpdateMarginViolation(ctx context.Context, violation *entity.MarginViolation) error

	AddPendingOrderCancel(ctx context.Context, item *entity.PendingOrderCancel) error
	ListPendingOrdersForViolation(ctx context.Context, violationID string) ([]*entity.PendingOrderCancel, error)
	UpdatePendingOrderCancelStatus(ctx context.Context, id, status string) error

	AddPositionForceClose(ctx context.Context, item *entity.PositionForceClose) error
	ListPositionsForViolation(ctx context.Context, violationID string) ([]*entity.PositionForceClose, error)
	UpdatePositionForceCloseStatus(ctx context.Context, id, status string) error
}
