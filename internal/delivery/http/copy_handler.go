package http

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/security"
	"fcom-trading-platform/internal/usecase/copy"
)

// CopyHandler phục vụ copy-trade paper (16-05): đăng ký/duyệt master,
// bám, publish fill, settle. Mọi lệnh qua OMS với Paper=true (service giữ).
// Publish gọi FanOut đồng bộ trên cùng code path; worker async phục vụ
// fill từ stream (đã chứng minh bằng chaos test) — HTTP demo không cần hàng đợi.
type CopyHandler struct {
	svc       *copy.CopyService
	ownership port.InvestorOwnershipPort
	issuer    *security.TokenIssuer
}

func NewCopyHandler(svc *copy.CopyService, ownership port.InvestorOwnershipPort, issuer *security.TokenIssuer) *CopyHandler {
	return &CopyHandler{svc: svc, ownership: ownership, issuer: issuer}
}

// Register gắn routes copy (literal trước wildcard `{id}`).
func (h *CopyHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/trading/copy/masters", h.SubmitMaster)
	mux.HandleFunc("GET /api/v1/trading/copy/masters", h.ListMasters)
	mux.HandleFunc("GET /api/v1/trading/copy/leaderboard", h.Leaderboard)
	mux.HandleFunc("POST /api/v1/trading/copy/masters/{id}/approve", h.ApproveMaster)
	mux.HandleFunc("POST /api/v1/trading/copy/subscriptions", h.Subscribe)
	mux.HandleFunc("POST /api/v1/trading/copy/publish", h.Publish)
	mux.HandleFunc("POST /api/v1/trading/copy/settle", h.Settle)
}

type submitMasterRequest struct {
	MasterID   string `json:"master_id"`
	OwnerSubNo string `json:"owner_sub_no"`
	StrategyID string `json:"strategy_id"`
	Symbol     string `json:"symbol"`
	CallPIN    string `json:"call_pin"`
}

// SubmitMaster đăng ký master (maker = user trong token, phải chủ sub).
func (h *CopyHandler) SubmitMaster(w http.ResponseWriter, r *http.Request) {
	var req submitMasterRequest
	if err := decodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "body không hợp lệ: "+err.Error())
		return
	}
	ictx, ok := authorizeInvestor(w, r, h.ownership, h.issuer, subAccountNo{SubAccountNo: req.OwnerSubNo, CallPIN: req.CallPIN})
	if !ok {
		return
	}
	if strings.TrimSpace(req.MasterID) == "" || strings.TrimSpace(req.Symbol) == "" {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "thiếu master_id hoặc symbol")
		return
	}
	m, err := h.svc.SubmitMaster(r.Context(), strings.TrimSpace(req.MasterID),
		strings.TrimSpace(req.OwnerSubNo), strings.TrimSpace(req.StrategyID),
		strings.TrimSpace(req.Symbol), strconv.FormatInt(ictx.UserID, 10))
	if err != nil {
		WriteError(w, http.StatusConflict, ErrCodeTradeValidation, err.Error())
		return
	}
	WriteSuccess(w, map[string]any{"master_id": m.ID, "status": string(m.Status)})
}

// ListMasters trả master APPROVED = discoverable (PENDING giấu, chết vẫn hiện).
func (h *CopyHandler) ListMasters(w http.ResponseWriter, r *http.Request) {
	token, ok := BearerToken(r)
	if !ok {
		WriteError(w, http.StatusUnauthorized, ErrCodeTradeUnauthorized, "thiếu authorization header")
		return
	}
	if _, role, err := h.issuer.Verify(token); err != nil || role != InvestorRoleClaim {
		WriteError(w, http.StatusForbidden, ErrCodeTradeForbidden, "token không thuộc phía nhà đầu tư")
		return
	}
	masters, err := h.svc.ListDiscoverable(r.Context())
	if err != nil {
		WriteError(w, http.StatusInternalServerError, ErrCodeTradeValidation, "không đọc được masters")
		return
	}
	out := make([]map[string]any, 0, len(masters))
	for _, m := range masters {
		out = append(out, map[string]any{"master_id": m.ID, "symbol": m.Symbol,
			"strategy_id": m.StrategyID, "status": string(m.Status)})
	}
	WriteSuccess(w, map[string]any{"masters": out})
}

