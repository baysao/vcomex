package order

import (
	"context"
	"fmt"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/fix"
)

// ExecutionReportHandler điều phối xử lý điện phản hồi khớp lệnh (35=8) từ Sở MXV
type ExecutionReportHandler struct {
	orderRepo      port.OrderRepository
	positionRepo   port.PositionRepository
	subAccountRepo port.SubAccountRepository
	contractRepo   port.ContractRepository
	commodityRepo  port.CommodityRepository
	eventPublisher port.OrderEventPublisher
	ocon           *OcoManager // 12-02: optional — nil → OCO hook bị bỏ qua (backward-compat)
}

// NewExecutionReportHandler khởi tạo handler
func NewExecutionReportHandler(
	orderRepo port.OrderRepository,
	positionRepo port.PositionRepository,
	subAccountRepo port.SubAccountRepository,
	contractRepo port.ContractRepository,
	commodityRepo port.CommodityRepository,
	eventPublisher port.OrderEventPublisher,
	ocon ...*OcoManager,
) *ExecutionReportHandler {
	var o *OcoManager
	if len(ocon) > 0 {
		o = ocon[0]
	}
	return &ExecutionReportHandler{
		orderRepo:      orderRepo,
		positionRepo:   positionRepo,
		subAccountRepo: subAccountRepo,
		contractRepo:   contractRepo,
		commodityRepo:  commodityRepo,
		eventPublisher: eventPublisher,
		ocon:           o,
	}
}

// HandleExecutionReport xử lý các trạng thái New, Partial, Filled, Canceled, Rejected
func (h *ExecutionReportHandler) HandleExecutionReport(ctx context.Context, report *fix.ExecutionReportDTO) error {
	clOrdID := report.ClOrdID
	if report.OrdStatus == "4" && report.OrigClOrdID != "" {
		// Với thông điệp hủy thành công, ClOrdID gốc nằm ở OrigClOrdID (Tag 41)
		clOrdID = report.OrigClOrdID
	}

	ord, err := h.orderRepo.FindByClientOrderID(ctx, clOrdID)
	if err != nil || ord == nil {
		return fmt.Errorf("%w: client_order_id=%s", entity.ErrOrderNotFound, clOrdID)
	}

	switch report.OrdStatus {
	case "0": // New (Lệnh đã vào sổ khớp sàn)
		ord.MXVOrderID = &report.OrderID
		if err := h.orderRepo.Save(ctx, ord); err != nil {
			return fmt.Errorf("save order on new: %w", err)
		}

	case "1", "2": // Partial Filled hoặc Fully Filled
		if report.LastQty > 0 {
			if err := ord.ApplyFill(report.LastQty, report.LastPx); err != nil {
				return fmt.Errorf("apply fill to order: %w", err)
			}
		}

		if report.OrdStatus == "2" {
			ord.Status = entity.OrderStatusFilled
		}

		ord.MXVOrderID = &report.OrderID
		if err := h.orderRepo.Save(ctx, ord); err != nil {
			return fmt.Errorf("save filled order: %w", err)
		}

		// Tự động cập nhật / mở vị thế mở (Position)
		if err := h.updatePositionOnFill(ctx, ord, report.LastQty, report.LastPx); err != nil {
			return fmt.Errorf("update position on fill: %w", err)
		}

		if h.eventPublisher != nil {
			_ = h.eventPublisher.PublishOrderExecution(ctx, ord)
		}

		// 12-02: nếu lệnh khớp là chân của cặp OCO → hủy đồng bộ chân còn lại trong cùng call
		// (hook tối thiểu — không đổi logic fill/position phía trên).
		if h.ocon != nil {
			_ = h.ocon.OnLegConsumed(ctx, ord.OrderID)
		}

	case "4": // Canceled (Đã hủy thành công)
		ord.Status = entity.OrderStatusCanceled
		ord.UpdatedAt = time.Now()
		if err := h.orderRepo.Save(ctx, ord); err != nil {
			return fmt.Errorf("save canceled order: %w", err)
		}

		if h.eventPublisher != nil {
			_ = h.eventPublisher.PublishOrderCanceled(ctx, ord)
		}

	case "8": // Rejected (Bị từ chối bởi MXV)
		_ = ord.Reject(report.Text)
		if err := h.orderRepo.Save(ctx, ord); err != nil {
			return fmt.Errorf("save rejected order: %w", err)
		}

		if h.eventPublisher != nil {
			_ = h.eventPublisher.PublishOrderRejected(ctx, ord, report.Text)
		}

	default:
		return fmt.Errorf("unsupported OrdStatus: %s", report.OrdStatus)
	}

	return nil
}

// updatePositionOnFill cập nhật số lượng vị thế mở khi có khớp lệnh
func (h *ExecutionReportHandler) updatePositionOnFill(
	ctx context.Context,
	ord *entity.Order,
	fillQty int64,
	fillPrice decimal.Decimal,
) error {
	existingPos, err := h.positionRepo.FindByContract(ctx, ord.SubAccountNo, ord.ContractCode)
	if err != nil {
		return err
	}

	if existingPos != nil {
		if existingPos.Side == ord.Side {
			// Cùng chiều: Gia tăng khối lượng và cập nhật giá vốn bình quân
			newQty := existingPos.OpenQuantity + fillQty
			totalValue := existingPos.AvgCostPrice.Mul(decimal.NewFromInt(existingPos.OpenQuantity)).
				Add(fillPrice.Mul(decimal.NewFromInt(fillQty)))
			newAvgPrice := totalValue.DivRound(decimal.NewFromInt(newQty), 4)

			existingPos.OpenQuantity = newQty
			existingPos.AvgCostPrice = newAvgPrice
		} else {
			// Ngược chiều: Đóng bớt hoặc tất toán vị thế
			if fillQty >= existingPos.OpenQuantity {
				existingPos.OpenQuantity = 0
			} else {
				existingPos.OpenQuantity -= fillQty
			}
		}
		return h.positionRepo.Save(ctx, existingPos)
	}

	// Mở vị thế mới
	contract, err := h.contractRepo.FindByCode(ctx, ord.ContractCode)
	if err != nil {
		return fmt.Errorf("lookup contract %s: %w", ord.ContractCode, err)
	}

	var imOrig, mmOrig decimal.Decimal
	commodity, err := h.commodityRepo.FindByCode(ctx, contract.CommodityCode)
	if err == nil && commodity != nil {
		imOrig = commodity.InitialMarginOrig
		mmOrig = commodity.InitialMarginOrig.Mul(decimal.NewFromFloat(0.8))
	} else {
		imOrig = decimal.NewFromInt(1000)
		mmOrig = decimal.NewFromInt(800)
	}

	newPos := &entity.Position{
		PositionID:              fmt.Sprintf("POS-%s-%d", ord.ContractCode, time.Now().UnixNano()),
		SubAccountNo:            ord.SubAccountNo,
		ContractCode:            ord.ContractCode,
		Side:                    ord.Side,
		OpenQuantity:            fillQty,
		AvgCostPrice:            fillPrice,
		Multiplier:              decimal.NewFromInt(50),
		InitialMarginPerLot:     imOrig,
		MaintenanceMarginPerLot: mmOrig,
		Currency:                "USD",
	}

	return h.positionRepo.Save(ctx, newPos)
}
