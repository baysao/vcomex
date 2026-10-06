package http

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/security"
)

// ---------------------------------------------------------------------------
// 07-18 — API ĐỌC cho nhà đầu tư: sao kê tiền, ngân hàng đã đăng ký, lịch sử đặt
// lệnh, lịch sử khớp lệnh.
//
// Phần này là phần RẺ VÀ AN TOÀN của side-track: chỉ đọc, không tiền, không lệnh.
// Mọi route đi qua `authorizeInvestor` — **cùng hàm** với API đặt lệnh của 07-17, không
// tự viết bản kiểm tra thứ hai (xem ghi chú ở `investor_guard.go`).
//
// Mã lỗi dùng chung `ERR_TRADE_*` của 07-17: đây là cùng một cổng phía nhà đầu tư,
// tách prefix chỉ sinh thêm một bộ từ vựng cùng tồn tại.
//
// DTO: MỌI field tiền là **decimal string** (Rule #1 + envelope §1.3). Web parse một
// lần ở `reportApi.ts`.
//
// Dùng `money4()` (đã có sẵn ở `cash_handler.go`) chứ KHÔNG dùng `decimal.String()`:
// `String()` bỏ chữ số 0 cuối ⇒ `500000000.0000` ra `"500000000"` — mất scale, và
// client tưởng là số nguyên. Đây đúng là bẫy đã sửa ở 09-24; test
// `TestTradingRead_TienLaString` khẳng định giá trị LITERAL nên bắt được ngay.
// ---------------------------------------------------------------------------

const (
	defaultReportLimit = 50
	maxReportLimit     = 200
)

// InvestorReportStore là đúng những gì handler cần. Gom một chỗ để test dùng một
// fake duy nhất, thay vì 4 dependency rời rạc.
type InvestorReportStore interface {
	ListCashStatements(ctx context.Context, subAccountNo string, limit, offset int) ([]*entity.CashTransaction, int, error)
	ListOrders(ctx context.Context, filter port.OrderFilter) ([]*entity.BrokerOrder, int, error)
	ListMatches(ctx context.Context, subAccountNo string, limit int) ([]*entity.OrderMatch, error)
	GetBankAccountsByCustomerID(ctx context.Context, customerID string) ([]*entity.CustomerBankAccount, error)
	// 07-19: vị thế đọc từ bảng `positions`. Không có trường P&L ở đây — xem
	// `OpenPosition` để biết vì sao thiếu hệ số nhân thì không được trả số bịa.
	ListPositions(ctx context.Context, subAccountNo string) ([]*entity.OpenPosition, error)
}

type TradingReadHandler struct {
	store     InvestorReportStore
	ownership port.InvestorOwnershipPort
	issuer    *security.TokenIssuer
}

func NewTradingReadHandler(store InvestorReportStore, ownership port.InvestorOwnershipPort, issuer *security.TokenIssuer) *TradingReadHandler {
	return &TradingReadHandler{store: store, ownership: ownership, issuer: issuer}
}

func (h *TradingReadHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/trading/reports/cash-statement", h.CashStatement)
	mux.HandleFunc("GET /api/v1/trading/reports/bank-accounts", h.BankAccounts)
	mux.HandleFunc("GET /api/v1/trading/reports/orders", h.OrderHistory)
	mux.HandleFunc("GET /api/v1/trading/reports/trades", h.TradeHistory)
	// 07-19: vị thế đang mở.
	mux.HandleFunc("GET /api/v1/trading/reports/positions", h.Positions)
}

// subFromQuery lấy `sub_account_no` từ query string. Route đọc không có body, nên
// dùng `subAccountNo` chỉ để tái dùng đúng hàm guard — không phải DTO JSON.
func subFromQuery(r *http.Request) (subAccountNo, error) {
	sub := strings.TrimSpace(r.URL.Query().Get("sub_account_no"))
	if sub == "" {
		return subAccountNo{}, errMissingSub
	}
	return subAccountNo{SubAccountNo: sub}, nil
}

var errMissingSub = errors.New("thiếu sub_account_no")

// paging đọc limit/offset. Offset âm hoặc limit vượt trần ⇒ lỗi tường minh thay vì
// âm thầm sửa — client hiển thị sai thì do chính nó, báo rõ hơn.
func paging(q url.Values) (limit, offset int, err error) {
	limit = defaultReportLimit
	if v := strings.TrimSpace(q.Get("limit")); v != "" {
		n, cerr := strconv.Atoi(v)
		if cerr != nil || n <= 0 {
			return 0, 0, errors.New("limit phải là số nguyên dương")
		}
		if n > maxReportLimit {
			return 0, 0, errors.New("limit vượt trần " + strconv.Itoa(maxReportLimit))
		}
		limit = n
	}
	if v := strings.TrimSpace(q.Get("offset")); v != "" {
		n, cerr := strconv.Atoi(v)
		if cerr != nil || n < 0 {
			return 0, 0, errors.New("offset phải là số nguyên không âm")
		}
		offset = n
	}
	return limit, offset, nil
}

// --- DTO: tiền LUÔN là string -----------------------------------------------

