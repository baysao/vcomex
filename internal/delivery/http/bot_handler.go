package http

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/security"
	"fcom-trading-platform/internal/usecase/bot"
	"fcom-trading-platform/internal/usecase/order"
)

// BotHandler phục vụ grid paper (16-02 AC-3/AC-4 stimuli, 16-03 AC-4):
// tạo/dừng/xem/giám sát bot. Mọi route qua authorizeInvestor.
// Engine paper-only ở tầng này: handler luôn dựng engine với paper=true —
// live là việc của plan sau, không có cờ nào mở ở đây.
type BotHandler struct {
	mu          sync.RWMutex
	engines     map[string]*bot.GridEngine
	supervisors map[string]*bot.Supervisor
	placeUC     *order.PlaceOrderUseCase
	orderRepo   port.OrderRepository
	kill        *bot.KillSwitch
	ownership   port.InvestorOwnershipPort
	issuer      *security.TokenIssuer
}

// NewBotHandler khởi tạo handler với deps đã dựng sẵn (main wire sau).
func NewBotHandler(placeUC *order.PlaceOrderUseCase, orderRepo port.OrderRepository, kill *bot.KillSwitch, ownership port.InvestorOwnershipPort, issuer *security.TokenIssuer) *BotHandler {
	return &BotHandler{
		engines:     make(map[string]*bot.GridEngine),
		supervisors: make(map[string]*bot.Supervisor),
		placeUC:     placeUC,
		orderRepo:   orderRepo,
		kill:        kill,
		ownership:   ownership,
		issuer:      issuer,
	}
}

// Register gắn routes grid paper.
func (h *BotHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/trading/bots/grid", h.CreateGrid)
	mux.HandleFunc("POST /api/v1/trading/bots/grid/{id}/stop", h.StopGrid)
	mux.HandleFunc("POST /api/v1/trading/bots/grid/{id}/resume", h.ResumeGrid)
	mux.HandleFunc("GET /api/v1/trading/bots/grid/{id}", h.GetGrid)
	mux.HandleFunc("GET /api/v1/trading/bots/grid/{id}/supervision", h.GetSupervision)
}

type createGridRequest struct {
	GridID       string `json:"grid_id"`
	SubAccountNo string `json:"sub_account_no"`
	Symbol       string `json:"symbol"`
	Lower        string `json:"lower"`
	Upper        string `json:"upper"`
	N            int    `json:"n"`
	Capital      string `json:"capital"`
	FeeBps       string `json:"fee_bps"`
	TargetBps    string `json:"target_bps"`
	MinNotional  string `json:"min_notional"`
	EntryPrice   string `json:"entry_price"`
	// Caps tùy chọn (16-03 AC-1): chuỗi rỗng ⇒ không giới hạn tầng đó.
	// DailyLossPct rỗng ⇒ 5%.
	MaxBotNotional    string `json:"max_bot_notional"`
	MaxSymbolNotional string `json:"max_symbol_notional"`
	MaxOpenOrders     int    `json:"max_open_orders"`
	DailyLossPct      string `json:"daily_loss_pct"`
	CallPIN           string `json:"call_pin"`
}

func decField(s, name string) (decimal.Decimal, string) {
	if strings.TrimSpace(s) == "" {
		return decimal.Zero, "thiếu " + name + " (decimal string)"
	}
	v, err := decimal.NewFromString(strings.TrimSpace(s))
	if err != nil {
		return decimal.Zero, name + " không phải decimal string"
	}
	return v, ""
}

