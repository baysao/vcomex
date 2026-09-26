package order

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// ConditionalActivationObserver nhận claim của lệnh điều kiện ngay khi nó chuẩn bị kích hoạt
// (đã qua re-check risk, CHƯA gửi 35=D). OcoManager dùng để hủy đồng bộ chân còn lại của cặp
// OCO trong cùng call kích hoạt (Phase 12 — không async queue). Return ErrOcoSiblingConsumed
// → engine DỪNG gửi lệnh (chân còn lại đã tiêu thụ trước).
type ConditionalActivationObserver interface {
	OnConditionalActivated(ctx context.Context, ord *entity.Order) error
}

// TriggerEngine là bộ não kích hoạt lệnh điều kiện (STP/STL) theo tick giá.
// Mô hình hold-then-send: lệnh dừng được giữ in-memory (ARMED) trong ConditionalRegistry,
// engine tự đánh giá tick và gửi lệnh kích hoạt (STP → MKT, STL → LO) qua FIX 35=D —
// độ trễ kích hoạt đo được cục bộ (target < 5ms, benchmark ở 12-03).
type TriggerEngine struct {
	orderRepo      port.OrderRepository
	subAccountRepo port.SubAccountRepository
	contractRepo   port.ContractRepository
	riskValidator  port.PreTradeRiskValidator
	fixGateway     port.FIXGatewayPort
	eventPublisher port.OrderEventPublisher
	registry       *ConditionalRegistry
	observers      []ConditionalActivationObserver // 12-02: gắn sau khởi tạo (wiring-time)
}

// NewTriggerEngine khởi tạo engine. registry bắt buộc (engine duy nhất sở hữu vòng đời điều kiện).
// observers là tham số variadic để không phá các consumer cũ (gọi với 7 tham số vẫn hợp lệ).
func NewTriggerEngine(
	orderRepo port.OrderRepository,
	subAccountRepo port.SubAccountRepository,
	contractRepo port.ContractRepository,
	riskValidator port.PreTradeRiskValidator,
	fixGateway port.FIXGatewayPort,
	eventPublisher port.OrderEventPublisher,
	registry *ConditionalRegistry,
	observers ...ConditionalActivationObserver,
) *TriggerEngine {
	return &TriggerEngine{
		orderRepo:      orderRepo,
		subAccountRepo: subAccountRepo,
		contractRepo:   contractRepo,
		riskValidator:  riskValidator,
		fixGateway:     fixGateway,
		eventPublisher: eventPublisher,
		registry:       registry,
		observers:      observers,
	}
}

// AddObserver đăng ký thêm observer sau khởi tạo — OcoManager phụ thuộc engine nên gắn sau.
// Phải gọi trước khi engine nhận tick (wiring-time, không lock — OnTick đọc slice không đổi).
func (e *TriggerEngine) AddObserver(obs ConditionalActivationObserver) {
	if obs != nil {
		e.observers = append(e.observers, obs)
	}
}

// ArmOrder nạp lệnh điều kiện STP/STL vào engine: kiểm tra giá dừng theo ma trận §4 so với Giá TT
// hiện tại (STP Mua: stop > LTP; STP Bán: stop < LTP), lưu PENDING_SEND và đăng ký ARMED.
func (e *TriggerEngine) ArmOrder(ctx context.Context, priceFeed port.PriceFeedPort, ord *entity.Order) error {
	if ord == nil {
		return fmt.Errorf("nil conditional order")
	}
	if ord.OrderType != entity.OrderTypeSTP && ord.OrderType != entity.OrderTypeSTL {
		return fmt.Errorf("%w: only STP/STL can be armed, got %s", entity.ErrInvalidOrderStateTransition, ord.OrderType)
	}
	if ord.StopPrice == nil || !ord.StopPrice.IsPositive() {
		return fmt.Errorf("%w: stop price required for %s", entity.ErrInvalidStopPrice, ord.OrderType)
	}

	ltp, err := priceFeed.LastPrice(ctx, ord.ContractCode)
	if err != nil {
		return fmt.Errorf("price feed %s: %w", ord.ContractCode, err)
	}
	// Ma trận kích hoạt (fcom-database-schema-v2.md §4): quan hệ động stop vs Giá TT tại thời điểm nạp.
	switch ord.Side {
	case entity.SideBuy:
		if !ord.StopPrice.GreaterThan(ltp) {
			return fmt.Errorf("%w: buy stop %s must be > LTP %s", entity.ErrInvalidStopPrice, ord.StopPrice, ltp)
		}
	case entity.SideSell:
		if !ord.StopPrice.LessThan(ltp) {
			return fmt.Errorf("%w: sell stop %s must be < LTP %s", entity.ErrInvalidStopPrice, ord.StopPrice, ltp)
		}
	default:
		return fmt.Errorf("%w: invalid side %s", entity.ErrInvalidOrderStateTransition, ord.Side)
	}

	if err := e.orderRepo.Save(ctx, ord); err != nil {
		return fmt.Errorf("persist armed order: %w", err)
	}
	if err := e.registry.Arm(ord); err != nil {
		return err
	}
	return nil
}