type cashStatementDTO struct {
	TransactionID     string `json:"transaction_id"`
	OccurredAt        string `json:"occurred_at"`
	TransactionType   string `json:"transaction_type"`
	Description       string `json:"description,omitempty"`
	AmountVND         string `json:"amount_vnd"`
	FeeVND            string `json:"fee_vnd"`
	RunningBalanceVND string `json:"running_balance_vnd"`
	ReferenceNo       string `json:"reference_no,omitempty"`
}

type bankAccountDTO struct {
	AccountNumber string `json:"account_number"`
	AccountHolder string `json:"account_holder"`
	BankCode      string `json:"bank_code"`
	BankName      string `json:"bank_name"`
	IsDefault     bool   `json:"is_default"`
}

type orderHistoryDTO struct {
	OrderID      string `json:"order_id"`
	PlacedAt     string `json:"placed_at"`
	ContractCode string `json:"contract_code"`
	Side         string `json:"side"`
	OrderType    string `json:"order_type"`
	Price        string `json:"price"`
	Quantity     int32  `json:"quantity"`
	Status       string `json:"status"`
	TimeInForce  string `json:"time_in_force"`
	RejectReason string `json:"reject_reason,omitempty"`
}

type tradeHistoryDTO struct {
	MatchID      string `json:"match_id"`
	OrderID      string `json:"order_id"`
	MatchedAt    string `json:"matched_at"`
	ContractCode string `json:"contract_code"`
	Side         string `json:"side"`
	Price        string `json:"price"`
	Quantity     int32  `json:"quantity"`
	// FeeVND là MỘT cột phí duy nhất: bảng `order_matches` chỉ có `fee`, không tách
	// được phí MXV và phí môi giới. Trước đây UI hiện hai cột `mxvFeeVND`/
	// `brokerFeeVND` lấy từ `MOCK_EXECUTIONS` — tách phí đó là bịa số. Đã bỏ
	// (07-18), thay bằng một cột và nhãn nói rõ chưa tách.
	FeeVND string `json:"fee_vnd"`
	// NetValueUSD = price × quantity, tính bằng decimal ở server rồi mới ra string.
	// Không để client tự nhân `number` — mất chữ số thập phân ở biên hiển thị.
	NetValueUSD string `json:"net_value_usd"`
}

