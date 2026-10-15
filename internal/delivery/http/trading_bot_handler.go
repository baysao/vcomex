package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/security"
	"fcom-trading-platform/internal/usecase/bot"
)

// TradingBotHandler phục vụ trading-bots paper (16-21): CRUD + start/pause/resume/stop
// + fills. Mọi route qua authorizeInvestor; sai chủ ⇒ 403 (gộp enumeration).
// Paper-only: service đi OMS Paper=true, không cờ live nào ở đây.
type TradingBotHandler struct {
	svc       *bot.TradingBotService
	ownership port.InvestorOwnershipPort
	issuer    *security.TokenIssuer
}

// NewTradingBotHandler khởi tạo handler với deps đã dựng sẵn (main wire sau).
func NewTradingBotHandler(svc *bot.TradingBotService, ownership port.InvestorOwnershipPort, issuer *security.TokenIssuer) *TradingBotHandler {
	return &TradingBotHandler{svc: svc, ownership: ownership, issuer: issuer}
}

// Register gắn routes trading-bots. Prefix riêng /trading/trading-bots để không
// đụng pattern grid cũ (/trading/bots/grid/{id} vs /bots/{id}/fills panic lúc
// đăng ký — bẫy literal-vs-wildcard cùng vị trí segment, xem 09-25).
func (h *TradingBotHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/trading/trading-bots", h.Create)
	mux.HandleFunc("GET /api/v1/trading/trading-bots", h.List)
	mux.HandleFunc("GET /api/v1/trading/trading-bots/{id}", h.Get)
	mux.HandleFunc("POST /api/v1/trading/trading-bots/{id}/start", h.Start)
	mux.HandleFunc("POST /api/v1/trading/trading-bots/{id}/pause", h.Pause)
	mux.HandleFunc("POST /api/v1/trading/trading-bots/{id}/resume", h.Resume)
	mux.HandleFunc("POST /api/v1/trading/trading-bots/{id}/stop", h.Stop)
	mux.HandleFunc("GET /api/v1/trading/trading-bots/{id}/fills", h.ListFills)
	mux.HandleFunc("POST /api/v1/trading/trading-bots/{id}/fills", h.RecordFill)
}

func botJSON(b *entity.TradingBot) map[string]any {
	return map[string]any{
		"id": b.ID, "owner_sub_no": b.OwnerSubNo, "type": string(b.Type),
		"symbol": b.Symbol, "direction": b.Direction, "leverage_x": b.LeverageX,
		"params": json.RawMessage(b.ParamsJSON), "capital": b.Capital.StringFixed(4),
		"status": string(b.Status), "paper": b.Paper, "version": b.Version,
	}
}

func botFillJSON(f *port.TradingBotFill) map[string]any {
	return map[string]any{
		"id": f.ID, "instance_id": f.InstanceID, "code": f.Code, "side": f.Side,
		"price": f.Price.StringFixed(4), "qty": f.Qty.StringFixed(4),
		"fee": f.Fee.StringFixed(4), "simulated": f.Simulated,
	}
}

// mapBotErr đổi lỗi service sang mã HTTP (sai thứ tự ⇒ 409, sai chủ ⇒ 403,
// không có ⇒ 404, còn lại 400/422).
func mapBotErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, bot.ErrTradingBotForbidden):
		WriteError(w, http.StatusForbidden, ErrCodeTradeForbidden, "không có quyền trên bot này")
	case errors.Is(err, port.ErrTradingBotNotFound):
		WriteError(w, http.StatusNotFound, ErrCodeTradeValidation, "bot không tồn tại")
	case errors.Is(err, bot.ErrTradingBotWrongStatus):
		WriteError(w, http.StatusConflict, ErrCodeTradeValidation, err.Error())
	case errors.Is(err, port.ErrTradingBotFillExists):
		WriteError(w, http.StatusConflict, ErrCodeTradeValidation, "fill code đã tồn tại")
	case errors.Is(err, entity.ErrTradingBotInvalid):
		WriteError(w, http.StatusUnprocessableEntity, ErrCodeTradeValidation, err.Error())
	default:
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, err.Error())
	}
}

