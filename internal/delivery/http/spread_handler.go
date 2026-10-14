package http

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/security"
	"fcom-trading-platform/internal/usecase/spread"
)

// SpreadHandler phuc vu spread (EPC-11): pair config maker-checker + dat cap
// paper + xem offset. Guard investor tai dung authorizeInvestor (07-17).
type SpreadHandler struct {
	pairRepo  port.SpreadPairRepository
	apprRepo  port.SpreadPairApprovalRepository
	mgr       *spread.SpreadManager
	ownership port.InvestorOwnershipPort
	issuer    *security.TokenIssuer
}

func NewSpreadHandler(pairRepo port.SpreadPairRepository, apprRepo port.SpreadPairApprovalRepository, mgr *spread.SpreadManager, ownership port.InvestorOwnershipPort, issuer *security.TokenIssuer) *SpreadHandler {
	return &SpreadHandler{pairRepo: pairRepo, apprRepo: apprRepo, mgr: mgr, ownership: ownership, issuer: issuer}
}

func (h *SpreadHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/trading/spread/pairs", h.ListPairs)
	mux.HandleFunc("POST /api/v1/trading/spread/pairs", h.SubmitPair)
	mux.HandleFunc("POST /api/v1/trading/spread/pairs/approve", h.ApprovePair)
	mux.HandleFunc("POST /api/v1/trading/spread/orders", h.PlaceSpread)
	mux.HandleFunc("POST /api/v1/trading/spread/offset", h.OffsetPreview)
}

func pairRow(p *entity.SpreadPair) map[string]any {
	return map[string]any{
		"pair_id": p.PairID, "leg_a_contract": p.LegAContract, "leg_b_contract": p.LegBContract,
		"correlation_ratio": p.CorrelationRatio.StringFixed(6), "offset_method": string(p.OffsetMethod),
		"status": string(p.Status), "maker_id": p.MakerID, "checker_id": p.CheckerID, "version_id": p.VersionID,
	}
}

func (h *SpreadHandler) requireInvestor(w http.ResponseWriter, r *http.Request) bool {
	token, ok := BearerToken(r)
	if !ok {
		WriteError(w, http.StatusUnauthorized, ErrCodeTradeUnauthorized, "thiếu authorization header")
		return false
	}
	if _, role, err := h.issuer.Verify(token); err != nil || role != InvestorRoleClaim {
		WriteError(w, http.StatusForbidden, ErrCodeTradeForbidden, "token không thuộc phía nhà đầu tư")
		return false
	}
	return true
}

// ListPairs — chỉ cần token investor hợp lệ. Trả ACTIVE pairs.
func (h *SpreadHandler) ListPairs(w http.ResponseWriter, r *http.Request) {
	if !h.requireInvestor(w, r) {
		return
	}
	pairs, err := h.pairRepo.ListActive(r.Context())
	if err != nil {
		WriteError(w, http.StatusInternalServerError, ErrCodeTradeValidation, "không đọc được pairs")
		return
	}
	out := make([]map[string]any, 0, len(pairs))
	for _, p := range pairs {
		out = append(out, pairRow(p))
	}
	WriteSuccess(w, map[string]any{"pairs": out})
}

type submitPairReq struct {
	PairID           string `json:"pair_id"`
	LegAContract     string `json:"leg_a_contract"`
	LegBContract     string `json:"leg_b_contract"`
	CorrelationRatio string `json:"correlation_ratio"`
	OffsetMethod     string `json:"offset_method"`
	SubAccountNo     string `json:"sub_account_no"`
}

// SubmitPair — maker tạo cặp DRAFT. Maker = user trong token (guard sở hữu sub).
func (h *SpreadHandler) SubmitPair(w http.ResponseWriter, r *http.Request) {
	var req submitPairReq
	if err := decodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "body không hợp lệ: "+err.Error())
		return
	}
	ictx, ok := authorizeInvestor(w, r, h.ownership, h.issuer, subAccountNo{SubAccountNo: req.SubAccountNo})
	if !ok {
		return
	}
	rho, err := decimal.NewFromString(strings.TrimSpace(req.CorrelationRatio))
	if err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "correlation_ratio không phải decimal string")
		return
	}
	p := &entity.SpreadPair{
		PairID: strings.TrimSpace(req.PairID), LegAContract: strings.TrimSpace(req.LegAContract),
		LegBContract: strings.TrimSpace(req.LegBContract), CorrelationRatio: rho,
		OffsetMethod: entity.SpreadOffsetMethod(strings.TrimSpace(req.OffsetMethod)),
		Status:       entity.SpreadPairPendingApproval, MakerID: strconv.FormatInt(ictx.UserID, 10),
	}
	if err := h.pairRepo.Save(r.Context(), p); err != nil {
		if strings.Contains(err.Error(), entity.ErrSpreadPairExists.Error()) {
			WriteError(w, http.StatusConflict, ErrCodeTradeValidation, err.Error())
			return
		}
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, err.Error())
		return
	}
	_ = h.apprRepo.Save(r.Context(), &entity.SpreadPairApproval{PairID: p.PairID, Action: "CREATE", MakerID: p.MakerID, CheckerID: "PENDING"})
	WriteSuccess(w, pairRow(p))
}

type approvePairReq struct {
	PairID       string `json:"pair_id"`
	SubAccountNo string `json:"sub_account_no"`
}

