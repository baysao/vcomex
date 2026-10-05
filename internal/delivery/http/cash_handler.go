package http

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	appsec "fcom-trading-platform/internal/security"
)

// Mã lỗi nghiệp vụ theo convention `ERR_<MIỀN>_NNN`.
const (
	// ErrCodeCashValidation — đầu vào sai (ID/amount/mã/trạng thái). → 400
	ErrCodeCashValidation = "ERR_CASH_001"
	// ErrCodeCashNotFound — không tìm thấy giao dịch/số dư. → 404
	ErrCodeCashNotFound = "ERR_CASH_002"
	// ErrCodeCashBusinessRule — sai quy luật chuyển trạng thái, xung đột
	// version. → 422
	ErrCodeCashBusinessRule = "ERR_CASH_003"
)

// CashHandler phục vụ các endpoint Backoffice tiền mặt (09-23).
//
// Mọi response qua envelope §1.3. Tiền vào là decimal string (Rule #1),
// tiền ra là string 4 chữ số thập phân để UI căn `tabular-nums`.
type CashHandler struct {
	repo port.CashRepository
}

// NewCashHandler khởi tạo handler với CashRepository (RAM hoặc PG).
func NewCashHandler(repo port.CashRepository) *CashHandler {
	return &CashHandler{repo: repo}
}

// Register gắn route tiền mặt vào mux.
//
// Segment literal (`balances`, `transactions`, `position-cost`) đăng ký trước
// wildcard theo đúng thứ tự ưu tiên của Go 1.22 — literal luôn thắng nên
// không có tranh chấp như `products` vs `{id}` ở loan.
func (h *CashHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/backoffice/cash/balances/{subAccountNo}", h.GetBalance)
	mux.HandleFunc("GET /api/v1/backoffice/cash/transactions", h.ListTransactions)
	mux.HandleFunc("POST /api/v1/backoffice/cash/transactions", h.CreateTransaction)
	mux.HandleFunc("GET /api/v1/backoffice/cash/transactions/{transId}", h.GetTransaction)
	mux.HandleFunc("PUT /api/v1/backoffice/cash/transactions/{transId}/status", h.UpdateTransactionStatus)
	mux.HandleFunc("GET /api/v1/backoffice/cash/position-cost/{subAccountNo}/{contractCode}", h.GetPositionCostBasis)
	mux.HandleFunc("PUT /api/v1/backoffice/cash/position-cost/{subAccountNo}/{contractCode}", h.UpdatePositionCostBasis)
}

// --- DTO (tiền ra luôn string 4 chữ số) --------------------------------------

type cashTransactionResponse struct {
	TransID       int64  `json:"trans_id"`
	SubAccountNo  string `json:"sub_account_no"`
	TransCode     string `json:"trans_code"`
	Status        string `json:"status"`
	Amount        string `json:"amount"`
	FeeAmount     string `json:"fee_amount"`
	BeforeBalance string `json:"before_balance"`
	AfterBalance  string `json:"after_balance"`
	MakerID       string `json:"maker_id"`
	CheckerID     string `json:"checker_id,omitempty"`
	Description   string `json:"description,omitempty"`
	RejectReason  string `json:"reject_reason,omitempty"`
	CreatedAt     string `json:"created_at"`
	ApprovedAt    string `json:"approved_at,omitempty"`
	RejectedAt    string `json:"rejected_at,omitempty"`
}

type cashBalanceResponse struct {
	SubAccountNo          string `json:"sub_account_no"`
	TVKDBalance           string `json:"tvkd_balance"`
	MXVBalance            string `json:"mxv_balance"`
	PendingDepositMargin  string `json:"pending_deposit_margin"`
	PendingWithdrawalTVKD string `json:"pending_withdrawal_tvkd"`
	PendingWithdrawalMXV  string `json:"pending_withdrawal_mxv"`
	PendingWithdrawalNH   string `json:"pending_withdrawal_nh"`
	UsableBalanceTVKD     string `json:"usable_balance_tvkd"`
	UsableBalanceMXV      string `json:"usable_balance_mxv"`
	VersionID             int32  `json:"version_id"`
}

type positionCostResponse struct {
	CostBasisID  int64  `json:"cost_basis_id"`
	SubAccountNo string `json:"sub_account_no"`
	ContractCode string `json:"contract_code"`
	LongQty      int32  `json:"long_qty"`
	ShortQty     int32  `json:"short_qty"`
	AvgLongCost  string `json:"avg_long_cost"`
	AvgShortCost string `json:"avg_short_cost"`
	VersionID    int32  `json:"version_id"`
}

func money4(d decimal.Decimal) string { return d.StringFixed(4) }

