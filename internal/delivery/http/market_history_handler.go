package http

// ==============================================================================
// 07-24 — Nến lịch sử cho chart phía nhà đầu tư.
//
//   GET /api/v1/trading/market/history?symbol=SI5COF27&resolution=15m&limit=200
//     → [{time(sec),open,high,low,close,volume}] (time số nguyên như
//        lightweight-charts UTCTimestamp; giá là chuỗi decimal — cùng quy ước
//        với marketQuoteDTO, không bao giờ số JSON thô).
//
// Nguồn: `marketdata.HistoryProvider` (sact proxy UDF hoặc mock deterministic
// ở 07-24; pg KHÔNG implement vì PG không có bảng nến — route 404 khi thiếu
// nguồn, giống posture /quotes khi thiếu DB).
//
// XÁC THỰC: cùng authorize Bearer investor như MarketHandler (không viết auth
// mới, không đổi hành vi /quotes). Resolutions chỉ bộ web đang dùng
// (marketdata.WebResolutions); ngoài bộ → 400 kèm valid list. Upstream hỏng
// → 502 (lỗi của nguồn, không phải lỗi nội bộ 500).
// ==============================================================================

import (
	"log"
	"net/http"
	"strconv"
	"strings"

	"fcom-trading-platform/internal/infrastructure/marketdata"
	"fcom-trading-platform/internal/infrastructure/persistence"
	"fcom-trading-platform/internal/infrastructure/security"
)

// Mã lỗi nghiệp vụ history: nối dãy ERR_MARKET_* (001/002 của quotes).
const (
	// ErrCodeMarketBadHistory — thiếu symbol / resolution lạ / limit sai. → 400
	ErrCodeMarketBadHistory = "ERR_MARKET_003"
	// ErrCodeMarketHistoryUpstream — nguồn nến hỏng. → 502
	ErrCodeMarketHistoryUpstream = "ERR_MARKET_004"
)

// MarketHistoryHandler phục vụ nến lịch sử cho chart.
type MarketHistoryHandler struct {
	provider marketdata.HistoryProvider
	issuer   *security.TokenIssuer
}

// NewMarketHistoryHandler khởi tạo handler với nguồn nến + issuer sẵn có.
func NewMarketHistoryHandler(provider marketdata.HistoryProvider, issuer *security.TokenIssuer) *MarketHistoryHandler {
	return &MarketHistoryHandler{provider: provider, issuer: issuer}
}

// Register gắn route history. Yêu cầu Bearer (kiểm trong handler vì middleware
// chung chỉ bảo vệ prefix `/api/v1/backoffice/*`) — cùng posture /quotes.
func (h *MarketHistoryHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/trading/market/history", h.GetHistory)
}

// --- DTO --------------------------------------------------------------------

// marketCandleDTO là nến cho lightweight-charts: time số nguyên giây, giá
// chuỗi decimal (server không phát float — quy ước từ 09-24-FIX).
type marketCandleDTO struct {
	Time   int64  `json:"time"`
	Open   string `json:"open"`
	High   string `json:"high"`
	Low    string `json:"low"`
	Close  string `json:"close"`
	Volume string `json:"volume"`
}

func toMarketCandleDTO(c marketdata.Candle) marketCandleDTO {
	return marketCandleDTO{
		Time:   c.Time,
		Open:   c.Open.String(),
		High:   c.High.String(),
		Low:    c.Low.String(),
		Close:  c.Close.String(),
		Volume: c.Volume.String(),
	}
}

// --- Handler ------------------------------------------------------------------

// authorize: cùng posture MarketHandler.authorize (401 chung, không phân biệt
// token sai theo cách khác). Không đụng MarketHandler — copy có chủ ý để plan
// này không sửa file của 07-13.
func (h *MarketHistoryHandler) authorize(w http.ResponseWriter, r *http.Request) bool {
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

// GetHistory trả nến của một mã theo resolution.
func (h *MarketHistoryHandler) GetHistory(w http.ResponseWriter, r *http.Request) {
	if !h.authorize(w, r) {
		return
	}
	symbol := strings.TrimSpace(r.URL.Query().Get("symbol"))
	if symbol == "" {
		WriteError(w, http.StatusBadRequest, ErrCodeMarketBadHistory, "thiếu symbol (ví dụ: ?symbol=SI5COF27&resolution=15m)")
		return
	}
	resolution := strings.TrimSpace(r.URL.Query().Get("resolution"))
	if resolution == "" {
		resolution = "15m"
	}
	// Fail-fast ở edge (không phụ thuộc provider validate): ngoài bộ web →
	// 400 kèm valid list.
	if _, err := marketdata.ParseResolution(resolution); err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeMarketBadHistory, err.Error())
		return
	}
	limit := 0
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			WriteError(w, http.StatusBadRequest, ErrCodeMarketBadHistory, "limit phải là số nguyên")
			return
		}
		limit = n
	}
	// 07-34 — con trỏ phân trang `to` (unix giây, optional; 0/vắng ⇒ now ở
	// provider). SACT lờ `from` nên endpoint không nhận from.
	var to int64
	if raw := strings.TrimSpace(r.URL.Query().Get("to")); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || n < 0 {
			WriteError(w, http.StatusBadRequest, ErrCodeMarketBadHistory, "to phải là unix giây (số nguyên ≥ 0)")
			return
		}
		to = n
	}
	candles, err := h.provider.HistoryPage(r.Context(), symbol, resolution, to, limit)
	if err != nil {
		switch {
		case err == persistence.ErrQuoteNotFound:
			WriteError(w, http.StatusNotFound, ErrCodeMarketNotFound, "chưa có dữ liệu cho mã "+symbol)
		case strings.Contains(err.Error(), marketdata.ErrBadResolution.Error()):
			WriteError(w, http.StatusBadRequest, ErrCodeMarketBadHistory, err.Error())
		default:
			// 07-26: log lý do nguồn hỏng (kèm s= của upstream trong err) để
			// phân biệt "sai symbol / upstream no_data" với bug mapping mà
			// không cần gọi tay upstream. Không log token/secret/URL.
			log.Printf("market history: symbol=%s resolution=%s lỗi nguồn: %v", symbol, resolution, err)
			WriteError(w, http.StatusBadGateway, ErrCodeMarketHistoryUpstream, "nguồn nến tạm hỏng, thử lại sau")
		}
		return
	}
	out := make([]marketCandleDTO, 0, len(candles))
	for _, c := range candles {
		out = append(out, toMarketCandleDTO(c))
	}
	WriteSuccess(w, out)
}
