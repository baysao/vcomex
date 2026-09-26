package order

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// ErrOcoSiblingConsumed báo TriggerEngine dừng gửi lệnh kích hoạt của chân SL: chân TP đã tiêu
// thụ contingency trước (fill) — gửi SL lúc này sẽ mở vị thế chưa được bảo hiểm. Chân SL đã bị
// hủy in-memory (CANCELED_BY_OCO) bởi manager trước khi trả sentinel này.
var ErrOcoSiblingConsumed = errors.New("oco sibling already consumed")

// OcoGroupStatus là trạng thái vòng đời của cặp OCO (in-memory — KHÔNG phải order_status_enum DB).
type OcoGroupStatus string

const (
	// OcoGroupActive cặp chờ: 2 chân cùng sống (TP nghỉ trên sàn, SL ARMED in-memory).
	OcoGroupActive OcoGroupStatus = "ACTIVE"
	// OcoGroupDone một chân đã tiêu thụ contingency (fill HOẶC kích hoạt) — cặp kết thúc.
	OcoGroupDone OcoGroupStatus = "DONE"
	// OcoGroupCanceledByOCO cặp bị hủy toàn bộ bởi nghiệp vụ OCO (dự trữ cho US-OCO-03/04 —
	// hủy cả cặp thủ công, ngoài scope 12-02).
	OcoGroupCanceledByOCO OcoGroupStatus = "CANCELED_BY_OCO"
)

// OcoGroup là cặp lệnh OCO (TP + SL) quản lý in-memory theo ROADMAP "quản lý trạng thái lệnh
// bộ nhớ". Không có bảng DB — trạng thái mất khi restart (rủi ro ghi nhận ở SUMMARY).
// mu *sync.Mutex là single-writer per group: serial hóa tiêu thụ/hủy để không bao giờ 2 chân
// cùng sống, không bao giờ hủy 2 lần.
type OcoGroup struct {
	GroupID       string
	SubAccountNo  string
	ContractCode  string
	Quantity      int64
	TakeProfit    *entity.Order // chân TP: LO đã gửi lên sàn MXV (35=D)
	StopLoss      *entity.Order // chân SL: STP giữ ARMED in-memory (chưa gửi)
	Status        OcoGroupStatus
	ConsumedByLeg entity.OrderOcoLeg // chân đã tiêu thụ contingency ("" nếu chưa)
	CancelErr     error              // lỗi hủy chân còn lại (ghi nhận để đối soát, không chặn chân tiêu thụ)
	CreatedAt     time.Time

	mu *sync.Mutex // con trỏ để bản sao OcoGroup (query/test) không dính copylocks
}

// Validate kiểm tra invariant tĩnh của cặp OCO trước khi arm:
//   - Cùng contract + khối lượng: đảm bảo bởi thiết kế một input dùng chung cho 2 chân — không kiểm tra lại.
//   - Ngược hướng giá giữa 2 chân theo chiều đóng vị thế:
//     SELL (đóng Long):  Giá TP > Stop SL  (vd TP 48 > SL 43)
//     BUY  (đóng Short): Giá TP < Stop SL  (vd TP 42 < SL 47)
//   - Quan hệ động stop vs Giá TT (§4) do TriggerEngine.ArmOrder kiểm tra tại thời điểm nạp.
func (g *OcoGroup) Validate() error {
	if g.TakeProfit == nil || g.StopLoss == nil {
		return fmt.Errorf("OCO requires both take-profit and stop-loss legs")
	}
	if g.TakeProfit.OrderType != entity.OrderTypeLO || g.TakeProfit.Price.Sign() <= 0 {
		return fmt.Errorf("%w: OCO take-profit leg must be a limit order with positive price", entity.ErrInvalidOrderPrice)
	}
	if g.StopLoss.OrderType != entity.OrderTypeSTP || g.StopLoss.StopPrice == nil || !g.StopLoss.StopPrice.IsPositive() {
		return fmt.Errorf("%w: OCO stop-loss leg must be a stop order with positive stop price", entity.ErrInvalidStopPrice)
	}
	if g.TakeProfit.Side != g.StopLoss.Side {
		return fmt.Errorf("%w: OCO legs must share the same side", entity.ErrInvalidOrderStateTransition)
	}
	tp, sl := g.TakeProfit.Price, *g.StopLoss.StopPrice
	switch g.TakeProfit.Side {
	case entity.SideSell: // đóng vị thế Long — TP cao hơn SL
		if !tp.GreaterThan(sl) {
			return fmt.Errorf("%w: sell OCO requires TP %s > stop %s", entity.ErrInvalidStopPrice, tp, sl)
		}
	case entity.SideBuy: // đóng vị thế Short — TP thấp hơn SL
		if !tp.LessThan(sl) {
			return fmt.Errorf("%w: buy OCO requires TP %s < stop %s", entity.ErrInvalidStopPrice, tp, sl)
		}
	default:
		return fmt.Errorf("%w: invalid OCO side %s", entity.ErrInvalidOrderStateTransition, g.TakeProfit.Side)
	}
	return nil
}

