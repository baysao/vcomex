package http

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/persistence"
	appsec "fcom-trading-platform/internal/security"
)

// Mã lỗi nghiệp vụ theo convention `ERR_<MIEN>_NNN`.
const (
	// ErrCodeParamsValidation — đầu vào sai → 400
	ErrCodeParamsValidation = "ERR_PARAMS_001"
	// ErrCodeParamsNotFound — không tìm thấy → 404
	ErrCodeParamsNotFound = "ERR_PARAMS_002"
	// ErrCodeParamsConflict — optimistic lock → 409
	ErrCodeParamsConflict = "ERR_PARAMS_003"
	// ErrCodeParamsDrift — aggregate bị chặn do schema drift → 501
	ErrCodeParamsDrift = "ERR_PARAMS_004"
)

// ParamsHandler phục vụ nhóm tham số cấu hình (09-25 Task 4).
//
// Dùng THẲNG `persistence.ProductConfigRepository` chứ không qua service:
// `ProductConfigService` hiện chỉ có 4 method về approval-transaction, chưa có
// CRUD cho tham số. Bọc thêm một tầng service chỉ để pass-through là thừa (YAGNI).
//
// PHẠM VI CỐ Ý HẠP CHẾ — 3 aggregate KHÔNG có route:
// `commodities`, `contracts`, `account_types`. Chúng trả `errSchemaDrift` ở
// adapter vì `09_09` bị `CREATE TABLE IF NOT EXISTS` bỏ qua (xem 09-27-PLAN.md).
// Không tạo route cho aggregate chưa map được: UI sẽ nhận dữ liệu sai âm thầm,
// tệ hơn là không có route. `security/page.tsx` cũng vẫn để nguyên cho tới khi
// xác định được nguồn dữ liệu thật (PLAN Fact 9) — không dựng hàng giả.
//
// Để các màn `params/commodities` và `params/account-types` lên dữ liệu thật,
// phải gỡ blocker ở `09-27` trước.
type ParamsHandler struct {
	repo persistence.ProductConfigRepository
}

// NewParamsHandler khởi tạo handler với ProductConfigRepository.
func NewParamsHandler(repo persistence.ProductConfigRepository) *ParamsHandler {
	return &ParamsHandler{repo: repo}
}

// Register gắn route tham số vào mux. Segment literal trước wildcard.
func (h *ParamsHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/backoffice/params/system", h.ListSystemParams)
	mux.HandleFunc("GET /api/v1/backoffice/params/system/{key}", h.GetSystemParam)
	mux.HandleFunc("PUT /api/v1/backoffice/params/system/{key}", h.SaveSystemParam)

	mux.HandleFunc("GET /api/v1/backoffice/params/currency", h.ListFXRates)
	mux.HandleFunc("GET /api/v1/backoffice/params/currency/{code}", h.GetFXRate)
	mux.HandleFunc("PUT /api/v1/backoffice/params/currency/{code}", h.SaveFXRate)

	mux.HandleFunc("GET /api/v1/backoffice/params/members", h.ListTradingMembers)
	mux.HandleFunc("GET /api/v1/backoffice/params/members/{id}", h.GetTradingMember)
	mux.HandleFunc("PUT /api/v1/backoffice/params/members/{id}", h.SaveTradingMember)

	mux.HandleFunc("GET /api/v1/backoffice/params/margin-baskets", h.ListMarginBaskets)
	mux.HandleFunc("GET /api/v1/backoffice/params/margin-baskets/{id}", h.GetMarginBasket)
	mux.HandleFunc("PUT /api/v1/backoffice/params/margin-baskets/{id}", h.SaveMarginBasket)

	mux.HandleFunc("GET /api/v1/backoffice/params/limit-baskets", h.ListLimitBaskets)
	mux.HandleFunc("GET /api/v1/backoffice/params/limit-baskets/{id}", h.GetLimitBasket)
	mux.HandleFunc("PUT /api/v1/backoffice/params/limit-baskets/{id}", h.SaveLimitBasket)

	mux.HandleFunc("GET /api/v1/backoffice/params/fees", h.ListFeeSchedules)
	mux.HandleFunc("GET /api/v1/backoffice/params/fees/{id}", h.GetFeeSchedule)
	mux.HandleFunc("PUT /api/v1/backoffice/params/fees/{id}", h.SaveFeeSchedule)

	mux.HandleFunc("GET /api/v1/backoffice/params/approvals", h.ListPendingApprovals)
}