func toCashTxResponse(t *entity.CashTransaction) cashTransactionResponse {
	out := cashTransactionResponse{
		TransID:       t.TransID,
		SubAccountNo:  t.SubAccountNo,
		TransCode:     string(t.TransCode),
		Status:        string(t.Status),
		Amount:        money4(t.Amount),
		FeeAmount:     money4(t.FeeAmount),
		BeforeBalance: money4(t.BeforeBalance),
		AfterBalance:  money4(t.AfterBalance),
		MakerID:       t.MakerID,
		Description:   t.Description,
		RejectReason:  t.RejectReason,
		CreatedAt:     t.CreatedAt.UTC().Format("2006-01-02T15:04:05Z07:00"),
	}
	if t.CheckerID != nil {
		out.CheckerID = *t.CheckerID
	}
	if t.ApprovedAt != nil {
		out.ApprovedAt = formatOptionalTime(t.ApprovedAt)
	}
	if t.RejectedAt != nil {
		out.RejectedAt = formatOptionalTime(t.RejectedAt)
	}
	return out
}

func toCashBalanceResponse(b *entity.CashBalance) cashBalanceResponse {
	return cashBalanceResponse{
		SubAccountNo:          b.SubAccountNo,
		TVKDBalance:           money4(b.TVKDBalance),
		MXVBalance:            money4(b.MXVBalance),
		PendingDepositMargin:  money4(b.PendingDepositMargin),
		PendingWithdrawalTVKD: money4(b.PendingWithdrawalTVKD),
		PendingWithdrawalMXV:  money4(b.PendingWithdrawalMXV),
		PendingWithdrawalNH:   money4(b.PendingWithdrawalNH),
		UsableBalanceTVKD:     money4(b.UsableBalanceTVKD),
		UsableBalanceMXV:      money4(b.UsableBalanceMXV),
		VersionID:             b.VersionID,
	}
}

func toPositionCostResponse(c *entity.PositionCostBasis) positionCostResponse {
	return positionCostResponse{
		CostBasisID:  c.CostBasisID,
		SubAccountNo: c.SubAccountNo,
		ContractCode: c.ContractCode,
		LongQty:      c.LongQty,
		ShortQty:     c.ShortQty,
		AvgLongCost:  money4(c.AvgLongCost),
		AvgShortCost: money4(c.AvgShortCost),
		VersionID:    c.VersionID,
	}
}

// --- helpers -----------------------------------------------------------------

func cashBadRequest(w http.ResponseWriter, msg string) {
	WriteError(w, http.StatusBadRequest, ErrCodeCashValidation, msg)
}

func cashNotFound(w http.ResponseWriter, msg string) {
	WriteError(w, http.StatusNotFound, ErrCodeCashNotFound, msg)
}

func cashBusinessRule(w http.ResponseWriter, msg string) {
	WriteError(w, http.StatusUnprocessableEntity, ErrCodeCashBusinessRule, msg)
}

// pathSubAccountNo trích + whitelist định danh tiểu khoản trong path.
// ValidateID chỉ cho [A-Za-z0-9_-] nên "../", "/", ".." traversal bị chặn ở đây.
func pathSubAccountNo(w http.ResponseWriter, r *http.Request, key string) (string, bool) {
	v := strings.TrimSpace(r.PathValue(key))
	if err := appsec.ValidateID(v); err != nil {
		cashBadRequest(w, key+" trong path không hợp lệ: "+err.Error())
		return "", false
	}
	return v, true
}

func pathTransID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	raw := strings.TrimSpace(r.PathValue("transId"))
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		cashBadRequest(w, "transId trong path không hợp lệ: phải là số nguyên dương")
		return 0, false
	}
	return id, true
}

func queryPageLimit(r *http.Request) (page, limit int) {
	page, limit = 1, defaultPageSize
	if v := strings.TrimSpace(r.URL.Query().Get("page")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			page = n
		}
	}
	if v := strings.TrimSpace(r.URL.Query().Get("limit")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	if limit > maxPageSize {
		limit = maxPageSize
	}
	return page, limit
}

// --- handlers -----------------------------------------------------------------

// GetBalance trả số dư tiền của một tiểu khoản.
func (h *CashHandler) GetBalance(w http.ResponseWriter, r *http.Request) {
	subNo, ok := pathSubAccountNo(w, r, "subAccountNo")
	if !ok {
		return
	}
	b, err := h.repo.GetBalance(r.Context(), subNo)
	if err != nil {
		cashNotFound(w, "không tìm thấy số dư: "+err.Error())
		return
	}
	WriteSuccess(w, toCashBalanceResponse(b))
}