// OcoManager quản lý vòng đời các cặp lệnh OCO: arm 2 chân, theo dõi consumption và hủy đồng bộ
// chân còn lại — "never 2 chân cùng sống". Deps thêm so với kế hoạch (subAccountRepo,
// contractRepo, registry) cần để chạy lại Pre-trade Risk cho chân TP tại thời điểm đặt (Rule #2)
// và hủy chân SL qua registry dùng chung với TriggerEngine — cùng pattern 12-01.
type OcoManager struct {
	orderRepo      port.OrderRepository
	subAccountRepo port.SubAccountRepository
	contractRepo   port.ContractRepository
	riskValidator  port.PreTradeRiskValidator
	fixGateway     port.FIXGatewayPort
	eventPublisher port.OrderEventPublisher
	trigger        *TriggerEngine
	priceFeed      port.PriceFeedPort
	registry       *ConditionalRegistry

	mu        sync.RWMutex
	groups    map[string]*OcoGroup // groupID -> cặp
	legOrders map[int64]string     // orderID -> groupID (chân TP/SL)
}

// NewOcoManager khởi tạo manager. registry phải là instance dùng chung với TriggerEngine
// (engine theo dõi kích hoạt, manager hủy chân SL qua đây).
func NewOcoManager(
	orderRepo port.OrderRepository,
	subAccountRepo port.SubAccountRepository,
	contractRepo port.ContractRepository,
	riskValidator port.PreTradeRiskValidator,
	fixGateway port.FIXGatewayPort,
	eventPublisher port.OrderEventPublisher,
	trigger *TriggerEngine,
	priceFeed port.PriceFeedPort,
	registry *ConditionalRegistry,
) *OcoManager {
	return &OcoManager{
		orderRepo:      orderRepo,
		subAccountRepo: subAccountRepo,
		contractRepo:   contractRepo,
		riskValidator:  riskValidator,
		fixGateway:     fixGateway,
		eventPublisher: eventPublisher,
		trigger:        trigger,
		priceFeed:      priceFeed,
		registry:       registry,
		groups:         make(map[string]*OcoGroup),
		legOrders:      make(map[int64]string),
	}
}