// OnTick đánh giá tick giá cho các lệnh ARMED của hợp đồng và kích hoạt lệnh chạm điều kiện.
// Crossing: Mua kích hoạt khi LTP >= stop; Bán kích hoạt khi LTP <= stop.
// Exactly-once: MarkTriggered chỉ thành công cho lệnh đang ARMED — bão tick không gửi 2 lần.
// Rule #2: Pre-trade risk được chạy lại tại thời điểm kích hoạt; thiếu margin → REJECTED, không gửi.
func (e *TriggerEngine) OnTick(ctx context.Context, tick port.PriceTick) error {
	arms := e.registry.ArmedByContract(tick.ContractCode)
	for i := range arms {
		ord := arms[i]
		stop := ord.StopPrice
		if stop == nil {
			continue
		}
		crossed := (ord.Side == entity.SideBuy && !tick.Price.LessThan(*stop)) ||
			(ord.Side == entity.SideSell && !tick.Price.GreaterThan(*stop))
		if !crossed {
			continue
		}

		stored, ok := e.registry.MarkTriggered(ord.OrderID)
		if !ok {
			continue // exactly-once — lệnh đã được tiêu thụ bởi tick trước
		}

		act := e.BuildActivationOrder(stored)
		if act == nil {
			continue
		}
		now := time.Now()
		act.TriggeredAt = &now

		// Rule #2 — re-check pre-trade margin trước khi gửi lệnh kích hoạt.
		sub, err := e.subAccountRepo.FindBySubAccountNo(ctx, act.SubAccountNo)
		if err != nil {
			e.rejectActivated(ctx, act, fmt.Sprintf("sub-account lookup: %v", err))
			continue
		}
		ctr, err := e.contractRepo.FindByCode(ctx, act.ContractCode)
		if err != nil {
			e.rejectActivated(ctx, act, fmt.Sprintf("contract lookup: %v", err))
			continue
		}
		if err := e.riskValidator.ValidatePreTradeRisk(ctx, act, sub, ctr); err != nil {
			e.rejectActivated(ctx, act, err.Error())
			continue
		}

		// 12-02: claim OCO TRƯỚC khi gửi lệnh kích hoạt — OcoManager hủy chân còn lại (TP) qua
		// 35=F ngay trong cùng call. Nếu chân TP đã tiêu thụ trước (fill) → ErrOcoSiblingConsumed
		// → DỪNG GỬI (chân SL đã bị hủy in-memory; gửi đi lúc này sẽ mở vị thế không được bảo hiểm).
		skipActivation := false
		for _, obs := range e.observers {
			if obs == nil {
				continue
			}
			if err := obs.OnConditionalActivated(ctx, act); errors.Is(err, ErrOcoSiblingConsumed) {
				skipActivation = true
			}
		}
		if skipActivation {
			continue
		}

		mxvID, err := e.fixGateway.SendNewOrderSingle(ctx, act)
		if err != nil {
			e.rejectActivated(ctx, act, "FIX Gateway error: "+err.Error())
			continue
		}
		if err := act.MarkSent(mxvID); err != nil {
			return fmt.Errorf("mark activated order sent: %w", err)
		}
		if err := e.orderRepo.Save(ctx, act); err != nil {
			return fmt.Errorf("persist activated order: %w", err)
		}
		_ = e.eventPublisher.PublishOrderPlaced(ctx, act)
	}
	return nil
}

// BuildActivationOrder chuyển lệnh điều kiện đã chạm thành lệnh kích hoạt theo ma trận §4:
// STP → MKT (không giữ giá), STL → LO (giữ nguyên Price). Trả về bản sao — không mutate lệnh gốc.
func (e *TriggerEngine) BuildActivationOrder(ord *entity.Order) *entity.Order {
	if ord == nil {
		return nil
	}
	act := *ord
	act.TriggeredAt = nil
	switch ord.OrderType {
	case entity.OrderTypeSTP:
		act.OrderType = entity.OrderTypeMKT
		act.Price = decimal.Zero
	case entity.OrderTypeSTL:
		act.OrderType = entity.OrderTypeLO
	default:
		return nil
	}
	act.StopPrice = nil // lệnh kích hoạt không còn mang tính điều kiện
	return &act
}

// rejectActivated ghi nhận lệnh kích hoạt bị từ chối (chạm điều kiện nhưng không đủ điều kiện
// thực thi — margin/lookup/gateway) — rule "không tự ý gửi lệnh thiếu ký quỹ".
func (e *TriggerEngine) rejectActivated(ctx context.Context, act *entity.Order, reason string) {
	_ = act.Reject(reason)
	_ = e.orderRepo.Save(ctx, act)
	_ = e.eventPublisher.PublishOrderRejected(ctx, act, reason)
}
