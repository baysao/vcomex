package order

import (
	"context"
	"fmt"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// CancelOrderInput chứa thông tin yêu cầu hủy lệnh
type CancelOrderInput struct {
	ClientOrderID string
	OrderID       int64
	SubAccountNo  string
}

// CancelOrderUseCase điều phối quy trình hủy lệnh chờ khớp
type CancelOrderUseCase struct {
	orderRepo      port.OrderRepository
	fixGateway     port.FIXGatewayPort
	eventPublisher port.OrderEventPublisher
}

// NewCancelOrderUseCase khởi tạo Use Case
func NewCancelOrderUseCase(
	orderRepo port.OrderRepository,
	fixGateway port.FIXGatewayPort,
	eventPublisher port.OrderEventPublisher,
) *CancelOrderUseCase {
	return &CancelOrderUseCase{
		orderRepo:      orderRepo,
		fixGateway:     fixGateway,
		eventPublisher: eventPublisher,
	}
}

// Execute thực hiện kiểm tra và gửi yêu cầu hủy lệnh lên Sở MXV (FIX 35=F)
func (uc *CancelOrderUseCase) Execute(ctx context.Context, input CancelOrderInput) (*entity.Order, error) {
	var ord *entity.Order
	var err error

	if input.ClientOrderID != "" {
		ord, err = uc.orderRepo.FindByClientOrderID(ctx, input.ClientOrderID)
	} else if input.OrderID != 0 {
		ord, err = uc.orderRepo.FindByID(ctx, input.OrderID)
	} else {
		return nil, fmt.Errorf("must specify either ClientOrderID or OrderID")
	}

	if err != nil || ord == nil {
		return nil, entity.ErrOrderNotFound
	}

	if input.SubAccountNo != "" && ord.SubAccountNo != input.SubAccountNo {
		return nil, fmt.Errorf("order %s does not belong to sub-account %s", ord.ClientOrderID, input.SubAccountNo)
	}

	// Chỉ cho phép hủy lệnh đang chờ khớp trên sàn (SENT hoặc PARTIAL_FILLED)
	if ord.Status != entity.OrderStatusSent && ord.Status != entity.OrderStatusPartialFilled {
		return nil, fmt.Errorf("cannot cancel order in status %s", ord.Status)
	}

	// Gửi điện FIX 35=F (Order Cancel Request)
	if err := uc.fixGateway.SendOrderCancelRequest(ctx, ord); err != nil {
		return nil, fmt.Errorf("fix gateway cancel order: %w", err)
	}

	return ord, nil
}