// ApprovePair — checker duyệt. SoD: checker ≠ maker.
func (h *SpreadHandler) ApprovePair(w http.ResponseWriter, r *http.Request) {
	var req approvePairReq
	if err := decodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "body không hợp lệ: "+err.Error())
		return
	}
	ictx, ok := authorizeInvestor(w, r, h.ownership, h.issuer, subAccountNo{SubAccountNo: req.SubAccountNo})
	if !ok {
		return
	}
	p, err := h.pairRepo.GetByID(r.Context(), strings.TrimSpace(req.PairID))
	if err != nil {
		WriteError(w, http.StatusNotFound, ErrCodeTradeValidation, "không tìm thấy pair")
		return
	}
	checkerID := strconv.FormatInt(ictx.UserID, 10)
	if checkerID == p.MakerID {
		WriteError(w, http.StatusForbidden, ErrCodeTradeForbidden, "maker không được tự duyệt")
		return
	}
	if !p.Status.CanTransitionTo(entity.SpreadPairActive) {
		WriteError(w, http.StatusConflict, ErrCodeTradeValidation, "pair không thể chuyển ACTIVE từ "+string(p.Status))
		return
	}
	approved := *p
	approved.Status = entity.SpreadPairActive
	approved.CheckerID = checkerID
	if err := h.pairRepo.UpdateWithVersion(r.Context(), &approved, p.VersionID); err != nil {
		WriteError(w, http.StatusConflict, ErrCodeTradeValidation, err.Error())
		return
	}
	_ = h.apprRepo.Save(r.Context(), &entity.SpreadPairApproval{PairID: p.PairID, Action: "CREATE", MakerID: p.MakerID, CheckerID: checkerID, Note: "approved"})
	WriteSuccess(w, pairRow(&approved))
}

type placeSpreadReq struct {
	PairID       string `json:"pair_id"`
	SubAccountNo string `json:"sub_account_no"`
	LegA         legReq `json:"leg_a"`
	LegB         legReq `json:"leg_b"`
}

type legReq struct {
	ContractCode string `json:"contract_code"`
	Side         string `json:"side"`
	Price        string `json:"price"`
	Quantity     int64  `json:"quantity"`
}

// PlaceSpread — đặt cặp paper. Guard sở hữu sub rồi delegate SpreadManager.
func (h *SpreadHandler) PlaceSpread(w http.ResponseWriter, r *http.Request) {
	var req placeSpreadReq
	if err := decodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "body không hợp lệ: "+err.Error())
		return
	}
	if _, ok := authorizeInvestor(w, r, h.ownership, h.issuer, subAccountNo{SubAccountNo: req.SubAccountNo}); !ok {
		return
	}
	pa, ea := decimal.NewFromString(strings.TrimSpace(req.LegA.Price))
	pb, eb := decimal.NewFromString(strings.TrimSpace(req.LegB.Price))
	if ea != nil || eb != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "price phải decimal string")
		return
	}
	out, err := h.mgr.PlaceSpread(r.Context(), spread.PlaceSpreadInput{
		PairID: strings.TrimSpace(req.PairID), SubAccountNo: strings.TrimSpace(req.SubAccountNo), Paper: true,
		LegA: spread.SpreadLegInput{ContractCode: req.LegA.ContractCode, Side: entity.OrderSide(req.LegA.Side), Price: pa, Quantity: req.LegA.Quantity},
		LegB: spread.SpreadLegInput{ContractCode: req.LegB.ContractCode, Side: entity.OrderSide(req.LegB.Side), Price: pb, Quantity: req.LegB.Quantity},
	})
	if err != nil {
		WriteError(w, http.StatusUnprocessableEntity, ErrCodeTradeValidation, err.Error())
		return
	}
	WriteSuccess(w, map[string]any{
		"group_id": out.Group.GroupID, "status": string(out.Group.Status),
		"leg_a_order_id": out.Group.LegA.OrderID, "leg_b_order_id": out.Group.LegB.OrderID,
	})
}

type offsetReq struct {
	PairID string `json:"pair_id"`
	ImA    string `json:"im_a"`
	ImB    string `json:"im_b"`
}

// OffsetPreview — xem ký quỹ cặp theo method của pair. Đọc, không ghi.
func (h *SpreadHandler) OffsetPreview(w http.ResponseWriter, r *http.Request) {
	var req offsetReq
	if err := decodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "body không hợp lệ: "+err.Error())
		return
	}
	if !h.requireInvestor(w, r) {
		return
	}
	pair, err := h.pairRepo.GetByID(r.Context(), strings.TrimSpace(req.PairID))
	if err != nil {
		WriteError(w, http.StatusNotFound, ErrCodeTradeValidation, "không tìm thấy pair")
		return
	}
	imA, e1 := decimal.NewFromString(strings.TrimSpace(req.ImA))
	imB, e2 := decimal.NewFromString(strings.TrimSpace(req.ImB))
	if e1 != nil || e2 != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "im_a/im_b phải decimal string")
		return
	}
	off, err := spread.OffsetRequiredMargin(imA, imB, pair.OffsetMethod, pair.CorrelationRatio)
	if err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, err.Error())
		return
	}
	WriteSuccess(w, map[string]any{
		"pair_id": pair.PairID, "offset_method": string(pair.OffsetMethod),
		"correlation_ratio": pair.CorrelationRatio.StringFixed(6), "required_margin": off.StringFixed(4),
	})
}