type reportPage struct {
	Total  int `json:"total"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

// --- Handlers ----------------------------------------------------------------

func (h *TradingReadHandler) CashStatement(w http.ResponseWriter, r *http.Request) {
	body, err := subFromQuery(r)
	if err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, err.Error())
		return
	}
	ic, ok := authorizeInvestor(w, r, h.ownership, h.issuer, body)
	if !ok {
		return
	}
	limit, offset, err := paging(r.URL.Query())
	if err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, err.Error())
		return
	}
	rows, total, err := h.store.ListCashStatements(r.Context(), ic.SubNo, limit, offset)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, ErrCodeTradeValidation, "không đọc được sao kê tiền")
		return
	}
	out := make([]cashStatementDTO, 0, len(rows))
	for _, tx := range rows {
		dto := cashStatementDTO{
			TransactionID:     strconv.FormatInt(tx.TransID, 10),
			OccurredAt:        tx.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
			TransactionType:   string(tx.TransCode),
			Description:       tx.Description,
			AmountVND:         money4(tx.Amount),
			FeeVND:            money4(tx.FeeAmount),
			RunningBalanceVND: money4(tx.AfterBalance),
		}
		if tx.MakerID != "" {
			dto.ReferenceNo = tx.MakerID
		}
		out = append(out, dto)
	}
	WriteSuccess(w, map[string]any{"items": out, "page": reportPage{Total: total, Limit: limit, Offset: offset}})
}

func (h *TradingReadHandler) BankAccounts(w http.ResponseWriter, r *http.Request) {
	body, err := subFromQuery(r)
	if err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, err.Error())
		return
	}
	ic, ok := authorizeInvestor(w, r, h.ownership, h.issuer, body)
	if !ok {
		return
	}
	// `customer_id` lấy từ CHÍNH lần tra quyền sở hữu ở guard — không tốn query thêm,
	// và không phải đoán từ tên tiểu khoản.
	rows, err := h.store.GetBankAccountsByCustomerID(r.Context(), ic.CustomerID)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, ErrCodeTradeValidation, "không đọc được tài khoản ngân hàng")
		return
	}
	out := make([]bankAccountDTO, 0, len(rows))
	for _, b := range rows {
		out = append(out, bankAccountDTO{
			AccountNumber: b.AccountNumber,
			AccountHolder: b.AccountHolder,
			BankCode:      b.BankCode,
			BankName:      b.BankName,
			IsDefault:     b.IsDefault,
		})
	}
	WriteSuccess(w, map[string]any{"items": out, "page": reportPage{Total: len(out), Limit: len(out), Offset: 0}})
}

func (h *TradingReadHandler) OrderHistory(w http.ResponseWriter, r *http.Request) {
	body, err := subFromQuery(r)
	if err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, err.Error())
		return
	}
	ic, ok := authorizeInvestor(w, r, h.ownership, h.issuer, body)
	if !ok {
		return
	}
	limit, offset, err := paging(r.URL.Query())
	if err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, err.Error())
		return
	}
	filter := port.OrderFilter{SubAccountNo: ic.SubNo, Limit: limit, Offset: offset}
	if v := strings.TrimSpace(r.URL.Query().Get("status")); v != "" {
		filter.Status = entity.OrderStatus(v)
	}
	rows, total, err := h.store.ListOrders(r.Context(), filter)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, ErrCodeTradeValidation, "không đọc được lịch sử đặt lệnh")
		return
	}
	out := make([]orderHistoryDTO, 0, len(rows))
	for _, o := range rows {
		dto := orderHistoryDTO{
			OrderID:      o.OrderID,
			PlacedAt:     o.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
			ContractCode: o.ContractCode,
			Side:         string(o.Side),
			OrderType:    string(o.OrderType),
			Price:        money4(o.Price),
			Quantity:     int32(o.Quantity),
			Status:       string(o.Status),
			TimeInForce:  string(o.TimeInForce),
		}
		if o.RejectReason != "" {
			dto.RejectReason = o.RejectReason
		}
		out = append(out, dto)
	}
	WriteSuccess(w, map[string]any{"items": out, "page": reportPage{Total: total, Limit: limit, Offset: offset}})
}

func (h *TradingReadHandler) TradeHistory(w http.ResponseWriter, r *http.Request) {
	body, err := subFromQuery(r)
	if err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, err.Error())
		return
	}
	ic, ok := authorizeInvestor(w, r, h.ownership, h.issuer, body)
	if !ok {
		return
	}
	limit, _, err := paging(r.URL.Query())
	if err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, err.Error())
		return
	}
	rows, err := h.store.ListMatches(r.Context(), ic.SubNo, limit)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, ErrCodeTradeValidation, "không đọc được lịch sử khớp lệnh")
		return
	}
	out := make([]tradeHistoryDTO, 0, len(rows))
	for _, m := range rows {
		// price × quantity bằng decimal, không phải float (Rule #1).
		notional := m.Price.Mul(decimal.NewFromInt(int64(m.Quantity)))
		out = append(out, tradeHistoryDTO{
			MatchID:      m.MatchID,
			OrderID:      m.OrderID,
			MatchedAt:    m.MatchedAt.UTC().Format("2006-01-02T15:04:05Z"),
			ContractCode: m.ContractCode,
			Side:         string(m.Side),
			Price:        money4(m.Price),
			Quantity:     m.Quantity,
			FeeVND:       money4(m.Fee),
			NetValueUSD:  money4(notional),
		})
	}
	// `ListMatches` có `limit` nhưng KHÔNG có total/offset (xem 07-18 Fact 11) ⇒
	// `total` bằng số dòng trả về, ghi rõ trong SUMMARY là giới hạn đã biết.
	WriteSuccess(w, map[string]any{"items": out, "page": reportPage{Total: len(out), Limit: limit, Offset: 0}})
}

// positionDTO là một vị thế đang mở, một phía một dòng.
//
// 07-19 (option-a): suy ra từ `order_matches`. **Không có trường P&L** — xem lý do ở
// `entity.OpenPosition`: `commodities.contract_size` rỗng nên thiếu hệ số nhân, và
// `CalculateUnrealizedPnL` nhân với hệ số đó. Trả P&L = 0 bây giờ là "khẳng định sai".
//
// `avg_cost_price` là giá vốn bình quân gia quyền, `total_fee_vnd` là tổng phí đã trả
// trên hợp đồng đó — cả hai đều là `numeric` trong DB nên trả string qua `money4`.
type positionDTO struct {
	ContractCode string `json:"contract_code"`
	Side         string `json:"side"` // BUY = long, SELL = short
	Quantity     int64  `json:"quantity"`
	AvgCostPrice string `json:"avg_cost_price"`
	TotalFeeVND  string `json:"total_fee_vnd"`
}

// Positions trả vị thế đang mở của tiểu khoản, đã qua guard sở hữu như mọi route khác.
func (h *TradingReadHandler) Positions(w http.ResponseWriter, r *http.Request) {
	body, err := subFromQuery(r)
	if err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, err.Error())
		return
	}
	ic, ok := authorizeInvestor(w, r, h.ownership, h.issuer, body)
	if !ok {
		return
	}
	rows, err := h.store.ListPositions(r.Context(), ic.SubNo)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, ErrCodeTradeValidation, "không đọc được vị thế đang mở")
		return
	}
	out := make([]positionDTO, 0, len(rows))
	for _, p := range rows {
		out = append(out, positionDTO{
			ContractCode: p.ContractCode,
			Side:         string(p.Side),
			Quantity:     p.OpenQuantity,
			AvgCostPrice: money4(p.AvgCostPrice),
			TotalFeeVND:  money4(p.TotalFeeVND),
		})
	}
	// Danh sách vị thế theo tiểu khoản thì ngắn, không phân trang: `total` = số dòng trả về.
	WriteSuccess(w, map[string]any{"items": out, "page": reportPage{Total: len(out), Limit: len(out), Offset: 0}})
}
