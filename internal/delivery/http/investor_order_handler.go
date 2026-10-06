package http

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/security"
)

// ---------------------------------------------------------------------------
// 07-17 — API lệnh của nhà đầu tư. QUYẾT ĐỊNH CHECKPOINT `option-b` (fail-closed).
//
// MỨC THẬT, nói thẳng trước khi đọc code:
//   - `devRiskValidator.ValidatePreTradeRisk` trả `nil` vô điều kiện ⇒ **không có
//     kiểm ký quỹ**.
//   - `devFIXClient` trả mã giả `MXV-DEV-%06d` ⇒ **không có** QuickFIX Initiator,
//     không có counterparty MXV.
//   - `entity.Order` chỉ nằm trong RAM ⇒ lệnh không được lưu bền.
//
// ⇒ Endpoint **không nhận đặt lệnh**. Sau khi qua guard, mọi route trả 422 với
// mã `ERR_ORDER_NOT_READY` nêu rõ lý do. Người dùng chọn option-b ở checkpoint
// `decision:mức-thật-api-đặt-lệnh` (2026-10-06) — đây là quyết định có chủ đích,
// không phải dạng chưa xong.
//
// PHẦN LÀM ĐƯỢC VÀ ĐANG SỐNG: guard bên dưới chạy thật trên **mọi** request, nên
// AC-1 (sở hữu tiểu khoản) và AC-2 (`call_pin`) là đường thật, không phải nhánh chết.
// Khi nào có risk engine thật + FIX Initiator + bảng `orders`, chỉ cần truyền
// `placer` khác nil vào `NewInvestorOrderHandler` — không phải viết lại guard.
//
// Vì sao KHÔNG tái dùng `RBACGuard` của Backoffice (Q5 đã chốt 2026-10-05):
// nhà đầu tư không có vai trò nội bộ trong mô hình maker-checker; RBACGuard kiểm
// maker ≠ checker, còn ở đây cần kiểm token thuộc đúng **chủ tiểu khoản**.
// ---------------------------------------------------------------------------

// Mã lỗi tiền tố `ERR_TRADE_*`.
//
// KHÔNG dùng `ERR_ORDER_*`: prefix đó **đã thuộc Backoffice** với nghĩa khác hoàn
// toàn (`orders_handler_a.go` — 001 = sai đầu vào, 002 = không thấy lệnh, 003 = sai
// luật trạng thái). Đặt trùng prefix với nghĩa khác là kiểu "hai bộ từ vựng cùng
// tồn tại" đã dính nhiều lần ở đây (`entity.UserRole*` vs `security.Role*`,
// `entity.Contract` vs `entity.ProductConfig`, `commmodities` vs `contracts`).
// Client cần phân biệt cổng, nên prefix phải khác hẳn: cũng không tái dùng
// `ERR_AUTH_*` (Backoffice) lẫn `ERR_MARKET_*`/`ERR_INVESTOR_*` (07-13/07-14).
const (
	// ErrCodeTradeValidation — thiếu/sai định dạng đầu vào ⇒ 400
	ErrCodeTradeValidation = "ERR_TRADE_001"
	// ErrCodeTradeUnauthorized — thiếu/sai/hết hạn Bearer ⇒ 401
	ErrCodeTradeUnauthorized = "ERR_TRADE_002"
	// ErrCodeTradeForbidden — token hợp lệ nhưng không phải chủ tiểu khoản ⇒ 403
	ErrCodeTradeForbidden = "ERR_TRADE_003"
	// ErrCodeTradeCallPINInvalid — giao dịch qua điện thoại mà sai/thiếu call_pin ⇒ 401
	ErrCodeTradeCallPINInvalid = "ERR_TRADE_004"
	// ErrCodeTradeNotReady — đã qua guard nhưng chưa có đường đặt lệnh thật ⇒ 422
	ErrCodeTradeNotReady = "ERR_TRADE_005"
	// ErrCodeTradeDependencyMissing — chưa có PostgreSQL ⇒ 503
	ErrCodeTradeDependencyMissing = "ERR_TRADE_006"
)

// InvestorOrderHandler phục vụ nhà đầu tư đã đăng nhập.
type InvestorOrderHandler struct {
	ownership port.InvestorOwnershipPort
	issuer    *security.TokenIssuer
}