// ApproveMaster checker duyệt master. Không dùng authorizeInvestor vì checker
// không phải chủ sub — chỉ cần token investor hợp lệ, checker ≠ maker do
// EnforceSoD trong service chặn (tự duyệt ⇒ 403). Checker phải là backoffice
// role là nợ ghi trong SUMMARY (paper: mọi investor ≠ maker đều duyệt được).
func (h *CopyHandler) ApproveMaster(w http.ResponseWriter, r *http.Request) {
	token, ok := BearerToken(r)
	if !ok {
		WriteError(w, http.StatusUnauthorized, ErrCodeTradeUnauthorized, "thiếu authorization header")
		return
	}
	uid, role, err := h.issuer.Verify(token)
	if err != nil || role != InvestorRoleClaim {
		WriteError(w, http.StatusForbidden, ErrCodeTradeForbidden, "token không thuộc phía nhà đầu tư")
		return
	}
	m, err := h.svc.ApproveMaster(r.Context(), r.PathValue("id"), uid)
	if err != nil {
		WriteError(w, http.StatusForbidden, ErrCodeTradeForbidden, "duyệt thất bại: "+err.Error())
		return
	}
	WriteSuccess(w, map[string]any{"master_id": m.ID, "status": string(m.Status)})
}

type subscribeRequest struct {
	MasterID       string `json:"master_id"`
	FollowerSubNo  string `json:"follower_sub_no"`
	Mode           string `json:"mode"`
	Amount         string `json:"amount"`
	Equity         string `json:"equity"`
	MaxSlippageBps string `json:"max_slippage_bps"`
	CslPct         string `json:"csl_pct"`
	CallPIN        string `json:"call_pin"`
}

// Subscribe cho follower bám master (phải chủ sub follower).
func (h *CopyHandler) Subscribe(w http.ResponseWriter, r *http.Request) {
	var req subscribeRequest
	if err := decodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "body không hợp lệ: "+err.Error())
		return
	}
	if _, ok := authorizeInvestor(w, r, h.ownership, h.issuer, subAccountNo{SubAccountNo: req.FollowerSubNo, CallPIN: req.CallPIN}); !ok {
		return
	}
	mode := copy.SubMode(strings.TrimSpace(req.Mode))
	if mode != copy.SubModeRatio && mode != copy.SubModeFixed {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "mode phải RATIO hoặc FIXED")
		return
	}
	amount, msg := decField(req.Amount, "amount")
	if msg != "" {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, msg)
		return
	}
	sub := &copy.CopySubscription{
		ID:       "CS-" + strings.TrimSpace(req.MasterID) + "-" + strings.TrimSpace(req.FollowerSubNo),
		MasterID: strings.TrimSpace(req.MasterID), FollowerSubNo: strings.TrimSpace(req.FollowerSubNo),
		Mode: mode, Amount: amount, MaxSlippageBps: decimal.RequireFromString("50"),
	}
	if strings.TrimSpace(req.Equity) != "" {
		v, err := decimal.NewFromString(strings.TrimSpace(req.Equity))
		if err != nil {
			WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "equity không phải decimal string")
			return
		}
		sub.Equity = v
	}
	if strings.TrimSpace(req.MaxSlippageBps) != "" {
		v, err := decimal.NewFromString(strings.TrimSpace(req.MaxSlippageBps))
		if err != nil {
			WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "max_slippage_bps không phải decimal string")
			return
		}
		sub.MaxSlippageBps = v
	}
	if strings.TrimSpace(req.CslPct) != "" {
		v, err := decimal.NewFromString(strings.TrimSpace(req.CslPct))
		if err != nil {
			WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "csl_pct không phải decimal string")
			return
		}
		sub.CslPct = v
	}
	if err := h.svc.Subscribe(r.Context(), sub); err != nil {
		WriteError(w, http.StatusUnprocessableEntity, ErrCodeTradeValidation, err.Error())
		return
	}
	WriteSuccess(w, map[string]any{"sub_id": sub.ID, "master_id": sub.MasterID})
}

type publishRequest struct {
	MasterIntentID string `json:"master_intent_id"`
	MasterID       string `json:"master_id"`
	OwnerSubNo     string `json:"owner_sub_no"`
	ContractCode   string `json:"contract_code"`
	Side           string `json:"side"`
	MasterLots     int64  `json:"master_lots"`
	MasterPrice    string `json:"master_price"`
	MasterEquity   string `json:"master_equity"`
	CallPIN        string `json:"call_pin"`
}