// ── System parameters ────────────────────────────────────────────────────────

func (h *ParamsHandler) ListSystemParams(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.ListSystemParams(r.Context())
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, list)
}

func (h *ParamsHandler) GetSystemParam(w http.ResponseWriter, r *http.Request) {
	p, err := h.repo.GetSystemParam(r.Context(), r.PathValue("key"))
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, p)
}

type saveSystemParamRequest struct {
	ParamValue  string `json:"param_value"`
	Description string `json:"description"`
	DataType    string `json:"data_type"`
	Category    string `json:"category"`
	MakerID     string `json:"maker_id"`
	VersionID   int64  `json:"version_id"`
}

func (h *ParamsHandler) SaveSystemParam(w http.ResponseWriter, r *http.Request) {
	var req saveSystemParamRequest
	if !decodeBody(w, r, &req) {
		return
	}
	key := r.PathValue("key")
	if err := appsec.ValidateID(key); err != nil {
		paramsBadRequest(w, "param_key không hợp lệ: "+err.Error())
		return
	}
	p, ok := loadOrNew(w, r, key, h.repo.GetSystemParam, func() *entity.SystemParameter {
		return &entity.SystemParameter{
			ParamKey: key,
			DataType: "STRING",
			Category: "SYSTEM",
		}
	})
	if !ok {
		return
	}
	isNew := p.VersionID == 0
	if !requireVersion(w, isNew, req.VersionID) {
		return
	}
	p.ParamValue = strings.TrimSpace(req.ParamValue)
	if req.Description != "" {
		p.Description = req.Description
	}
	if req.DataType != "" {
		p.DataType = req.DataType
	}
	if req.Category != "" {
		p.Category = req.Category
	}
	if req.MakerID != "" {
		p.MakerID = req.MakerID
	}
	p.VersionID = req.VersionID
	if err := h.repo.SaveSystemParam(r.Context(), p); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	if isNew {
		WriteCreated(w, p)
		return
	}
	WriteSuccess(w, p)
}

// ── FX rates ─────────────────────────────────────────────────────────────────

func (h *ParamsHandler) ListFXRates(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.ListFXRates(r.Context())
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, list)
}

func (h *ParamsHandler) GetFXRate(w http.ResponseWriter, r *http.Request) {
	f, err := h.repo.GetFXRate(r.Context(), r.PathValue("code"))
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, f)
}

type saveFXRateRequest struct {
	ExchangeRate  string `json:"exchange_rate"`
	BuyRate       string `json:"buy_rate"`
	SellRate      string `json:"sell_rate"`
	Status        string `json:"status"`
	MakerID       string `json:"maker_id"`
	VersionID     int64  `json:"version_id"`
	EffectiveDate string `json:"effective_date"`
}