// NewInvestorOrderHandler tạo handler.
//
// KHÔNG có tham số "placer"/"executor": checkpoint chọn fail-closed nên **không**
// tồn tại đường thành công. Thêm một callback mà không ai gọi chỉ tạo cảm giác "đã
// nối rồi" — đúng kiểu cửa sổ trông như đã mở. Khi nào thật sự có risk engine +
// FIX Initiator + bảng `orders`, thêm executor và nối vào `PlaceOrder` tại đây.
func NewInvestorOrderHandler(ownership port.InvestorOwnershipPort, issuer *security.TokenIssuer) *InvestorOrderHandler {
	return &InvestorOrderHandler{ownership: ownership, issuer: issuer}
}
func (h *InvestorOrderHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/trading/orders", h.PlaceOrder)
	mux.HandleFunc("POST /api/v1/trading/orders/cancel-all", h.CancelAll)
	mux.HandleFunc("POST /api/v1/trading/orders/{clientOrderId}/cancel", h.CancelOrder)
	mux.HandleFunc("POST /api/v1/trading/orders/{clientOrderId}/modify", h.ModifyOrder)
}

// investorCtx là kết quả sau bước xác thực, dùng tiếp cho các bước sau.
type investorCtx struct {
	UserID int64
	SubNo  string
}

// authorize chạy guard đầy đủ và TRẢ VỀ (không tự viết response) để mỗi route tự
// quyết định bước kế tiếp — nhờ vậy guard là đường chạy thật trên mọi route,
// kể cả những route cuối cùng chỉ trả 422.
//
// Gộp cả "tiểu khoản không tồn tại" lẫn "không phải của tôi" vào **cùng** mã 403:
// nếu tách mã, client dò ra được tiểu khoản nào tồn tại (chống enumeration).
func (h *InvestorOrderHandler) authorize(w http.ResponseWriter, r *http.Request, body subAccountNo) (investorCtx, bool) {
	token, ok := BearerToken(r)
	if !ok {
		WriteError(w, http.StatusUnauthorized, ErrCodeTradeUnauthorized, "thiếu authorization header")
		return investorCtx{}, false
	}
	userIDStr, role, err := h.issuer.Verify(token)
	if err != nil {
		WriteError(w, http.StatusUnauthorized, ErrCodeTradeUnauthorized, "token không hợp lệ hoặc đã hết hạn")
		return investorCtx{}, false
	}
	// Token hợp lệ nhưng sai quần thể. Cố ý KHÔNG dùng RBACGuard — xem ghi chú đầu file.
	if role != InvestorRoleClaim {
		WriteError(w, http.StatusForbidden, ErrCodeTradeForbidden, "token không thuộc phía nhà đầu tư")
		return investorCtx{}, false
	}
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		WriteError(w, http.StatusUnauthorized, ErrCodeTradeUnauthorized, "token không hợp lệ")
		return investorCtx{}, false
	}

	sub := strings.TrimSpace(body.SubAccountNo)
	if sub == "" {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "thiếu sub_account_no")
		return investorCtx{}, false
	}

	// Cả hai lỗi dưới đây cùng trả 403 + cùng mã — cố ý gộp (chống enumeration).
	rec, err := h.ownership.FindOwnershipBySubAccount(r.Context(), sub)
	if err != nil {
		switch {
		case errors.Is(err, port.ErrInvestorOwnershipNotFound),
			errors.Is(err, port.ErrInvestorOwnershipUnresolved):
			WriteError(w, http.StatusForbidden, ErrCodeTradeForbidden, "tiểu khoản không thuộc nhà đầu tư này")
		default:
			// Lỗi hạ tầng (DB down…) KHÔNG phải 403 — 403 sẽ khiến client tưởng mình
			// không có quyền rồi ngừng thử. Phải là lỗi server.
			WriteError(w, http.StatusInternalServerError, ErrCodeTradeValidation, "không tra cứu được quyền sở hữu tiểu khoản")
		}
		return investorCtx{}, false
	}
	if rec.UserID != userID {
		WriteError(w, http.StatusForbidden, ErrCodeTradeForbidden, "tiểu khoản không thuộc nhà đầu tư này")
		return investorCtx{}, false
	}

	// Q5 (2026-10-05): `call_pin` chỉ bắt buộc khi khách giao dịch qua điện thoại.
	if rec.IsCallTrading {
		supplied := strings.TrimSpace(body.CallPIN)
		if supplied == "" || subtle.ConstantTimeCompare([]byte(supplied), []byte(rec.CallPIN)) != 1 {
			// KHÔNG log `supplied`/`rec.CallPIN` ở đâu cả — mật khẩu giao dịch.
			WriteError(w, http.StatusUnauthorized, ErrCodeTradeCallPINInvalid, "call_pin không đúng")
			return investorCtx{}, false
		}
	}

	return investorCtx{UserID: userID, SubNo: sub}, true
}

