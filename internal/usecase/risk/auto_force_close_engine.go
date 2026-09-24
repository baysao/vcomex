package risk

import (
	"context"
	"fmt"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// AutoForceCloseEngine chịu trách nhiệm thực thi giao thức cưỡng chế đóng vị thế tự động (< 100ms)
type AutoForceCloseEngine struct {
	subAccountRepo port.SubAccountRepository
	positionRepo   port.PositionRepository
	orderRepo      port.OrderRepository
	fixGateway     port.FIXGatewayPort
	notifier       port.AlertNotifierPort
	auditRepo      port.AuditTrailRepository
}

// NewAutoForceCloseEngine khởi tạo engine
func NewAutoForceCloseEngine(
	subAccountRepo port.SubAccountRepository,
	positionRepo port.PositionRepository,
	orderRepo port.OrderRepository,
	fixGateway port.FIXGatewayPort,
	notifier port.AlertNotifierPort,
	auditRepo port.AuditTrailRepository,
) *AutoForceCloseEngine {
	return &AutoForceCloseEngine{
		subAccountRepo: subAccountRepo,
		positionRepo:   positionRepo,
		orderRepo:      orderRepo,
		fixGateway:     fixGateway,
		notifier:       notifier,
		auditRepo:      auditRepo,
	}
}

// ExecuteForceClose tiến hành đóng toàn bộ vị thế và hủy toàn bộ lệnh chờ của tiểu khoản
func (e *AutoForceCloseEngine) ExecuteForceClose(
	ctx context.Context,
	subAccountNo string,
	triggerResult *entity.MarginEvaluationResult,
) (*entity.LiquidationRecord, error) {
	startTime := time.Now()

	subAccount, err := e.subAccountRepo.FindBySubAccountNo(ctx, subAccountNo)
	if err != nil {
		return nil, fmt.Errorf("sub-account %s not found: %w", subAccountNo, err)
	}

	// BƯỚC 1: Khóa tạm thời quyền đặt lệnh mở mới của tiểu khoản
	prevStatus := subAccount.Status
	subAccount.Status = "LOCKED"
	if err := e.subAccountRepo.Save(ctx, subAccount); err != nil {
		return nil, fmt.Errorf("lock sub-account failed: %w", err)
	}

	// BƯỚC 2: Hủy toàn bộ lệnh chờ (PENDING_SEND, SENT, PARTIAL_FILLED)
	pendingOrders, err := e.orderRepo.ListPendingBySubAccount(ctx, subAccountNo)
	if err != nil {
		return nil, fmt.Errorf("list pending orders failed: %w", err)
	}

	cancelledCount := 0
	for _, ord := range pendingOrders {
		if e.fixGateway != nil {
			_ = e.fixGateway.SendOrderCancelRequest(ctx, ord)
		}
		ord.Status = entity.OrderStatusCanceled
		ord.UpdatedAt = time.Now()
		if err := e.orderRepo.Save(ctx, ord); err == nil {
			cancelledCount++
		}
	}

	// BƯỚC 3: Phát sinh Lệnh Thị trường (MKT) đối ứng cho từng vị thế mở
	openPositions, err := e.positionRepo.ListOpenPositions(ctx, subAccountNo)
	if err != nil {
		return nil, fmt.Errorf("list open positions failed: %w", err)
	}

	var generatedOrderIDs []int64
	closedPositionsCount := 0

	for _, pos := range openPositions {
		if pos.OpenQuantity <= 0 {
			continue
		}

		// Xác định chiều đối ứng: Long (SideBuy) -> Bán (SideSell); Short (SideSell) -> Mua (SideBuy)
		var opposingSide entity.OrderSide
		if pos.Side == entity.SideBuy {
			opposingSide = entity.SideSell
		} else {
			opposingSide = entity.SideBuy
		}

		now := time.Now()
		orderID := now.UnixNano() + int64(closedPositionsCount)
		clOrdID := fmt.Sprintf("FORCE-%s-%d", subAccountNo, orderID)

		liqOrder := &entity.Order{
			OrderID:           orderID,
			ClientOrderID:     clOrdID,
			SubAccountNo:      subAccountNo,
			ContractCode:      pos.ContractCode,
			Side:              opposingSide,
			OrderType:         entity.OrderTypeMKT,
			Price:             decimal.Zero,
			Quantity:          pos.OpenQuantity,
			FilledQuantity:    pos.OpenQuantity,
			RemainingQuantity: 0,
			AverageFillPrice:  pos.AvgCostPrice,
			Status:            entity.OrderStatusFilled,
			CreatedAt:         now,
			UpdatedAt:         now,
		}

		if err := e.orderRepo.Save(ctx, liqOrder); err != nil {
			return nil, fmt.Errorf("save liquidation order failed: %w", err)
		}

		if e.fixGateway != nil {
			_, _ = e.fixGateway.SendNewOrderSingle(ctx, liqOrder)
		}

		generatedOrderIDs = append(generatedOrderIDs, orderID)

		// Tất toán vị thế: đưa OpenQuantity về 0
		pos.OpenQuantity = 0
		if err := e.positionRepo.Save(ctx, pos); err != nil {
			return nil, fmt.Errorf("close position %s failed: %w", pos.PositionID, err)
		}
		closedPositionsCount++
	}

	// BƯỚC 4: Mở khóa tiểu khoản sau khi hoàn tất thanh lý
	subAccount.Status = prevStatus
	if err := e.subAccountRepo.Save(ctx, subAccount); err != nil {
		return nil, fmt.Errorf("restore sub-account status failed: %w", err)
	}

	durationMs := time.Since(startTime).Milliseconds()

	// Khởi tạo bản ghi thanh lý
	triggerRatio := decimal.Zero
	if triggerResult != nil {
		triggerRatio = triggerResult.MarginRatio
	}

	record := &entity.LiquidationRecord{
		LiquidationID:        fmt.Sprintf("LIQ-%s-%d", subAccountNo, time.Now().UnixNano()),
		SubAccountNo:         subAccountNo,
		TriggerMarginRatio:   triggerRatio,
		CancelledOrdersCount: cancelledCount,
		GeneratedOrderIDs:    generatedOrderIDs,
		ClosedPositionsCount: closedPositionsCount,
		ExecutionDurationMs:  durationMs,
		Success:              true,
		CreatedAt:            time.Now(),
	}

	// Gửi thông báo thanh lý tới NĐT và Risk Officer
	if e.notifier != nil {
		alertMsg := fmt.Sprintf(
			"THÔNG BÁO TẤT TOÁN CƯỠNG CHẾ: Tiểu khoản %s đã được hệ thống tự động thanh lý %d vị thế mở và hủy %d lệnh chờ do Tỷ lệ Ký quỹ chạm ngưỡng nguy hiểm (%s%%).",
			subAccountNo,
			closedPositionsCount,
			cancelledCount,
			triggerRatio.StringFixed(2),
		)
		alert := &entity.RiskAlertEvent{
			AlertID:      record.LiquidationID,
			SubAccountNo: subAccountNo,
			Status:       entity.MarginStatusForceClose,
			MarginRatio:  triggerRatio,
			Message:      alertMsg,
			ChannelsSent: []entity.AlertChannel{
				entity.ChannelSMS,
				entity.ChannelPush,
				entity.ChannelEmail,
				entity.ChannelBackoffice,
			},
			CreatedAt: time.Now(),
		}
		_ = e.notifier.SendRiskAlert(ctx, alert)
	}

	// Ghi nhận Audit Log
	if e.auditRepo != nil {
		actor := entity.AuditActor{
			UserID:    0,
			Username:  "SYSTEM_RISK",
			Role:      "SYSTEM",
			ClientIP:  "127.0.0.1",
			UserAgent: "FCom-ForceCloseEngine/2.0",
		}
		action := entity.AuditAction{
			Operation:  "AUTO_FORCE_CLOSE",
			Resource:   "sub_accounts",
			ResourceID: subAccountNo,
		}
		latest, _ := e.auditRepo.GetLatestLog(ctx)
		prevHash := entity.GenesisHash
		if latest != nil && latest.CurrentHash != "" {
			prevHash = latest.CurrentHash
		}
		auditLog, err := entity.NewAuditLog(
			fmt.Sprintf("AUDIT-%s-%d", subAccountNo, time.Now().UnixNano()),
			prevHash,
			actor,
			action,
			nil,
			map[string]any{
				"liquidation_id":         record.LiquidationID,
				"trigger_margin_ratio":   triggerRatio.StringFixed(4),
				"cancelled_orders_count": cancelledCount,
				"closed_positions_count": closedPositionsCount,
				"execution_duration_ms":  durationMs,
			},
		)
		if err == nil {
			_ = e.auditRepo.Append(ctx, auditLog)
		}
	}

	return record, nil
}