// SaveFXRate áp chung quy tắc tiền của miền tham số: mọi tỷ giá là CHUỖI
// decimal 4 chữ số, parse bằng `decimal.NewFromString` (chấp nhận "1.2345").
// KHÔNG qua float (Rule #1) — `NewFromString` không tạo đường nào để lọt float.
func (h *ParamsHandler) SaveFXRate(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	if err := appsec.ValidateID(code); err != nil {
		paramsBadRequest(w, "currency_code không hợp lệ: "+err.Error())
		return
	}
	var req saveFXRateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	rate, ok := loadOrNew(w, r, code, h.repo.GetFXRate, func() *entity.CurrencyExchangeRate {
		return &entity.CurrencyExchangeRate{CurrencyCode: code, Status: "ACTIVE"}
	})
	if !ok {
		return
	}
	isNew := rate.VersionID == 0
	if !requireVersion(w, isNew, req.VersionID) {
		return
	}
	for _, f := range []struct {
		label string
		raw   string
		dst   *decimal.Decimal
	}{
		{"exchange_rate", req.ExchangeRate, &rate.ExchangeRate},
		{"buy_rate", req.BuyRate, &rate.BuyRate},
		{"sell_rate", req.SellRate, &rate.SellRate},
	} {
		if f.raw == "" {
			continue
		}
		d, perr := decimal.NewFromString(f.raw)
		if perr != nil {
			paramsBadRequest(w, f.label+" phải là số thập phân dạng chuỗi, ví dụ \"25400.0000\"")
			return
		}
		*f.dst = d
	}
	if req.Status != "" {
		rate.Status = req.Status
	}
	if req.MakerID != "" {
		rate.MakerID = req.MakerID
	}

	rate.VersionID = req.VersionID
	if err := h.repo.SaveFXRate(r.Context(), rate); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	if isNew {
		WriteCreated(w, rate)
		return
	}
	WriteSuccess(w, rate)
}

// ── Trading members ──────────────────────────────────────────────────────────

func (h *ParamsHandler) ListTradingMembers(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.ListTradingMembers(r.Context())
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, list)
}

func (h *ParamsHandler) GetTradingMember(w http.ResponseWriter, r *http.Request) {
	m, err := h.repo.GetTradingMember(r.Context(), r.PathValue("id"))
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, m)
}

type saveMemberRequest struct {
	MemberCode  string `json:"member_code"`
	MemberType  string `json:"member_type"`
	CompanyName string `json:"company_name"`
	Address     string `json:"address"`
	Phone       string `json:"phone"`
	Website     string `json:"website"`
	Status      string `json:"status"`
	MakerID     string `json:"maker_id"`
	VersionID   int64  `json:"version_id"`
}

func (h *ParamsHandler) SaveTradingMember(w http.ResponseWriter, r *http.Request) {
	var req saveMemberRequest
	if !decodeBody(w, r, &req) {
		return
	}
	mid := r.PathValue("id")
	m, ok := loadOrNew(w, r, mid, h.repo.GetTradingMember, func() *entity.TradingMember {
		return &entity.TradingMember{ID: mid}
	})
	if !ok {
		return
	}
	isNew := m.VersionID == 0
	if !requireVersion(w, isNew, req.VersionID) {
		return
	}
	if req.MemberCode != "" {
		m.MemberCode = req.MemberCode
	}
	if req.MemberType != "" {
		m.MemberType = req.MemberType
	}
	if req.CompanyName != "" {
		m.CompanyName = req.CompanyName
	}
	if req.Address != "" {
		m.Address = req.Address
	}
	if req.Phone != "" {
		m.Phone = req.Phone
	}
	if req.Website != "" {
		m.Website = req.Website
	}
	if req.Status != "" {
		m.Status = req.Status
	}
	if req.MakerID != "" {
		m.MakerID = req.MakerID
	}

	m.VersionID = req.VersionID
	if err := h.repo.SaveTradingMember(r.Context(), m); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	if isNew {
		WriteCreated(w, m)
		return
	}
	WriteSuccess(w, m)
}

// ── Margin ratio baskets ─────────────────────────────────────────────────────

func (h *ParamsHandler) ListMarginBaskets(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.ListMarginBaskets(r.Context())
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, list)
}

func (h *ParamsHandler) GetMarginBasket(w http.ResponseWriter, r *http.Request) {
	b, err := h.repo.GetMarginBasket(r.Context(), r.PathValue("id"))
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, b)
}

type saveMarginBasketRequest struct {
	BasketCode     string `json:"basket_code"`
	BasketName     string `json:"basket_name"`
	Nature         string `json:"nature"`
	Status         string `json:"status"`
	ApprovalStatus string `json:"approval_status"`
	MakerID        string `json:"maker_id"`
	VersionID      int64  `json:"version_id"`
}

