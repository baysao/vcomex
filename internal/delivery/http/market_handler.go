package http

// ==============================================================================
// 07-13 — REST giá thị trường phía nhà đầu tư (khách hàng).
//
// Hai route đọc:
//   GET /api/v1/trading/market/quotes        → mọi hợp đồng đang có dòng giá
//   GET /api/v1/trading/market/quotes/{code} → một hợp đồng
//
// Nguồn: `port.MarketQuotePort` (adapter PG ở 07-12 — `contract_quotes` cho giá
// giao dịch, `contracts.reference_price` cho giá tham chiếu theo D1).
//
// XÁC THỰC: bắt buộc Bearer token investor (verify bằng cùng `authIssuer` với
// Backoffice — cùng định dạng token). Thiếu/sai token ⇒ 401, không trả giá cho
// request ẩn danh. Cùng posture với WS handshake (đã chặn ẩn danh từ 07-12).
// KHÔNG kiểm `role` ở đây — việc đó thuộc service có guard (xem cảnh báo đã ghi
// ở `investor_auth_handler.go` cho 07-15).
//
// Tiền/giá trong response là **chuỗi decimal** (`.String()`), không bao giờ số
// JSON thô — đúng quy ước `ws.Tick.Prc` và DTO 09-24-FIX. Client `Number()` hay
// không là việc của client; server không phát float.
// ==============================================================================

import (
	"net/http"
	"strings"
	"time"

	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/persistence"
	"fcom-trading-platform/internal/infrastructure/security"
)

// Mã lỗi nghiệp vụ: tiền tố ERR_MARKET_* — không tái dùng mã của miền khác.
const (
	// ErrCodeMarketUnauthorized — thiếu/sai token. → 401
	ErrCodeMarketUnauthorized = "ERR_MARKET_001"
	// ErrCodeMarketNotFound — mã không có dòng giá. → 404
	ErrCodeMarketNotFound = "ERR_MARKET_002"
)

// MarketHandler phục vụ endpoint giá thị trường cho nhà đầu tư.
type MarketHandler struct {
	repo   port.MarketQuotePort
	issuer *security.TokenIssuer
}

// NewMarketHandler khởi tạo handler với repo giá + issuer đã cấu hình.
func NewMarketHandler(repo port.MarketQuotePort, issuer *security.TokenIssuer) *MarketHandler {
	return &MarketHandler{repo: repo, issuer: issuer}
}

// Register gắn route vào mux. Cả hai route đều yêu cầu Bearer (kiểm trong từng
// handler vì middleware chung chỉ bảo vệ prefix `/api/v1/backoffice/*`).
func (h *MarketHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/trading/market/quotes", h.ListQuotes)
	mux.HandleFunc("GET /api/v1/trading/market/quotes/{code}", h.GetQuote)
}

// --- DTO --------------------------------------------------------------------

// marketQuoteDTO là `port.Quote` nhưng giá ở dạng chuỗi decimal — client hiển thị
// trực tiếp được mà không `Number()` (tránh tái tạo lỗi float của 09-24-FIX).
type marketQuoteDTO struct {
	ContractCode    string    `json:"contract_code"`
	LastPrice       string    `json:"last_price"`
	BidPrice        string    `json:"bid_price"`
	AskPrice        string    `json:"ask_price"`
	Volume          string    `json:"volume"`
	CeilingPrice    string    `json:"ceiling_price"`
	FloorPrice      string    `json:"floor_price"`
	ReferencePrice  string    `json:"reference_price"`
	SettlementPrice string    `json:"settlement_price"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func toMarketQuoteDTO(q port.Quote) marketQuoteDTO {
	return marketQuoteDTO{
		ContractCode:    q.ContractCode,
		LastPrice:       q.LastPrice.String(),
		BidPrice:        q.BidPrice.String(),
		AskPrice:        q.AskPrice.String(),
		Volume:          q.Volume.String(),
		CeilingPrice:    q.CeilingPrice.String(),
		FloorPrice:      q.FloorPrice.String(),
		ReferencePrice:  q.ReferencePrice.String(),
		SettlementPrice: q.SettlementPrice.String(),
		UpdatedAt:       q.UpdatedAt,
	}
}

// --- Handler ------------------------------------------------------------------

// authorize kiểm Bearer token investor. Mọi lỗi (thiếu/sai/hết hạn) ra cùng một
// 401 chung — token sai không có gì để phân biệt thêm ở tầng này.
func (h *MarketHandler) authorize(w http.ResponseWriter, r *http.Request) bool {
	token, ok := BearerToken(r)
	if !ok {
		WriteError(w, http.StatusUnauthorized, ErrCodeMarketUnauthorized, "thiếu authorization header")
		return false
	}
	if _, _, err := h.issuer.Verify(token); err != nil {
		WriteError(w, http.StatusUnauthorized, ErrCodeMarketUnauthorized, "token không hợp lệ hoặc đã hết hạn")
		return false
	}
	return true
}

// ListQuotes trả giá mọi hợp đồng đang có dòng giá (sắp theo mã ở adapter).
// Chưa có dòng nào ⇒ mảng rỗng `[]`, không phải null hay 404.
func (h *MarketHandler) ListQuotes(w http.ResponseWriter, r *http.Request) {
	if !h.authorize(w, r) {
		return
	}
	list, err := h.repo.ListQuotes(r.Context())
	if err != nil {
		WriteError(w, http.StatusInternalServerError, CodeInternalError,
			"lỗi nội bộ, vui lòng báo lại mã trace_id")
		return
	}
	out := make([]marketQuoteDTO, 0, len(list))
	for _, q := range list {
		out = append(out, toMarketQuoteDTO(q))
	}
	WriteSuccess(w, out)
}

// GetQuote trả giá một hợp đồng. Mã chưa có dòng giá ⇒ 404 (không trả giá 0).
func (h *MarketHandler) GetQuote(w http.ResponseWriter, r *http.Request) {
	if !h.authorize(w, r) {
		return
	}
	code := strings.TrimSpace(r.PathValue("code"))
	if code == "" {
		WriteError(w, http.StatusBadRequest, ErrCodeMarketNotFound, "thiếu mã hợp đồng")
		return
	}
	q, err := h.repo.Quote(r.Context(), code)
	if err != nil {
		if err == persistence.ErrQuoteNotFound {
			WriteError(w, http.StatusNotFound, ErrCodeMarketNotFound, "chưa có dòng giá cho mã "+code)
			return
		}
		WriteError(w, http.StatusInternalServerError, CodeInternalError,
			"lỗi nội bộ, vui lòng báo lại mã trace_id")
		return
	}
	WriteSuccess(w, toMarketQuoteDTO(q))
}