// PlaceOco lắp cặp OCO: chân TP là Limit gửi ngay lên sàn (35=D), chân SL là Stop giữ ARMED
// in-memory (không gửi). input.Price = giá chân TP; input.StopPrice = điểm dừng chân SL;
// cả 2 chân cùng Side/contract/qty (một input chung). Trả về chân TP (output.Order).
//
// Thứ tự chống race: đăng ký group TRƯỚC khi gửi TP — fill/trigger tới sớm không rơi vào
// khoảng trống "lệnh đã ở sàn nhưng chưa có nhóm". Chân SL arm sau risk (nếu risk fail,
// không có gì phải rollback).
func (m *OcoManager) PlaceOco(ctx context.Context, input PlaceOrderInput) (*PlaceOrderOutput, error) {
	if input.OrderType != entity.OrderTypeOCO {
		return nil, fmt.Errorf("%w: PlaceOco requires OrderTypeOCO, got %s", entity.ErrInvalidOrderStateTransition, input.OrderType)
	}
	if input.StopPrice == nil || !input.StopPrice.IsPositive() {
		return nil, fmt.Errorf("%w: OCO requires stop_price > 0", entity.ErrInvalidStopPrice)
	}

	baseID := input.OrderID
	if baseID == 0 {
		baseID = time.Now().UnixNano()
	}
	groupID := input.OcoGroupID
	if groupID == "" {
		groupID = fmt.Sprintf("OCO-%d", baseID)
	}

	// 1. Tạo 2 lệnh chân — mỗi chân một ClOrdID riêng (FIX yêu cầu định danh duy nhất).
	tp, err := entity.NewOrder(baseID, input.ClientOrderID+"-TP", input.SubAccountNo, input.ContractCode,
		input.Side, entity.OrderTypeLO, input.Price, input.Quantity)
	if err != nil {
		return nil, fmt.Errorf("create OCO take-profit leg: %w", err)
	}
	sl, err := entity.NewOrder(baseID+1, input.ClientOrderID+"-SL", input.SubAccountNo, input.ContractCode,
		input.Side, entity.OrderTypeSTP, decimal.Zero, input.Quantity)
	if err != nil {
		return nil, fmt.Errorf("create OCO stop-loss leg: %w", err)
	}
	if err := sl.SetConditional(*input.StopPrice); err != nil {
		return nil, fmt.Errorf("set OCO stop-loss stop: %w", err)
	}
	if err := tp.SetOco(groupID, entity.OcoLegTakeProfit); err != nil {
		return nil, fmt.Errorf("mark OCO TP leg: %w", err)
	}
	if err := sl.SetOco(groupID, entity.OcoLegStopLoss); err != nil {
		return nil, fmt.Errorf("mark OCO SL leg: %w", err)
	}

	group := &OcoGroup{
		GroupID: groupID, SubAccountNo: input.SubAccountNo, ContractCode: input.ContractCode,
		Quantity: input.Quantity, TakeProfit: tp, StopLoss: sl,
		Status: OcoGroupActive, CreatedAt: time.Now(), mu: &sync.Mutex{},
	}
	if err := group.Validate(); err != nil {
		return nil, err
	}

	// 2. Rule #2 — Pre-trade Risk trên chân TP tại thời điểm đặt (chân rủi ro của cặp;
	//    chân SL được re-check lại khi kích hoạt qua TriggerEngine 12-01).
	sub, err := m.subAccountRepo.FindBySubAccountNo(ctx, input.SubAccountNo)
	if err != nil {
		return nil, fmt.Errorf("lookup sub-account %s: %w", input.SubAccountNo, err)
	}
	ctr, err := m.contractRepo.FindByCode(ctx, input.ContractCode)
	if err != nil {
		return nil, fmt.Errorf("lookup contract %s: %w", input.ContractCode, err)
	}
	if err := m.riskValidator.ValidatePreTradeRisk(ctx, tp, sub, ctr); err != nil {
		_ = tp.Reject(err.Error())
		_ = m.orderRepo.Save(ctx, tp)
		_ = m.eventPublisher.PublishOrderRejected(ctx, tp, err.Error())
		return nil, err
	}

	// 3. Lưu chân TP PENDING_SEND (audit) rồi arm chân SL (§4 so LTP — giữ ARMED, không gửi FIX).
	if err := m.orderRepo.Save(ctx, tp); err != nil {
		return nil, fmt.Errorf("persist OCO TP leg: %w", err)
	}
	if err := m.trigger.ArmOrder(ctx, m.priceFeed, sl); err != nil {
		_ = tp.Reject(fmt.Sprintf("arm OCO SL leg: %v", err))
		_ = m.orderRepo.Save(ctx, tp)
		_ = m.eventPublisher.PublishOrderRejected(ctx, tp, err.Error())
		return nil, err
	}

	// 4. Đăng ký group TRƯỚC khi gửi TP: fill/trigger race không rơi vào khoảng trống.
	m.register(group)

	// 5. Gửi chân TP lên sàn (35=D) — mirror place_order steps 6-8.
	mxvID, err := m.fixGateway.SendNewOrderSingle(ctx, tp)
	if err != nil {
		m.cancelSLCleanup(ctx, group)
		_ = tp.Reject("FIX Gateway error: " + err.Error())
		_ = m.orderRepo.Save(ctx, tp)
		_ = m.eventPublisher.PublishOrderRejected(ctx, tp, err.Error())
		m.unregister(groupID)
		return nil, fmt.Errorf("fix gateway send OCO TP leg: %w", err)
	}
	if err := tp.MarkSent(mxvID); err != nil {
		return nil, fmt.Errorf("mark OCO TP leg sent: %w", err)
	}
	if err := m.orderRepo.Save(ctx, tp); err != nil {
		return nil, fmt.Errorf("persist OCO TP leg sent: %w", err)
	}
	_ = m.eventPublisher.PublishOrderPlaced(ctx, tp)

	return &PlaceOrderOutput{Order: tp}, nil
}