func (h *ParamsHandler) SaveMarginBasket(w http.ResponseWriter, r *http.Request) {
	var req saveMarginBasketRequest
	if !decodeBody(w, r, &req) {
		return
	}
	bid := r.PathValue("id")
	b, ok := loadOrNew(w, r, bid, h.repo.GetMarginBasket, func() *entity.MarginRatioBasket {
		return &entity.MarginRatioBasket{ID: bid, Status: "ACTIVE", ApprovalStatus: "ACTIVE"}
	})
	if !ok {
		return
	}
	isNew := b.VersionID == 0
	if !requireVersion(w, isNew, req.VersionID) {
		return
	}
	if req.BasketCode != "" {
		b.BasketCode = req.BasketCode
	}
	if req.BasketName != "" {
		b.BasketName = req.BasketName
	}
	if req.Nature != "" {
		b.Nature = req.Nature
	}
	if req.Status != "" {
		b.Status = req.Status
	}
	if req.ApprovalStatus != "" {
		b.ApprovalStatus = req.ApprovalStatus
	}
	if req.MakerID != "" {
		b.MakerID = req.MakerID
	}

	b.VersionID = req.VersionID
	if err := h.repo.SaveMarginBasket(r.Context(), b); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	if isNew {
		WriteCreated(w, b)
		return
	}
	WriteSuccess(w, b)
}

// ── Position limit baskets ──────────────────────────────────────────────────

func (h *ParamsHandler) ListLimitBaskets(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.ListLimitBaskets(r.Context())
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, list)
}

func (h *ParamsHandler) GetLimitBasket(w http.ResponseWriter, r *http.Request) {
	b, err := h.repo.GetLimitBasket(r.Context(), r.PathValue("id"))
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, b)
}

type saveLimitBasketRequest struct {
	BasketCode     string `json:"basket_code"`
	BasketName     string `json:"basket_name"`
	Nature         string `json:"nature"`
	Status         string `json:"status"`
	ApprovalStatus string `json:"approval_status"`
	MakerID        string `json:"maker_id"`
	VersionID      int64  `json:"version_id"`
}

func (h *ParamsHandler) SaveLimitBasket(w http.ResponseWriter, r *http.Request) {
	var req saveLimitBasketRequest
	if !decodeBody(w, r, &req) {
		return
	}
	bid := r.PathValue("id")
	b, ok := loadOrNew(w, r, bid, h.repo.GetLimitBasket, func() *entity.PositionLimitBasket {
		return &entity.PositionLimitBasket{ID: bid, Status: "ACTIVE", ApprovalStatus: "ACTIVE"}
	})
	if !ok {
		return
	}
	isNew := b.VersionID == 0
	if !requireVersion(w, isNew, req.VersionID) {
		return
	}
	if req.BasketCode != "" {
		b.BasketCode = req.BasketCode
	}
	if req.BasketName != "" {
		b.BasketName = req.BasketName
	}
	if req.Nature != "" {
		b.Nature = req.Nature
	}
	if req.Status != "" {
		b.Status = req.Status
	}
	if req.ApprovalStatus != "" {
		b.ApprovalStatus = req.ApprovalStatus
	}
	if req.MakerID != "" {
		b.MakerID = req.MakerID
	}

	b.VersionID = req.VersionID
	if err := h.repo.SaveLimitBasket(r.Context(), b); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	if isNew {
		WriteCreated(w, b)
		return
	}
	WriteSuccess(w, b)
}

// ── Fee schedules ────────────────────────────────────────────────────────────

func (h *ParamsHandler) ListFeeSchedules(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.ListFeeSchedules(r.Context())
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, list)
}

func (h *ParamsHandler) GetFeeSchedule(w http.ResponseWriter, r *http.Request) {
	f, err := h.repo.GetFeeSchedule(r.Context(), r.PathValue("id"))
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, f)
}

