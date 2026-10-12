package bot

import (
	"context"
	"fmt"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/usecase/order"
)

// GridLevel là một mức grid: giá + phía + qty + idempotency key.
type GridLevel struct {
	Idx           int
	Price         decimal.Decimal
	Side          GridSide
	Qty           int64
	ClientOrderID string
	Filled        bool
}

// levelPrice trả giá level i (0..N): lower + i·step.
func levelPrice(lower, upper decimal.Decimal, n, i int) decimal.Decimal {
	step := upper.Sub(lower).Div(decimal.NewFromInt(int64(n)))
	return lower.Add(step.Mul(decimal.NewFromInt(int64(i))))
}

// BuildLevels dựng full ladder N+1 levels tại entryPrice: dưới ⇒ BUY, trên ⇒
// SELL, ngang giá ⇒ bỏ qua. Qty = floor(quotePerLevel/price) (venue chỉ nhận
// nguyên; <1 ⇒ level bỏ qua kèm lý do — không đặt lệnh rác).
func BuildLevels(gridID string, cfg GridConfig, entryPrice decimal.Decimal) ([]GridLevel, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	quote := cfg.QuotePerLevel()
	var out []GridLevel
	for i := 0; i <= cfg.N; i++ {
		price := levelPrice(cfg.Lower, cfg.Upper, cfg.N, i)
		cmp := price.Cmp(entryPrice)
		if cmp == 0 {
			continue
		}
		side := GridSideSell
		if cmp < 0 {
			side = GridSideBuy
		}
		qty := quote.Div(price).Truncate(0).IntPart()
		if qty < 1 {
			continue
		}
		out = append(out, GridLevel{
			Idx:           i,
			Price:         price,
			Side:          side,
			Qty:           qty,
			ClientOrderID: fmt.Sprintf("%s-L%02d", gridID, i),
		})
	}
	return out, nil
}

// GridEngine chạy vòng lặp grid: rải ladder → fill chân nào sinh chân đối ứng.
// Pure điều phối qua PlaceOrderUseCase (idempotent + paper flag của 16-01);
// không gọi venue trực tiếp, không giữ tiền.
type GridEngine struct {
	gridID string
	cfg    GridConfig
	sub    string
	levels []GridLevel
	place  *order.PlaceOrderUseCase
	paper  bool
	kill   *KillSwitch
	// Out-band tracking (16-02 Task 3): đếm close ngoài band liên tiếp.
	outCount int
	paused   bool
	alerter  HaltAlerter
	// 16-03: caps + daily guard (optional — nil ⇒ bỏ qua, test cấu phần).
	risk  *BotRiskLimits
	daily *DailyLossGuard
}

// SetRisk gắn caps + daily guard (gọi trước PlaceLadder để có hiệu lực).
func (e *GridEngine) SetRisk(risk *BotRiskLimits, daily *DailyLossGuard) {
	e.risk = risk
	e.daily = daily
}

