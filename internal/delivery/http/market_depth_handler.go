package http

// =============================================================================
// 07-27 — Sổ lệnh depth đa-level cho nhà đầu tư.
//
//   GET /api/v1/trading/market/depth?symbol=SI5COF27&levels=10
//     → {symbol, bids:[{price,size}], asks:[{price,size}], spread, mid}
//       (giá/size là chuỗi decimal — cùng quy ước marketQuoteDTO, không bao
//       giờ số JSON thô).
//
// Nguồn: `marketdata.DepthProvider` (SACTSource cache depth từ WS, mock
// deterministic; pg KHÔNG implement — route 404/vắng đúng như history).
// Chưa có WS data → 404 `ERR_MARKET_002` — KHÔNG bịa levels (khác history:
// cache trống là "chưa có", không phải "mã sai", nhưng cùng một mã lỗi vì
// caller chỉ cần biết "chưa có dữ liệu cho mã này").
//
// XÁC THỰC: cùng authorize Bearer investor như MarketHandler/HistoryHandler
// (copy có chủ ý, không viết auth mới). levels clamp 1..20 (NormalizeLevels).
// Upstream hỏng → 502 `ERR_MARKET_004`.
// =============================================================================

import (
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/infrastructure/marketdata"
	"fcom-trading-platform/internal/infrastructure/persistence"
	"fcom-trading-platform/internal/infrastructure/security"
)

// ErrCodeMarketBadDepth — thiếu symbol / levels không phải số. → 400
const ErrCodeMarketBadDepth = "ERR_MARKET_005"

// MarketDepthHandler phục vụ sổ lệnh depth đa-level.
type MarketDepthHandler struct {
	provider marketdata.DepthProvider
	issuer   *security.TokenIssuer
}

// NewMarketDepthHandler khởi tạo handler với nguồn depth + issuer sẵn có.
func NewMarketDepthHandler(provider marketdata.DepthProvider, issuer *security.TokenIssuer) *MarketDepthHandler {
	return &MarketDepthHandler{provider: provider, issuer: issuer}
}

// Register gắn route depth. Yêu cầu Bearer (kiểm trong handler vì middleware
// chung chỉ bảo vệ prefix `/api/v1/backoffice/*`) — cùng posture /quotes.
func (h *MarketDepthHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/trading/market/depth", h.GetDepth)
}

// --- DTO --------------------------------------------------------------------

// marketDepthLevelDTO một mức giá: tiền là chuỗi decimal (quy ước 09-24-FIX).
type marketDepthLevelDTO struct {
	Price string `json:"price"`
	Size  string `json:"size"`
}

// marketDepthDTO sổ một mã: spread/mid chỉ có khi đủ 2 bên (omitted khi không
// tính được — KHÔNG ghi "0" vì đó là khẳng định sai).
type marketDepthDTO struct {
	Symbol string                `json:"symbol"`
	Bids   []marketDepthLevelDTO `json:"bids"`
	Asks   []marketDepthLevelDTO `json:"asks"`
	Spread string                `json:"spread,omitempty"`
	Mid    string                `json:"mid,omitempty"`
}

func toMarketDepthDTO(book marketdata.DepthBook) marketDepthDTO {
	bids := make([]marketDepthLevelDTO, 0, len(book.Bids))
	for _, l := range book.Bids {
		bids = append(bids, marketDepthLevelDTO{Price: l.Price.String(), Size: l.Size.String()})
	}
	asks := make([]marketDepthLevelDTO, 0, len(book.Asks))
	for _, l := range book.Asks {
		asks = append(asks, marketDepthLevelDTO{Price: l.Price.String(), Size: l.Size.String()})
	}
	dto := marketDepthDTO{Symbol: book.Symbol, Bids: bids, Asks: asks}
	if len(book.Bids) > 0 && len(book.Asks) > 0 {
		spread := book.Asks[0].Price.Sub(book.Bids[0].Price)
		mid := book.Bids[0].Price.Add(book.Asks[0].Price).DivRound(decimal.NewFromInt(2), 4)
		dto.Spread = spread.String()
		dto.Mid = mid.String()
	}
	return dto
}

// --- Handler ------------------------------------------------------------------

// authorize: cùng posture MarketHandler/HistoryHandler (copy có chủ ý — 07-24
// đã chọn cách này để mỗi plan không sửa file của plan trước).
func (h *MarketDepthHandler) authorize(w http.ResponseWriter, r *http.Request) bool {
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

// GetDepth trả sổ depth đa-level của một mã.
func (h *MarketDepthHandler) GetDepth(w http.ResponseWriter, r *http.Request) {
	if !h.authorize(w, r) {
		return
	}
	symbol := strings.TrimSpace(r.URL.Query().Get("symbol"))
	if symbol == "" {
		WriteError(w, http.StatusBadRequest, ErrCodeMarketBadDepth, "thiếu symbol (ví dụ: ?symbol=SI5COF27&levels=10)")
		return
	}
	levels := 0
	if raw := strings.TrimSpace(r.URL.Query().Get("levels")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			WriteError(w, http.StatusBadRequest, ErrCodeMarketBadDepth, "levels phải là số nguyên (1..20)")
			return
		}
		levels = n
	}
	book, err := h.provider.Depth(r.Context(), symbol, levels)
	if err != nil {
		switch {
		case err == persistence.ErrQuoteNotFound, err == marketdata.ErrNoDepthData:
			WriteError(w, http.StatusNotFound, ErrCodeMarketNotFound, "chưa có dữ liệu depth cho mã "+symbol)
		default:
			// Giữ cùng bài học 07-26: log lý do (kèm sentinel của nguồn) để
			// phân biệt "chưa có data" với bug mapping. Không log token/URL.
			log.Printf("market depth: symbol=%s levels=%d lỗi nguồn: %v", symbol, levels, err)
			WriteError(w, http.StatusBadGateway, ErrCodeMarketHistoryUpstream, "nguồn depth tạm hỏng, thử lại sau")
		}
		return
	}
	WriteSuccess(w, toMarketDepthDTO(book))
}
