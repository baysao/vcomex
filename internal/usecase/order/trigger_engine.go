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
	trailCalc      TrailingStopCalculator          // 12-03: stateless, cập nhật CurrentStopPx trên tick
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

// ArmOrder nạp lệnh điều kiện (STP/STL/trailing) vào engine, giữ ARMED in-memory.
//   - STP/STL: kiểm tra giá dừng theo ma trận §4 so với Giá TT hiện tại (STP Mua: stop > LTP;
//     STP Bán: stop < LTP), lưu PENDING_SEND.
//   - TRAILING_STOP: KHÔNG kiểm tra động stop-vs-LTP tại nạp — stop khởi tạo từ refPrice ∓ offset;
//     trail chỉ trượt một chiều theo tick (12-03). Không đặt fee khi nạp vì lệnh chưa lên sàn
//     (risk tại KÍCH HOẠT, Rule #2 — đúng mô hình 12-01).
func (e *TriggerEngine) ArmOrder(ctx context.Context, priceFeed port.PriceFeedPort, ord *entity.Order) error {
	if ord == nil {
		return fmt.Errorf("nil conditional order")
	}
	switch ord.OrderType {
	case entity.OrderTypeSTP, entity.OrderTypeSTL:
		// giữ nguyên: kiểm tra động theo ma trận §4 dưới đây
	case entity.OrderTypeTrailingStop:
		// trailing: không ràng buộc động tại nạp — nếu giá đã chạm/thủng stop ngay lúc nạp thì
		// tick kế tiếp kích hoạt (bảo vệ vị thế — đúng ngữ nghĩa stop), không từ chối.
	default:
		return fmt.Errorf("%w: only STP/STL/trailing can be armed, got %s", entity.ErrInvalidOrderStateTransition, ord.OrderType)
	}
	if ord.StopPrice == nil || !ord.StopPrice.IsPositive() {
		return fmt.Errorf("%w: stop price required for %s", entity.ErrInvalidStopPrice, ord.OrderType)
	}

	if ord.OrderType == entity.OrderTypeSTP || ord.OrderType == entity.OrderTypeSTL {
		if priceFeed == nil {
			return fmt.Errorf("%w: price feed required for %s", entity.ErrInvalidStopPrice, ord.OrderType)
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
	// 12-03: các lookup sub-account/contract là bất biến trong một tick (risk engine CHỈ ĐỌC
	// account/contract — không mutate) → cache theo tick để burst N activations không lookup
	// trùng. Snapshot nguồn vẫn một lần; 1000 lệnh cùng contract/hợp đồng → 1 lookup.
	type subEntry struct {
		sub *entity.SubAccount
		err error
	}
	subCache := make(map[string]subEntry, 4)
	getSub := func(no string) (*entity.SubAccount, error) {
		if v, ok := subCache[no]; ok {
			return v.sub, v.err
		}
		s, err := e.subAccountRepo.FindBySubAccountNo(ctx, no)
		subCache[no] = subEntry{sub: s, err: err}
		return s, err
	}
	var (
		ctrOnce bool
		ctr     *entity.Contract
		ctrErr  error
	)
	getContract := func() (*entity.Contract, error) {
		if ctrOnce {
			return ctr, ctrErr
		}
		ctr, ctrErr = e.contractRepo.FindByCode(ctx, tick.ContractCode)
		ctrOnce = true
		return ctr, ctrErr
	}

	arms := e.registry.ArmedByContract(tick.ContractCode)
	for i := range arms {
		ord := arms[i]
		stop := ord.StopPrice
		if stop == nil {
			continue
		}

		// 12-03 TRAILING: trail-then-evaluate — CẬP NHẬT CurrentStopPx trước khi đánh giá crossing,
		// cùng một tick (không tách manager.OnTick riêng để tránh phụ thuộc thứ tự gọi từ wiring).
		// Trail in-memory, một chiều, KHÔNG gửi 35=G: stop mới luôn nằm phía có lợi so với ltp
		// (SELL: ltp−offset < ltp; BUY: ltp+offset > ltp) nên không bao giờ tạo trigger giả; khi
		// giá đảo chiều vượt stop → kích hoạt bảo vệ vị thế (stop không lùi nên không né kích hoạt).
		if ord.OrderType == entity.OrderTypeTrailingStop && ord.TrailOffset != nil && ord.CurrentStopPx != nil {
			ns, err := e.trailCalc.NextStop(ord.Side, tick.Price, *ord.CurrentStopPx, *ord.TrailOffset)
			if err != nil {
				continue // tick không hợp lệ (ltp <= 0) — bỏ qua, không kích hoạt, stop giữ nguyên
			}
			stop = &ns
			if !ns.Equal(*ord.CurrentStopPx) {
				e.registry.UpdateTrailingStop(ord.OrderID, ns)
			}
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

		// Rule #2 — re-check pre-trade margin trước khi gửi lệnh kích hoạt (lookup cache theo tick —
		// 12-03: account/contract bất biến trong một tick; risk engine chỉ đọc, không mutate).
		sub, err := getSub(act.SubAccountNo)
		if err != nil {
			e.rejectActivated(ctx, act, fmt.Sprintf("sub-account lookup: %v", err))
			continue
		}
		ctr, err := getContract()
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
// STP → MKT (không giữ giá), STL → LO (giữ nguyên Price), TRAILING_STOP → MKT (12-03 — lệnh
// dừng trượt kích hoạt thị trường khi chạm CurrentStopPx). Trả về bản sao — không mutate lệnh gốc.
func (e *TriggerEngine) BuildActivationOrder(ord *entity.Order) *entity.Order {
	if ord == nil {
		return nil
	}
	act := *ord
	act.TriggeredAt = nil
	switch ord.OrderType {
	case entity.OrderTypeSTP, entity.OrderTypeTrailingStop:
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
