package http

// =============================================================================
// 07-28 — Tape khớp lệnh public cho nhà đầu tư.
//
//   GET /api/v1/trading/market/translog?code=SI5COF27&limit=30
//     → [{time, price, change, size, side}]
//       (tiền là chuỗi decimal — cùng quy ước marketQuoteDTO, không bao giờ
//       số JSON thô; side "up"/"down"/"flat" suy từ dấu change).
//
// Nguồn: `marketdata.TranslogProvider` (SACTSource proxy /datafeed/translog,
// guest upstream). pg KHÔNG implement — route vắng đúng như history/depth.
// Upstream rỗng → 404 `ERR_MARKET_002` — KHÔNG bịa tick (cùng posture depth).
//
// XÁC THỰC: cùng authorize Bearer investor như MarketHandler/HistoryHandler/
// DepthHandler (copy có chủ ý, không viết auth mới). limit clamp 1..50.
// Upstream hỏng → 502 `ERR_MARKET_004`.
// =============================================================================

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"fcom-trading-platform/internal/infrastructure/marketdata"
	"fcom-trading-platform/internal/infrastructure/security"
)

// ErrCodeMarketBadTranslog — thiếu code / limit không phải số. → 400
const ErrCodeMarketBadTranslog = "ERR_MARKET_006"

// MarketTranslogHandler phục vụ tape khớp lệnh.
type MarketTranslogHandler struct {
	provider marketdata.TranslogProvider
	issuer   *security.TokenIssuer
}

// NewMarketTranslogHandler khởi tạo handler với nguồn tape + issuer sẵn có.
func NewMarketTranslogHandler(provider marketdata.TranslogProvider, issuer *security.TokenIssuer) *MarketTranslogHandler {
	return &MarketTranslogHandler{provider: provider, issuer: issuer}
}

// Register gắn route translog. Yêu cầu Bearer (kiểm trong handler vì
// middleware chung chỉ bảo vệ prefix `/api/v1/backoffice/*`) — cùng posture
// /quotes.
func (h *MarketTranslogHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/trading/market/translog", h.GetTranslog)
}

// --- DTO --------------------------------------------------------------------

// marketTradeTickDTO một dòng khớp: tiền là chuỗi decimal (quy ước 09-24-FIX),
// time là unix giây (0 khi upstream thiếu — xếp cuối, không bịa giờ).
type marketTradeTickDTO struct {
	Time   int64  `json:"time"`
	Price  string `json:"price"`
	Change string `json:"change"`
	Size   string `json:"size"`
	Side   string `json:"side"`
}

func toMarketTradeTickDTO(t marketdata.TradeTick) marketTradeTickDTO {
	return marketTradeTickDTO{
		Time:   t.Time,
		Price:  t.Price.String(),
		Change: t.Change.String(),
		Size:   t.Size.String(),
		Side:   t.Side,
	}
}

// --- Handler ------------------------------------------------------------------

// authorize: cùng posture MarketHandler/HistoryHandler/DepthHandler (copy có
// chủ ý — mỗi plan không sửa file của plan trước).
func (h *MarketTranslogHandler) authorize(w http.ResponseWriter, r *http.Request) bool {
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

// GetTranslog trả tape khớp lệnh của một mã, mới nhất trước.
func (h *MarketTranslogHandler) GetTranslog(w http.ResponseWriter, r *http.Request) {
	if !h.authorize(w, r) {
		return
	}
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	if code == "" {
		WriteError(w, http.StatusBadRequest, ErrCodeMarketBadTranslog, "thiếu code (ví dụ: ?code=SI5COF27&limit=30)")
		return
	}
	limit := 0
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			WriteError(w, http.StatusBadRequest, ErrCodeMarketBadTranslog, "limit phải là số nguyên (1..50)")
			return
		}
		limit = n
	}
	ticks, err := h.provider.Translog(r.Context(), code, limit)
	if err != nil {
		switch {
		case errors.Is(err, marketdata.ErrNoTranslogData):
			WriteError(w, http.StatusNotFound, ErrCodeMarketNotFound, "chưa có dữ liệu tape cho mã "+code)
		default:
			log.Printf("market translog: code=%s limit=%d lỗi nguồn: %v", code, limit, err)
			WriteError(w, http.StatusBadGateway, ErrCodeMarketHistoryUpstream, "nguồn tape tạm hỏng, thử lại sau")
		}
		return
	}
	out := make([]marketTradeTickDTO, 0, len(ticks))
	for _, t := range ticks {
		out = append(out, toMarketTradeTickDTO(t))
	}
	WriteSuccess(w, out)
}