type saveFeeScheduleRequest struct {
	FeeCode   string           `json:"fee_code"`
	FeeName   string           `json:"fee_name"`
	FeeType   string           `json:"fee_type"`
	Nature    string           `json:"nature"`
	Scope     string           `json:"scope"`
	CalcType  string           `json:"calc_type"`
	CalcBasis string           `json:"calc_basis"`
	Channel   string           `json:"channel"`
	OrderSide string           `json:"order_side"`
	Status    string           `json:"status"`
	MakerID   string           `json:"maker_id"`
	VersionID int64            `json:"version_id"`
	MinFee    string           `json:"min_fee"`
	MaxFee    string           `json:"max_fee"`
	FeeValue  string           `json:"fee_value"`
	Items     []feeDetailInput `json:"details"`
}

// feeDetailInput là dòng chi tiết của biểu phí; `fee_value` là CHUỖI decimal
// (Rule #1) vì đây là tiền/biểu phí.
type feeDetailInput struct {
	ID       string `json:"id"`
	RefType  string `json:"ref_type"`
	RefCode  string `json:"ref_code"`
	FeeValue string `json:"fee_value"`
}

func (h *ParamsHandler) SaveFeeSchedule(w http.ResponseWriter, r *http.Request) {
	var req saveFeeScheduleRequest
	if !decodeBody(w, r, &req) {
		return
	}
	fid := r.PathValue("id")
	f, ok := loadOrNew(w, r, fid, h.repo.GetFeeSchedule, func() *entity.FeeScheduleConfig {
		return &entity.FeeScheduleConfig{ID: fid, Status: "ACTIVE", CalcType: "FIXED", CalcBasis: "TRANSACTION_QTY"}
	})
	if !ok {
		return
	}
	isNew := f.VersionID == 0
	if !requireVersion(w, isNew, req.VersionID) {
		return
	}
	if req.FeeCode != "" {
		f.FeeCode = req.FeeCode
	}
	if req.FeeName != "" {
		f.FeeName = req.FeeName
	}
	if req.FeeType != "" {
		f.FeeType = req.FeeType
	}
	if req.Nature != "" {
		f.Nature = req.Nature
	}
	if req.Scope != "" {
		f.Scope = req.Scope
	}
	if req.CalcType != "" {
		f.CalcType = req.CalcType
	}
	if req.CalcBasis != "" {
		f.CalcBasis = req.CalcBasis
	}
	if req.Channel != "" {
		f.Channel = req.Channel
	}
	if req.OrderSide != "" {
		f.OrderSide = req.OrderSide
	}
	if req.Status != "" {
		f.Status = req.Status
	}
	if req.MakerID != "" {
		f.MakerID = req.MakerID
	}

	// Mọi ô tiền parse bằng chuỗi; `dec` báo lỗi kèm tên trường để UI biết
	// chính xác ô nào sai thay vì lỗi chung chung.
	dec := func(label, raw string, dst *decimal.Decimal) bool {
		if raw == "" {
			return true
		}
		d, perr := decimal.NewFromString(raw)
		if perr != nil {
			paramsBadRequest(w, label+" phải là số thập phân dạng chuỗi, ví dụ \"0.0300\"")
			return false
		}
		*dst = d
		return true
	}
	if !dec("min_fee", req.MinFee, &f.MinFee) ||
		!dec("max_fee", req.MaxFee, &f.MaxFee) ||
		!dec("fee_value", req.FeeValue, &f.FeeValue) {
		return
	}

	// `details` chỉ thay khi client gửi kèm (nil = giữ nguyên danh sách cũ).
	if req.Items != nil {
		details := make([]entity.FeeScheduleItem, 0, len(req.Items))
		for i, it := range req.Items {
			var v decimal.Decimal
			if it.FeeValue != "" {
				d, perr := decimal.NewFromString(it.FeeValue)
				if perr != nil {
					paramsBadRequest(w, "details["+itoa(i)+"].fee_value phải là số thập phân dạng chuỗi")
					return
				}
				v = d
			}
			details = append(details, entity.FeeScheduleItem{
				ID:            it.ID,
				FeeScheduleID: f.ID,
				RefType:       it.RefType,
				RefCode:       it.RefCode,
				FeeValue:      v,
			})
		}
		f.Details = details
	}

	f.VersionID = req.VersionID
	if err := h.repo.SaveFeeSchedule(r.Context(), f); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	if isNew {
		WriteCreated(w, f)
		return
	}
	WriteSuccess(w, f)
}