// OnLegConsumed tiêu thụ contingency của cặp OCO: chân gọi đến (fill 35=8 từ
// ExecutionReportHandler hoặc kích hoạt thành công từ TriggerEngine) khiến chân còn lại bị hủy
// đồng bộ trong cùng call. Exactly-once: single-writer per group — lần gọi thứ 2 bị bỏ qua.
func (m *OcoManager) OnLegConsumed(ctx context.Context, orderID int64) error {
	g, leg, ok := m.lookup(orderID)
	if !ok {
		return nil // lệnh không thuộc cặp OCO — no-op
	}

	g.mu.Lock()
	if g.Status != OcoGroupActive {
		g.mu.Unlock()
		return nil // cặp đã tiêu thụ/hủy — exactly-once
	}
	g.Status = OcoGroupDone
	g.ConsumedByLeg = leg
	g.mu.Unlock()

	// Hủy chân còn lại bên ngoài lock group (tránh giữ lock qua I/O repo/FIX).
	var err error
	switch leg {
	case entity.OcoLegTakeProfit:
		// Chân TP khớp → hủy chân SL trong memory (chưa từng tới sàn — không cần 35=F).
		err = m.cancelSiblingInMemory(ctx, g.StopLoss)
	case entity.OcoLegStopLoss:
		// Chân SL kích hoạt → hủy chân TP đang nghỉ trên sàn qua 35=F;
		// trạng thái CANCELED của TP do ack 35=8 (OrdStatus=4) cập nhật sau ("chờ cập nhật").
		err = m.cancelSiblingOnExchange(ctx, g.TakeProfit)
	}
	if err != nil {
		g.mu.Lock()
		g.CancelErr = err
		g.mu.Unlock()
	}
	return nil
}

// OnConditionalActivated — ConditionalActivationObserver: TriggerEngine gọi khi lệnh điều kiện
// chạm điều kiện và đã qua re-check risk, NGAY TRƯỚC khi gửi 35=D (claim trước khi gửi, không
// bao giờ chân SL lên sàn khi cặp đã bị chân TP tiêu thụ). Nếu là chân SL của cặp OCO:
//   - cặp còn ACTIVE → claim DONE(SL) + hủy TP qua 35=F trong cùng call;
//   - chân TP đã tiêu thụ trước (fill) → hủy SL in-memory và trả ErrOcoSiblingConsumed để
//     engine DỪNG GỬI (tránh mở vị thế mới chưa được bảo hiểm).
func (m *OcoManager) OnConditionalActivated(ctx context.Context, ord *entity.Order) error {
	if ord == nil || ord.OcoGroupID == nil {
		return nil // không phải chân OCO — engine xử lý bình thường
	}
	g, leg, ok := m.lookup(ord.OrderID)
	if !ok {
		return nil // ngoài cặp OCO đang theo dõi — không cản engine
	}
	if leg != entity.OcoLegStopLoss {
		return nil // chỉ chân SL (STP/STL) được engine kích hoạt; chân TP (LO) không qua đây
	}

	g.mu.Lock()
	if g.Status == OcoGroupDone && g.ConsumedByLeg == entity.OcoLegTakeProfit {
		// Chân TP thắng cuộc đua trước — SL không được phép lên sàn: hủy in-memory, báo engine bỏ gửi.
		g.mu.Unlock()
		if err := m.cancelSiblingInMemory(ctx, g.StopLoss); err != nil {
			return err
		}
		return ErrOcoSiblingConsumed
	}
	if g.Status != OcoGroupActive {
		g.mu.Unlock()
		return nil // cặp đã đóng (SL đã claim, hủy toàn bộ...) — không có việc phải làm
	}
	g.Status = OcoGroupDone
	g.ConsumedByLeg = entity.OcoLegStopLoss
	g.mu.Unlock()

	// Hủy chân TP đang nghỉ trên sàn qua 35=F NGAY TRƯỚC khi chân SL được gửi (cùng call kích hoạt).
	if err := m.cancelSiblingOnExchange(ctx, g.TakeProfit); err != nil {
		g.mu.Lock()
		g.CancelErr = err
		g.mu.Unlock()
	}
	return nil
}

