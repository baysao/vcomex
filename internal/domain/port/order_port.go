package port

import (
	"context"

	"fcom-trading-platform/internal/domain/entity"
)

// OrderRepository định nghĩa Driven Port cho việc lưu trữ và truy vấn thực thể Order
type OrderRepository interface {
	Save(ctx context.Context, order *entity.Order) error
	FindByID(ctx context.Context, orderID int64) (*entity.Order, error)
	FindByClientOrderID(ctx context.Context, clientOrderID string) (*entity.Order, error)
	UpdateStatus(ctx context.Context, orderID int64, status entity.OrderStatus) error
	ListPendingBySubAccount(ctx context.Context, subAccountNo string) ([]*entity.Order, error)
}

// PreTradeRiskValidator định nghĩa Driven Port kiểm tra 5 bước rủi ro trước giao dịch (< 2ms)
type PreTradeRiskValidator interface {
	ValidatePreTradeRisk(
		ctx context.Context,
		order *entity.Order,
		subAccount *entity.SubAccount,
		contract *entity.Contract,
	) error
}

// FIXGatewayPort định nghĩa Driven Port kết nối FIX Protocol 4.4 với Sở MXV
type FIXGatewayPort interface {
	SendNewOrderSingle(ctx context.Context, order *entity.Order) (string, error)
	SendOrderCancelRequest(ctx context.Context, order *entity.Order) error
}

// OrderEventPublisher định nghĩa Driven Port phát sinh sự kiện Kafka cho CQRS
type OrderEventPublisher interface {
	PublishOrderPlaced(ctx context.Context, order *entity.Order) error
	PublishOrderExecution(ctx context.Context, order *entity.Order) error
	PublishOrderCanceled(ctx context.Context, order *entity.Order) error
	PublishOrderRejected(ctx context.Context, order *entity.Order, reason string) error
}
