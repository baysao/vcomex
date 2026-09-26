package order

import (
	"context"
	"fmt"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/security"
)

type PlaceBrokerOrderRequest struct {
	SubAccountNo string          `json:"sub_account_no"`
	CustomerID   string          `json:"customer_id"`
	Side         entity.OrderSide `json:"side"`
	OrderType    entity.OrderType `json:"order_type"`
	ContractCode string          `json:"contract_code"`
	Quantity     int32           `json:"quantity"`
	Price        decimal.Decimal `json:"price"`
	StopPrice    decimal.Decimal `json:"stop_price"`
	TimeInForce  entity.TimeInForce `json:"time_in_force"`
	MakerID      string          `json:"maker_id"`
}

type ModifyBrokerOrderRequest struct {
	OrderID      string          `json:"order_id"`
	NewQuantity  int32           `json:"new_quantity"`
	NewPrice     decimal.Decimal `json:"new_price"`
	NewStopPrice decimal.Decimal `json:"new_stop_price"`
	MakerID      string          `json:"maker_id"`
}

type ClosePositionRequest struct {
	SubAccountNo string `json:"sub_account_no"`
	ContractCode string `json:"contract_code"`
	LongQty      int32  `json:"long_qty"`
	ShortQty     int32  `json:"short_qty"`
	MakerID      string `json:"maker_id"`
}

type ReversePositionRequest struct {
	SubAccountNo string `json:"sub_account_no"`
	ContractCode string `json:"contract_code"`
	CurrentSide  entity.OrderSide `json:"current_side"`
	CurrentQty   int32  `json:"current_qty"`
	TargetQty    int32  `json:"target_qty"`
	MakerID      string `json:"maker_id"`
}

type BrokerOrderService struct {
	orderRepo port.OrderRepository
	subAccRepo port.SubAccountRepository
	rbacGuard  *security.RBACGuard
}

func NewBrokerOrderService(
	orderRepo port.OrderRepository,
	subAccRepo port.SubAccountRepository,
	rbacGuard *security.RBACGuard,
) *BrokerOrderService {
	return &BrokerOrderService{
		orderRepo:  orderRepo,
		subAccRepo: subAccRepo,
		rbacGuard:  rbacGuard,
	}
}

// PlaceBrokerOrder xử lý lập lệnh môi giới từ Backoffice (HDSD 2.5.1)
func (s *BrokerOrderService) PlaceBrokerOrder(ctx context.Context, req PlaceBrokerOrderRequest) (*entity.BrokerOrder, error) {
	if req.SubAccountNo == "" || req.ContractCode == "" || req.MakerID == "" {
		return nil, fmt.Errorf("missing required parameters")
	}

	// 1. Kiểm tra sự tồn tại của tiểu khoản
	subAcc, err := s.subAccRepo.FindBySubAccountNo(ctx, req.SubAccountNo)
	if err != nil {
		return nil, fmt.Errorf("sub account error: %w", err)
	}

	// 2. Tạo đối tượng Lệnh
	orderID := fmt.Sprintf("ORD-%d", time.Now().UnixNano())
	order := &entity.BrokerOrder{
		OrderID:      orderID,
		SubAccountNo: req.SubAccountNo,
		CustomerID:   subAcc.CustomerID,
		Side:         req.Side,
		OrderType:    req.OrderType,
		ContractCode: req.ContractCode,
		Quantity:     req.Quantity,
		Price:        req.Price,
		StopPrice:    req.StopPrice,
		TimeInForce:  req.TimeInForce,
		Status:       entity.OrderStatusPending,
		MakerID:      req.MakerID,
	}

	// 3. Validate lệnh (Giả định giá trần/sàn từ contract: floor=10.0, ceiling=1000.0)
	floor := decimal.NewFromFloat(10.0)
	ceiling := decimal.NewFromFloat(1000.0)
	if err := order.Validate(floor, ceiling); err != nil {
		return nil, err
	}

	// 4. Lưu lệnh vào CSDL
	if err := s.orderRepo.CreateOrder(ctx, order); err != nil {
		return nil, fmt.Errorf("failed to save broker order: %w", err)
	}

	return order, nil
}

// ApproveBrokerOrder duyệt lệnh và gửi sang Order Engine (HDSD 2.5.1)
func (s *BrokerOrderService) ApproveBrokerOrder(ctx context.Context, orderID string, checkerID string) error {
	order, err := s.orderRepo.GetOrder(ctx, orderID)
	if err != nil {
		return err
	}

	if order.Status != entity.OrderStatusPending {
		return fmt.Errorf("order %s is not pending approval", orderID)
	}

	// Kiểm tra SoD Maker-Checker
	if s.rbacGuard != nil {
		if err := s.rbacGuard.EnforceSoD(checkerID, order.MakerID, "broker_order"); err != nil {
			return err
		}
	}

	// Transition sang APPROVED -> SENT
	if err := s.orderRepo.UpdateOrderStatus(ctx, orderID, entity.OrderStatusSent, checkerID, ""); err != nil {
		return err
	}

	return nil
}

