package http

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/security"
)

// ---------------------------------------------------------------------------
// 07-36 — Đặt lệnh thật qua SACT Gateway REST (LIMIT/MARKET, TimeInForce DAY).
//
// Route RIÊNG `POST /api/v1/trading/sact/orders`, bên cạnh (không đè)
// `POST /api/v1/trading/orders` của 07-17 (fail-closed 422 giữ nguyên theo
// boundary — đăng ký trùng pattern là mux panic lúc boot, nên không thể chung).
//
// Thứ tự: validate → `authorizeInvestor` (guard chung 07-17) → lấy token SACT
// đã persist (07-35) → lazy-refresh khi hết hạn → pre-trade risk (buying power
// cho BUY) → adapter 4 bước → 200 envelope §1.3.
// ---------------------------------------------------------------------------

type sactPlaceOrderRequest struct {
	SubAccountNo string `json:"sub_account_no"`
	CallPIN      string `json:"call_pin"`
	Symbol       string `json:"symbol"`
	Side         string `json:"side"`
	Type         string `json:"type"`
	Qty          int    `json:"qty"`
	LimitPrice   string `json:"limit_price"`
	TimeInForce  string `json:"time_in_force"`
}

type sactOrderResponse struct {
	OrderId  string `json:"order_id"`
	Status   string `json:"status"`
	Side     string `json:"side"`
	Quantity int    `json:"quantity"`
	Price    string `json:"price"`
}

// SACTOrderCredentialStore là 2 thao tác token SACT mà handler cần (định nghĩa
// tại nơi dùng, theo đúng cách `SACTUserStore` của login-sact).
type SACTOrderCredentialStore interface {
	GetSACTCredentialsByUserID(ctx context.Context, userID int64) (*port.SACTCredentials, error)
	SaveSACTTokens(ctx context.Context, userID int64, accessToken, refreshToken string, expiry time.Time) error
}

type SACTOrderHandler struct {
	sactOrder port.SACTOrderPort
	ownership port.InvestorOwnershipPort
	auth      port.SACTAuthPort
	issuer    *security.TokenIssuer
	store     SACTOrderCredentialStore
}

func NewSACTOrderHandler(sactOrder port.SACTOrderPort, ownership port.InvestorOwnershipPort, auth port.SACTAuthPort, issuer *security.TokenIssuer, store SACTOrderCredentialStore) *SACTOrderHandler {
	return &SACTOrderHandler{sactOrder: sactOrder, ownership: ownership, auth: auth, issuer: issuer, store: store}
}

func (h *SACTOrderHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/trading/sact/orders", h.PlaceOrder)
}

// sactRefreshSkew là biên an toàn: token còn dưới 60s là coi như hết để không
// đặt lệnh bằng token chết giữa chừng (4 bước adapter mất vài giây).
const sactRefreshSkew = 60 * time.Second