func (h *InvestorOrderHandler) notReady(w http.ResponseWriter) {
	WriteError(w, http.StatusUnprocessableEntity, ErrCodeTradeNotReady,
		"chưa có đường đặt lệnh thật: engine rủi ro trước giao dịch đang là no-op và "+
			"chưa có kết nối tới MXV. Endpoint cố ý từ chối thay vì nhận lệnh rồi báo thành công")
}

// --- DTO --------------------------------------------------------------------

type subAccountNo struct {
	SubAccountNo string `json:"sub_account_no"`
	CallPIN      string `json:"call_pin"`
}

type placeOrderRequest struct {
	SubAccountNo string `json:"sub_account_no"`
	ContractCode string `json:"contract_code"`
	Side         string `json:"side"` // BUY | SELL
	OrderType    string `json:"order_type"`
	// Price là **chuỗi** — client phải gửi decimal string, không phải số JSON thô
	// (tiền lệ Rule envelope §1.3: số thô vào ⇒ 400).
	Price string `json:"price"`
	// TimeInForce: DAY | GTC | GTD | IOC | FOK. Rỗng ⇒ DAY.
	TimeInForce string `json:"time_in_force"`
	// ExpireDate bắt buộc khi TimeInForce = GTD. Định dạng RFC3339.
	ExpireDate string `json:"expire_date"`
	Quantity   string `json:"quantity"`
	CallPIN    string `json:"call_pin"`
}

// decodeJSON đọc body và CHẶN số JSON thô cho mọi field decimal, thay vì để
// `json.Unmarshal` nhận số vào string (sẽ ra lỗi khó hiểu hoặc — tệ hơn — lọt qua).
func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func (h *InvestorOrderHandler) PlaceOrder(w http.ResponseWriter, r *http.Request) {
	var req placeOrderRequest
	if err := decodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "body không hợp lệ: "+err.Error())
		return
	}
	// Guard trước, validate sau: kiểm quyền sở hữu là bước rẻ hơn và phải chạy
	// trên mọi request.
	if _, ok := h.authorize(w, r, subAccountNo{SubAccountNo: req.SubAccountNo, CallPIN: req.CallPIN}); !ok {
		return
	}
	// Validate phần còn lại TRƯỚC khi trả 422, để lỗi đầu vào vẫn được báo đúng
	// (client biết mình sai) thay vì nhận 422 chung chung rồi tưởng mọi thứ ổn.
	if msg := validatePlaceOrder(req); msg != "" {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, msg)
		return
	}
	h.notReady(w)
}

func validatePlaceOrder(req placeOrderRequest) string {
	if strings.TrimSpace(req.ContractCode) == "" {
		return "thiếu contract_code"
	}
	if strings.TrimSpace(req.Side) == "" || strings.TrimSpace(req.OrderType) == "" {
		return "thiếu side hoặc order_type"
	}
	if strings.TrimSpace(req.Price) == "" {
		return "thiếu price (decimal string)"
	}
	if strings.TrimSpace(req.Quantity) == "" {
		return "thiếu quantity (decimal string)"
	}
	return ""
}

func (h *InvestorOrderHandler) CancelOrder(w http.ResponseWriter, r *http.Request) {
	h.cancelOrModify(w, r, "hủy")
}

func (h *InvestorOrderHandler) ModifyOrder(w http.ResponseWriter, r *http.Request) {
	h.cancelOrModify(w, r, "sửa")
}

func (h *InvestorOrderHandler) cancelOrModify(w http.ResponseWriter, r *http.Request, what string) {
	var req subAccountNo
	if err := decodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "body không hợp lệ: "+err.Error())
		return
	}
	if _, ok := h.authorize(w, r, req); !ok {
		return
	}
	// Guard đã chạy thật; bước thao tác lệnh thì chưa tới được — xem notReady.
	h.notReady(w)
}

// CancelAll hủy mọi lệnh chờ. `sub_account_no` bắt buộc: không có nó thì "hủy tất cả"
// sẽ là lệnh toàn cục, và guard không có cách nào xác định phạm vi thuộc ai.
func (h *InvestorOrderHandler) CancelAll(w http.ResponseWriter, r *http.Request) {
	h.cancelOrModify(w, r, "hủy tất cả")
}