type createBotRequest struct {
	SubAccountNo string          `json:"sub_account_no"`
	Type         string          `json:"type"`
	Symbol       string          `json:"symbol"`
	Direction    string          `json:"direction"`
	LeverageX    int             `json:"leverage_x"`
	Params       json.RawMessage `json:"params"`
	Capital      string          `json:"capital"`
	CallPIN      string          `json:"call_pin"`
}

// Create tạo instance DRAFT (201).
func (h *TradingBotHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createBotRequest
	if err := decodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "body không hợp lệ: "+err.Error())
		return
	}
	ictx, ok := authorizeInvestor(w, r, h.ownership, h.issuer, subAccountNo{SubAccountNo: req.SubAccountNo, CallPIN: req.CallPIN})
	if !ok {
		return
	}
	capital, msg := decField(req.Capital, "capital")
	if msg != "" {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, msg)
		return
	}
	b, err := h.svc.Create(r.Context(), ictx.SubNo, entity.BotType(strings.TrimSpace(req.Type)),
		strings.TrimSpace(req.Symbol), strings.TrimSpace(req.Direction), req.LeverageX, req.Params, capital)
	if err != nil {
		mapBotErr(w, err)
		return
	}
	w.Header().Set("Location", "/api/v1/trading/trading-bots/"+b.ID)
	WriteCreated(w, botJSON(b))
}

// List trả instances của chủ (sub qua query).
func (h *TradingBotHandler) List(w http.ResponseWriter, r *http.Request) {
	ictx, ok := authorizeInvestor(w, r, h.ownership, h.issuer, subAccountNo{SubAccountNo: r.URL.Query().Get("sub_account_no")})
	if !ok {
		return
	}
	list, err := h.svc.List(r.Context(), ictx.SubNo)
	if err != nil {
		mapBotErr(w, err)
		return
	}
	out := make([]map[string]any, 0, len(list))
	for _, b := range list {
		out = append(out, botJSON(b))
	}
	WriteSuccess(w, out)
}

func (h *TradingBotHandler) owned(w http.ResponseWriter, r *http.Request) (investorCtx, string, bool) {
	id := r.PathValue("id")
	if strings.TrimSpace(id) == "" {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "thiếu id")
		return investorCtx{}, "", false
	}
	ictx, ok := authorizeInvestor(w, r, h.ownership, h.issuer, subAccountNo{SubAccountNo: r.URL.Query().Get("sub_account_no")})
	if !ok {
		return investorCtx{}, "", false
	}
	return ictx, id, true
}

// Get trả 1 instance.
func (h *TradingBotHandler) Get(w http.ResponseWriter, r *http.Request) {
	ictx, id, ok := h.owned(w, r)
	if !ok {
		return
	}
	b, err := h.svc.Get(r.Context(), ictx.SubNo, id)
	if err != nil {
		mapBotErr(w, err)
		return
	}
	WriteSuccess(w, botJSON(b))
}

type actionRequest struct {
	SubAccountNo string `json:"sub_account_no"`
	CallPIN      string `json:"call_pin"`
	EntryPrice   string `json:"entry_price"`
}

func (h *TradingBotHandler) actionAuth(w http.ResponseWriter, r *http.Request) (investorCtx, string, decimal.Decimal, bool) {
	var req actionRequest
	if err := decodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "body không hợp lệ: "+err.Error())
		return investorCtx{}, "", decimal.Zero, false
	}
	id := r.PathValue("id")
	ictx, ok := authorizeInvestor(w, r, h.ownership, h.issuer, subAccountNo{SubAccountNo: req.SubAccountNo, CallPIN: req.CallPIN})
	if !ok {
		return investorCtx{}, "", decimal.Zero, false
	}
	var entry decimal.Decimal
	if strings.TrimSpace(req.EntryPrice) != "" {
		v, msg := decField(req.EntryPrice, "entry_price")
		if msg != "" {
			WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, msg)
			return investorCtx{}, "", decimal.Zero, false
		}
		entry = v
	}
	return ictx, id, entry, true
}