func (h *SACTOrderHandler) PlaceOrder(w http.ResponseWriter, r *http.Request) {
	var req sactPlaceOrderRequest
	if err := decodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "body không hợp lệ: "+err.Error())
		return
	}
	req.Symbol = strings.TrimSpace(req.Symbol)
	req.Side = strings.ToUpper(strings.TrimSpace(req.Side))
	req.Type = strings.ToUpper(strings.TrimSpace(req.Type))
	req.TimeInForce = strings.ToUpper(strings.TrimSpace(req.TimeInForce))
	if req.TimeInForce == "" {
		req.TimeInForce = "DAY"
	}

	if req.Symbol == "" {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "thiếu symbol")
		return
	}
	if req.Side != "BUY" && req.Side != "SELL" {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "side phải là BUY hoặc SELL")
		return
	}
	if req.Type != "LIMIT" && req.Type != "MARKET" {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "type phải là LIMIT hoặc MARKET")
		return
	}
	if req.Qty <= 0 {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "qty phải > 0")
		return
	}
	if req.Type == "LIMIT" && req.LimitPrice == "" {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "LIMIT cần limit_price")
		return
	}
	if req.Type == "MARKET" && req.LimitPrice != "" {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "MARKET không được có limit_price")
		return
	}
	// Phạm vi plan: chỉ DAY (T). STOP/STOPLIMIT/IOC/FOK/GTD ⇒ plan sau.
	if req.TimeInForce != "DAY" {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "07-36 chỉ hỗ trợ time_in_force DAY")
		return
	}
	var limitPrice decimal.Decimal
	if req.LimitPrice != "" {
		var err error
		if limitPrice, err = decimal.NewFromString(req.LimitPrice); err != nil || !limitPrice.IsPositive() {
			WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "limit_price không hợp lệ")
			return
		}
	}

	ictx, ok := authorizeInvestor(w, r, h.ownership, h.issuer,
		subAccountNo{SubAccountNo: req.SubAccountNo, CallPIN: req.CallPIN})
	if !ok {
		return
	}

	ctx := r.Context()
	creds, err := h.store.GetSACTCredentialsByUserID(ctx, ictx.UserID)
	if err != nil {
		if errors.Is(err, port.ErrSACTCredentialsNotFound) {
			WriteError(w, http.StatusUnauthorized, ErrCodeTradeUnauthorized,
				"chưa login SACT — hãy login SACT trước khi đặt lệnh")
			return
		}
		WriteError(w, http.StatusInternalServerError, ErrCodeTradeValidation, "không đọc được token SACT")
		return
	}
	if creds.AccountID == "" {
		WriteError(w, http.StatusUnauthorized, ErrCodeTradeUnauthorized,
			"thiếu SACT account — hãy login SACT lại")
		return
	}

	// Lazy-refresh: token hết hạn (kèm biên an toàn) thì đổi refresh_token lấy
	// cặp mới rồi persist — đúng hợp đồng `port.SACTAuthPort.Refresh`.
	accessToken := creds.AccessToken
	if creds.ExpiresAt.IsZero() || time.Now().Add(sactRefreshSkew).After(creds.ExpiresAt) {
		newTokens, rerr := h.auth.Refresh(ctx, creds.RefreshToken, creds.Username)
		if rerr != nil {
			var se *port.SACTAuthError
			if errors.As(rerr, &se) {
				WriteError(w, http.StatusUnauthorized, ErrCodeTradeUnauthorized,
					"phiên SACT hết hạn — hãy login SACT lại")
				return
			}
			WriteError(w, http.StatusBadGateway, ErrCodeTradeValidation, "không kết nối được SACT Gateway")
			return
		}
		accessToken = newTokens.AccessToken
		// Ghi persist thất bại thì vẫn đặt lệnh bằng token mới trong tay (lệnh
		// quan trọng hơn cache); lần sau sẽ refresh lại. Không silent: vẫn trả
		// 200 bình thường vì lệnh mới là kết quả chính.
		_ = h.store.SaveSACTTokens(ctx, ictx.UserID,
			newTokens.AccessToken, newTokens.RefreshToken, newTokens.ExpiresAt)
	}

	// Pre-trade risk AC-3 (BUY): notional <= buying power VND, KHÔNG float.
	// SELL không có nguồn vị thế phía mình — để SACT precheck (bước 1 adapter)
	// chặn, lỗi lan về client theo AC-5.
	if req.Side == "BUY" {
		power, ok := h.auth.AssetBalance(ctx, accessToken, creds.Username, creds.AccountID)
		if !ok {
			WriteError(w, http.StatusBadGateway, ErrCodeTradeValidation,
				"không đọc được sức mua SACT — từ chối để an toàn")
			return
		}
		if notional := limitPrice.Mul(decimal.NewFromInt(int64(req.Qty))); notional.GreaterThan(power) {
			WriteError(w, http.StatusBadRequest, ErrCodeTradeInsufficientFunds,
				"không đủ sức mua SACT cho lệnh này")
			return
		}
	}

	placed, err := h.sactOrder.PlaceOrder(ctx, accessToken, creds.AccountID, port.PlaceOrderRequest{
		Username:   creds.Username,
		Instrument: req.Symbol,
		Side:       req.Side,
		Type:       req.Type,
		Qty:        req.Qty,
		LimitPrice: limitPrice,
		TimeType:   "T", // DAY — mã timeType của SACT cho lệnh ngày
	})
	if err != nil {
		var se *port.SACTOrderError
		if errors.As(err, &se) {
			// SACT 5xx là lỗi gateway (502), còn lại là từ chối nghiệp vụ
			// (400, giữ nguyên `em` gốc cho client hiển thị).
			if se.EC >= 500 {
				WriteError(w, http.StatusBadGateway, ErrCodeTradeValidation, "SACT Gateway lỗi: "+se.EM)
				return
			}
			WriteError(w, http.StatusBadRequest, ErrCodeTradeSACTRejected, se.EM)
			return
		}
		WriteError(w, http.StatusBadGateway, ErrCodeTradeValidation, "không kết nối được SACT Gateway")
		return
	}

	WriteSuccess(w, &sactOrderResponse{
		OrderId:  placed.OrderId,
		Status:   placed.Status,
		Side:     placed.Side,
		Quantity: placed.Quantity,
		Price:    placed.Price,
	})
}