// ── Approval queue ───────────────────────────────────────────────────────────

func (h *ParamsHandler) ListPendingApprovals(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.ListPendingApprovalTransactions(r.Context())
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, list)
}

// ── helpers ──────────────────────────────────────────────────────────────────

func paramsBadRequest(w http.ResponseWriter, msg string) {
	WriteError(w, http.StatusBadRequest, ErrCodeParamsValidation, msg)
}

// loadOrNew đọc bản ghi theo khoá; nếu chưa tồn tại thì trả một bản mới.
//
// `Save*` trong port là **upsert**, nên handler phải cho phép TẠO MỚI chứ không
// chỉ sửa: bắt buộc đọc trước là để mang `version_id` hiện tại vào điều kiện
// khóa lạc quan. `version = 0` đánh dấu "dòng mới" — nhánh INSERT của adapter
// sẽ đặt `version_id = 1`.
//
// Trả về `ok=false` nghĩa là đã ghi lỗi vào response, caller phải dừng.
func loadOrNew[T any](
	w http.ResponseWriter,
	r *http.Request,
	key string,
	get func(context.Context, string) (*T, error),
	mk func() *T,
) (*T, bool) {
	cur, err := get(r.Context(), key)
	if err != nil {
		if errors.Is(err, persistence.ErrProductConfigNotFound) {
			return mk(), true
		}
		writeParamsDomainError(w, err)
		return nil, false
	}
	return cur, true
}

// requireVersion chặn GHI MÙ: bản ghi đã tồn tại thì bắt buộc phải gửi
// `version_id` của bản vừa đọc. Bản MỚI thì không có version nào để lệch nên
// miễn — `Save*` sẽ tự đặt version 1.
func requireVersion(w http.ResponseWriter, isNew bool, versionID int64) bool {
	if !isNew && versionID == 0 {
		paramsBadRequest(w, "version_id là bắt buộc: gửi version_id của bản ghi vừa đọc để chống ghi đè mù")
		return false
	}
	return true
}

// writeParamsDomainError dịch lỗi repo sang HTTP.
//
// So khớp theo **chuỗi** vì sentinel nằm ở tầng persistence dùng chung cho cả
// RAM lẫn PG (ở đây `errors.Is` ĐÚNG vì adapter PG tái dùng đúng biến của
// `persistence` — xem `product_config_repo_pg.go`).
func writeParamsDomainError(w http.ResponseWriter, err error) {
	msg := err.Error()
	switch {
	case strings.Contains(msg, "schema drift"), strings.Contains(msg, "09-27"):
		// Aggregate bị chặn: 501 nói rõ "chưa hỗ trợ" thay vì 500 "lỗi hệ thống",
		// và nêu plan để biết đường gỡ.
		WriteError(w, http.StatusNotImplemented, ErrCodeParamsDrift, msg)
	case errors.Is(err, persistence.ErrProductConfigNotFound):
		WriteError(w, http.StatusNotFound, ErrCodeParamsNotFound, msg)
	case errors.Is(err, persistence.ErrOptimisticLocking):
		// 409: client đang giữ version cũ → cần đọc lại rồi mới sửa được.
		WriteError(w, http.StatusConflict, ErrCodeParamsConflict, msg)
	default:
		WriteError(w, http.StatusInternalServerError, CodeInternalError,
			"lỗi nội bộ, vui lòng báo lại mã trace_id")
	}
}

// itoa đánh số dòng trong thông báo lỗi chi tiết biểu phí.
func itoa(i int) string { return strconv.Itoa(i) }