// NewGridEngine khởi tạo engine (validate config trước, fail-closed).
func NewGridEngine(gridID string, cfg GridConfig, sub string, placeUC *order.PlaceOrderUseCase, paper bool, kill *KillSwitch) (*GridEngine, error) {
	if gridID == "" || sub == "" || placeUC == nil {
		return nil, fmt.Errorf("%w: thiếu gridID/sub/placeUC", ErrGridConfigInvalid)
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &GridEngine{gridID: gridID, cfg: cfg, sub: sub, place: placeUC, paper: paper, kill: kill}, nil
}

// SetAlerter gắn kênh alert cho pause out-of-band (optional, nil ⇒ im lặng).
func (e *GridEngine) SetAlerter(a HaltAlerter) {
	e.alerter = a
}

// MaxOutClosesOrDefault trả ngưỡng dừng (config <=0 ⇒ 3).
func (e *GridEngine) MaxOutClosesOrDefault() int {
	if e.cfg.MaxOutCloses <= 0 {
		return 3
	}
	return e.cfg.MaxOutCloses
}

// IsPaused cho biết engine đã dừng entry (out-of-band đủ ngưỡng hoặc tay).
func (e *GridEngine) IsPaused() bool {
	return e.paused
}

// OutCount trả số close ngoài band liên tiếp hiện tại.
func (e *GridEngine) OutCount() int {
	return e.outCount
}

// RecordClose ghi nhận 1 close: trong band ⇒ reset đếm; ngoài band ⇒ đếm và
// pause khi đủ ngưỡng (dừng entry, giữ legs, bắn alert 1 lần lúc chuyển).
func (e *GridEngine) RecordClose(ctx context.Context, price decimal.Decimal) {
	if price.GreaterThanOrEqual(e.cfg.Lower) && price.LessThanOrEqual(e.cfg.Upper) {
		e.outCount = 0
		return
	}
	e.outCount++
	if !e.paused && e.outCount >= e.MaxOutClosesOrDefault() {
		e.paused = true
		if e.alerter != nil {
			_ = e.alerter.SendHaltAlert(ctx, e.sub,
				fmt.Sprintf("out-of-band %d closes liên tiếp (band %s–%s)", e.outCount, e.cfg.Lower, e.cfg.Upper), 0)
		}
	}
}

// Pause dừng entry tay (giữ legs). Resume mở lại và reset đếm out-band.
func (e *GridEngine) Pause() {
	e.paused = true
}

// Resume mở entry lại sau pause tay hoặc out-of-band (người quyết — log ở caller).
func (e *GridEngine) Resume() {
	e.paused = false
	e.outCount = 0
}

// checkEntryAllowed gộp kill-switch + pause + caps + daily (16-03): entry mới
// phải qua mọi cửa. Notional tính bảo thủ = capital (single-symbol; portfolio
// nhiều symbol thuộc 16-05).
func (e *GridEngine) checkEntryAllowed() error {
	if err := e.kill.CheckAllowed(); err != nil {
		return err
	}
	if e.paused {
		return fmt.Errorf("grid %s paused (out-of-band hoặc tay)", e.gridID)
	}
	if e.daily != nil && e.daily.IsHalted() {
		return errDailyHalted
	}
	if e.risk != nil {
		open := len(e.levels)
		if err := e.risk.CheckIntent(e.cfg.Capital, e.cfg.Capital, open); err != nil {
			return err
		}
	}
	return nil
}

// Levels trả về ladder hiện tại (copy).
func (e *GridEngine) Levels() []GridLevel {
	out := make([]GridLevel, len(e.levels))
	copy(out, e.levels)
	return out
}

// GridSnapshot là ảnh trạng thái cho status endpoint (16-02 AC-4 stimuli,
// endpoint đầy đủ thuộc 16-03).
type GridSnapshot struct {
	GridID   string
	SubNo    string
	Symbol   string
	Paused   bool
	OutCount int
	Levels   int
	Filled   int
	Paper    bool
}

// Snapshot chụp trạng thái hiện tại (copy, không giữ lock gọi lâu).
func (e *GridEngine) Snapshot() GridSnapshot {
	filled := 0
	for _, lv := range e.levels {
		if lv.Filled {
			filled++
		}
	}
	return GridSnapshot{
		GridID: e.gridID, SubNo: e.sub, Symbol: e.cfg.Symbol, Paused: e.paused,
		OutCount: e.outCount, Levels: len(e.levels), Filled: filled, Paper: e.paper,
	}
}

// PlaceLadder rải toàn bộ ladder tại entryPrice qua OMS (mỗi level 1 intent
// idempotent). Halt/pause ⇒ từ chối trước khi gửi bất kỳ lệnh nào.
func (e *GridEngine) PlaceLadder(ctx context.Context, entryPrice decimal.Decimal) error {
	if err := e.checkEntryAllowed(); err != nil {
		return err
	}
	levels, err := BuildLevels(e.gridID, e.cfg, entryPrice)
	if err != nil {
		return err
	}
	// OrderID: UnixNano + offset theo level — UnixNano đơn lẻ có thể trùng khi
	// rải loop nhanh trên Windows (độ phân giải timer thô); cộng offset bảo đảm
	// duy nhất trong 1 ladder (caller production truyền ID thật thì không đụng).
	baseID := time.Now().UnixNano()
	for li, lv := range levels {
		ordType := entity.OrderTypeLO
		side := entity.SideBuy
		if lv.Side == GridSideSell {
			side = entity.SideSell
		}
		if _, err := e.place.Execute(ctx, order.PlaceOrderInput{
			OrderID:       baseID + int64(li),
			ClientOrderID: lv.ClientOrderID,
			SubAccountNo:  e.sub,
			ContractCode:  e.cfg.Symbol,
			Side:          side,
			OrderType:     ordType,
			Price:         lv.Price,
			Quantity:      lv.Qty,
			Paper:         e.paper,
		}); err != nil {
			return fmt.Errorf("place level %d: %w", lv.Idx, err)
		}
	}
	e.levels = levels
	return nil
}

// OnFill xử lý 1 fill ở level có clientOrderID: đánh dấu + đặt chân đối ứng
// (BUY i ⇒ SELL i+1, SELL i ⇒ BUY i−1) với qty từ filled THỰC (không intended).
// Hết biên (i+1 > N hoặc i−1 < 0) ⇒ không đặt gì (ra band xử lý ở Task 3).
func (e *GridEngine) OnFill(ctx context.Context, clientOrderID string, filledQty int64) error {
	if err := e.checkEntryAllowed(); err != nil {
		return err
	}
	at := -1
	for i, lv := range e.levels {
		if lv.ClientOrderID == clientOrderID {
			at = i
			break
		}
	}
	if at < 0 {
		return fmt.Errorf("%w: level lạ %q", ErrGridConfigInvalid, clientOrderID)
	}
	if filledQty < 1 {
		return fmt.Errorf("%w: filledQty phải > 0", ErrGridConfigInvalid)
	}
	e.levels[at].Filled = true
	return e.placeOpposite(ctx, e.levels[at], filledQty)
}

// placeOpposite đặt chân đối ứng kề level đã fill.
func (e *GridEngine) placeOpposite(ctx context.Context, lv GridLevel, filledQty int64) error {
	var oppIdx int
	var oppSide entity.OrderSide
	if lv.Side == GridSideBuy {
		oppIdx = lv.Idx + 1
		oppSide = entity.SideSell
	} else {
		oppIdx = lv.Idx - 1
		oppSide = entity.SideBuy
	}
	if oppIdx < 0 || oppIdx > e.cfg.N {
		return nil // hết biên band — Task 3 quyết policy
	}
	price := levelPrice(e.cfg.Lower, e.cfg.Upper, e.cfg.N, oppIdx)
	_, err := e.place.Execute(ctx, order.PlaceOrderInput{
		ClientOrderID: fmt.Sprintf("%s-L%02d-R", e.gridID, oppIdx),
		SubAccountNo:  e.sub,
		ContractCode:  e.cfg.Symbol,
		Side:          oppSide,
		OrderType:     entity.OrderTypeLO,
		Price:         price,
		Quantity:      filledQty,
		Paper:         e.paper,
	})
	if err != nil {
		return fmt.Errorf("place opposite L%d: %w", oppIdx, err)
	}
	return nil
}