// CreateGrid tạo bot grid paper và rải ladder ngay tại entry price.
func (h *BotHandler) CreateGrid(w http.ResponseWriter, r *http.Request) {
	var req createGridRequest
	if err := decodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "body không hợp lệ: "+err.Error())
		return
	}
	if _, ok := authorizeInvestor(w, r, h.ownership, h.issuer, subAccountNo{SubAccountNo: req.SubAccountNo, CallPIN: req.CallPIN}); !ok {
		return
	}
	lower, msg := decField(req.Lower, "lower")
	upper, msg2 := decField(req.Upper, "upper")
	capital, msg3 := decField(req.Capital, "capital")
	feeBps, msg4 := decField(req.FeeBps, "fee_bps")
	targetBps, msg5 := decField(req.TargetBps, "target_bps")
	minNotional, msg6 := decField(req.MinNotional, "min_notional")
	entry, msg7 := decField(req.EntryPrice, "entry_price")
	for _, m := range []string{msg, msg2, msg3, msg4, msg5, msg6, msg7} {
		if m != "" {
			WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, m)
			return
		}
	}
	if strings.TrimSpace(req.GridID) == "" || strings.TrimSpace(req.Symbol) == "" {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "thiếu grid_id hoặc symbol")
		return
	}
	cfg := bot.GridConfig{
		Symbol: strings.TrimSpace(req.Symbol), Lower: lower, Upper: upper, N: req.N,
		Capital: capital, FeeBps: feeBps, SlippageBps: decimal.Zero,
		TargetBps: targetBps, MinNotional: minNotional,
	}
	eng, err := bot.NewGridEngine(strings.TrimSpace(req.GridID), cfg, strings.TrimSpace(req.SubAccountNo), h.placeUC, true, h.kill)
	if err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "config không đạt: "+err.Error())
		return
	}
	// Caps + daily guard tùy chọn (16-03 AC-1/AC-2; rỗng ⇒ không giới hạn/5%).
	limits := bot.BotRiskLimits{}
	if strings.TrimSpace(req.MaxBotNotional) != "" {
		v, err := decimal.NewFromString(strings.TrimSpace(req.MaxBotNotional))
		if err != nil {
			WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "max_bot_notional không phải decimal string")
			return
		}
		limits.MaxBotNotional = v
	}
	if strings.TrimSpace(req.MaxSymbolNotional) != "" {
		v, err := decimal.NewFromString(strings.TrimSpace(req.MaxSymbolNotional))
		if err != nil {
			WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "max_symbol_notional không phải decimal string")
			return
		}
		limits.MaxSymbolNotional = v
	}
	limits.MaxOpenOrders = req.MaxOpenOrders
	dailyPct := decimal.NewFromInt(5)
	if strings.TrimSpace(req.DailyLossPct) != "" {
		v, err := decimal.NewFromString(strings.TrimSpace(req.DailyLossPct))
		if err != nil {
			WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "daily_loss_pct không phải decimal string")
			return
		}
		dailyPct = v
	}
	guard := bot.NewDailyLossGuard(dailyPct)
	eng.SetRisk(&limits, guard)
	if err := eng.PlaceLadder(r.Context(), entry); err != nil {
		WriteError(w, http.StatusUnprocessableEntity, ErrCodeTradeValidation, "rải ladder thất bại: "+err.Error())
		return
	}
	h.mu.Lock()
	h.engines[eng.Snapshot().GridID] = eng
	h.supervisors[eng.Snapshot().GridID] = bot.NewSupervisor(h.orderRepo, h.kill, guard)
	h.mu.Unlock()
	WriteSuccess(w, map[string]any{"grid_id": eng.Snapshot().GridID, "levels": eng.Snapshot().Levels})
}

// gridOf lấy engine theo path id (404 khi chưa từng tạo — id ngẫu nhiên nên
// 404 không lộ gì thêm ngoài "chưa có").
func (h *BotHandler) gridOf(w http.ResponseWriter, r *http.Request) (*bot.GridEngine, bool) {
	id := r.PathValue("id")
	h.mu.RLock()
	eng, ok := h.engines[id]
	h.mu.RUnlock()
	if !ok {
		WriteError(w, http.StatusNotFound, ErrCodeTradeValidation, "grid không tồn tại")
		return nil, false
	}
	return eng, true
}

// StopGrid pause entry (giữ legs) — cần quyền trên sub của chính grid đó.
func (h *BotHandler) StopGrid(w http.ResponseWriter, r *http.Request) {
	eng, ok := h.gridOf(w, r)
	if !ok {
		return
	}
	if _, ok := authorizeInvestor(w, r, h.ownership, h.issuer, subAccountNo{SubAccountNo: eng.Snapshot().SubNo}); !ok {
		return
	}
	eng.Pause()
	WriteSuccess(w, map[string]any{"grid_id": eng.Snapshot().GridID, "paused": true})
}