// RejectBrokerOrder từ chối duyệt lệnh (HDSD 2.5.1)
func (s *BrokerOrderService) RejectBrokerOrder(ctx context.Context, orderID string, checkerID string, reason string) error {
	order, err := s.orderRepo.GetOrder(ctx, orderID)
	if err != nil {
		return err
	}

	if order.Status != entity.OrderStatusPending {
		return fmt.Errorf("order %s is not pending approval", orderID)
	}

	if s.rbacGuard != nil {
		if err := s.rbacGuard.EnforceSoD(checkerID, order.MakerID, "broker_order"); err != nil {
			return err
		}
	}

	return s.orderRepo.UpdateOrderStatus(ctx, orderID, entity.OrderStatusRejected, checkerID, reason)
}

// CancelBrokerOrder đẩy lệnh hủy (HDSD 2.5.2)
func (s *BrokerOrderService) CancelBrokerOrder(ctx context.Context, orderID string, checkerID string) error {
	order, err := s.orderRepo.GetOrder(ctx, orderID)
	if err != nil {
		return err
	}

	if !order.CanBeCancelled() {
		return fmt.Errorf("order %s cannot be cancelled in status %s", orderID, order.Status)
	}

	if s.rbacGuard != nil {
		if err := s.rbacGuard.EnforceSoD(checkerID, order.MakerID, "broker_order_cancel"); err != nil {
			return err
		}
	}

	// Ghi nhận modification
	mod := &entity.OrderModification{
		OrderID:          orderID,
		Action:           "CANCEL",
		OriginalQuantity: order.Quantity,
		Status:           "APPROVED",
		MakerID:          order.MakerID,
		CheckerID:        &checkerID,
	}
	if err := s.orderRepo.CreateModification(ctx, mod); err != nil {
		return err
	}

	return s.orderRepo.UpdateOrderStatus(ctx, orderID, entity.OrderStatusCanceled, checkerID, "Cancelled by Backoffice User")
}

// ModifyBrokerOrder đẩy lệnh sửa (HDSD 2.5.2)
func (s *BrokerOrderService) ModifyBrokerOrder(ctx context.Context, req ModifyBrokerOrderRequest, checkerID string) error {
	order, err := s.orderRepo.GetOrder(ctx, req.OrderID)
	if err != nil {
		return err
	}

	if !order.CanBeCancelled() {
		return fmt.Errorf("order %s cannot be modified in status %s", req.OrderID, order.Status)
	}

	if s.rbacGuard != nil {
		if err := s.rbacGuard.EnforceSoD(checkerID, req.MakerID, "broker_order_modify"); err != nil {
			return err
		}
	}

	mod := &entity.OrderModification{
		OrderID:           req.OrderID,
		Action:            "MODIFY",
		OriginalQuantity:  order.Quantity,
		NewQuantity:       req.NewQuantity,
		OriginalPrice:     order.Price,
		NewPrice:          req.NewPrice,
		OriginalStopPrice: order.StopPrice,
		NewStopPrice:      req.NewStopPrice,
		Status:            "APPROVED",
		MakerID:           req.MakerID,
		CheckerID:         &checkerID,
	}
	return s.orderRepo.CreateModification(ctx, mod)
}

// ClosePosition tất toán vị thế (HDSD 2.5.3)
func (s *BrokerOrderService) ClosePosition(ctx context.Context, req ClosePositionRequest) (*entity.PositionClosure, error) {
	if req.SubAccountNo == "" || req.ContractCode == "" {
		return nil, fmt.Errorf("missing required position details")
	}

	closure := &entity.PositionClosure{
		SubAccountNo:  req.SubAccountNo,
		ContractCode:  req.ContractCode,
		LongQty:       req.LongQty,
		ShortQty:      req.ShortQty,
		CloseLongQty:  req.LongQty,
		CloseShortQty: req.ShortQty,
		ActionType:    "CLOSE",
		Status:        "COMPLETED",
		MakerID:       req.MakerID,
	}

	if err := s.orderRepo.CreatePositionClosure(ctx, closure); err != nil {
		return nil, err
	}

	return closure, nil
}

// ReversePosition đảo chiều vị thế (HDSD 2.5.4)
func (s *BrokerOrderService) ReversePosition(ctx context.Context, req ReversePositionRequest) (*entity.PositionClosure, error) {
	if req.SubAccountNo == "" || req.ContractCode == "" {
		return nil, fmt.Errorf("missing required position details")
	}

	closure := &entity.PositionClosure{
		SubAccountNo: req.SubAccountNo,
		ContractCode: req.ContractCode,
		LongQty:      req.CurrentQty,
		ActionType:   "REVERSE",
		Status:       "COMPLETED",
		MakerID:      req.MakerID,
	}

	if err := s.orderRepo.CreatePositionClosure(ctx, closure); err != nil {
		return nil, err
	}

	return closure, nil
}