type createTransactionRequest struct {
	SubAccountNo       string `json:"sub_account_no"`
	TransCode          string `json:"trans_code"`
	Amount             string `json:"amount"`
	FeeAmount          string `json:"fee_amount"`
	BeforeBalance      string `json:"before_balance"`
	AfterBalance       string `json:"after_balance"`
	BeneficiaryAccount string `json:"beneficiary_account"`
	BeneficiaryBank    string `json:"beneficiary_bank"`
	BeneficiaryName    string `json:"beneficiary_name"`
	MakerID            string `json:"maker_id"`
	Description        string `json:"description"`
}

// CreateTransaction ghi một bút toán tiền mới.
func (h *CashHandler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	var req createTransactionRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if err := appsec.ValidateID(strings.TrimSpace(req.SubAccountNo)); err != nil {
		cashBadRequest(w, "sub_account_no không hợp lệ: "+err.Error())
		return
	}
	if strings.TrimSpace(req.MakerID) == "" {
		cashBadRequest(w, "maker_id là bắt buộc (audit trail tài chính)")
		return
	}
	amount, err := appsec.ValidateAmount(req.Amount)
	if err != nil {
		cashBadRequest(w, "amount "+err.Error())
		return
	}
	tx := &entity.CashTransaction{
		SubAccountNo:       strings.TrimSpace(req.SubAccountNo),
		TransCode:          entity.TransCode(strings.TrimSpace(req.TransCode)),
		Status:             entity.TransStatusPending,
		Amount:             amount,
		BeneficiaryAccount: appsec.SanitizeText(req.BeneficiaryAccount, appsec.MaxFreeTextLen),
		BeneficiaryBank:    appsec.SanitizeText(req.BeneficiaryBank, appsec.MaxFreeTextLen),
		BeneficiaryName:    appsec.SanitizeText(req.BeneficiaryName, appsec.MaxFreeTextLen),
		MakerID:            strings.TrimSpace(req.MakerID),
		Description:        appsec.SanitizeText(req.Description, appsec.MaxFreeTextLen),
	}
	if v := strings.TrimSpace(req.FeeAmount); v != "" {
		d, err := appsec.ValidateAmount(v)
		if err != nil {
			cashBadRequest(w, "fee_amount "+err.Error())
			return
		}
		tx.FeeAmount = d
	}
	if v := strings.TrimSpace(req.BeforeBalance); v != "" {
		d, err := appsec.ValidateAmount(v)
		if err != nil {
			cashBadRequest(w, "before_balance "+err.Error())
			return
		}
		tx.BeforeBalance = d
	}
	if v := strings.TrimSpace(req.AfterBalance); v != "" {
		d, err := appsec.ValidateAmount(v)
		if err != nil {
			cashBadRequest(w, "after_balance "+err.Error())
			return
		}
		tx.AfterBalance = d
	}
	if err := tx.Validate(); err != nil {
		cashBadRequest(w, "giao dịch không hợp lệ: "+err.Error())
		return
	}
	if err := h.repo.CreateTransaction(r.Context(), tx); err != nil {
		cashBusinessRule(w, "không ghi được giao dịch: "+err.Error())
		return
	}
	WriteCreated(w, toCashTxResponse(tx))
}

// GetTransaction đọc một bút toán theo ID.
func (h *CashHandler) GetTransaction(w http.ResponseWriter, r *http.Request) {
	id, ok := pathTransID(w, r)
	if !ok {
		return
	}
	t, err := h.repo.GetTransaction(r.Context(), id)
	if err != nil {
		cashNotFound(w, "không tìm thấy giao dịch")
		return
	}
	WriteSuccess(w, toCashTxResponse(t))
}

// ListTransactions liệt kê giao dịch có lọc + phân trang, trả tổng khớp lọc.
func (h *CashHandler) ListTransactions(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := port.CashFilter{SubAccountNo: strings.TrimSpace(q.Get("sub_account_no"))}
	if v := strings.TrimSpace(q.Get("trans_code")); v != "" {
		filter.TransCode = entity.TransCode(v)
	}
	if v := strings.TrimSpace(q.Get("status")); v != "" {
		switch entity.TransStatus(v) {
		case entity.TransStatusPending, entity.TransStatusPendingApproval,
			entity.TransStatusApproved, entity.TransStatusRejected,
			entity.TransStatusCompleted:
			filter.Status = entity.TransStatus(v)
		default:
			cashBadRequest(w, "status không hợp lệ")
			return
		}
	}
	page, limit := queryPageLimit(r)
	filter.Limit = limit
	filter.Offset = (page - 1) * limit

	list, total, err := h.repo.ListTransactions(r.Context(), filter)
	if err != nil {
		cashBusinessRule(w, "không liệt kê được giao dịch: "+err.Error())
		return
	}
	out := make([]cashTransactionResponse, 0, len(list))
	for _, t := range list {
		out = append(out, toCashTxResponse(t))
	}
	WritePaged(w, out, NewMeta(page, limit, total))
}