// Publish nhận fill master (chủ master) và nở fan-out đồng bộ.
func (h *CopyHandler) Publish(w http.ResponseWriter, r *http.Request) {
	var req publishRequest
	if err := decodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "body không hợp lệ: "+err.Error())
		return
	}
	if _, ok := authorizeInvestor(w, r, h.ownership, h.issuer, subAccountNo{SubAccountNo: req.OwnerSubNo, CallPIN: req.CallPIN}); !ok {
		return
	}
	if strings.TrimSpace(req.MasterIntentID) == "" || strings.TrimSpace(req.MasterID) == "" ||
		strings.TrimSpace(req.ContractCode) == "" || req.MasterLots <= 0 {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "thiếu intent/master/contract/lots")
		return
	}
	side := entity.OrderSide(strings.TrimSpace(req.Side))
	if side != entity.SideBuy && side != entity.SideSell {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "side phải BUY hoặc SELL")
		return
	}
	price, msg := decField(req.MasterPrice, "master_price")
	equity, msg2 := decField(req.MasterEquity, "master_equity")
	if msg != "" || msg2 != "" {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, msg+msg2)
		return
	}
	rep, err := h.svc.FanOut(r.Context(), copy.MasterFillEvent{
		MasterIntentID: strings.TrimSpace(req.MasterIntentID), MasterID: strings.TrimSpace(req.MasterID),
		ContractCode: strings.TrimSpace(req.ContractCode), Side: side,
		MasterLots: req.MasterLots, MasterPrice: price, MasterEquity: equity,
	})
	if err != nil {
		WriteError(w, http.StatusUnprocessableEntity, ErrCodeTradeValidation, err.Error())
		return
	}
	legs := make([]map[string]any, 0, len(rep.Legs))
	for _, leg := range rep.Legs {
		legs = append(legs, map[string]any{"sub_no": leg.SubNo,
			"client_order_id": leg.ClientOrderID, "lots": leg.Lots,
			"skipped": leg.Skipped, "reason": leg.Reason})
	}
	WriteSuccess(w, map[string]any{"legs": legs})
}

type settleRequest struct {
	MasterID      string `json:"master_id"`
	FollowerSubNo string `json:"follower_sub_no"`
	Net           string `json:"net"`
	ShareBps      string `json:"share_bps"`
	CallPIN       string `json:"call_pin"`
}

// Settle chạy HWM settle 1 kỳ cho follower (phải chủ sub follower).
func (h *CopyHandler) Settle(w http.ResponseWriter, r *http.Request) {
	var req settleRequest
	if err := decodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "body không hợp lệ: "+err.Error())
		return
	}
	if _, ok := authorizeInvestor(w, r, h.ownership, h.issuer, subAccountNo{SubAccountNo: req.FollowerSubNo, CallPIN: req.CallPIN}); !ok {
		return
	}
	net, msg := decField(req.Net, "net")
	if msg != "" {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, msg)
		return
	}
	shareBps := decimal.Zero
	if strings.TrimSpace(req.ShareBps) != "" {
		v, err := decimal.NewFromString(strings.TrimSpace(req.ShareBps))
		if err != nil {
			WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "share_bps không phải decimal string")
			return
		}
		shareBps = v
	}
	sub, err := h.svc.FindSub(r.Context(), strings.TrimSpace(req.MasterID), strings.TrimSpace(req.FollowerSubNo))
	if err != nil {
		WriteError(w, http.StatusNotFound, ErrCodeTradeValidation, err.Error())
		return
	}
	payout, newHWM, err := h.svc.SettleCopy(r.Context(), sub.ID, net, shareBps)
	if err != nil {
		WriteError(w, http.StatusUnprocessableEntity, ErrCodeTradeValidation, err.Error())
		return
	}
	WriteSuccess(w, map[string]any{"payout": payout.StringFixed(4), "new_hwm": newHWM.StringFixed(4)})
}

// Leaderboard trả masters discoverable kèm score risk-adjusted (AC-4: chết
// vẫn hiện — RETIRED giữ hạng thật qua BoardMasterScores, score vắng = "0"
// khi master chưa có subs/equity để tính).
func (h *CopyHandler) Leaderboard(w http.ResponseWriter, r *http.Request) {
	token, ok := BearerToken(r)
	if !ok {
		WriteError(w, http.StatusUnauthorized, ErrCodeTradeUnauthorized, "thiếu authorization header")
		return
	}
	if _, role, err := h.issuer.Verify(token); err != nil || role != InvestorRoleClaim {
		WriteError(w, http.StatusForbidden, ErrCodeTradeForbidden, "token không thuộc phía nhà đầu tư")
		return
	}
	masters, err := h.svc.ListDiscoverable(r.Context())
	if err != nil {
		WriteError(w, http.StatusInternalServerError, ErrCodeTradeValidation, "không đọc được masters")
		return
	}
	scores, err := h.svc.BoardMasterScores(r.Context())
	if err != nil {
		WriteError(w, http.StatusInternalServerError, ErrCodeTradeValidation, "không tính được score")
		return
	}
	out := make([]map[string]any, 0, len(masters))
	for _, m := range masters {
		score := "0"
		if v, found := scores[m.ID]; found {
			score = v.StringFixed(4)
		}
		out = append(out, map[string]any{"master_id": m.ID, "symbol": m.Symbol,
			"strategy_id": m.StrategyID, "status": string(m.Status), "score": score})
	}
	WriteSuccess(w, map[string]any{"masters": out})
}