// ResumeGrid mở entry lại (người quyết, log ở engine caller sau này).
func (h *BotHandler) ResumeGrid(w http.ResponseWriter, r *http.Request) {
	eng, ok := h.gridOf(w, r)
	if !ok {
		return
	}
	if _, ok := authorizeInvestor(w, r, h.ownership, h.issuer, subAccountNo{SubAccountNo: eng.Snapshot().SubNo}); !ok {
		return
	}
	eng.Resume()
	WriteSuccess(w, map[string]any{"grid_id": eng.Snapshot().GridID, "paused": false})
}

// GetGrid trả snapshot trạng thái engine.
func (h *BotHandler) GetGrid(w http.ResponseWriter, r *http.Request) {
	eng, ok := h.gridOf(w, r)
	if !ok {
		return
	}
	if _, ok := authorizeInvestor(w, r, h.ownership, h.issuer, subAccountNo{SubAccountNo: eng.Snapshot().SubNo}); !ok {
		return
	}
	snap := eng.Snapshot()
	WriteSuccess(w, map[string]any{
		"grid_id": snap.GridID, "symbol": snap.Symbol, "paused": snap.Paused,
		"out_count": snap.OutCount, "levels": snap.Levels, "filled": snap.Filled,
		"paper": snap.Paper,
	})
}

// GetSupervision trả ảnh giám sát đầy đủ (16-03 AC-4): engine + halt/daily +
// fills hôm nay + PnL cash-flow paper + reconcile cuối. PnL là cash-flow
// (ΣSELL − ΣBUY − fees), KHÔNG phải realized — ghi rõ trong key để khỏi hiểu lầm.
func (h *BotHandler) GetSupervision(w http.ResponseWriter, r *http.Request) {
	eng, ok := h.gridOf(w, r)
	if !ok {
		return
	}
	snap := eng.Snapshot()
	if _, ok := authorizeInvestor(w, r, h.ownership, h.issuer, subAccountNo{SubAccountNo: snap.SubNo}); !ok {
		return
	}
	h.mu.RLock()
	sup, ok := h.supervisors[snap.GridID]
	h.mu.RUnlock()
	if !ok {
		WriteError(w, http.StatusNotFound, ErrCodeTradeValidation, "supervisor không tồn tại")
		return
	}
	supSnap := sup.Snapshot()

	matches, err := h.orderRepo.ListMatches(r.Context(), snap.SubNo, 500)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, ErrCodeTradeValidation, "không đọc được fills")
		return
	}
	today := time.Now().UTC().Format("2006-01-02")
	var buys, sells []bot.MatchLeg
	fees := decimal.Zero
	fillsToday := 0
	for _, m := range matches {
		if m.MatchedAt.UTC().Format("2006-01-02") != today {
			continue
		}
		fillsToday++
		fees = fees.Add(m.Fee)
		leg := bot.MatchLeg{Qty: decimal.NewFromInt(int64(m.Quantity)), Price: m.Price}
		if m.Side == entity.SideSell {
			sells = append(sells, leg)
		} else if m.Side == entity.SideBuy {
			buys = append(buys, leg)
		}
	}
	cf := bot.SummarizeFillsToday(buys, sells, fees)

	WriteSuccess(w, map[string]any{
		"grid_id": snap.GridID, "symbol": snap.Symbol, "paused": snap.Paused,
		"paper":  snap.Paper,
		"halted": supSnap.Halted, "halt_reason": supSnap.HaltReason,
		"daily_halted": supSnap.DailyHalted, "daily_halt_day": supSnap.DailyHaltDay,
		"fills_today": fillsToday, "fees_today": fees.StringFixed(4),
		"paper_pnl_cashflow": cf.Net.StringFixed(4),
		"last_reconcile": map[string]any{
			"has": supSnap.HasReport, "checked": supSnap.Checked,
			"orphans": supSnap.Orphans, "ghosts": supSnap.Ghosts,
			"at": supSnap.LastRunUTC.Format(time.RFC3339),
		},
	})
}