// Start chuyển DRAFT→RUNNING (entry_price bắt buộc cho grid).
func (h *TradingBotHandler) Start(w http.ResponseWriter, r *http.Request) {
	ictx, id, entry, ok := h.actionAuth(w, r)
	if !ok {
		return
	}
	b, err := h.svc.Start(r.Context(), ictx.SubNo, id, entry)
	if err != nil {
		mapBotErr(w, err)
		return
	}
	WriteSuccess(w, botJSON(b))
}

// Pause chuyển RUNNING→PAUSED.
func (h *TradingBotHandler) Pause(w http.ResponseWriter, r *http.Request) {
	ictx, id, _, ok := h.actionAuth(w, r)
	if !ok {
		return
	}
	b, err := h.svc.Pause(r.Context(), ictx.SubNo, id)
	if err != nil {
		mapBotErr(w, err)
		return
	}
	WriteSuccess(w, botJSON(b))
}

// Resume chuyển PAUSED→RUNNING.
func (h *TradingBotHandler) Resume(w http.ResponseWriter, r *http.Request) {
	ictx, id, _, ok := h.actionAuth(w, r)
	if !ok {
		return
	}
	b, err := h.svc.Resume(r.Context(), ictx.SubNo, id)
	if err != nil {
		mapBotErr(w, err)
		return
	}
	WriteSuccess(w, botJSON(b))
}

// Stop chuyển RUNNING/PAUSED→STOPPED.
func (h *TradingBotHandler) Stop(w http.ResponseWriter, r *http.Request) {
	ictx, id, _, ok := h.actionAuth(w, r)
	if !ok {
		return
	}
	b, err := h.svc.Stop(r.Context(), ictx.SubNo, id)
	if err != nil {
		mapBotErr(w, err)
		return
	}
	WriteSuccess(w, botJSON(b))
}

// ListFills trả fills của instance.
func (h *TradingBotHandler) ListFills(w http.ResponseWriter, r *http.Request) {
	ictx, id, ok := h.owned(w, r)
	if !ok {
		return
	}
	fills, err := h.svc.Fills(r.Context(), ictx.SubNo, id)
	if err != nil {
		mapBotErr(w, err)
		return
	}
	out := make([]map[string]any, 0, len(fills))
	for _, f := range fills {
		out = append(out, botFillJSON(f))
	}
	WriteSuccess(w, out)
}

type recordFillRequest struct {
	SubAccountNo string `json:"sub_account_no"`
	CallPIN      string `json:"call_pin"`
	Side         string `json:"side"`
	Code         string `json:"code"`
	Price        string `json:"price"`
	Qty          string `json:"qty"`
}

// RecordFill ghi fill thủ công (loại không-engine).
func (h *TradingBotHandler) RecordFill(w http.ResponseWriter, r *http.Request) {
	var req recordFillRequest
	if err := decodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "body không hợp lệ: "+err.Error())
		return
	}
	ictx, ok := authorizeInvestor(w, r, h.ownership, h.issuer, subAccountNo{SubAccountNo: req.SubAccountNo, CallPIN: req.CallPIN})
	if !ok {
		return
	}
	price, msg := decField(req.Price, "price")
	qty, msg2 := decField(req.Qty, "qty")
	if msg != "" {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, msg)
		return
	}
	if msg2 != "" {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, msg2)
		return
	}
	if err := h.svc.RecordFill(r.Context(), ictx.SubNo, r.PathValue("id"),
		strings.TrimSpace(req.Side), strings.TrimSpace(req.Code), price, qty); err != nil {
		mapBotErr(w, err)
		return
	}
	WriteSuccess(w, map[string]any{"recorded": true})
}