// GroupStatus trả về trạng thái vòng đời cặp OCO (false khi group không tồn tại).
func (m *OcoManager) GroupStatus(_ context.Context, groupID string) (OcoGroupStatus, bool) {
	m.mu.RLock()
	g, ok := m.groups[groupID]
	m.mu.RUnlock()
	if !ok {
		return "", false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.Status, true
}

// Group trả về bản sao cặp OCO (query/test) — đọc dưới lock group; mu là con trỏ nên bản sao
// an toàn, không expose con trỏ nội bộ.
func (m *OcoManager) Group(_ context.Context, groupID string) (OcoGroup, bool) {
	m.mu.RLock()
	g, ok := m.groups[groupID]
	m.mu.RUnlock()
	if !ok {
		return OcoGroup{}, false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return *g, true
}

// cancelSiblingInMemory hủy chân SL in-memory do chân TP đã tiêu thụ — engine state
// CANCELED_BY_OCO (registry), persist CANCELED (enum DB không đổi), kèm event hủy.
// Chân đã final / không còn ARMED → bỏ qua (exactly-once).
func (m *OcoManager) cancelSiblingInMemory(ctx context.Context, sl *entity.Order) error {
	if sl == nil || sl.IsFinal() {
		return nil
	}
	if !m.registry.MarkCanceledByOCO(sl.OrderID) {
		return nil // đã trigger/cancel bởi nhánh khác — không có việc phải hủy
	}
	if err := sl.Cancel(); err != nil {
		return err
	}
	if err := m.orderRepo.Save(ctx, sl); err != nil {
		return err
	}
	if m.eventPublisher != nil {
		_ = m.eventPublisher.PublishOrderCanceled(ctx, sl)
	}
	return nil
}

// cancelSLCleanup hủy chân SL in-memory khi cặp lỗi tại thời điểm đặt (rollback TP gửi thất bại) —
// registry CANCELED (không mang ngữ nghĩa OCO consume), persist CANCELED, kèm event hủy.
func (m *OcoManager) cancelSLCleanup(ctx context.Context, group *OcoGroup) {
	if group == nil || group.StopLoss == nil || group.StopLoss.IsFinal() {
		return
	}
	if !m.registry.MarkCanceled(group.StopLoss.OrderID) {
		return
	}
	_ = group.StopLoss.Cancel()
	_ = m.orderRepo.Save(ctx, group.StopLoss)
	if m.eventPublisher != nil {
		_ = m.eventPublisher.PublishOrderCanceled(ctx, group.StopLoss)
	}
}

// cancelSiblingOnExchange hủy chân TP đang nghỉ trên sàn qua FIX 35=F. Chỉ chân đã tới sàn
// (SENT/PARTIAL_FILLED) mới cần hủy trên sàn; status CANCELED do ack 35=8 cập nhật sau.
func (m *OcoManager) cancelSiblingOnExchange(ctx context.Context, tp *entity.Order) error {
	if tp == nil || tp.IsFinal() {
		return nil
	}
	if tp.Status != entity.OrderStatusSent && tp.Status != entity.OrderStatusPartialFilled {
		return nil
	}
	if m.fixGateway == nil {
		return nil
	}
	return m.fixGateway.SendOrderCancelRequest(ctx, tp)
}

// register đăng ký cặp vào bảng theo dõi (groupID + 2 orderID chân).
func (m *OcoManager) register(g *OcoGroup) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.groups[g.GroupID] = g
	m.legOrders[g.TakeProfit.OrderID] = g.GroupID
	m.legOrders[g.StopLoss.OrderID] = g.GroupID
}

// unregister gỡ cặp khỏi bảng theo dõi (chỉ dùng khi cặp thất bại tại thời điểm đặt).
func (m *OcoManager) unregister(groupID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if g, ok := m.groups[groupID]; ok {
		delete(m.groups, groupID)
		delete(m.legOrders, g.TakeProfit.OrderID)
		delete(m.legOrders, g.StopLoss.OrderID)
	}
}

// lookup xác định cặp OCO + chân tương ứng với orderID (RLock ngắn, trả về con trỏ group ổn định).
func (m *OcoManager) lookup(orderID int64) (*OcoGroup, entity.OrderOcoLeg, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	groupID, ok := m.legOrders[orderID]
	if !ok {
		return nil, "", false
	}
	g, ok := m.groups[groupID]
	if !ok {
		return nil, "", false
	}
	switch {
	case g.TakeProfit != nil && g.TakeProfit.OrderID == orderID:
		return g, entity.OcoLegTakeProfit, true
	case g.StopLoss != nil && g.StopLoss.OrderID == orderID:
		return g, entity.OcoLegStopLoss, true
	}
	return nil, "", false
}