type updateTransactionStatusRequest struct {
	Status       string `json:"status"`
	CheckerID    string `json:"checker_id"`
	RejectReason string `json:"reject_reason"`
}

// UpdateTransactionStatus duyệt/từ chối/hoàn tất một giao dịch.
func (h *CashHandler) UpdateTransactionStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := pathTransID(w, r)
	if !ok {
		return
	}
	var req updateTransactionStatusRequest
	if !decodeBody(w, r, &req) {
		return
	}
	var status entity.TransStatus
	switch entity.TransStatus(strings.TrimSpace(req.Status)) {
	case entity.TransStatusApproved, entity.TransStatusRejected, entity.TransStatusCompleted:
		status = entity.TransStatus(strings.TrimSpace(req.Status))
	default:
		cashBadRequest(w, "status không hợp lệ (chỉ nhận APPROVED/REJECTED/COMPLETED)")
		return
	}
	checkerID := strings.TrimSpace(req.CheckerID)
	if checkerID == "" {
		checkerID = actorFrom(r).UserID
	}
	if err := appsec.ValidateID(checkerID); err != nil {
		cashBadRequest(w, "checker_id không hợp lệ (bắt buộc): "+err.Error())
		return
	}
	if err := h.repo.UpdateTransactionStatus(r.Context(), id, status, checkerID,
		appsec.SanitizeText(req.RejectReason, appsec.MaxFreeTextLen)); err != nil {
		msg := err.Error()
		if strings.Contains(msg, "invalid status transition") {
			cashBusinessRule(w, msg)
			return
		}
		if strings.Contains(msg, "not found") {
			cashNotFound(w, "không tìm thấy giao dịch")
			return
		}
		cashBusinessRule(w, msg)
		return
	}
	t, err := h.repo.GetTransaction(r.Context(), id)
	if err != nil {
		cashNotFound(w, "không tìm thấy giao dịch")
		return
	}
	WriteSuccess(w, toCashTxResponse(t))
}

// GetPositionCostBasis đọc giá vốn vị thế của một cặp (tiểu khoản, hợp đồng).
func (h *CashHandler) GetPositionCostBasis(w http.ResponseWriter, r *http.Request) {
	subNo, ok := pathSubAccountNo(w, r, "subAccountNo")
	if !ok {
		return
	}
	contract, ok := pathSubAccountNo(w, r, "contractCode")
	if !ok {
		return
	}
	c, err := h.repo.GetPositionCostBasis(r.Context(), subNo, contract)
	if err != nil {
		cashNotFound(w, "không tìm thấy giá vốn: "+err.Error())
		return
	}
	WriteSuccess(w, toPositionCostResponse(c))
}

type updatePositionCostRequest struct {
	LongQty      int32  `json:"long_qty"`
	ShortQty     int32  `json:"short_qty"`
	AvgLongCost  string `json:"avg_long_cost"`
	AvgShortCost string `json:"avg_short_cost"`
	VersionID    int32  `json:"version_id"`
}

// UpdatePositionCostBasis cập nhật giá vốn (DC05) với khóa lạc quan.
func (h *CashHandler) UpdatePositionCostBasis(w http.ResponseWriter, r *http.Request) {
	subNo, ok := pathSubAccountNo(w, r, "subAccountNo")
	if !ok {
		return
	}
	contract, ok := pathSubAccountNo(w, r, "contractCode")
	if !ok {
		return
	}
	var req updatePositionCostRequest
	if !decodeBody(w, r, &req) {
		return
	}
	cost := &entity.PositionCostBasis{
		SubAccountNo: subNo,
		ContractCode: contract,
		LongQty:      req.LongQty,
		ShortQty:     req.ShortQty,
		VersionID:    req.VersionID,
	}
	var err error
	if v := strings.TrimSpace(req.AvgLongCost); v != "" {
		if cost.AvgLongCost, err = appsec.ValidateAmount(v); err != nil {
			cashBadRequest(w, "avg_long_cost "+err.Error())
			return
		}
	}
	if v := strings.TrimSpace(req.AvgShortCost); v != "" {
		if cost.AvgShortCost, err = appsec.ValidateAmount(v); err != nil {
			cashBadRequest(w, "avg_short_cost "+err.Error())
			return
		}
	}
	if err := h.repo.UpdatePositionCostBasis(r.Context(), cost); err != nil {
		if strings.Contains(err.Error(), "optimistic lock") {
			cashBusinessRule(w, "xung đột version giá vốn: "+err.Error())
			return
		}
		cashBusinessRule(w, "không cập nhật được giá vốn: "+err.Error())
		return
	}
	WriteSuccess(w, toPositionCostResponse(cost))
}
