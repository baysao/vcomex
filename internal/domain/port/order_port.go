package port

import (
	"context"

	"fcom-trading-platform/internal/domain/entity"
)

type OrderFilter struct {
	SubAccountNo string
	ContractCode string
	Status       entity.OrderStatus
	Side         entity.OrderSide
	Limit        int
	Offset       int
}

type OrderRepository interface {
	Save(ctx context.Context, order *entity.Order) error
	FindByID(ctx context.Context, orderID int64) (*entity.Order, error)
	FindByClientOrderID(ctx context.Context, clientOrderID string) (*entity.Order, error)
	ListPendingBySubAccount(ctx context.Context, subAccountNo string) ([]*entity.Order, error)

	CreateOrder(ctx context.Context, order *entity.BrokerOrder) error
	GetOrder(ctx context.Context, orderID string) (*entity.BrokerOrder, error)
	ListOrders(ctx context.Context, filter OrderFilter) ([]*entity.BrokerOrder, int, error)
	UpdateOrderStatus(ctx context.Context, orderID string, status entity.OrderStatus, checkerID string, reason string) error

	CreateModification(ctx context.Context, mod *entity.OrderModification) error
	CreatePositionClosure(ctx context.Context, closure *entity.PositionClosure) error

	RecordMatch(ctx context.Context, match *entity.OrderMatch) error
	ListMatches(ctx context.Context, subAccountNo string, limit int) ([]*entity.OrderMatch, error)
}

type ContractRepository interface {
	Save(ctx context.Context, contract *entity.Contract) error
	FindByCode(ctx context.Context, contractCode string) (*entity.Contract, error)
	ListActive(ctx context.Context) ([]*entity.Contract, error)
}

type CommodityRepository interface {
	Save(ctx context.Context, commodity *entity.Commodity) error
	FindByCode(ctx context.Context, code string) (*entity.Commodity, error)
}

type PreTradeRiskValidator interface {
	ValidatePreTradeRisk(ctx context.Context, order *entity.Order, subAcc *entity.SubAccount, contract *entity.Contract) error
}

type FIXGatewayPort interface {
	SendNewOrderSingle(ctx context.Context, order *entity.Order) (string, error)
	SendOrderCancelRequest(ctx context.Context, order *entity.Order) error
}

type OrderEventPublisher interface {
	PublishOrderPlaced(ctx context.Context, order *entity.Order) error
	PublishOrderRejected(ctx context.Context, order *entity.Order, reason string) error
	PublishExecutionReport(ctx context.Context, order *entity.Order) error
	PublishOrderExecution(ctx context.Context, order *entity.Order) error
	PublishOrderCanceled(ctx context.Context, order *entity.Order) error
}
