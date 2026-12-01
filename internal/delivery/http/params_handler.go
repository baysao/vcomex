package http

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/persistence"
	"fcom-trading-platform/internal/infrastructure/security"
	appsec "fcom-trading-platform/internal/security"
	"fcom-trading-platform/internal/usecase/param"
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
	// ErrCodeParamsForbidden — thiếu quyền duyệt / vi phạm SoD → 403
	ErrCodeParamsForbidden = "ERR_PARAMS_005"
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
	repo  persistence.ProductConfigRepository
	guard *security.RBACGuard
	// pcs: luồng duyệt GD 9999/9998/9997 cho account-types (09-47). `nil` ⇒
	// tự dựng từ repo+guard trong constructor để 9 site test chỉ cần truyền `nil`.
	pcs *param.ProductConfigService
}

// NewParamsHandler khởi tạo handler với ProductConfigRepository + RBAC guard
// (09-46). `guard` KHÔNG được nil: `actionGated` fail-closed từ chối ghi khi
// guard vắng mặt. `svc` nil ⇒ dựng `ProductConfigService` từ repo+guard.
func NewParamsHandler(repo persistence.ProductConfigRepository, guard *security.RBACGuard, svc *param.ProductConfigService) *ParamsHandler {
	if svc == nil {
		svc = param.NewProductConfigService(repo, guard)
	}
	return &ParamsHandler{repo: repo, guard: guard, pcs: svc}
}

// actionGated bọc route ghi `params/*` bằng role-gate 09-46 với action chỉ
// định. Vi phạm ⇒ 403 `ERR_PARAMS_005` + SEV-1 WORM (qua `SetAuditLogger`).
func (h *ParamsHandler) actionGated(action string, fn http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if h.guard == nil {
			WriteError(w, http.StatusForbidden, ErrCodeParamsForbidden, "params guard chưa được cấu hình")
			return
		}
		if err := h.guard.Enforce(actorFrom(r), action, "params"); err != nil {
			WriteError(w, http.StatusForbidden, ErrCodeParamsForbidden, err.Error())
			return
		}
		fn(w, r)
	}
}

// Register gắn route tham số vào mux. Segment literal trước wildcard.
func (h *ParamsHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/backoffice/params/system", h.ListSystemParams)
	// 09-28: literal `/system/export` phải đứng trước wildcard `/system/{key}`
	// (ServeMux 1.22+ tự ưu tiên literal, thứ tự ở đây chỉ để đọc rõ ý).
	mux.HandleFunc("GET /api/v1/backoffice/params/system/export", h.ExportSystemParamsCSV)
	mux.HandleFunc("GET /api/v1/backoffice/params/system/{key}", h.GetSystemParam)
	mux.HandleFunc("PUT /api/v1/backoffice/params/system/{key}", h.actionGated(security.ActionCreate, h.SaveSystemParam))
	mux.HandleFunc("DELETE /api/v1/backoffice/params/system/{key}", h.actionGated(security.ActionCreate, h.DeleteSystemParam))

	mux.HandleFunc("GET /api/v1/backoffice/params/currency", h.ListFXRates)
	// 09-33: literal `/currency/export` đứng TRƯỚC wildcard `/currency/{code}`
	// (ServeMux 1.22+ tự ưu tiên literal, thứ tự ở đây chỉ để đọc rõ ý).
	mux.HandleFunc("GET /api/v1/backoffice/params/currency/export", h.ExportFXRatesCSV)
	mux.HandleFunc("GET /api/v1/backoffice/params/currency/{code}", h.GetFXRate)
	mux.HandleFunc("PUT /api/v1/backoffice/params/currency/{code}", h.actionGated(security.ActionCreate, h.SaveFXRate))
	mux.HandleFunc("DELETE /api/v1/backoffice/params/currency/{code}", h.actionGated(security.ActionCreate, h.DeleteFXRate))

	mux.HandleFunc("GET /api/v1/backoffice/params/members", h.ListTradingMembers)
	// 09-36: literal `/members/export` đứng TRƯỚC wildcard `/members/{code}`
	// (ServeMux 1.22+ tự ưu tiên literal, thứ tự ở đây chỉ để đọc rõ ý).
	mux.HandleFunc("GET /api/v1/backoffice/params/members/export", h.ExportTradingMembersCSV)
	// Khoá đường dẫn là **Mã thành viên** (`member_code`), không phải cột `id`.
	mux.HandleFunc("GET /api/v1/backoffice/params/members/{code}", h.GetTradingMember)
	mux.HandleFunc("PUT /api/v1/backoffice/params/members/{code}", h.actionGated(security.ActionCreate, h.SaveTradingMember))
	mux.HandleFunc("DELETE /api/v1/backoffice/params/members/{code}", h.actionGated(security.ActionCreate, h.DeleteTradingMember))

	mux.HandleFunc("GET /api/v1/backoffice/params/margin-baskets", h.ListMarginBaskets)
	// 09-41: literal `/margin-baskets/export` va `/margin-baskets/next-code` phai
	// truoc wildcard `/{id}` (ServeMux 1.22+ uu tien literal, thu tu o day de doc).
	mux.HandleFunc("GET /api/v1/backoffice/params/margin-baskets/export", h.ExportMarginBasketsCSV)
	mux.HandleFunc("GET /api/v1/backoffice/params/margin-baskets/next-code", h.NextMarginBasketCode)
	mux.HandleFunc("GET /api/v1/backoffice/params/margin-baskets/{id}", h.GetMarginBasket)
	mux.HandleFunc("PUT /api/v1/backoffice/params/margin-baskets/{id}", h.actionGated(security.ActionCreate, h.SaveMarginBasket))
	mux.HandleFunc("DELETE /api/v1/backoffice/params/margin-baskets/{id}", h.actionGated(security.ActionCreate, h.DeleteMarginBasket))
	mux.HandleFunc("GET /api/v1/backoffice/params/margin-basket-items/export", h.ExportMarginBasketItemsCSV)

	mux.HandleFunc("GET /api/v1/backoffice/params/limit-baskets", h.ListLimitBaskets)
	// 09-42: literal `/export` va `/next-code` phai truoc wildcard `/{id}`.
	mux.HandleFunc("GET /api/v1/backoffice/params/limit-baskets/export", h.ExportLimitBasketsCSV)
	mux.HandleFunc("GET /api/v1/backoffice/params/limit-baskets/next-code", h.NextLimitBasketCode)
	mux.HandleFunc("GET /api/v1/backoffice/params/limit-baskets/{id}", h.GetLimitBasket)
	mux.HandleFunc("PUT /api/v1/backoffice/params/limit-baskets/{id}", h.actionGated(security.ActionCreate, h.SaveLimitBasket))
	mux.HandleFunc("DELETE /api/v1/backoffice/params/limit-baskets/{id}", h.actionGated(security.ActionCreate, h.DeleteLimitBasket))
	mux.HandleFunc("GET /api/v1/backoffice/params/limit-basket-items/export", h.ExportLimitBasketItemsCSV)

	mux.HandleFunc("GET /api/v1/backoffice/params/fees", h.ListFeeSchedules)
	// 09-44: literal `/export` va `/next-code` phai truoc wildcard `/{id}`.
	mux.HandleFunc("GET /api/v1/backoffice/params/fees/export", h.ExportFeeSchedulesCSV)
	mux.HandleFunc("GET /api/v1/backoffice/params/fees/next-code", h.NextFeeCode)
	mux.HandleFunc("GET /api/v1/backoffice/params/fees/{id}", h.GetFeeSchedule)
	mux.HandleFunc("PUT /api/v1/backoffice/params/fees/{id}", h.actionGated(security.ActionCreate, h.SaveFeeSchedule))
	mux.HandleFunc("DELETE /api/v1/backoffice/params/fees/{id}", h.actionGated(security.ActionCreate, h.DeleteFeeSchedule))
	mux.HandleFunc("GET /api/v1/backoffice/params/fee-details/export", h.ExportFeeDetailsCSV)

	mux.HandleFunc("GET /api/v1/backoffice/params/approvals", h.ListPendingApprovals)
	// 09-47: duyệt/từ chối GD 9999/9998/9997 — gate ActionApprove (min rank 2,
	// CHECKER trở lên). SoD (Maker ≠ Checker) enforced trong ProductConfigService
	// qua RBACGuard.EnforceSoD (log SEV-1).
	mux.HandleFunc("POST /api/v1/backoffice/params/approvals/{id}/approve", h.actionGated(security.ActionApprove, h.ApproveApprovalTransaction))
	mux.HandleFunc("POST /api/v1/backoffice/params/approvals/{id}/reject", h.actionGated(security.ActionApprove, h.RejectApprovalTransaction))

	// 09-27 Task 5: 3 aggregate đã gỡ blocker (migration `09_27_…` thêm cột bộ
	// `09_09`). Đường ghi dùng **PUT** theo khoá nghiệp vụ, giống 7 aggregate
	// sạch phía trên: `PUT /commodities/{code}` vừa tạo mới (201) vừa sửa (200).
	mux.HandleFunc("GET /api/v1/backoffice/params/commodities", h.ListCommodities)
	// 09-38: literal `/commodities/export` đứng TRƯỚC wildcard `/commodities/{code}`
	// (ServeMux 1.22+ tự ưu tiên literal; thứ tự ở đây chỉ để đọc rõ ý).
	mux.HandleFunc("GET /api/v1/backoffice/params/commodities/export", h.ExportCommoditiesCSV)
	mux.HandleFunc("GET /api/v1/backoffice/params/commodities/{code}", h.GetCommodity)
	// 09-52: hàng hóa/hợp đồng chuyển sang luồng Maker→Checker (submit
	// 9999/9998/9997, duyệt qua /approvals). Gate ActionCreate (min rank 1)
	// để MAKER submit được — mirror account-types 09-47.
	mux.HandleFunc("PUT /api/v1/backoffice/params/commodities/{code}", h.actionGated(security.ActionCreate, h.SaveCommodity))
	mux.HandleFunc("DELETE /api/v1/backoffice/params/commodities/{code}", h.actionGated(security.ActionCreate, h.DeleteCommodity))

	mux.HandleFunc("GET /api/v1/backoffice/params/contracts", h.ListContracts)
	// 09-39: literal `/contracts/export` đứng TRƯỚC wildcard `/contracts/{code}`.
	mux.HandleFunc("GET /api/v1/backoffice/params/contracts/export", h.ExportContractsCSV)
	mux.HandleFunc("GET /api/v1/backoffice/params/contracts/{code}", h.GetContract)
	mux.HandleFunc("PUT /api/v1/backoffice/params/contracts/{code}", h.actionGated(security.ActionCreate, h.SaveContract))
	mux.HandleFunc("DELETE /api/v1/backoffice/params/contracts/{code}", h.actionGated(security.ActionCreate, h.DeleteContract))

	mux.HandleFunc("GET /api/v1/backoffice/params/account-types", h.ListAccountTypes)
	// 09-47: literal `/account-types/next-code` đứng TRƯỚC wildcard `/{code}`.
	mux.HandleFunc("GET /api/v1/backoffice/params/account-types/next-code", h.NextAccountTypeCode)
	mux.HandleFunc("GET /api/v1/backoffice/params/account-types/{code}", h.GetAccountType)
	// 09-47: PUT = SUBMIT GD 9999/9998 (không ghi `account_types` — duyệt mới
	// ghi). Gate ActionCreate (min rank 1) để MAKER submit được; duyệt/từ chối
	// qua POST /approvals/{id}/* với ActionApprove.
	mux.HandleFunc("PUT /api/v1/backoffice/params/account-types/{code}", h.actionGated(security.ActionCreate, h.SaveAccountType))
	mux.HandleFunc("DELETE /api/v1/backoffice/params/account-types/{code}", h.actionGated(security.ActionCreate, h.DeleteAccountType))
}

// ── Commodities / Contracts / Account types (09-27) ──────────────────────────
//
// Cùng quy tắc tiền như 7 aggregate sạch: mọi số là **chuỗi decimal** parse bằng
// `decimal.NewFromString`, không qua float (Rule #1); `version_id` bắt buộc khi
// sửa dòng đã có, vắng thì 400 (xem `requireVersion`).

func (h *ParamsHandler) ListCommodities(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.ListCommodities(r.Context())
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, list)
}

func (h *ParamsHandler) GetCommodity(w http.ResponseWriter, r *http.Request) {
	c, err := h.repo.GetCommodity(r.Context(), r.PathValue("code"))
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, c)
}

// ── 09-38: Hàng hóa (commodities) ────────────────────────────────────────────
//
// Đặc tả nghiệp vụ 20 field — validate ở handler (nguồn sự thật server), KHÔNG
// chỉ ở client. Quy tắc: field **có gửi** (khác rỗng) thì phải hợp lệ; khi
// **TẠO** thì các field bắt buộc phải có. Nhờ vậy dòng cũ (dev seed `ZLE` có
// `exchange=”`, `price_limit_type=”`, `lot=0`) vẫn sửa được mà không vi phạm.
const (
	// maxCommodityNameLen - cột `commodity_name` VARCHAR(255).
	maxCommodityNameLen = 255
	// maxCommodityNotesLen - "Ghi chú" tối đa 4000 ký tự (yêu cầu nghiệp vụ; cột là TEXT).
	maxCommodityNotesLen = 4000
	// maxCommodityCountryLen - cột `country_code` VARCHAR(10) (ISO 3166-2: "VN-HN", "GB-ENG").
	maxCommodityCountryLen = 10
	// maxCommodityMonthsLen - "Các tháng đến hạn" CSV ("3,6,9,12"); cột là TEXT.
	maxCommodityMonthsLen = 50
	// devSeedCommodityCode - dòng dev seed (market watch + WS giá đọc) ⇒ KHÔNG xoá.
	devSeedCommodityCode = "ZLE"
)

// 4 nhóm hàng hóa · 10 sở giao dịch · 4 loại tiền gốc (đặc tả nghiệp vụ).
var (
	commodityGroups = map[string]bool{
		// Giá trị theo quy ước DB (`09_09`: "AGRICULTURE, METALS, INDUSTRIAL_RAW, ENERGY").
		"AGRICULTURE": true, "METALS": true, "INDUSTRIAL_RAW": true, "ENERGY": true,
	}
	commodityExchanges = map[string]bool{
		"CBOT": true, "ICE EU": true, "ICE SGX": true, "NYMEX": true, "COMEX": true,
		"SGX": true, "LME": true, "ICE US": true, "TOCOM": true, "BMDX": true,
		// Mã sàn MXV công bố (18_01): ACM = Apex Commodity Market, OSE = Osaka
		// Exchange, ICEEU/ICEUS là cách MXV viết ICE Europe / ICE US.
		"ACM": true, "OSE": true, "ICEEU": true, "ICEUS": true,
	}
	// Tiền tệ: đặc tả ghi "CYN (Chinese Yuan)" nhưng DB/ISO dùng **CNY**
	// (`currency_exchange_rates` có CNY, không có CYN) ⇒ nhận cả hai, `fxRateFor`
	// fallback CYN → CNY để ký quỹ VND vẫn tính được.
	commodityCurrencies = map[string]bool{"USD": true, "JPY": true, "MYR": true, "CYN": true, "CNY": true}
	// Trạng thái hàng hóa + loại biên độ (2 giá trị mỗi loại).
	commodityStatuses        = map[string]bool{"ACTIVE": true, "INACTIVE": true}
	commodityPriceLimitTypes = map[string]bool{"ABSOLUTE": true, "RELATIVE": true}
)

// tradingHoursRE - khung giờ giao dịch: "HH:MM-HH:MM" ngăn cách bằng ";"
// chấp nhận cả dấu gạch nối và en-dash (đặc tả ghi "HH:MM – HH:MM").
var tradingHoursRE = regexp.MustCompile(`^\d{1,2}:\d{2}\s*[-–]\s*\d{1,2}:\d{2}(\s*;\s*\d{1,2}:\d{2}\s*[-–]\s*\d{1,2}:\d{2})*$`)

// commodityExpirationMonthsRE - "Các tháng đến hạn": CSV, mỗi phần tử số 1..12.
var commodityExpirationMonthsRE = regexp.MustCompile(`^\s*\d{1,2}(\s*,\s*\d{1,2})*\s*$`)

// validateCommodityTradingHours kiểm tra từng khung giờ (dùng chung cho cả
// create và update): "HH:MM-HH:MM;HH:MM-HH:MM".
func validateCommodityTradingHours(v string) bool {
	if v == "" {
		return true
	}
	if !tradingHoursRE.MatchString(v) {
		return false
	}
	for _, part := range strings.Split(v, ";") {
		ends := strings.FieldsFunc(part, func(r rune) bool { return r == '-' || r == '–' })
		if len(ends) != 2 {
			return false
		}
		for _, e := range ends {
			hh, mm, ok := strings.Cut(strings.TrimSpace(e), ":")
			if !ok {
				return false
			}
			h, err := strconv.Atoi(hh)
			if err != nil || h < 0 || h > 24 {
				return false
			}
			m, err := strconv.Atoi(mm)
			if err != nil || m < 0 || m > 59 {
				return false
			}
		}
	}
	return true
}

// validateCommodityExpirationMonths kiểm tra "3,6,9,12" (mỗi tháng 1..12).
func validateCommodityExpirationMonths(v string) bool {
	if v == "" {
		return true
	}
	if !commodityExpirationMonthsRE.MatchString(v) {
		return false
	}
	for _, part := range strings.Split(v, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil || n < 1 || n > 12 {
			return false
		}
	}
	return true
}

// validateCommodityPriceLimit kiểm tra cặp (loại biên độ, giá trị biên độ):
// Tuyệt đối ⇒ số nguyên dương; Tương đối ⇒ > 0 với tối đa 1 chữ số thập phân.
func validateCommodityPriceLimit(limitType string, value decimal.Decimal) bool {
	switch limitType {
	case "ABSOLUTE":
		// số nguyên dương: không có phần thập phân và > 0
		return value.IsPositive() && value.Equal(value.Truncate(0))
	case "RELATIVE":
		if !value.IsPositive() {
			return false
		}
		// tối đa 1 chữ số thập phân: value*10 phải là số nguyên
		return value.Mul(decimal.NewFromInt(10)).Equal(value.Mul(decimal.NewFromInt(10)).Truncate(0))
	}
	return false
}

type saveCommodityRequest struct {
	CommodityName          string `json:"commodity_name"`
	CommodityGroup         string `json:"commodity_group"`
	Exchange               string `json:"exchange"`
	CountryCode            string `json:"country_code"`
	MinTickStep            string `json:"min_tick_step"`
	ContractSize           string `json:"contract_size"`
	ContractUnit           string `json:"contract_unit"`
	Lot                    int    `json:"lot"`
	MinQty                 int    `json:"min_qty"`
	PriceQuoteDesc         string `json:"price_quote_desc"`
	PriceQuoteUnit         string `json:"price_quote_unit"`
	ExpirationMonths       string `json:"expiration_months"`
	MarginOriginalCurrency string `json:"margin_original_currency"`
	CurrencyCode           string `json:"currency_code"`
	CommodityFee           string `json:"commodity_fee"`
	Status                 string `json:"status"`
	PriceLimitType         string `json:"price_limit_type"`
	PriceLimitValue        string `json:"price_limit_value"`
	TradingHours           string `json:"trading_hours"`
	Notes                  string `json:"notes"`
	VersionID              int64  `json:"version_id"`
}

func (h *ParamsHandler) SaveCommodity(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimSpace(r.PathValue("code"))
	if err := appsec.ValidateID(code); err != nil {
		paramsBadRequest(w, "commodity_code không hợp lệ: "+err.Error())
		return
	}
	var req saveCommodityRequest
	if !decodeBody(w, r, &req) {
		return
	}
	comm, ok := loadOrNew(w, r, code, h.repo.GetCommodity, func() *entity.CommodityConfig {
		// Dòng mới phải có `margin_original_currency` > 0 và `min_tick_step` > 0:
		// đó là CHECK của bộ cột `000002` dùng chung (xem SaveCommodity adapter).
		// Giá trị mặc định ở đây chỉ để dòng hợp lệ; UI gửi giá trị thật.
		return &entity.CommodityConfig{
			CommodityCode:          code,
			MinTickStep:            decimal.RequireFromString("0.00001"),
			MarginOriginalCurrency: decimal.RequireFromString("0.0001"),
			PriceQuoteUnit:         decimal.RequireFromString("1.0000"),
			Status:                 "ACTIVE",
			Exchange:               "UNKNOWN",
			CurrencyCode:           "USD",
			CommodityGroup:         "AGRICULTURE",
		}
	})
	if !ok {
		return
	}
	isNew := comm.VersionID == 0
	if !requireVersion(w, isNew, req.VersionID) {
		return
	}
	// 09-52: 409 EXPLICIT cho dòng ĐÃ TỒN TẠI — mirror account-types 09-47
	// (submit lane không còn rơi xuống khóa lạc quan của repo vì KHÔNG ghi bảng).
	if !isNew && req.VersionID != comm.VersionID {
		WriteError(w, http.StatusConflict, ErrCodeParamsConflict,
			"version_id lệch: bản ghi đã thay đổi từ khi bạn đọc, vui lòng tải lại")
		return
	}
	// Snapshot CŨ — chụp SAU khi load, TRƯỚC khi apply req. Dòng mới thì oldData = nil.
	var oldData any
	if !isNew {
		if b, merr := json.Marshal(comm); merr == nil {
			oldData = json.RawMessage(b)
		}
	}
	// 09-38: field BẮT BUỘC khi TẠO — kiểm trên REQUEST (default trong
	// `loadOrNew` có sẵn giá trị ⇒ kiểm trên entity sẽ không bắt được "thiếu").
	if isNew {
		switch {
		case strings.TrimSpace(req.CommodityName) == "":
			paramsBadRequest(w, "Tên hàng hóa là bắt buộc")
			return
		case strings.TrimSpace(req.CommodityGroup) == "":
			paramsBadRequest(w, "Nhóm hàng hóa là bắt buộc")
			return
		case strings.TrimSpace(req.Exchange) == "":
			paramsBadRequest(w, "Sở giao dịch là bắt buộc")
			return
		case strings.TrimSpace(req.CurrencyCode) == "":
			paramsBadRequest(w, "Tiền tệ là bắt buộc")
			return
		case strings.TrimSpace(req.PriceLimitType) == "":
			paramsBadRequest(w, "Loại biên độ là bắt buộc")
			return
		case req.Lot <= 0:
			paramsBadRequest(w, "Lô phải là số nguyên dương")
			return
		case req.MinQty <= 0:
			paramsBadRequest(w, "KL tối thiểu phải là số nguyên dương")
			return
		}
	}
	// ── 09-38: ghi đè CHỈ khi client gửi giá trị khác rỗng (giữ pattern cũ) ──
	if req.CommodityName != "" {
		comm.CommodityName = strings.TrimSpace(req.CommodityName)
	}
	if req.CommodityGroup != "" {
		comm.CommodityGroup = strings.TrimSpace(req.CommodityGroup)
	}
	if req.Exchange != "" {
		comm.Exchange = strings.TrimSpace(req.Exchange)
	}
	if req.CountryCode != "" {
		comm.CountryCode = strings.TrimSpace(req.CountryCode)
	}
	if req.ContractSize != "" {
		comm.ContractSize = strings.TrimSpace(req.ContractSize)
	}
	if req.ContractUnit != "" {
		comm.ContractUnit = strings.TrimSpace(req.ContractUnit)
	}
	if req.Lot > 0 {
		comm.Lot = req.Lot
	}
	if req.MinQty > 0 {
		comm.MinQty = req.MinQty
	}
	if req.PriceQuoteDesc != "" {
		comm.PriceQuoteDesc = strings.TrimSpace(req.PriceQuoteDesc)
	}
	if req.ExpirationMonths != "" {
		comm.ExpirationMonths = strings.TrimSpace(req.ExpirationMonths)
	}
	if req.CurrencyCode != "" {
		comm.CurrencyCode = strings.TrimSpace(req.CurrencyCode)
	}
	if req.Status != "" {
		comm.Status = strings.TrimSpace(req.Status)
	}
	if req.PriceLimitType != "" {
		comm.PriceLimitType = strings.TrimSpace(req.PriceLimitType)
	}
	if req.TradingHours != "" {
		comm.TradingHours = strings.TrimSpace(req.TradingHours)
	}
	if req.Notes != "" {
		comm.Notes = strings.TrimSpace(req.Notes)
	}
	// 09-38: `maker_id` = NGƯỜI VỪA GHI (từ token/header), không lấy từ body
	// (client kiểm soát được ⇒ mất vết người sửa). 09-52: CHECKER do DUYET ghi —
	// reset rỗng ở đây (mirror account-types 09-47).
	comm.CheckerID = ""
	if actor := actorFrom(r).UserID; actor != "" {
		comm.MakerID = actor
	}

	// Số: parse từ CHUỖI, bỏ qua nếu client không gửi (giữ giá trị cũ).
	//
	// `scale` = số chữ số thập phân của CỘT DB: NUMERIC(18,4) cho margin/fee/biên
	// độ ⇒ gửi nhiều hơn 4 dp sẽ bị Postgres **làm tròn âm thầm** (mất dữ liệu,
	// vi phạm Rule #1) ⇒ chặn ở biên; `min_tick_step` là NUMERIC(18,5) (spec:
	// "sau dấu phẩy 5 số thập phân") ⇒ cho phép 5.
	for _, f := range []struct {
		label string
		raw   string
		scale int32
		dst   *decimal.Decimal
	}{
		{"min_tick_step", req.MinTickStep, 5, &comm.MinTickStep},
		{"price_quote_unit", req.PriceQuoteUnit, 4, &comm.PriceQuoteUnit},
		{"margin_original_currency", req.MarginOriginalCurrency, 4, &comm.MarginOriginalCurrency},
		{"commodity_fee", req.CommodityFee, 4, &comm.CommodityFee},
		{"price_limit_value", req.PriceLimitValue, 4, &comm.PriceLimitValue},
	} {
		if f.raw == "" {
			continue
		}
		d, perr := decimal.NewFromString(strings.TrimSpace(f.raw))
		if perr != nil {
			paramsBadRequest(w, f.label+" phải là số thập phân dạng chuỗi, ví dụ \"1.5000\"")
			return
		}
		if -d.Exponent() > f.scale {
			paramsBadRequest(w, f.label+" tối đa "+itoa(int(f.scale))+" chữ số thập phân (cột DB là NUMERIC(18,"+itoa(int(f.scale))+")")
			return
		}
		*f.dst = d
	}

	// ── 09-38: validate nghiệp vụ (sau khi merge ⇒ dùng giá trị HIỆN TẠI) ──
	if err := validateCommodityFields(comm); err != "" {
		paramsBadRequest(w, err)
		return
	}

	// 09-38: `margin_vnd` do SERVER tính = ký quỹ gốc × tỷ giá quy đổi của
	// `currency_code` (bỏ qua giá trị client gửi ⇒ không giả lập được ký quỹ VND).
	fx, fxErr := h.fxRateFor(r.Context(), comm.CurrencyCode)
	if fxErr != "" {
		paramsBadRequest(w, fxErr)
		return
	}
	comm.MarginVND = comm.MarginOriginalCurrency.Mul(fx)

	comm.VersionID = req.VersionID
	// 09-52: chỉ 1 GD PENDING cho 1 mã (D8) — chặn trước khi tạo GD mới.
	if err := h.ensureNoPending(r.Context(), "COMMODITY", code); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	transCode := entity.TransCodeEdit
	if isNew {
		transCode = entity.TransCodeAdd
	}
	tx, err := h.pcs.SubmitApprovalTransaction(
		r.Context(), transCode, "COMMODITY", code, oldData, comm, actorFrom(r))
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	if isNew {
		WriteCreated(w, tx)
		return
	}
	WriteSuccess(w, tx)
}

// validateCommodityFields kiểm tra 20 field của hàng hóa (09-38).
//
// Quy tắc: field **được gửi** (khác rỗng) phải hợp lệ; khi TẠO dòng mới thì các
// field bắt buộc phải có. Trả về chuỗi lỗi (rỗng = hợp lệ).
func validateCommodityFields(c *entity.CommodityConfig) string {
	if c.CommodityName != "" && len([]rune(c.CommodityName)) > maxCommodityNameLen {
		return "Tên hàng hóa tối đa 255 ký tự"
	}
	if c.CommodityGroup != "" && !commodityGroups[c.CommodityGroup] {
		return "Nhóm hàng hóa không hợp lệ (AGRICULTURE | METALS | INDUSTRIAL_RAW | ENERGY)"
	}
	if c.Exchange != "" && !commodityExchanges[c.Exchange] {
		return "Sở giao dịch không hợp lệ (CBOT | ICE EU | ICE SGX | NYMEX | COMEX | SGX | LME | ICE US | TOCOM | BMDX)"
	}
	if c.CountryCode != "" && len([]rune(c.CountryCode)) > maxCommodityCountryLen {
		return "Mã quốc gia tối đa 10 ký tự (ví dụ VN-HN, GB-ENG)"
	}
	if c.CurrencyCode != "" && !commodityCurrencies[c.CurrencyCode] {
		return "Tiền tệ không hợp lệ (USD | JPY | MYR | CNY)"
	}
	if c.Status != "" && !commodityStatuses[c.Status] {
		return "Trạng thái hàng hóa không hợp lệ (ACTIVE | INACTIVE)"
	}
	if c.MinTickStep.Sign() <= 0 {
		return "Bước giá tối thiểu phải lớn hơn 0"
	}
	if c.PriceQuoteUnit.Sign() <= 0 {
		return "Đơn vị yết giá phải lớn hơn 0"
	}
	if c.MarginOriginalCurrency.Sign() <= 0 {
		return "Ký quỹ (nguyên tệ) phải lớn hơn 0"
	}
	if c.CommodityFee.Sign() < 0 {
		return "Phí hàng hóa không được âm"
	}
	if c.PriceLimitType != "" {
		if !commodityPriceLimitTypes[c.PriceLimitType] {
			return "Loại biên độ không hợp lệ (ABSOLUTE | RELATIVE)"
		}
		if !validateCommodityPriceLimit(c.PriceLimitType, c.PriceLimitValue) {
			if c.PriceLimitType == "ABSOLUTE" {
				return "Giá trị biên độ tuyệt đối phải là số nguyên dương"
			}
			return "Giá trị biên độ tương đối phải lớn hơn 0 và tối đa 1 chữ số thập phân (ví dụ 0.05)"
		}
	}
	if !validateCommodityExpirationMonths(c.ExpirationMonths) {
		return "Các tháng đến hạn phải là danh sách số 1..12 ngăn cách bằng dấu \",\" (ví dụ 3,6,9,12)"
	}
	if len([]rune(c.ExpirationMonths)) > maxCommodityMonthsLen {
		return "Các tháng đến hạn tối đa 50 ký tự"
	}
	if !validateCommodityTradingHours(c.TradingHours) {
		return "Giờ giao dịch sai định dạng HH:MM-HH:MM;HH:MM-HH:MM"
	}
	if len([]rune(c.Notes)) > maxCommodityNotesLen {
		return "Ghi chú tối đa 4000 ký tự"
	}
	return ""
}

// fxRateFor trả tỷ giá quy đổi (VND) của một loại tiền gốc (09-38).
// Rỗng = không có tỷ giá ⇒ thông báo cho người dùng biết cần khai báo tỷ giá.
func (h *ParamsHandler) fxRateFor(ctx context.Context, currencyCode string) (decimal.Decimal, string) {
	if currencyCode == "" {
		return decimal.Zero, "Tiền tệ là bắt buộc để tính ký quỹ VND"
	}
	rates, err := h.repo.ListFXRates(ctx)
	if err != nil {
		return decimal.Zero, "Không đọc được tỷ giá quy đổi: " + err.Error()
	}
	// Số "tỷ giá quy đổi" = `exchange_rate` (KHÔNG phải `buy_rate`).
	// Chỉ dùng dòng **ACTIVE**; nhiều dòng cùng tiền tệ ⇒ lấy dòng
	// `effective_date` mới nhất.
	rate, ok := pickActiveFXRate(rates, currencyCode)
	if !ok && currencyCode == "CYN" {
		// Đặc tả ghi "CYN" nhưng bảng tỷ giá dùng "CNY" (ISO 4217) ⇒ fallback.
		rate, ok = pickActiveFXRate(rates, "CNY")
	}
	if !ok {
		return decimal.Zero, "Chưa có tỷ giá quy đổi đang áp dụng cho " + currencyCode + " — hãy khai báo ở Tỷ giá nguyên tệ trước"
	}
	return rate, ""
}

// pickActiveFXRate chọn tỷ giá ACTIVE mới nhất cho một mã tiền.
func pickActiveFXRate(rates []entity.CurrencyExchangeRate, code string) (decimal.Decimal, bool) {
	var best entity.CurrencyExchangeRate
	found := false
	for _, r := range rates {
		if r.CurrencyCode != code || r.Status != "ACTIVE" {
			continue
		}
		if !found || r.EffectiveDate.After(best.EffectiveDate) {
			best = r
			found = true
		}
	}
	if !found {
		return decimal.Zero, false
	}
	return best.ExchangeRate, true
}

// DeleteCommodity = SUBMIT GD 9997 (09-52). KHÔNG xóa vật lý — duyệt xong
// engine set `status = INACTIVE` (FK `contracts_commodity_code` không bao giờ
// bị phá; hàng hóa còn hợp đồng vẫn xoá mềm được).
//
// Mã dev seed (`ZLE`) bị CHẶN: market watch + WebSocket giá đọc dòng đó (dữ liệu
// chung với dev-server) — xoá ⇒ các màn khác mất dữ liệu.
func (h *ParamsHandler) DeleteCommodity(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimSpace(r.PathValue("code"))
	if err := appsec.ValidateID(code); err != nil {
		paramsBadRequest(w, "Mã hàng hóa không hợp lệ: "+err.Error())
		return
	}
	if code == devSeedCommodityCode {
		WriteError(w, http.StatusConflict, ErrCodeParamsConflict,
			"Mã hàng hóa "+devSeedCommodityCode+" là dữ liệu dev seed (market watch và WebSocket giá dùng chung) — không xoá được")
		return
	}
	var req deleteMemberRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if !requireVersion(w, false, req.VersionID) {
		return
	}
	comm, err := h.repo.GetCommodity(r.Context(), code)
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	// 09-52: version-guard EXPLICIT — submit lane không ghi bảng nên khóa lạc
	// quan của repo không còn tự bắt lệch phiên bản nữa.
	if req.VersionID != comm.VersionID {
		WriteError(w, http.StatusConflict, ErrCodeParamsConflict,
			"version_id lệch: bản ghi đã thay đổi từ khi bạn đọc, vui lòng tải lại")
		return
	}
	if err := h.ensureNoPending(r.Context(), "COMMODITY", code); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	// GD 9997: oldData + newData đều là snapshot hiện tại — duyệt set INACTIVE.
	tx, err := h.pcs.SubmitApprovalTransaction(
		r.Context(), entity.TransCodeDelete, "COMMODITY", code, comm, comm, actorFrom(r))
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, tx)
}

// ExportCommoditiesCSV kết xuất toàn bộ hàng hóa ra CSV (09-38).
//
// BOM UTF-8 đầu file để Excel nhận đúng tiếng Việt; KHÔNG bọc envelope §1.3:
// đây là file tải về, client đọc thẳng blob.
func (h *ParamsHandler) ExportCommoditiesCSV(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.ListCommodities(r.Context())
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	var buf bytes.Buffer
	buf.Write([]byte{0xEF, 0xBB, 0xBF}) // BOM UTF-8 cho Excel
	cw := csv.NewWriter(&buf)
	if err := cw.Write([]string{
		"Mã hàng hóa", "Tên hàng hóa", "Nhóm hàng hóa", "Sở giao dịch", "Mã quốc gia",
		"Bước giá tối thiểu", "Độ lớn hợp đồng", "Đơn vị hợp đồng", "Lô", "KL tối thiểu",
		"Diễn giải đơn vị yết giá", "Đơn vị yết giá", "Các tháng đến hạn",
		"Ký quỹ (nguyên tệ)", "Ký quỹ (VND)", "Tiền tệ", "Phí hàng hóa", "Trạng thái",
		"Loại biên độ", "Giá trị biên độ", "Giờ giao dịch", "Ghi chú",
	}); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	for _, c := range list {
		if err := cw.Write([]string{
			c.CommodityCode,
			c.CommodityName,
			c.CommodityGroup,
			c.Exchange,
			c.CountryCode,
			c.MinTickStep.StringFixed(4),
			c.ContractSize,
			c.ContractUnit,
			strconv.Itoa(c.Lot),
			strconv.Itoa(c.MinQty),
			c.PriceQuoteDesc,
			c.PriceQuoteUnit.StringFixed(4),
			c.ExpirationMonths,
			c.MarginOriginalCurrency.StringFixed(4),
			c.MarginVND.StringFixed(4),
			c.CurrencyCode,
			c.CommodityFee.StringFixed(4),
			commodityStatusLabel(c.Status),
			c.PriceLimitType,
			c.PriceLimitValue.StringFixed(4),
			c.TradingHours,
			c.Notes,
		}); err != nil {
			writeParamsDomainError(w, err)
			return
		}
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="hang-hoa.csv"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(buf.Bytes())
}

// commodityStatusLabel dịch mã trạng thái hàng hóa sang nhãn tiếng Việt.
func commodityStatusLabel(status string) string {
	switch status {
	case "ACTIVE":
		return "Hoạt động"
	case "INACTIVE":
		return "Không hoạt động"
	default:
		return status
	}
}

func (h *ParamsHandler) ListContracts(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.ListContracts(r.Context(), strings.TrimSpace(r.URL.Query().Get("commodity_code")))
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, list)
}

func (h *ParamsHandler) GetContract(w http.ResponseWriter, r *http.Request) {
	c, err := h.repo.GetContract(r.Context(), r.PathValue("code"))
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, c)
}

// ── 09-39: Hợp đồng (contracts) ───────────────────────────────────────────────
//
// Mã HĐ = **3 ký tự đầu mã hàng hóa** + **1 ký tự tháng** + **2 số cuối năm**
// (D1/D2) ⇒ 6 ký tự. Tháng/Năm đến hạn **diễn giải từ mã** ⇒ server kiểm
// khớp (D3) — server là nguồn sự thật, client có thể gõ sai.
const (
	// maxContractNameLen - cột `contract_name` VARCHAR(255).
	maxContractNameLen = 255
	// contractCodeLen - mã HĐ = 3 (mã HH) + 1 (ký tự tháng) + 2 (năm).
	contractCodeLen = 6
	// devSeedContractCode - dòng dev seed (market watch + WS giá đọc) ⇒ KHÔNG xoá.
	devSeedContractCode = "ZLEK26"
)

// contractStatuses - 3 trạng thái CK (đặc tả).
var contractStatuses = map[string]bool{
	"PENDING_TRADING": true, "TRADING": true, "EXPIRED": true,
}

// contractMonthCodes - ký tự tháng đáo hạn (D2): F=1, G=2, H=3, J=4, K=5, M=6,
// N=7, Q=8, U=9, V=10, X=11, Z=12 (bảng mã futures chuẩn).
var contractMonthCodes = map[byte]int{
	'F': 1, 'G': 2, 'H': 3, 'J': 4, 'K': 5, 'M': 6,
	'N': 7, 'Q': 8, 'U': 9, 'V': 10, 'X': 11, 'Z': 12,
}

type saveContractRequest struct {
	CommodityCode   string `json:"commodity_code"`
	ContractName    string `json:"contract_name"`
	LastTradingDay  string `json:"last_trading_day"`
	FirstNoticeDay  string `json:"first_notice_day"`
	ExpiryMonth     int    `json:"expiry_month"`
	ExpiryYear      int    `json:"expiry_year"`
	FloorPrice      string `json:"floor_price"`
	CeilingPrice    string `json:"ceiling_price"`
	ReferencePrice  string `json:"reference_price"`
	SettlementPrice string `json:"settlement_price"`
	Status          string `json:"status"`
	VersionID       int64  `json:"version_id"`
}

func (h *ParamsHandler) SaveContract(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimSpace(r.PathValue("code"))
	if err := appsec.ValidateID(code); err != nil {
		paramsBadRequest(w, "contract_code không hợp lệ: "+err.Error())
		return
	}
	var req saveContractRequest
	if !decodeBody(w, r, &req) {
		return
	}
	contract, ok := loadOrNew(w, r, code, h.repo.GetContract, func() *entity.ContractConfig {
		return &entity.ContractConfig{ContractCode: code, Status: "PENDING_TRADING"}
	})
	if !ok {
		return
	}
	isNew := contract.VersionID == 0
	if !requireVersion(w, isNew, req.VersionID) {
		return
	}
	// 09-52: 409 EXPLICIT cho dòng ĐÃ TỒN TẠI — mirror account-types 09-47.
	if !isNew && req.VersionID != contract.VersionID {
		WriteError(w, http.StatusConflict, ErrCodeParamsConflict,
			"version_id lệch: bản ghi đã thay đổi từ khi bạn đọc, vui lòng tải lại")
		return
	}
	// Snapshot CŨ (D2) — chụp SAU khi load, TRƯỚC khi apply req. Dòng mới thì oldData = nil.
	var oldData any
	if !isNew {
		if b, merr := json.Marshal(contract); merr == nil {
			oldData = json.RawMessage(b)
		}
	}
	// 09-39: snapshot dòng ĐANG LƯU để biết field nào client thực sự đổi ⇒
	// chỉ validate phần đổi (dòng cũ `ZLEK26` có `status='ACTIVE'` ngoài enum
	// và `expiry_year=2026` lệch mã "25" ⇒ vẫn phải sửa được field khác).
	before := *contract
	if req.CommodityCode != "" {
		contract.CommodityCode = strings.TrimSpace(req.CommodityCode)
	}
	if req.ContractName != "" {
		contract.ContractName = strings.TrimSpace(req.ContractName)
	}
	if req.ExpiryMonth > 0 {
		contract.ExpiryMonth = req.ExpiryMonth
	}
	if req.ExpiryYear > 0 {
		contract.ExpiryYear = req.ExpiryYear
	}
	if req.Status != "" {
		contract.Status = strings.TrimSpace(req.Status)
	}

	// Ngày: chuỗi ISO `YYYY-MM-DD`. Để trống ⇒ giữ nguyên (NULL hợp lệ cho
	// `first_notice_day`; `last_trading_day` NOT NULL nên client phải gửi).
	if raw := strings.TrimSpace(req.FirstNoticeDay); raw != "" {
		d, perr := time.Parse("2006-01-02", raw)
		if perr != nil {
			paramsBadRequest(w, "first_notice_day phải là ngày YYYY-MM-DD")
			return
		}
		contract.FirstNoticeDay = &d
	}
	if raw := strings.TrimSpace(req.LastTradingDay); raw != "" {
		d, perr := time.Parse("2006-01-02", raw)
		if perr != nil {
			paramsBadRequest(w, "last_trading_day phải là ngày YYYY-MM-DD")
			return
		}
		contract.LastTradingDay = &d
	}
	if isNew && contract.LastTradingDay == nil {
		paramsBadRequest(w, "last_trading_day là bắt buộc khi tạo hợp đồng mới")
		return
	}

	// Giá: parse từ CHUỖI (Rule #1), chặn vượt scale cột NUMERIC(18,4) —
	// Postgres **làm tròn âm thầm** nếu gửi nhiều hơn 4 chữ số thập phân.
	for _, f := range []struct {
		label string
		raw   string
		dst   *decimal.Decimal
	}{
		{"floor_price", req.FloorPrice, &contract.FloorPrice},
		{"ceiling_price", req.CeilingPrice, &contract.CeilingPrice},
		{"reference_price", req.ReferencePrice, &contract.ReferencePrice},
		{"settlement_price", req.SettlementPrice, &contract.SettlementPrice},
	} {
		if f.raw == "" {
			continue
		}
		d, perr := decimal.NewFromString(strings.TrimSpace(f.raw))
		if perr != nil {
			paramsBadRequest(w, f.label+" phải là số thập phân dạng chuỗi, ví dụ \"2500.0000\"")
			return
		}
		if -d.Exponent() > 4 {
			paramsBadRequest(w, f.label+" tối đa 4 chữ số thập phân (cột DB là NUMERIC(18,4))")
			return
		}
		*f.dst = d
	}

	// ── 09-39: validate nghiệp vụ hợp đồng (mã HĐ, ngày, giá, bước giá, trạng thái) ──
	if err := h.validateContract(r.Context(), contract, before, isNew); err != "" {
		paramsBadRequest(w, err)
		return
	}

	// 09-39: `maker_id` = NGƯỜI VỪA GHI (từ token), không lấy từ body
	// (client kiểm soát được ⇒ mất vết người sửa). 09-52: CHECKER do DUYET ghi.
	contract.CheckerID = ""
	if actor := actorFrom(r).UserID; actor != "" {
		contract.MakerID = actor
	}

	contract.VersionID = req.VersionID
	// 09-52: chỉ 1 GD PENDING cho 1 mã (D8).
	if err := h.ensureNoPending(r.Context(), "CONTRACT", code); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	transCode := entity.TransCodeEdit
	if isNew {
		transCode = entity.TransCodeAdd
	}
	tx, err := h.pcs.SubmitApprovalTransaction(
		r.Context(), transCode, "CONTRACT", code, oldData, contract, actorFrom(r))
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	if isNew {
		WriteCreated(w, tx)
		return
	}
	WriteSuccess(w, tx)
}

// validateContract kiểm tra nghiệp vụ hợp đồng (09-39).
//
// Quy tắc: **chỉ kiểm field ĐÃ ĐỔI** so với dòng đang lưu (mã HĐ — vì là
// khoá — luôn được kiểm). Nhờ vậy dòng cũ (`ZLEK26`: `status='ACTIVE'` ngoài
// enum 3 giá trị, `expiry_year=2026` lệch 2 số cuối của mã "25") vẫn sửa được
// field khác mà không vi phạm. Khi TẠO ⇒ mọi field đều "đã đổi" ⇒ kiểm hết.
//
// Trả về chuỗi lỗi (rỗng = hợp lệ).
func (h *ParamsHandler) validateContract(ctx context.Context, c *entity.ContractConfig, before entity.ContractConfig, isNew bool) string {
	changed := map[string]bool{
		"commodity_code":   c.CommodityCode != before.CommodityCode,
		"contract_name":    c.ContractName != before.ContractName,
		"expiry_month":     c.ExpiryMonth != before.ExpiryMonth,
		"expiry_year":      c.ExpiryYear != before.ExpiryYear,
		"status":           c.Status != before.Status,
		"last_trading_day": !sameContractDate(c.LastTradingDay, before.LastTradingDay),
		"first_notice_day": !sameContractDate(c.FirstNoticeDay, before.FirstNoticeDay),
		"floor_price":      !c.FloorPrice.Equal(before.FloorPrice),
		"ceiling_price":    !c.CeilingPrice.Equal(before.CeilingPrice),
		"reference_price":  !c.ReferencePrice.Equal(before.ReferencePrice),
		"settlement_price": !c.SettlementPrice.Equal(before.SettlementPrice),
	}
	if isNew {
		for k := range changed {
			changed[k] = true
		}
	}
	anyChanged := func(keys ...string) bool {
		for _, k := range keys {
			if changed[k] {
				return true
			}
		}
		return false
	}

	// ── Mã HĐ (luôn kiểm): 3 ký tự mã HH + ký tự tháng + 2 số năm ──
	if len(c.ContractCode) != contractCodeLen {
		return "Mã hợp đồng phải có 6 ký tự: 3 ký tự mã hàng hóa + 1 ký tự tháng (F G H J K M N Q U V X Z) + 2 số cuối năm"
	}
	month, ok := contractMonthCodes[c.ContractCode[3]]
	if !ok {
		return "Ký tự tháng trong mã hợp đồng phải là F G H J K M N Q U V X Z (tháng 1..12)"
	}
	if len(c.CommodityCode) < 3 {
		return "Mã hàng hóa phải có tối thiểu 3 ký tự để ghép mã hợp đồng"
	}
	if !strings.HasPrefix(c.ContractCode, c.CommodityCode[:3]) {
		return "Mã hợp đồng phải bắt đầu bằng 3 ký tự đầu của mã hàng hóa (" + c.CommodityCode[:3] + ")"
	}
	year, _ := strconv.Atoi(c.ContractCode[4:6])
	year += 2000

	// ── Tháng/Năm đến hạn phải khớp ký tự trong mã (D3) ──
	if anyChanged("expiry_month", "expiry_year") {
		if c.ExpiryMonth != month {
			return "Tháng đến hạn phải khớp ký tự tháng trong mã hợp đồng (" + strconv.Itoa(month) + ")"
		}
		if c.ExpiryYear != year {
			return "Năm đến hạn phải khớp 2 số cuối trong mã hợp đồng (" + strconv.Itoa(year) + ")"
		}
	}
	if anyChanged("expiry_month") && (c.ExpiryMonth < 1 || c.ExpiryMonth > 12) {
		return "Tháng đến hạn phải từ 1 đến 12"
	}
	if anyChanged("expiry_year") && c.ExpiryYear < 2000 {
		return "Năm đến hạn phải từ 2000 trở lên"
	}

	// ── Tên hợp đồng ──
	if anyChanged("contract_name") && c.ContractName == "" {
		return "Tên hợp đồng là bắt buộc"
	}
	if len([]rune(c.ContractName)) > maxContractNameLen {
		return "Tên hợp đồng tối đa 255 ký tự"
	}

	// ── Mã hàng hóa: khoá tự nhiên (mã HĐ = tiền tố HH) ──
	if !isNew && c.CommodityCode != before.CommodityCode {
		return "Không được đổi mã hàng hóa của hợp đồng đã tạo"
	}

	// ── Hàng hóa phải tồn tại (đồng thời lấy bước giá để kiểm giá) ──
	comm, err := h.repo.GetCommodity(ctx, c.CommodityCode)
	if err != nil {
		return "Mã hàng hóa không tồn tại: " + c.CommodityCode
	}

	// ── Ngày: GDCC bắt buộc khi tạo; GDCC > ngày thông báo đầu tiên (D6) ──
	if isNew && c.LastTradingDay == nil {
		return "Ngày giao dịch cuối cùng là bắt buộc"
	}
	if c.LastTradingDay != nil && c.FirstNoticeDay != nil &&
		!c.LastTradingDay.After(*c.FirstNoticeDay) {
		return "Ngày giao dịch cuối cùng phải sau ngày thông báo đầu tiên"
	}

	// ── Giá: > 0, sàn ≤ trần, tham chiếu trong [sàn, trần] ──
	if anyChanged("floor_price", "ceiling_price", "reference_price", "settlement_price") {
		for _, f := range []struct {
			label string
			val   decimal.Decimal
		}{
			{"Giá sàn", c.FloorPrice},
			{"Giá trần", c.CeilingPrice},
			{"Giá thanh toán", c.SettlementPrice},
		} {
			if f.val.Sign() <= 0 {
				return f.label + " phải lớn hơn 0"
			}
		}
		if c.FloorPrice.GreaterThan(c.CeilingPrice) {
			return "Giá sàn không được lớn hơn giá trần"
		}
		if c.ReferencePrice.Sign() > 0 &&
			(c.ReferencePrice.LessThan(c.FloorPrice) || c.ReferencePrice.GreaterThan(c.CeilingPrice)) {
			return "Giá tham chiếu phải nằm trong khoảng [giá sàn, giá trần]"
		}
		// Bước giá (D5): giá phải là BỘI SỐ của `min_tick_step` của hàng hóa.
		step := comm.MinTickStep
		if step.Sign() <= 0 {
			step = decimal.NewFromInt(1)
		}
		for _, f := range []struct {
			label string
			val   decimal.Decimal
		}{
			{"Giá sàn", c.FloorPrice},
			{"Giá trần", c.CeilingPrice},
			{"Giá tham chiếu", c.ReferencePrice},
		} {
			if f.val.Sign() <= 0 {
				continue
			}
			if !f.val.Mod(step).IsZero() {
				return f.label + " phải là bội số của bước giá hàng hóa (" + step.String() + ")"
			}
		}
	}

	// ── Trạng thái CK (3 giá trị) + nếu GDCC = hôm nay thì chỉ EXPIRED (D7) ──
	if anyChanged("status") && !contractStatuses[c.Status] {
		return "Trạng thái hợp đồng không hợp lệ (PENDING_TRADING | TRADING | EXPIRED)"
	}
	if anyChanged("status", "last_trading_day") && c.LastTradingDay != nil &&
		c.LastTradingDay.Format("2006-01-02") == time.Now().Format("2006-01-02") &&
		c.Status != "EXPIRED" {
		return "Ngày giao dịch cuối cùng là hôm nay nên trạng thái phải là EXPIRED"
	}
	return ""
}

// sameContractDate so 2 ngày (nil-safe) — dùng để biết field ngày có đổi không.
func sameContractDate(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Format("2006-01-02") == b.Format("2006-01-02")
}

// DeleteContract = SUBMIT GD 9997 (09-52). KHÔNG xóa vật lý — duyệt xong
// engine set `status = EXPIRED`.
//
// Mã dev seed (`ZLEK26`) bị CHẶN: market watch + WebSocket giá đọc dòng đó
// (dữ liệu chung với dev-server) — xoá ⇒ các màn khác mất dữ liệu.
func (h *ParamsHandler) DeleteContract(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimSpace(r.PathValue("code"))
	if err := appsec.ValidateID(code); err != nil {
		paramsBadRequest(w, "Mã hợp đồng không hợp lệ: "+err.Error())
		return
	}
	if code == devSeedContractCode {
		WriteError(w, http.StatusConflict, ErrCodeParamsConflict,
			"Mã hợp đồng "+devSeedContractCode+" là dữ liệu dev seed (market watch và WebSocket giá dùng chung) — không xoá được")
		return
	}
	var req deleteMemberRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if !requireVersion(w, false, req.VersionID) {
		return
	}
	contract, err := h.repo.GetContract(r.Context(), code)
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	// 09-52: version-guard EXPLICIT — submit lane không ghi bảng nên khóa lạc
	// quan của repo không còn tự bắt lệch phiên bản nữa.
	if req.VersionID != contract.VersionID {
		WriteError(w, http.StatusConflict, ErrCodeParamsConflict,
			"version_id lệch: bản ghi đã thay đổi từ khi bạn đọc, vui lòng tải lại")
		return
	}
	if err := h.ensureNoPending(r.Context(), "CONTRACT", code); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	// GD 9997: oldData + newData đều là snapshot hiện tại — duyệt set EXPIRED.
	tx, err := h.pcs.SubmitApprovalTransaction(
		r.Context(), entity.TransCodeDelete, "CONTRACT", code, contract, contract, actorFrom(r))
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, tx)
}

// ExportContractsCSV kết xuất toàn bộ hợp đồng ra CSV (09-39).
//
// BOM UTF-8 đầu file để Excel nhận đúng tiếng Việt; KHÔNG bọc envelope §1.3:
// đây là file tải về, client đọc thẳng blob.
func (h *ParamsHandler) ExportContractsCSV(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.ListContracts(r.Context(), "")
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	var buf bytes.Buffer
	buf.Write([]byte{0xEF, 0xBB, 0xBF}) // BOM UTF-8 cho Excel
	cw := csv.NewWriter(&buf)
	if err := cw.Write([]string{
		"Mã hợp đồng", "Mã hàng hóa", "Tên hợp đồng", "Ngày thông báo đầu tiên",
		"Ngày giao dịch cuối cùng", "Tháng đến hạn", "Năm đến hạn", "Giá sàn",
		"Giá trần", "Giá tham chiếu", "Giá thanh toán", "Trạng thái",
	}); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	for _, c := range list {
		if err := cw.Write([]string{
			c.ContractCode,
			c.CommodityCode,
			c.ContractName,
			formatContractDate(c.FirstNoticeDay),
			formatContractDate(c.LastTradingDay),
			strconv.Itoa(c.ExpiryMonth),
			strconv.Itoa(c.ExpiryYear),
			c.FloorPrice.StringFixed(4),
			c.CeilingPrice.StringFixed(4),
			c.ReferencePrice.StringFixed(4),
			c.SettlementPrice.StringFixed(4),
			contractStatusLabel(c.Status),
		}); err != nil {
			writeParamsDomainError(w, err)
			return
		}
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="hop-dong.csv"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(buf.Bytes())
}

// formatContractDate trả ngày dạng YYYY-MM-DD (rỗng = không có).
func formatContractDate(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("2006-01-02")
}

// contractStatusLabel dịch mã trạng thái CK sang nhãn hiển thị tiếng Việt.
func contractStatusLabel(status string) string {
	switch status {
	case "PENDING_TRADING":
		return "Chờ giao dịch"
	case "TRADING":
		return "Giao dịch"
	case "EXPIRED":
		return "Đáo hạn"
	default:
		return status
	}
}

func (h *ParamsHandler) ListAccountTypes(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.ListAccountTypes(r.Context())
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, list)
}

func (h *ParamsHandler) GetAccountType(w http.ResponseWriter, r *http.Request) {
	a, err := h.repo.GetAccountType(r.Context(), r.PathValue("code"))
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, a)
}

// ── Enum account_types (09-47 D4/D5) ─────────────────────────────────────────
//
// Từ vựng enum **UN_SUFFIXED**: đúng hằng `entity.NatureSystem/NatureCompliance/
// NatureNormal` + seed DB (`NORMAL`). Màn 09-46 cũ dùng `NORMAL_N`/`COMPLIANCE_C`/
// `SYSTEM_S` là từ vựng chết — sửa row legacy suffix ⇒ 400 buộc chọn lại.
// Guard `params_enum_guard_test.go` so tập Go ↔ TS; validation D4/D5 dùng CHÍNH
// các map này (không khai báo lại).
var (
	accountTypeNatures    = map[string]bool{"SYSTEM": true, "COMPLIANCE": true, "NORMAL": true}
	accountTypeCategories = map[string]bool{"MARGIN_M": true, "TRADING_T": true}
	accountTypeSubtypes   = map[string]bool{"STANDARD": true, "LME": true, "SPREAD": true, "NANO": true}
	accountTypeStatuses   = map[string]bool{"ACTIVE": true, "INACTIVE": true}
)

type saveAccountTypeRequest struct {
	AccountTypeName      string `json:"account_type_name"`
	AccountCategory      string `json:"account_category"`
	Nature               string `json:"nature"`
	MarginBasketID       string `json:"margin_basket_id"`
	LimitBasketID        string `json:"limit_basket_id"`
	MaintenanceMarginPct string `json:"maintenance_margin_pct"`
	CallMarginPct        string `json:"call_margin_pct"`
	ForceClosePct        string `json:"force_close_pct"`
	ApplicableSubtype    string `json:"applicable_subtype"`
	Status               string `json:"status"`
	VersionID            int64  `json:"version_id"`
}

// SaveAccountType là **SUBMIT lane** (09-47): KHÔNG ghi bảng `account_types`.
// Nó chỉ dựng + validate dữ liệu rồi tạo GD 9999 (tạo mới) / 9998 (chỉnh sửa)
// ở `approval_transactions`. Bảng chính chỉ đổi khi CHECKER duyệt qua
// `POST /approvals/{id}/approve` (D2).
func (h *ParamsHandler) SaveAccountType(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimSpace(r.PathValue("code"))
	if err := appsec.ValidateID(code); err != nil {
		paramsBadRequest(w, "account_type_code không hợp lệ: "+err.Error())
		return
	}
	var req saveAccountTypeRequest
	if !decodeBody(w, r, &req) {
		return
	}
	accType, ok := loadOrNew(w, r, code, h.repo.GetAccountType, func() *entity.AccountTypeConfig {
		// `id` và `account_type_code` cùng lấy theo khoá trên path: RAM oracle khoá
		// map theo `ID` còn adapter PG khoá theo `account_type_code`. Đặt cả hai
		// bằng khoá này thì hai backend hành xử giống nhau, và giá trị `id` cũng
		// khớp `account_type_id` mà migration 09-27 backfill cho dữ liệu seed.
		return &entity.AccountTypeConfig{
			ID:                   code,
			AccountTypeCode:      code,
			AccountTypeName:      code,
			AccountCategory:      "MARGIN_M",
			Nature:               "NORMAL",
			MaintenanceMarginPct: decimal.RequireFromString("80"),
			CallMarginPct:        decimal.RequireFromString("70"),
			ForceClosePct:        decimal.RequireFromString("50"),
			ApplicableSubtype:    "STANDARD",
			Status:               "ACTIVE",
		}
	})
	if !ok {
		return
	}
	isNew := accType.VersionID == 0
	if !requireVersion(w, isNew, req.VersionID) {
		return
	}
	// 09-47: 409 EXPLICIT ở submit — `requireVersion` chỉ bắt `version_id` thiều,
	// còn lệch phiên bản phải 409 rõ ràng (submit lane không còn rơi xuống khóa
	// lạc quan của repo vì KHÔNG ghi bảng).
	if !isNew && req.VersionID != accType.VersionID {
		WriteError(w, http.StatusConflict, ErrCodeParamsConflict,
			"version_id lệch: bản ghi đã thay đổi từ khi bạn đọc, vui lòng tải lại")
		return
	}
	// Snapshot CŨ (D2) — chụp SAU khi load, TRƯỚC khi apply req. Dòng mới thì
	// oldData = nil (không có gì để so sánh).
	var oldData any
	if !isNew {
		if b, merr := json.Marshal(accType); merr == nil {
			oldData = json.RawMessage(b)
		}
	}
	if req.AccountTypeName != "" {
		accType.AccountTypeName = strings.TrimSpace(req.AccountTypeName)
	}
	if req.AccountCategory != "" {
		accType.AccountCategory = strings.TrimSpace(req.AccountCategory)
	}
	if req.Nature != "" {
		accType.Nature = strings.TrimSpace(req.Nature)
	}
	if req.MarginBasketID != "" {
		accType.MarginBasketID = strings.TrimSpace(req.MarginBasketID)
	}
	if req.LimitBasketID != "" {
		accType.LimitBasketID = strings.TrimSpace(req.LimitBasketID)
	}
	if req.ApplicableSubtype != "" {
		accType.ApplicableSubtype = strings.TrimSpace(req.ApplicableSubtype)
	}
	if req.Status != "" {
		accType.Status = strings.TrimSpace(req.Status)
	}
	// 09-47: `maker_id` = NGƯỜI VỪA SUBMIT (header), không nhận từ body (giả
	// mạo dấu vết được). `checker_id` reset: checker do DUYET ghi, không phải
	// do submit — và bản ghi legacy có thể đang mang checker cũ.
	accType.CheckerID = ""
	if actor := actorFrom(r).UserID; actor != "" {
		accType.MakerID = actor
	}

	// Ngưỡng ký quỹ là **số tài chính** (Rule #1): chỉ nhận chuỗi decimal.
	for _, f := range []struct {
		label string
		raw   string
		dst   *decimal.Decimal
	}{
		{"maintenance_margin_pct", req.MaintenanceMarginPct, &accType.MaintenanceMarginPct},
		{"call_margin_pct", req.CallMarginPct, &accType.CallMarginPct},
		{"force_close_pct", req.ForceClosePct, &accType.ForceClosePct},
	} {
		if f.raw == "" {
			continue
		}
		d, perr := decimal.NewFromString(f.raw)
		if perr != nil {
			paramsBadRequest(w, f.label+" phải là số thập phân dạng chuỗi, ví dụ \"80.00\"")
			return
		}
		*f.dst = d
	}

	// D6: % phải NGUYÊN trong [0,100] — spec user "co the 0-100 nguyen".
	for _, f := range []struct {
		label string
		d     decimal.Decimal
	}{
		{"maintenance_margin_pct", accType.MaintenanceMarginPct},
		{"call_margin_pct", accType.CallMarginPct},
		{"force_close_pct", accType.ForceClosePct},
	} {
		if f.d.LessThan(decimal.Zero) || f.d.GreaterThan(decimal.NewFromInt(100)) {
			paramsBadRequest(w, f.label+" phải trong khoảng 0-100")
			return
		}
		if !f.d.Truncate(0).Equal(f.d) {
			paramsBadRequest(w, f.label+" phải là số nguyên (0-100)")
			return
		}
	}

	// Thứ tự ngưỡng là bất biến nghiệp vụ: duy trì ≥ gọi ký quỹ ≥ buộc đóng.
	if accType.MaintenanceMarginPct.LessThan(accType.CallMarginPct) ||
		accType.CallMarginPct.LessThan(accType.ForceClosePct) {
		paramsBadRequest(w, "thứ tự ngưỡng sai: maintenance_margin_pct phải ≥ call_margin_pct ≥ force_close_pct")
		return
	}

	// D4/D5: validate enum TRƯỚC khi kiểm cặp (thông điệp lỗi rõ ràng hơn).
	if !accountTypeNatures[accType.Nature] {
		paramsBadRequest(w, "tính chất không hợp lệ: phải là SYSTEM, COMPLIANCE hoặc NORMAL")
		return
	}
	if !accountTypeCategories[accType.AccountCategory] {
		paramsBadRequest(w, "loại tài khoản không hợp lệ: phải là MARGIN_M hoặc TRADING_T")
		return
	}
	if !accountTypeSubtypes[accType.ApplicableSubtype] {
		paramsBadRequest(w, "loại sản phẩm không hợp lệ: phải là STANDARD, LME, SPREAD hoặc NANO")
		return
	}
	if !accountTypeStatuses[accType.Status] {
		paramsBadRequest(w, "trạng thái không hợp lệ: phải là ACTIVE hoặc INACTIVE")
		return
	}
	// D4: cặp (tính chất, loại tài khoản) — COMPLIANCE chỉ cho MARGIN_M;
	// SYSTEM/NORMAL chỉ cho TRADING_T.
	// Chỉ kiểm khi NGƯỜI DÙNG chỉ định đủ cặp: dòng mới chưa đặt gì thì mặc định
	// mk() là MARGIN_M+NORMAL (chưa hợp lệ D4) — gỡ được khi họ chọn lại trên form.
	if req.Nature != "" && req.AccountCategory != "" {
		switch accType.Nature {
		case "COMPLIANCE":
			if accType.AccountCategory != "MARGIN_M" {
				paramsBadRequest(w, "tính chất COMPLIANCE chỉ dùng cho loại tài khoản MARGIN_M (Ky quy)")
				return
			}
		case "SYSTEM", "NORMAL":
			if accType.AccountCategory != "TRADING_T" {
				paramsBadRequest(w, "tính chất SYSTEM/NORMAL chỉ dùng cho loại tài khoản TRADING_T (Giao dich)")
				return
			}
		}
	}

	// AC-4: rổ tham chiếu phải TỒN TẠI trước khi submit.
	if accType.MarginBasketID != "" {
		if _, err := h.repo.GetMarginBasket(r.Context(), accType.MarginBasketID); err != nil {
			paramsBadRequest(w, "margin_basket_id không tồn tại: "+accType.MarginBasketID)
			return
		}
	}
	if accType.LimitBasketID != "" {
		if _, err := h.repo.GetLimitBasket(r.Context(), accType.LimitBasketID); err != nil {
			paramsBadRequest(w, "limit_basket_id không tồn tại: "+accType.LimitBasketID)
			return
		}
	}

	// 09-47: 409 EXPLICIT cho dòng ĐÃ TỒN TẠI — chạy TRƯỚC D8 để client đang giữ
	// version cũ được báo "tải lại" (409) thay vì báo trùng PENDING (400) gây
	// nhầm. Dòng mới thì isNew ⇒ bỏ qua nhánh này.
	if !isNew && req.VersionID != accType.VersionID {
		WriteError(w, http.StatusConflict, ErrCodeParamsConflict,
			"version_id lệch: bản ghi đã thay đổi từ khi bạn đọc, vui lòng tải lại")
		return
	}

	// D8: chặn trùng yêu cầu PENDING cho cùng mã — chỉ với dòng MỚI (dòng đã tồn
	// tại đã bung 409 phía trên nếu lệch version; nếu trùng PENDING mà version
	// vẫn khớp thì vẫn chặn để không có 2 GD song song cho 1 mã).
	if err := h.ensureNoPendingAccountType(r.Context(), code); err != nil {
		writeParamsDomainError(w, err)
		return
	}

	accType.VersionID = req.VersionID
	transCode := entity.TransCodeEdit
	if isNew {
		transCode = entity.TransCodeAdd
	}
	tx, err := h.pcs.SubmitApprovalTransaction(
		r.Context(), transCode, "ACCOUNT_TYPE", code, oldData, accType, actorFrom(r))
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	if isNew {
		WriteCreated(w, tx)
		return
	}
	WriteSuccess(w, tx)
}

// DeleteAccountType = SUBMIT GD 9997 (09-47 D9). KHÔNG xóa vật lý:
// `sub_accounts.account_type_id` FK chặn xóa dòng đã gắn tài khoản. Duyệt xong
// ⇒ service set `status = INACTIVE`.
func (h *ParamsHandler) DeleteAccountType(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimSpace(r.PathValue("code"))
	if err := appsec.ValidateID(code); err != nil {
		paramsBadRequest(w, "account_type_code không hợp lệ: "+err.Error())
		return
	}
	accType, err := h.repo.GetAccountType(r.Context(), code)
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	if err := h.ensureNoPendingAccountType(r.Context(), code); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	// GD 9997: oldData + newData đều là snapshot hiện tại — duyệt sẽ set
	// INACTIVE lên chính bản ghi này.
	tx, err := h.pcs.SubmitApprovalTransaction(
		r.Context(), entity.TransCodeDelete, "ACCOUNT_TYPE", code, accType, accType, actorFrom(r))
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, tx)
}

// ApproveApprovalTransaction duyệt GD 9999/9998/9997. Gate ActionApprove đã
// bọc ở route; SoD (Maker ≠ Checker) do service enforce qua RBACGuard.
func (h *ParamsHandler) ApproveApprovalTransaction(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if err := h.pcs.ApproveTransaction(r.Context(), id, actorFrom(r)); err != nil {
		writeApprovalDomainError(w, err)
		return
	}
	tx, rerr := h.repo.GetApprovalTransaction(r.Context(), id)
	if rerr != nil {
		writeParamsDomainError(w, rerr)
		return
	}
	WriteSuccess(w, tx)
}

// RejectApprovalTransaction từ chối GD. `reason` BẮT BUỘC (không rỗng) để hàng
// đợi có dấu vết vì sao bị chặn.
func (h *ParamsHandler) RejectApprovalTransaction(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	var req struct {
		Reason string `json:"reason"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.Reason) == "" {
		paramsBadRequest(w, "reason là bắt buộc khi từ chối yêu cầu")
		return
	}
	if err := h.pcs.RejectTransaction(r.Context(), id, strings.TrimSpace(req.Reason), actorFrom(r)); err != nil {
		writeApprovalDomainError(w, err)
		return
	}
	tx, rerr := h.repo.GetApprovalTransaction(r.Context(), id)
	if rerr != nil {
		writeParamsDomainError(w, rerr)
		return
	}
	WriteSuccess(w, tx)
}

// ensureNoPending chặn submit trùng: chỉ 1 GD PENDING cho 1 mã của 1 aggregate.
func (h *ParamsHandler) ensureNoPending(ctx context.Context, entityType, entityID string) error {
	list, err := h.repo.ListPendingApprovalTransactions(ctx)
	if err != nil {
		return err
	}
	for _, tx := range list {
		if tx.EntityType == entityType && tx.EntityID == entityID {
			return fmt.Errorf("%w (GD %s)", ErrParamsPendingDuplicate, tx.ID)
		}
	}
	return nil
}

// ensureNoPendingAccountType chặn submit trùng (D8): chỉ 1 GD PENDING cho 1 mã.
func (h *ParamsHandler) ensureNoPendingAccountType(ctx context.Context, code string) error {
	return h.ensureNoPending(ctx, "ACCOUNT_TYPE", code)
}

// NextAccountTypeCode sinh mã tiếp theo (khuôn NextFeeCode 09-44): số lớn nhất
// +1, pad 4 chữ số.
func (h *ParamsHandler) NextAccountTypeCode(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.ListAccountTypes(r.Context())
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	max := 0
	for _, a := range list {
		if n, cerr := strconv.Atoi(strings.TrimSpace(a.AccountTypeCode)); cerr == nil && n > max {
			max = n
		}
	}
	code := strconv.Itoa(max + 1)
	for len(code) < 4 {
		code = "0" + code
	}
	WriteSuccess(w, map[string]string{"code": code})
}

// writeApprovalDomainError dịch lỗi service approve/reject sang HTTP.
func writeApprovalDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, param.ErrSoDViolation):
		WriteError(w, http.StatusForbidden, ErrCodeParamsForbidden, err.Error())
	case errors.Is(err, param.ErrTxNotFound):
		WriteError(w, http.StatusNotFound, ErrCodeParamsNotFound, err.Error())
	case errors.Is(err, param.ErrAlreadyDecided):
		paramsBadRequest(w, err.Error())
	default:
		writeParamsDomainError(w, err)
	}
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
	VersionID   int64  `json:"version_id"`
}

func (h *ParamsHandler) SaveSystemParam(w http.ResponseWriter, r *http.Request) {
	var req saveSystemParamRequest
	if !decodeBody(w, r, &req) {
		return
	}
	key := strings.TrimSpace(r.PathValue("key"))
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
	if !isNew && req.VersionID != p.VersionID {
		WriteError(w, http.StatusConflict, ErrCodeParamsConflict,
			"version_id lệch: bản ghi đã thay đổi từ khi bạn đọc, vui lòng tải lại")
		return
	}
	var oldData any
	if !isNew {
		if b, merr := json.Marshal(p); merr == nil {
			oldData = json.RawMessage(b)
		}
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
	p.CheckerID = ""
	if actor := actorFrom(r).UserID; actor != "" {
		p.MakerID = actor
	}
	p.VersionID = req.VersionID

	if err := h.ensureNoPending(r.Context(), "SYSTEM_PARAM", key); err != nil {
		writeParamsDomainError(w, err)
		return
	}

	transCode := entity.TransCodeEdit
	if isNew {
		transCode = entity.TransCodeAdd
	}
	tx, err := h.pcs.SubmitApprovalTransaction(
		r.Context(), transCode, "SYSTEM_PARAM", key, oldData, p, actorFrom(r))
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	if isNew {
		WriteCreated(w, tx)
		return
	}
	WriteSuccess(w, tx)
}

type deleteSystemParamRequest struct {
	VersionID int64 `json:"version_id"`
}

// DeleteSystemParam = SUBMIT GD 9997 (09-50): không xoá ngay, duyệt mới xoá.
func (h *ParamsHandler) DeleteSystemParam(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimSpace(r.PathValue("key"))
	if err := appsec.ValidateID(key); err != nil {
		paramsBadRequest(w, "param_key không hợp lệ: "+err.Error())
		return
	}
	var req deleteSystemParamRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if !requireVersion(w, false, req.VersionID) {
		return
	}
	p, err := h.repo.GetSystemParam(r.Context(), key)
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	if req.VersionID != p.VersionID {
		WriteError(w, http.StatusConflict, ErrCodeParamsConflict,
			"version_id lệch: bản ghi đã thay đổi từ khi bạn đọc, vui lòng tải lại")
		return
	}
	if err := h.ensureNoPending(r.Context(), "SYSTEM_PARAM", key); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	tx, err := h.pcs.SubmitApprovalTransaction(
		r.Context(), entity.TransCodeDelete, "SYSTEM_PARAM", key, p, p, actorFrom(r))
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, tx)
}

// ExportSystemParamsCSV kết xuất toàn bộ tham số hệ thống ra CSV.
//
// KHÔNG bọc envelope §1.3: đây là file tải về, client đọc thẳng blob. Vì vậy
// hàm này là endpoint duy nhất trong nhóm params không dùng `WriteSuccess`.
// BOM UTF-8 ở đầu để Excel nhận đúng tiếng Việt; tiêu đề cột theo đúng nhãn UI.
func (h *ParamsHandler) ExportSystemParamsCSV(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.ListSystemParams(r.Context())
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	var buf bytes.Buffer
	buf.Write([]byte{0xEF, 0xBB, 0xBF}) // BOM UTF-8 cho Excel
	cw := csv.NewWriter(&buf)
	if err := cw.Write([]string{"Mã tham số", "Giá trị", "Mô tả"}); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	for _, p := range list {
		if err := cw.Write([]string{p.ParamKey, p.ParamValue, p.Description}); err != nil {
			writeParamsDomainError(w, err)
			return
		}
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="tham-so-he-thong.csv"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(buf.Bytes())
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
	VersionID     int64  `json:"version_id"`
	EffectiveDate string `json:"effective_date"`
}

// maxFXCurrencyCodeLen — cột `currency_code` là VARCHAR(10) (migration 09_09).
// `appsec.ValidateID` cho tối đa 64 ký tự ⇒ phải chặn riêng, nếu không
// Postgres trả 500 "value too long for type character varying(10)".
const maxFXCurrencyCodeLen = 10

// SaveFXRate áp chung quy tắc tiền của miền tham số: mọi tỷ giá là CHUỖI
// decimal 4 chữ số, parse bằng `decimal.NewFromString` (chấp nhận "1.2345").
// KHÔNG qua float (Rule #1) — `NewFromString` không tạo đường nào để lọt float.
//
// 09-33 bổ sung 3 chặn ở biên tin cậy:
//   - mã nguyên tệ ≤ 10 ký tự (khớp cột VARCHAR(10), nếu không ⇒ 500);
//   - tạo MỚI thì 3 tỷ giá đều BẮT BUỘC (trước đây để trống ⇒ ghi 0.0000);
//   - mọi tỷ giá phải > 0 (bảng `exchange_rates` legacy có CHECK > 0, bảng này
//     không có ⇒ tỷ giá 0 lọt vào tính ký quỹ).
func (h *ParamsHandler) SaveFXRate(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimSpace(r.PathValue("code"))
	if err := appsec.ValidateID(code); err != nil {
		paramsBadRequest(w, "currency_code không hợp lệ: "+err.Error())
		return
	}
	if len(code) > maxFXCurrencyCodeLen {
		paramsBadRequest(w, "currency_code tối đa 10 ký tự")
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
	if !isNew && req.VersionID != rate.VersionID {
		WriteError(w, http.StatusConflict, ErrCodeParamsConflict,
			"version_id lệch: bản ghi đã thay đổi từ khi bạn đọc, vui lòng tải lại")
		return
	}
	var oldData any
	if !isNew {
		if b, merr := json.Marshal(rate); merr == nil {
			oldData = json.RawMessage(b)
		}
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
			if isNew {
				paramsBadRequest(w, "thiếu "+f.label+" khi tạo mới")
				return
			}
			continue
		}
		d, perr := decimal.NewFromString(f.raw)
		if perr != nil {
			paramsBadRequest(w, f.label+" phải là số thập phân dạng chuỗi, ví dụ \"25400.0000\"")
			return
		}
		if !d.IsPositive() {
			paramsBadRequest(w, f.label+" phải lớn hơn 0")
			return
		}
		*f.dst = d
	}
	if req.Status != "" {
		rate.Status = req.Status
	}
	rate.CheckerID = ""
	if actor := actorFrom(r).UserID; actor != "" {
		rate.MakerID = actor
	}
	rate.VersionID = req.VersionID

	if err := h.ensureNoPending(r.Context(), "FX_RATE", code); err != nil {
		writeParamsDomainError(w, err)
		return
	}

	transCode := entity.TransCodeEdit
	if isNew {
		transCode = entity.TransCodeAdd
	}
	tx, err := h.pcs.SubmitApprovalTransaction(
		r.Context(), transCode, "FX_RATE", code, oldData, rate, actorFrom(r))
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	if isNew {
		WriteCreated(w, tx)
		return
	}
	WriteSuccess(w, tx)
}

type deleteFXRateRequest struct {
	VersionID int64 `json:"version_id"`
}

// DeleteFXRate = SUBMIT GD 9997 (09-50): không xoá ngay, duyệt mới xoá.
func (h *ParamsHandler) DeleteFXRate(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimSpace(r.PathValue("code"))
	if err := appsec.ValidateID(code); err != nil {
		paramsBadRequest(w, "currency_code không hợp lệ: "+err.Error())
		return
	}
	if len(code) > maxFXCurrencyCodeLen {
		paramsBadRequest(w, "currency_code tối đa 10 ký tự")
		return
	}
	var req deleteFXRateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if !requireVersion(w, false, req.VersionID) {
		return
	}
	rate, err := h.repo.GetFXRate(r.Context(), code)
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	if req.VersionID != rate.VersionID {
		WriteError(w, http.StatusConflict, ErrCodeParamsConflict,
			"version_id lệch: bản ghi đã thay đổi từ khi bạn đọc, vui lòng tải lại")
		return
	}
	if err := h.ensureNoPending(r.Context(), "FX_RATE", code); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	tx, err := h.pcs.SubmitApprovalTransaction(
		r.Context(), entity.TransCodeDelete, "FX_RATE", code, rate, rate, actorFrom(r))
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, tx)
}

// ExportFXRatesCSV kết xuất toàn bộ tỷ giá ra CSV (09-33).
//
// BOM UTF-8 ở đầu để Excel nhận đúng tiếng Việt; tỷ giá ghi **nguyên bản** 4
// chữ số theo `StringFixed(4)` (quy ước cột NUMERIC(18,4)) — không phân cách
// nghìn, không float.
//
// KHÔNG bọc envelope §1.3: đây là file tải về, client đọc thẳng blob.
func (h *ParamsHandler) ExportFXRatesCSV(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.ListFXRates(r.Context())
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	var buf bytes.Buffer
	buf.Write([]byte{0xEF, 0xBB, 0xBF}) // BOM UTF-8 cho Excel
	cw := csv.NewWriter(&buf)
	if err := cw.Write([]string{"Nguyên tệ", "Tỷ giá quy đổi", "Tỷ giá mua", "Tỷ giá bán", "Trạng thái"}); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	for _, f := range list {
		if err := cw.Write([]string{
			f.CurrencyCode,
			// `StringFixed(4)` chuẩn hoá 4 chữ số: `String()` cắt số 0 cuối
			// ("25400.0000" → "25400") và RAM/PG cho hai dạng khác nhau ⇒ CSV
			// lệch giữa adapter. 4 chữ số là quy ước của cột NUMERIC(18,4).
			f.ExchangeRate.StringFixed(4),
			f.BuyRate.StringFixed(4),
			f.SellRate.StringFixed(4),
			fxRateStatusLabel(f.Status),
		}); err != nil {
			writeParamsDomainError(w, err)
			return
		}
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="ty-gia-nguyen-te.csv"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(buf.Bytes())
}

// fxRateStatusLabel dịch mã trạng thái tỷ giá sang nhãn hiển thị tiếng Việt.
func fxRateStatusLabel(status string) string {
	switch status {
	case "ACTIVE":
		return "Đang áp dụng"
	case "INACTIVE":
		return "Ngừng áp dụng"
	default:
		return status
	}
}

// ── Trading members ──────────────────────────────────────────────────────────

// 09-36 — Thành viên kinh doanh / môi giới (HDSD 2.2.7).
//
// Khoá nghiệp vụ = **Mã thành viên** (`member_code`, UNIQUE) — cột `id` chỉ
// mirror (mẫu `commodities`). Không maker-checker (đồng bộ 09-33 `currency` +
// 09-34 `system`): tạo/sửa ghi thẳng giá trị đang hiệu lực, xoá là xoá thật
// (vẫn có khoá lạc quan `version_id`).
const (
	// maxMemberCodeLen - cột `member_code` VARCHAR(20) (migration 09_09).
	maxMemberCodeLen = 20
	// maxMemberTextLen - "Tên công ty"/"Địa chỉ" tối đa 4000 ký tự (yêu cầu
	// nghiệp vụ). `company_name` được nới sang VARCHAR(4000) ở migration 09_33;
	// `address` đã là TEXT.
	maxMemberTextLen = 4000
	// maxMemberPhoneLen - cột `phone` VARCHAR(50).
	maxMemberPhoneLen = 50
	// maxMemberWebsiteLen - cột `website` VARCHAR(255).
	maxMemberWebsiteLen = 255
)

var (
	// Mã thành viên là **số** ⇒ chỉ chấp nhận chữ số, tối đa 20 ký tự.
	memberCodeRE = regexp.MustCompile(`^[0-9]{1,20}$`)
	// Số điện thoại: kiểu số ⇒ chỉ chữ số (tối đa 50).
	memberPhoneRE = regexp.MustCompile(`^[0-9]{1,50}$`)
)

// memberTypeLabel dịch mã loại thành viên sang nhãn hiển thị tiếng Việt.
func memberTypeLabel(t string) string {
	switch t {
	case "TRADING_MEMBER":
		return "Thành viên kinh doanh"
	case "BROKERAGE_MEMBER":
		return "Thành viên môi giới"
	default:
		return t
	}
}

// memberStatusLabel dịch mã trạng thái thành viên sang nhãn hiển thị tiếng Việt.
func memberStatusLabel(s string) string {
	switch s {
	case "ACTIVE":
		return "Đang hoạt động"
	case "PAUSED":
		return "Tạm dừng giao dịch"
	case "STOPPED":
		return "Ngừng giao dịch"
	case "TERMINATED":
		return "Đã chấm dứt tư cách"
	default:
		return s
	}
}

func (h *ParamsHandler) ListTradingMembers(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.ListTradingMembers(r.Context())
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, list)
}

func (h *ParamsHandler) GetTradingMember(w http.ResponseWriter, r *http.Request) {
	m, err := h.repo.GetTradingMember(r.Context(), r.PathValue("code"))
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

// deleteMemberRequest - xoá cứng có khoá lạc quan (version_id bắt buộc).
type deleteMemberRequest struct {
	VersionID int64 `json:"version_id"`
}

func (h *ParamsHandler) SaveTradingMember(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimSpace(r.PathValue("code"))
	if err := appsec.ValidateID(code); err != nil {
		paramsBadRequest(w, "Mã thành viên không hợp lệ: "+err.Error())
		return
	}
	// Mã thành viên là **số** (HDSD 2.2.7) ⇒ chỉ chữ số, tối đa 20 ký tự.
	if !memberCodeRE.MatchString(code) {
		paramsBadRequest(w, "Mã thành viên phải là số, tối đa 20 ký tự")
		return
	}
	var req saveMemberRequest
	if !decodeBody(w, r, &req) {
		return
	}
	// `member_code` trong body (nếu có) phải khớp khoá trên URL.
	if req.MemberCode != "" && strings.TrimSpace(req.MemberCode) != code {
		paramsBadRequest(w, "Mã thành viên trong body không khớp Mã trên URL")
		return
	}
	memberType := strings.TrimSpace(req.MemberType)
	if memberType != "" && memberType != "TRADING_MEMBER" && memberType != "BROKERAGE_MEMBER" {
		paramsBadRequest(w, "Loại thành viên không hợp lệ (TRADING_MEMBER | BROKERAGE_MEMBER)")
		return
	}
	status := strings.TrimSpace(req.Status)
	switch status {
	case "", "ACTIVE", "PAUSED", "STOPPED", "TERMINATED":
	default:
		paramsBadRequest(w, "Trạng thái không hợp lệ (ACTIVE | PAUSED | STOPPED | TERMINATED)")
		return
	}
	companyName := strings.TrimSpace(req.CompanyName)
	if companyName == "" {
		paramsBadRequest(w, "Tên công ty là bắt buộc")
		return
	}
	if len([]rune(companyName)) > maxMemberTextLen {
		paramsBadRequest(w, "Tên công ty tối đa 4000 ký tự")
		return
	}
	address := strings.TrimSpace(req.Address)
	if len([]rune(address)) > maxMemberTextLen {
		paramsBadRequest(w, "Địa chỉ tối đa 4000 ký tự")
		return
	}
	phone := strings.TrimSpace(req.Phone)
	if phone != "" && !memberPhoneRE.MatchString(phone) {
		paramsBadRequest(w, "Số điện thoại phải là số, tối đa 50 ký tự")
		return
	}
	website := strings.TrimSpace(req.Website)
	if len([]rune(website)) > maxMemberWebsiteLen {
		paramsBadRequest(w, "Website tối đa 255 ký tự")
		return
	}

	m, ok := loadOrNew(w, r, code, h.repo.GetTradingMember, func() *entity.TradingMember {
		// Dòng mới: `id` mirror `member_code` (mẫu `commodities`).
		return &entity.TradingMember{ID: code, MemberCode: code, MemberType: "TRADING_MEMBER", Status: "ACTIVE"}
	})
	if !ok {
		return
	}
	isNew := m.VersionID == 0
	if !requireVersion(w, isNew, req.VersionID) {
		return
	}
	if !isNew && req.VersionID != m.VersionID {
		WriteError(w, http.StatusConflict, ErrCodeParamsConflict,
			"version_id lệch: bản ghi đã thay đổi từ khi bạn đọc, vui lòng tải lại")
		return
	}
	var oldData any
	if !isNew {
		if b, merr := json.Marshal(m); merr == nil {
			oldData = json.RawMessage(b)
		}
	}
	m.MemberCode = code
	if memberType != "" {
		m.MemberType = memberType
	}
	if status != "" {
		m.Status = status
	}
	if companyName != "" {
		m.CompanyName = companyName
	}
	if address != "" {
		m.Address = address
	}
	if phone != "" {
		m.Phone = phone
	}
	if website != "" {
		m.Website = website
	}
	m.CheckerID = ""
	if actor := actorFrom(r).UserID; actor != "" {
		m.MakerID = actor
	}
	m.VersionID = req.VersionID

	if err := h.ensureNoPending(r.Context(), "TRADING_MEMBER", code); err != nil {
		writeParamsDomainError(w, err)
		return
	}

	transCode := entity.TransCodeEdit
	if isNew {
		transCode = entity.TransCodeAdd
	}
	tx, err := h.pcs.SubmitApprovalTransaction(
		r.Context(), transCode, "TRADING_MEMBER", code, oldData, m, actorFrom(r))
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	if isNew {
		WriteCreated(w, tx)
		return
	}
	WriteSuccess(w, tx)
}

// DeleteTradingMember = SUBMIT GD 9997 (09-50): không xoá ngay, duyệt mới xoá.
func (h *ParamsHandler) DeleteTradingMember(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimSpace(r.PathValue("code"))
	if err := appsec.ValidateID(code); err != nil {
		paramsBadRequest(w, "Mã thành viên không hợp lệ: "+err.Error())
		return
	}
	if !memberCodeRE.MatchString(code) {
		paramsBadRequest(w, "Mã thành viên phải là số, tối đa 20 ký tự")
		return
	}
	var req deleteMemberRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if !requireVersion(w, false, req.VersionID) {
		return
	}
	member, err := h.repo.GetTradingMember(r.Context(), code)
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	if req.VersionID != member.VersionID {
		WriteError(w, http.StatusConflict, ErrCodeParamsConflict,
			"version_id lệch: bản ghi đã thay đổi từ khi bạn đọc, vui lòng tải lại")
		return
	}
	if err := h.ensureNoPending(r.Context(), "TRADING_MEMBER", code); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	tx, err := h.pcs.SubmitApprovalTransaction(
		r.Context(), entity.TransCodeDelete, "TRADING_MEMBER", code, member, member, actorFrom(r))
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, tx)
}

// ExportTradingMembersCSV kết xuất toàn bộ thành viên ra CSV (09-36).
//
// BOM UTF-8 đầu file để Excel nhận đúng tiếng Việt; KHÔNG bọc envelope §1.3:
// đây là file tải về, client đọc thẳng blob.
func (h *ParamsHandler) ExportTradingMembersCSV(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.ListTradingMembers(r.Context())
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	var buf bytes.Buffer
	buf.Write([]byte{0xEF, 0xBB, 0xBF}) // BOM UTF-8 cho Excel
	cw := csv.NewWriter(&buf)
	if err := cw.Write([]string{"Mã", "Thành viên", "Tên công ty", "Địa chỉ", "Số điện thoại", "Website", "Trạng thái"}); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	for _, m := range list {
		if err := cw.Write([]string{
			m.MemberCode,
			memberTypeLabel(m.MemberType),
			m.CompanyName,
			m.Address,
			m.Phone,
			m.Website,
			memberStatusLabel(m.Status),
		}); err != nil {
			writeParamsDomainError(w, err)
			return
		}
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="thanh-vien-kinh-doanh.csv"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(buf.Bytes())
}

// ── Margin ratio baskets ─────────────────────────────────────────────────────

// ── 09-41: Rổ hệ số ký quỹ (margin_ratio_baskets) ───────────────────────────
//
// Mã rổ = 4 chữ số sinh bằng nút @ (server bảo đảm **không trùng**). Trạng thái
// duyệt **read-only** (client không gửi) ⇒ server giữ giá trị đang lưu; rổ mới
// => "PENDING" (P - Chờ duyệt). Dòng "Hợp đồng ký quỹ" (`items`) ghi **qua
// PUT của rổ** (mảng đầy đủ) — xem D6 trong plan 09-41.
const (
	// maxMarginBasketNameLen - cột `basket_name` VARCHAR(255).
	maxMarginBasketNameLen = 255
	// maxMarginBasketDescriptionLen - cột `description` VARCHAR(500) (migration 09_34).
	maxMarginBasketDescriptionLen = 500
	// maxMarginRatioPct - cột NUMERIC(5,2) ⇒ tối đa 999 (đặc tả: tối đa 3 số).
	maxMarginRatioPct = 999
)

// marginBasketNatures - 3 tính chất rổ (đặc tả; default DB 'NORMAL').
var marginBasketNatures = map[string]bool{"SYSTEM": true, "COMPLIANCE": true, "NORMAL": true}

// marginBasketStatuses - 2 trạng thái (đặc tả; default DB 'ACTIVE').
var marginBasketStatuses = map[string]bool{"ACTIVE": true, "EXPIRED": true}

// marginBasketCodeRE - mã rổ 4 chữ số (nút @ sinh, ví dụ 0019).
var marginBasketCodeRE = regexp.MustCompile(`^[0-9]{4}$`)

type saveMarginBasketRequest struct {
	BasketCode  string `json:"basket_code"`
	BasketName  string `json:"basket_name"`
	Description string `json:"description"`
	Nature      string `json:"nature"`
	// Ngày ISO `YYYY-MM-DD` (client hiển thị DD/MM/YYYY).
	EffectiveDate string `json:"effective_date"`
	ExpiryDate    string `json:"expiry_date"`
	Status        string `json:"status"`
	// 09-46: bỏ `approval_status` khỏi body — "Trạng thái duyệt" là sự thật giả
	// (không có đường duyệt, Fact 09-46 #10). Client cũ gửi field này vẫn 2xx:
	// `encoding/json` bỏ field lạ. Cột DB giữ nguyên (không migration).
	// Items = con trỏ: nil = client KHÔNG gửi ⇒ giữ nguyên items đang lưu
	// (form tab 1 không sửa items — gửi mảng rỗng sẽ XOÁ SẠCH items, đúng lỗi
	// tiềm ẩn của 09-39/09-40 đã ghi).
	Items     *[]saveMarginBasketItemRequest `json:"items"`
	VersionID int64                          `json:"version_id"`
}

type saveMarginBasketItemRequest struct {
	// `id` khong nhan tu client - server sinh (xem SaveMarginBasket).
	ContractCode             string `json:"contract_code"`
	IndividualMarginRatioPct string `json:"individual_margin_ratio_pct"`
	CorporateMarginRatioPct  string `json:"corporate_margin_ratio_pct"`
}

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

func (h *ParamsHandler) SaveMarginBasket(w http.ResponseWriter, r *http.Request) {
	var req saveMarginBasketRequest
	if !decodeBody(w, r, &req) {
		return
	}
	bid := r.PathValue("id")
	b, ok := loadOrNew(w, r, bid, h.repo.GetMarginBasket, func() *entity.MarginRatioBasket {
		// 09-41: rổ mới ⇒ trạng thái duyệt "P - Chờ duyệt" (ảnh đặc tả).
		return &entity.MarginRatioBasket{ID: bid, Status: "ACTIVE", ApprovalStatus: "ACTIVE"}
	})
	if !ok {
		return
	}
	isNew := b.VersionID == 0
	if !requireVersion(w, isNew, req.VersionID) {
		return
	}
	if !isNew && req.VersionID != b.VersionID {
		WriteError(w, http.StatusConflict, ErrCodeParamsConflict,
			"version_id lệch: bản ghi đã thay đổi từ khi bạn đọc, vui lòng tải lại")
		return
	}
	var oldData any
	if !isNew {
		if ob, merr := json.Marshal(b); merr == nil {
			oldData = json.RawMessage(ob)
		}
	}
	before := *b

	// ── merge (giữ pattern cũ: chỉ ghi khi client gửi giá trị khác rỗng) ──
	if req.BasketCode != "" {
		b.BasketCode = strings.TrimSpace(req.BasketCode)
	}
	if req.BasketName != "" {
		b.BasketName = strings.TrimSpace(req.BasketName)
	}
	b.Description = strings.TrimSpace(req.Description)
	if req.Nature != "" {
		b.Nature = strings.TrimSpace(req.Nature)
	}
	if req.Status != "" {
		b.Status = strings.TrimSpace(req.Status)
	}
	// Ngày: ISO `YYYY-MM-DD` (client hiển thị DD/MM/YYYY).
	if raw := strings.TrimSpace(req.EffectiveDate); raw != "" {
		d, perr := time.Parse("2006-01-02", raw)
		if perr != nil {
			paramsBadRequest(w, "Ngày hiệu lực phải là ngày YYYY-MM-DD")
			return
		}
		b.EffectiveDate = &d
	}
	if raw := strings.TrimSpace(req.ExpiryDate); raw != "" {
		d, perr := time.Parse("2006-01-02", raw)
		if perr != nil {
			paramsBadRequest(w, "Ngày hết hạn phải là ngày YYYY-MM-DD")
			return
		}
		b.ExpiryDate = &d
	}
	// 09-42: `basket_code` phải KHỚP mã trong đường dẫn (id của rổ = mã rổ,
	// D5) — nếu lệch thì `id` dòng hạn mức (prefix = mã rổ) sẽ lệch với
	// `basket_id` => mất ý nghĩa khi đọc bảng.
	if code := strings.TrimSpace(req.BasketCode); code != "" && code != bid {
		paramsBadRequest(w, "Mã rổ không khớp với mã trong đường dẫn")
		return
	}
	// Items: chỉ thay khi client GỬI key `items` (con trỏ khác nil).
	if req.Items != nil {
		items := make([]entity.MarginRatioBasketItem, 0, len(*req.Items))
		seen := map[string]bool{}
		for i, it := range *req.Items {
			code := strings.TrimSpace(it.ContractCode)
			if code == "" {
				paramsBadRequest(w, "Dòng "+itoa(i+1)+": mã hợp đồng là bắt buộc")
				return
			}
			if seen[code] {
				paramsBadRequest(w, "Dòng "+itoa(i+1)+": mã hợp đồng bị lặp trong rổ: "+code)
				return
			}
			seen[code] = true
			ind, ierr := decimal.NewFromString(strings.TrimSpace(it.IndividualMarginRatioPct))
			if ierr != nil {
				paramsBadRequest(w, "Dòng "+itoa(i+1)+": hệ số ký quỹ cá nhân phải là số")
				return
			}
			corp, cerr := decimal.NewFromString(strings.TrimSpace(it.CorporateMarginRatioPct))
			if cerr != nil {
				paramsBadRequest(w, "Dòng "+itoa(i+1)+": hệ số ký quỹ tổ chức phải là số")
				return
			}
			// 09-41: `id` item do SERVER sinh (`<mã rổ>-<mã hợp đồng>`) - client
			// khong gửi id => khong lo trung PK (23505). Dai <= 4 + 1 + 30 = 35 <= 50.
			id := b.BasketCode + "-" + code
			items = append(items, entity.MarginRatioBasketItem{
				ID:                       id,
				BasketID:                 b.ID,
				ContractCode:             code,
				IndividualMarginRatioPct: ind,
				CorporateMarginRatioPct:  corp,
			})
		}
		b.Items = items
	}
	// 09-41: `maker_id` = NGƯỜI VỪA GHI (từ token), không lấy từ body.
	b.CheckerID = ""
	if actor := actorFrom(r).UserID; actor != "" {
		b.MakerID = actor
	}

	// ── validate nghiệp vụ (chỉ trường đã đổi) ──
	if msg := h.validateMarginBasket(r.Context(), b, before, isNew); msg != "" {
		paramsBadRequest(w, msg)
		return
	}

	if err := h.ensureNoPending(r.Context(), "MARGIN_BASKET", bid); err != nil {
		writeParamsDomainError(w, err)
		return
	}

	b.VersionID = req.VersionID
	transCode := entity.TransCodeEdit
	if isNew {
		transCode = entity.TransCodeAdd
	}
	tx, err := h.pcs.SubmitApprovalTransaction(
		r.Context(), transCode, "MARGIN_BASKET", bid, oldData, b, actorFrom(r))
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	if isNew {
		WriteCreated(w, tx)
		return
	}
	WriteSuccess(w, tx)
}

// validateMarginBasket kiểm nghiệp vụ rổ hệ số ký quỹ (09-41).
//
// Quy tắc: **chỉ kiểm trường ĐÃ ĐỔI** so với dòng đang lưu (giống 09-39) ⇒
// dòng cũ không bị chặn oan; khi TẠO thì mọi trường là "đã đổi" ⇒ kiểm hết.
// Trả về chuỗi lỗi (rỗng = hợp lệ).
func (h *ParamsHandler) validateMarginBasket(ctx context.Context, b *entity.MarginRatioBasket, before entity.MarginRatioBasket, isNew bool) string {
	changed := map[string]bool{
		"basket_code":    b.BasketCode != before.BasketCode,
		"basket_name":    b.BasketName != before.BasketName,
		"description":    b.Description != before.Description,
		"nature":         b.Nature != before.Nature,
		"effective_date": !sameContractDate(b.EffectiveDate, before.EffectiveDate),
		"expiry_date":    !sameContractDate(b.ExpiryDate, before.ExpiryDate),
		"status":         b.Status != before.Status,
	}
	if isNew {
		for k := range changed {
			changed[k] = true
		}
	}
	anyChanged := func(keys ...string) bool {
		for _, k := range keys {
			if changed[k] {
				return true
			}
		}
		return false
	}

	if anyChanged("basket_code") {
		if b.BasketCode == "" {
			return "Mã rổ là bắt buộc"
		}
		if !marginBasketCodeRE.MatchString(b.BasketCode) {
			return "Mã rổ phải gồm 4 chữ số (ví dụ 0019)"
		}
	}
	if anyChanged("basket_name") {
		if b.BasketName == "" {
			return "Tên rổ là bắt buộc"
		}
	}
	if len([]rune(b.BasketName)) > maxMarginBasketNameLen {
		return "Tên rổ tối đa 255 ký tự"
	}
	if len([]rune(b.Description)) > maxMarginBasketDescriptionLen {
		return "Diễn giải tên rổ chứng khoán tối đa 500 ký tự"
	}
	if anyChanged("nature") && !marginBasketNatures[b.Nature] {
		return "Tính chất rổ không hợp lệ (SYSTEM | COMPLIANCE | NORMAL)"
	}
	if anyChanged("status") && !marginBasketStatuses[b.Status] {
		return "Trạng thái rổ không hợp lệ (ACTIVE | EXPIRED)"
	}
	if b.EffectiveDate == nil {
		return "Ngày hiệu lực là bắt buộc"
	}
	if b.ExpiryDate != nil {
		if !b.ExpiryDate.After(*b.EffectiveDate) {
			return "Ngày hết hạn phải sau ngày hiệu lực"
		}
		// So theo phần ngày (YYYY-MM-DD) de ">= hom nay" dung ca khi het han
		// = hom nay (so sanh thoi diem se loai).
		if b.ExpiryDate.Format("2006-01-02") < time.Now().Format("2006-01-02") {
			return "Ngày hết hạn không được nhỏ hơn ngày hiện tại của hệ thống"
		}
	}
	// Dòng hợp đồng ký quỹ: mã hợp đồng phải tồn tại (cột KHÔNG có FK ⇒
	// validate ở server) + hệ số là số nguyên dương tối đa 3 số.
	for i, it := range b.Items {
		if _, err := h.repo.GetContract(ctx, it.ContractCode); err != nil {
			return "Dòng " + itoa(i+1) + ": mã hợp đồng không tồn tại: " + it.ContractCode
		}
		for _, f := range []struct {
			label string
			val   decimal.Decimal
		}{
			{"hệ số ký quỹ cá nhân", it.IndividualMarginRatioPct},
			{"hệ số ký quỹ tổ chức", it.CorporateMarginRatioPct},
		} {
			if f.val.Sign() <= 0 {
				return "Dòng " + itoa(i+1) + ": " + f.label + " phải là số nguyên dương"
			}
			if f.val.GreaterThan(decimal.NewFromInt(maxMarginRatioPct)) {
				return "Dòng " + itoa(i+1) + ": " + f.label + " tối đa 3 số"
			}
			if !f.val.Equal(f.val.Truncate(0)) {
				return "Dòng " + itoa(i+1) + ": " + f.label + " phải là số nguyên"
			}
		}
	}
	return ""
}

// DeleteMarginBasket xoá vật lý một rổ hệ số ký quỹ (09-41) — version-guard.
//
// Rổ còn dòng "Hợp đồng ký quỹ" ⇒ **409** (FK `margin_ratio_basket_items.basket_id`
// NO ACTION ⇒ để xoá sẽ lỗi 500).
func (h *ParamsHandler) DeleteMarginBasket(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if err := appsec.ValidateID(id); err != nil {
		paramsBadRequest(w, "Mã rổ không hợp lệ: "+err.Error())
		return
	}
	var req deleteMemberRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if !requireVersion(w, false, req.VersionID) {
		return
	}
	b, err := h.repo.GetMarginBasket(r.Context(), id)
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	if req.VersionID != b.VersionID {
		WriteError(w, http.StatusConflict, ErrCodeParamsConflict,
			"version_id lệch: bản ghi đã thay đổi từ khi bạn đọc, vui lòng tải lại")
		return
	}
	if len(b.Items) > 0 {
		WriteError(w, http.StatusConflict, ErrCodeParamsConflict,
			"Rổ "+id+" còn "+itoa(len(b.Items))+" dòng hợp đồng ký quỹ — không xoá được")
		return
	}
	// 09-41: `account_types.margin_basket_id` trỏ tới rổ (FK SET NULL theo DDL
	// 09_27) ⇒ xoá rổ sẽ **SET NULL im lặng** (mất liên hệ) ⇒ chặn 409.
	types, terr := h.repo.ListAccountTypes(r.Context())
	if terr != nil {
		writeParamsDomainError(w, terr)
		return
	}
	for _, at := range types {
		if at.MarginBasketID == id {
			WriteError(w, http.StatusConflict, ErrCodeParamsConflict,
				"Rổ "+id+" đang được dùng bởi loại tài khoản "+at.AccountTypeCode+" — không xoá được")
			return
		}
	}
	if err := h.ensureNoPending(r.Context(), "MARGIN_BASKET", id); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	tx, err := h.pcs.SubmitApprovalTransaction(
		r.Context(), entity.TransCodeDelete, "MARGIN_BASKET", id, b, b, actorFrom(r))
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, tx)
}

// NextMarginBasketCode sinh mã rổ 4 chữ số kế tiếp **không trùng** (09-41).
//
// Server đảm bảo "không trùng trong hệ thống" (client tự chọn thì race) ⇒
// UNIQUE `basket_code` là backstop ⇒ 409 khi trùng.
func (h *ParamsHandler) NextMarginBasketCode(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.ListMarginBaskets(r.Context())
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	max := 0
	for _, b := range list {
		if n, cerr := strconv.Atoi(strings.TrimSpace(b.BasketCode)); cerr == nil && n > max {
			max = n
		}
	}
	code := strconv.Itoa(max + 1)
	for len(code) < 4 {
		code = "0" + code
	}
	WriteSuccess(w, map[string]string{"code": code})
}

// ExportMarginBasketsCSV kết xuất toàn bộ rổ hệ số ký quỹ ra CSV (09-41).
func (h *ParamsHandler) ExportMarginBasketsCSV(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.ListMarginBaskets(r.Context())
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	rows := make([][]string, 0, len(list))
	for _, b := range list {
		rows = append(rows, []string{
			b.BasketCode,
			b.BasketName,
			b.Description,
			marginBasketNatureLabel(b.Nature),
			formatMarginDate(b.EffectiveDate),
			formatMarginDate(b.ExpiryDate),
			marginBasketStatusLabel(b.Status),
			marginBasketApprovalLabel(b.ApprovalStatus),
		})
	}
	writeMarginCSV(w, "ro-he-so-ky-quy.csv",
		[]string{"Mã rổ", "Tên rổ", "Diễn giải tên rổ chứng khoán", "Tính chất rổ",
			"Ngày hiệu lực", "Ngày hết hạn", "Trạng thái", "Trạng thái duyệt"}, rows)
}

// ExportMarginBasketItemsCSV kết xuất danh sách hợp đồng ký quỹ ra CSV (09-41).
//
// Nguồn: items của mọi rổ (repo đã nạp items kèm list) ⇒ không cần API join mới.
func (h *ParamsHandler) ExportMarginBasketItemsCSV(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.ListMarginBaskets(r.Context())
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	rows := make([][]string, 0)
	for _, b := range list {
		for _, it := range b.Items {
			rows = append(rows, []string{
				b.BasketCode,
				it.ContractCode,
				it.IndividualMarginRatioPct.StringFixed(2),
				it.CorporateMarginRatioPct.StringFixed(2),
			})
		}
	}
	writeMarginCSV(w, "hop-dong-ky-quy.csv",
		[]string{"Mã rổ", "Mã Hợp đồng", "Hệ số ký quỹ cá nhân (%)", "Hệ số ký quỹ tổ chức (%)"}, rows)
}

// writeMarginCSV ghi CSV: BOM UTF-8 + header + rows (09-41).
func writeMarginCSV(w http.ResponseWriter, filename string, header []string, rows [][]string) {
	var buf bytes.Buffer
	buf.Write([]byte{0xEF, 0xBB, 0xBF}) // BOM UTF-8 cho Excel
	cw := csv.NewWriter(&buf)
	_ = cw.Write(header)
	for _, row := range rows {
		_ = cw.Write(row)
	}
	cw.Flush()
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(buf.Bytes())
}

// formatMarginDate trả ngày DD/MM/YYYY (đúng định dạng UI), rỗng = không có.
func formatMarginDate(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("02/01/2006")
}

// marginBasketNatureLabel dịch tính chất rổ sang nhãn tiếng Việt.
func marginBasketNatureLabel(v string) string {
	switch v {
	case "SYSTEM":
		return "Hệ thống"
	case "COMPLIANCE":
		return "Tuân thủ"
	case "NORMAL":
		return "Sản phẩm"
	default:
		return v
	}
}

// marginBasketStatusLabel dịch trạng thái rổ sang nhãn tiếng Việt.
func marginBasketStatusLabel(v string) string {
	switch v {
	case "ACTIVE":
		return "Hoạt động"
	case "EXPIRED":
		return "Hết hiệu lực"
	default:
		return v
	}
}

// marginBasketApprovalLabel dịch trạng thái duyệt sang nhãn (A/P theo đặc tả).
func marginBasketApprovalLabel(v string) string {
	switch v {
	case "ACTIVE":
		return "A - Hoạt động"
	case "PENDING":
		return "P - Chờ duyệt"
	default:
		return v
	}
}

// ── 09-42: Rổ hạn mức vị thế (position_limit_baskets) ───────────────────────
//
// Mã rổ = 4 chữ số sinh bằng nút @ (server bảo đảm **không trùng**). Trạng thái
// duyệt **read-only** (client không gửi) ⇒ server giữ giá trị đang lưu; rổ mới
// => "PENDING" (P - Chờ duyệt). Dòng "Hợp đồng hạn mức" (`items`) ghi **qua
// PUT của rổ** (mảng đầy đủ) — pattern 09-41 (D6 của plan 09-42).
const (
	// maxLimitBasketNameLen - cột `basket_name` VARCHAR(255).
	maxLimitBasketNameLen = 255
	// maxLimitBasketDescriptionLen - cột `description` VARCHAR(500) (migration 09_35).
	maxLimitBasketDescriptionLen = 500
	// maxLimitInt - cột `individual_limit`/`corporate_limit` INT ⇒ tối đa 2147483647.
	maxLimitInt = 2147483647
	// maxLimitBasketItemIDLen - cột `position_limit_basket_items.id` VARCHAR(50).
	maxLimitBasketItemIDLen = 50
)

// positionLimitNatures - 3 tính chất rổ (đặc tả; default DB 'NORMAL').
var positionLimitNatures = map[string]bool{"SYSTEM": true, "COMPLIANCE": true, "NORMAL": true}

// positionLimitStatuses - 2 trạng thái (đặc tả; default DB 'ACTIVE').
var positionLimitStatuses = map[string]bool{"ACTIVE": true, "EXPIRED": true}

// positionLimitRefTypes - 2 loại tham chiếu (comment DDL 09_09).
var positionLimitRefTypes = map[string]bool{"COMMODITY": true, "CONTRACT": true}

// limitBasketCodeRE - mã rổ 4 chữ số (nút @ sinh, ví dụ 0019).
var limitBasketCodeRE = regexp.MustCompile(`^[0-9]{4}$`)

type saveLimitBasketRequest struct {
	BasketCode  string `json:"basket_code"`
	BasketName  string `json:"basket_name"`
	Description string `json:"description"`
	Nature      string `json:"nature"`
	// Ngày ISO `YYYY-MM-DD` (client hiển thị DD/MM/YYYY).
	EffectiveDate string `json:"effective_date"`
	ExpiryDate    string `json:"expiry_date"`
	Status        string `json:"status"`
	// 09-46: bỏ `approval_status` khỏi body — "Trạng thái duyệt" là sự thật giả
	// (không có đường duyệt). Client cũ gửi field này vẫn 2xx (json bỏ field lạ).
	// Items = con trỏ: nil = client KHÔNG gửi ⇒ giữ nguyên items đang lưu
	// (form tab 1 không sửa items — gửi mảng rỗng sẽ XOÁ SẠCH items).
	Items     *[]saveLimitBasketItemRequest `json:"items"`
	VersionID int64                         `json:"version_id"`
}

type saveLimitBasketItemRequest struct {
	// `id` không nhận từ client - server sinh (xem SaveLimitBasket).
	RefType         string `json:"ref_type"`
	RefCode         string `json:"ref_code"`
	IndividualLimit string `json:"individual_limit"`
	CorporateLimit  string `json:"corporate_limit"`
}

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

func (h *ParamsHandler) SaveLimitBasket(w http.ResponseWriter, r *http.Request) {
	var req saveLimitBasketRequest
	if !decodeBody(w, r, &req) {
		return
	}
	bid := r.PathValue("id")
	b, ok := loadOrNew(w, r, bid, h.repo.GetLimitBasket, func() *entity.PositionLimitBasket {
		// 09-42: rổ mới ⇒ trạng thái duyệt "P - Chờ duyệt" (đặc tả D7).
		return &entity.PositionLimitBasket{ID: bid, Status: "ACTIVE", ApprovalStatus: "ACTIVE"}
	})
	if !ok {
		return
	}
	isNew := b.VersionID == 0
	if !requireVersion(w, isNew, req.VersionID) {
		return
	}
	if !isNew && req.VersionID != b.VersionID {
		WriteError(w, http.StatusConflict, ErrCodeParamsConflict,
			"version_id lệch: bản ghi đã thay đổi từ khi bạn đọc, vui lòng tải lại")
		return
	}
	var oldData any
	if !isNew {
		if ob, merr := json.Marshal(b); merr == nil {
			oldData = json.RawMessage(ob)
		}
	}
	before := *b

	// ── merge (giữ pattern cũ: chỉ ghi khi client gửi giá trị khác rỗng) ──
	if req.BasketCode != "" {
		b.BasketCode = strings.TrimSpace(req.BasketCode)
	}
	if req.BasketName != "" {
		b.BasketName = strings.TrimSpace(req.BasketName)
	}
	b.Description = strings.TrimSpace(req.Description)
	if req.Nature != "" {
		b.Nature = strings.TrimSpace(req.Nature)
	}
	if req.Status != "" {
		b.Status = strings.TrimSpace(req.Status)
	}
	// Ngày: ISO `YYYY-MM-DD` (client hiển thị DD/MM/YYYY).
	if raw := strings.TrimSpace(req.EffectiveDate); raw != "" {
		d, perr := time.Parse("2006-01-02", raw)
		if perr != nil {
			paramsBadRequest(w, "Ngày hiệu lực phải là ngày YYYY-MM-DD")
			return
		}
		b.EffectiveDate = &d
	}
	if raw := strings.TrimSpace(req.ExpiryDate); raw != "" {
		d, perr := time.Parse("2006-01-02", raw)
		if perr != nil {
			paramsBadRequest(w, "Ngày hết hạn phải là ngày YYYY-MM-DD")
			return
		}
		b.ExpiryDate = &d
	}
	// Items: chỉ thay khi client GỬI key `items` (con trỏ khác nil).
	if req.Items != nil {
		items := make([]entity.PositionLimitBasketItem, 0, len(*req.Items))
		seen := map[string]bool{}
		for i, it := range *req.Items {
			refType := strings.TrimSpace(strings.ToUpper(it.RefType))
			if refType == "" {
				paramsBadRequest(w, "Dòng "+itoa(i+1)+": loại tham chiếu là bắt buộc")
				return
			}
			if !positionLimitRefTypes[refType] {
				paramsBadRequest(w, "Dòng "+itoa(i+1)+": loại tham chiếu không hợp lệ (COMMODITY | CONTRACT)")
				return
			}
			refCode := strings.TrimSpace(it.RefCode)
			if refCode == "" {
				paramsBadRequest(w, "Dòng "+itoa(i+1)+": mã tham chiếu là bắt buộc")
				return
			}
			key := refType + "|" + refCode
			if seen[key] {
				paramsBadRequest(w, "Dòng "+itoa(i+1)+": mã tham chiếu bị lặp trong rổ: "+refCode)
				return
			}
			seen[key] = true
			ind, ierr := parseLimitInt(it.IndividualLimit)
			if ierr != "" {
				paramsBadRequest(w, "Dòng "+itoa(i+1)+": hạn mức cá nhân "+ierr)
				return
			}
			corp, cerr := parseLimitInt(it.CorporateLimit)
			if cerr != "" {
				paramsBadRequest(w, "Dòng "+itoa(i+1)+": hạn mức tổ chức "+cerr)
				return
			}
			// 09-42: `id` do SERVER sinh, deterministic (<ma ro>-<LOAI>-<ma tham chieu>)
			// => khong lo trung PK (23505). Dai <= 4 + 1 + 9 + 1 + 30 = 45 <= 50,
			// NHUNG ngan sach do phu thuoc do dai cot cua bang nguon (commodities/
			// contracts) => guard do dai (doi 500 cua PG thanh 400 ERR_PARAMS_001).
			id := limitBasketItemID(b.BasketCode, refType, refCode)
			if len([]rune(id)) > maxLimitBasketItemIDLen {
				paramsBadRequest(w, "Dòng "+itoa(i+1)+": mã tham chiếu quá dài (mã tham chiếu tối đa 35 ký tự)")
				return
			}
			items = append(items, entity.PositionLimitBasketItem{
				ID:              id,
				BasketID:        b.ID,
				RefType:         refType,
				RefCode:         refCode,
				IndividualLimit: ind,
				CorporateLimit:  corp,
			})
		}
		b.Items = items
	}
	// 09-42: `maker_id` = NGƯỜI VỪA GHI (từ token), không lấy từ body.
	b.CheckerID = ""
	if actor := actorFrom(r).UserID; actor != "" {
		b.MakerID = actor
	}

	// ── validate nghiệp vụ (chỉ trường đã đổi) ──
	if msg := h.validateLimitBasket(r.Context(), b, before, isNew); msg != "" {
		paramsBadRequest(w, msg)
		return
	}

	if err := h.ensureNoPending(r.Context(), "LIMIT_BASKET", bid); err != nil {
		writeParamsDomainError(w, err)
		return
	}

	b.VersionID = req.VersionID
	transCode := entity.TransCodeEdit
	if isNew {
		transCode = entity.TransCodeAdd
	}
	tx, err := h.pcs.SubmitApprovalTransaction(
		r.Context(), transCode, "LIMIT_BASKET", bid, oldData, b, actorFrom(r))
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	if isNew {
		WriteCreated(w, tx)
		return
	}
	WriteSuccess(w, tx)
}

// validateLimitBasket kiểm nghiệp vụ rổ hạn mức (09-42).
//
// Quy tắc: **chỉ kiểm trường ĐÃ ĐỔI** so với dòng đang lưu (giống 09-39) ⇒
// dòng cũ không bị chặn oan; khi TẠO thì mọi trường là "đã đổi" ⇒ kiểm hết.
// Trả về chuỗi lỗi (rỗng = hợp lệ).
func (h *ParamsHandler) validateLimitBasket(ctx context.Context, b *entity.PositionLimitBasket, before entity.PositionLimitBasket, isNew bool) string {
	changed := map[string]bool{
		"basket_code":    b.BasketCode != before.BasketCode,
		"basket_name":    b.BasketName != before.BasketName,
		"description":    b.Description != before.Description,
		"nature":         b.Nature != before.Nature,
		"effective_date": !sameContractDate(b.EffectiveDate, before.EffectiveDate),
		"expiry_date":    !sameContractDate(b.ExpiryDate, before.ExpiryDate),
		"status":         b.Status != before.Status,
	}
	if isNew {
		for k := range changed {
			changed[k] = true
		}
	}
	anyChanged := func(keys ...string) bool {
		for _, k := range keys {
			if changed[k] {
				return true
			}
		}
		return false
	}

	if anyChanged("basket_code") {
		if b.BasketCode == "" {
			return "Mã rổ là bắt buộc"
		}
		if !limitBasketCodeRE.MatchString(b.BasketCode) {
			return "Mã rổ phải gồm 4 chữ số (ví dụ 0019)"
		}
	}
	if anyChanged("basket_name") {
		if b.BasketName == "" {
			return "Tên rổ là bắt buộc"
		}
	}
	if len([]rune(b.BasketName)) > maxLimitBasketNameLen {
		return "Tên rổ tối đa 255 ký tự"
	}
	if len([]rune(b.Description)) > maxLimitBasketDescriptionLen {
		return "Diễn giải tên rổ chứng khoán tối đa 500 ký tự"
	}
	if anyChanged("nature") && !positionLimitNatures[b.Nature] {
		return "Tính chất rổ không hợp lệ (SYSTEM | COMPLIANCE | NORMAL)"
	}
	if anyChanged("status") && !positionLimitStatuses[b.Status] {
		return "Trạng thái rổ không hợp lệ (ACTIVE | EXPIRED)"
	}
	if b.EffectiveDate == nil {
		return "Ngày hiệu lực là bắt buộc"
	}
	if b.ExpiryDate != nil {
		if !b.ExpiryDate.After(*b.EffectiveDate) {
			return "Ngày hết hạn phải sau ngày hiệu lực"
		}
		// So theo phần ngày (YYYY-MM-DD) de ">= hom nay" dung ca khi het han
		// = hom nay (so sanh thoi diem se loai).
		if b.ExpiryDate.Format("2006-01-02") < time.Now().Format("2006-01-02") {
			return "Ngày hết hạn không được nhỏ hơn ngày hiện tại của hệ thống"
		}
	}
	// Dòng hạn mức: mã tham chiếu phải tồn tại theo loại (cột KHÔNG có FK ⇒
	// validate ở server) + hạn mức là số nguyên dương.
	for i, it := range b.Items {
		switch it.RefType {
		case "COMMODITY":
			if _, err := h.repo.GetCommodity(ctx, it.RefCode); err != nil {
				return "Dòng " + itoa(i+1) + ": mã hàng hóa không tồn tại: " + it.RefCode
			}
		case "CONTRACT":
			if _, err := h.repo.GetContract(ctx, it.RefCode); err != nil {
				return "Dòng " + itoa(i+1) + ": mã hợp đồng không tồn tại: " + it.RefCode
			}
		default:
			return "Dòng " + itoa(i+1) + ": loại tham chiếu không hợp lệ (COMMODITY | CONTRACT)"
		}
		for _, f := range []struct {
			label string
			val   int
		}{
			{"hạn mức cá nhân", it.IndividualLimit},
			{"hạn mức tổ chức", it.CorporateLimit},
		} {
			if f.val <= 0 {
				return "Dòng " + itoa(i+1) + ": " + f.label + " phải là số nguyên dương"
			}
		}
	}
	return ""
}

// parseLimitInt đọc hạn mức (client gửi **chuỗi**) ⇒ int hợp lệ (> 0, ≤ INT max).
// Trả chuỗi lỗi (rỗng = hợp lệ).
func parseLimitInt(raw string) (int, string) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, "là bắt buộc"
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, "phải là số nguyên dương"
		}
	}
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		return 0, "phải là số nguyên dương"
	}
	if n > maxLimitInt {
		return 0, "vượt giới hạn số nguyên (tối đa 2147483647)"
	}
	return n, ""
}

// limitBasketItemID sinh `id` cho dòng hạn mức (09-42) — **server sinh**, client
// không gửi ⇒ không lo trùng PK (23505). Dạng `<mã rổ>-<LOẠI>-<mã tham chiếu>`:
// dài tối đa 4 + 1 + 9 + 1 + 30 = 45 ≤ 50 (cột `id` VARCHAR(50)).
func limitBasketItemID(basketCode, refType, refCode string) string {
	return basketCode + "-" + refType + "-" + refCode
}

// DeleteLimitBasket xoá vật lý một rổ hạn mức (09-42) — version-guard.
//
// Rổ còn dòng "Hợp đồng hạn mức" ⇒ **409** (FK `position_limit_basket_items.
// basket_id` NO ACTION ở dev DB nhưng DDL 09_09 khai CASCADE ⇒ chặn ở tầng app).
func (h *ParamsHandler) DeleteLimitBasket(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if err := appsec.ValidateID(id); err != nil {
		paramsBadRequest(w, "Mã rổ không hợp lệ: "+err.Error())
		return
	}
	var req deleteMemberRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if !requireVersion(w, false, req.VersionID) {
		return
	}
	b, err := h.repo.GetLimitBasket(r.Context(), id)
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	if req.VersionID != b.VersionID {
		WriteError(w, http.StatusConflict, ErrCodeParamsConflict,
			"version_id lệch: bản ghi đã thay đổi từ khi bạn đọc, vui lòng tải lại")
		return
	}
	if len(b.Items) > 0 {
		WriteError(w, http.StatusConflict, ErrCodeParamsConflict,
			"Rổ "+id+" còn "+itoa(len(b.Items))+" dòng hạn mức — không xoá được")
		return
	}
	// 09-42: `account_types.limit_basket_id` trỏ tới rổ (FK SET NULL theo DDL
	// 09_27) ⇒ xoá rổ sẽ **SET NULL im lặng** (mất liên hệ) ⇒ chặn 409.
	types, terr := h.repo.ListAccountTypes(r.Context())
	if terr != nil {
		writeParamsDomainError(w, terr)
		return
	}
	for _, at := range types {
		if at.LimitBasketID == id {
			WriteError(w, http.StatusConflict, ErrCodeParamsConflict,
				"Rổ "+id+" đang được dùng bởi loại tài khoản "+at.AccountTypeCode+" — không xoá được")
			return
		}
	}
	if err := h.ensureNoPending(r.Context(), "LIMIT_BASKET", id); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	tx, err := h.pcs.SubmitApprovalTransaction(
		r.Context(), entity.TransCodeDelete, "LIMIT_BASKET", id, b, b, actorFrom(r))
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, tx)
}

// NextLimitBasketCode sinh mã rổ 4 chữ số kế tiếp **không trùng** (09-42).
//
// Server đảm bảo "không trùng trong hệ thống" (client tự chọn thì race) ⇒
// UNIQUE `basket_code` là backstop ⇒ 409 khi trùng.
func (h *ParamsHandler) NextLimitBasketCode(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.ListLimitBaskets(r.Context())
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	max := 0
	for _, b := range list {
		if n, cerr := strconv.Atoi(strings.TrimSpace(b.BasketCode)); cerr == nil && n > max {
			max = n
		}
	}
	code := strconv.Itoa(max + 1)
	for len(code) < 4 {
		code = "0" + code
	}
	WriteSuccess(w, map[string]string{"code": code})
}

// ExportLimitBasketsCSV kết xuất toàn bộ rổ hạn mức ra CSV (09-42).
func (h *ParamsHandler) ExportLimitBasketsCSV(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.ListLimitBaskets(r.Context())
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	rows := make([][]string, 0, len(list))
	for _, b := range list {
		rows = append(rows, []string{
			b.BasketCode,
			b.BasketName,
			b.Description,
			limitBasketNatureLabel(b.Nature),
			formatLimitDate(b.EffectiveDate),
			formatLimitDate(b.ExpiryDate),
			limitBasketStatusLabel(b.Status),
			limitBasketApprovalLabel(b.ApprovalStatus),
		})
	}
	writeLimitCSV(w, "ro-han-muc.csv",
		[]string{"Mã rổ", "Tên rổ", "Diễn giải tên rổ chứng khoán", "Tính chất rổ",
			"Ngày hiệu lực", "Ngày hết hạn", "Trạng thái", "Trạng thái duyệt"}, rows)
}

// ExportLimitBasketItemsCSV kết xuất danh sách hợp đồng hạn mức ra CSV (09-42).
//
// Nguồn: items của mọi rổ (repo đã nạp items kèm list) ⇒ không cần API join mới.
func (h *ParamsHandler) ExportLimitBasketItemsCSV(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.ListLimitBaskets(r.Context())
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	rows := make([][]string, 0)
	for _, b := range list {
		for _, it := range b.Items {
			rows = append(rows, []string{
				b.BasketCode,
				b.BasketName,
				limitBasketRefTypeLabel(it.RefType),
				it.RefCode,
				strconv.Itoa(it.IndividualLimit),
				strconv.Itoa(it.CorporateLimit),
			})
		}
	}
	writeLimitCSV(w, "hop-dong-han-muc.csv",
		[]string{"Mã rổ", "Tên rổ", "Loại tham chiếu", "Mã tham chiếu",
			"Hạn mức cá nhân", "Hạn mức tổ chức"}, rows)
}

// writeLimitCSV ghi CSV: BOM UTF-8 + header + rows (09-42).
func writeLimitCSV(w http.ResponseWriter, filename string, header []string, rows [][]string) {
	var buf bytes.Buffer
	buf.Write([]byte{0xEF, 0xBB, 0xBF}) // BOM UTF-8 cho Excel
	cw := csv.NewWriter(&buf)
	_ = cw.Write(header)
	for _, row := range rows {
		_ = cw.Write(row)
	}
	cw.Flush()
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(buf.Bytes())
}

// formatLimitDate trả ngày DD/MM/YYYY (đúng định dạng UI), rỗng = không có.
func formatLimitDate(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("02/01/2006")
}

// limitBasketNatureLabel dịch tính chất rổ sang nhãn tiếng Việt.
func limitBasketNatureLabel(v string) string {
	switch v {
	case "SYSTEM":
		return "Hệ thống"
	case "COMPLIANCE":
		return "Tuân thủ"
	case "NORMAL":
		return "Sản phẩm"
	default:
		return v
	}
}

// limitBasketStatusLabel dịch trạng thái rổ sang nhãn tiếng Việt.
func limitBasketStatusLabel(v string) string {
	switch v {
	case "ACTIVE":
		return "Hoạt động"
	case "EXPIRED":
		return "Hết hiệu lực"
	default:
		return v
	}
}

// limitBasketApprovalLabel dịch trạng thái duyệt sang nhãn (A/P theo đặc tả).
func limitBasketApprovalLabel(v string) string {
	switch v {
	case "ACTIVE":
		return "A - Hoạt động"
	case "PENDING":
		return "P - Chờ duyệt"
	default:
		return v
	}
}

// limitBasketRefTypeLabel dịch loại tham chiếu sang nhãn tiếng Việt.
func limitBasketRefTypeLabel(v string) string {
	switch v {
	case "COMMODITY":
		return "Theo Hàng hóa"
	case "CONTRACT":
		return "Theo Hợp đồng"
	default:
		return v
	}
}

// ── 09-44: Biểu phí (fee_schedules) + chi tiết ──────────────────────────────
//
// Mã biểu phí: nút @ sinh (server bảo đảm **không trùng**) **hoặc** người dùng
// nhập mã bất kỳ (theo đặc tả) ⇒ ô mã **EDITABLE** (khác 09-41/09-42). Dòng
// chi tiết (`details`) ghi **qua PUT của biểu phí** (mảng đầy đủ) — pattern
// 09-41/09-42 (D9 của plan 09-44).
const (
	// maxFeeCodeLen - cột `fee_code` VARCHAR(50).
	maxFeeCodeLen = 50
	// maxFeeNameLen - cột `fee_name` VARCHAR(255).
	maxFeeNameLen = 255
	// maxFeeDecimalScale - cột NUMERIC(18,4) ⇒ chặn > 4 dp (Postgres làm tròn âm thầm).
	maxFeeDecimalScale = 4
)

// feeTypes - 3 loại biểu phí (đặc tả; default DB 'TRADING_FEE').
var feeTypes = map[string]bool{"TRADING_FEE": true, "CASH_INTEREST": true, "IM_INTEREST": true}

// feeNatures - 3 tính chất biểu phí (đặc tả; default DB 'NORMAL').
var feeNatures = map[string]bool{"SYSTEM": true, "NORMAL": true, "CUSTOMER": true}

// feeScopes - 3 phạm vi áp dụng (đặc tả; default DB 'ALL').
var feeScopes = map[string]bool{"ALL": true, "COMMODITY": true, "CONTRACT": true}

// feeCalcTypes - 3 loại: Cố định | Lũy tiến | Bậc tháng (2 cái sau "chưa sử dụng").
var feeCalcTypes = map[string]bool{"FIXED": true, "PROGRESSIVE": true, "TIERED": true}

// feeCalcModes - 3 cách tính: Giá trị cố định | Tỷ lệ phần trăm | Giá trị quy định.
var feeCalcModes = map[string]bool{"FIXED_VALUE": true, "PERCENT": true, "PRESCRIBED": true}

// feeCalcBases - 2 cách tính theo: Giá trị giao dịch | Số lượng giao dịch.
var feeCalcBases = map[string]bool{"TRANSACTION_VALUE": true, "TRANSACTION_QTY": true}

// feeStatuses - 2 trạng thái: Hoạt động | Không hoạt động (default DB 'ACTIVE').
var feeStatuses = map[string]bool{"ACTIVE": true, "INACTIVE": true}

// feeChannels - 6 kênh giao dịch (default DB 'ALL').
var feeChannels = map[string]bool{"ALL": true, "ONLINE": true, "FLOOR": true, "CALL_CENTER": true, "MOBILE": true, "OPEN_API": true}

// feeOrderSides - 3 loại lệnh (default DB 'ALL').
var feeOrderSides = map[string]bool{"ALL": true, "BUY": true, "SELL": true}

// feeRefTypes - 2 loại tham chiếu của dòng chi tiết (COMMODITY/CONTRACT).
var feeRefTypes = map[string]bool{"COMMODITY": true, "CONTRACT": true}

type saveFeeScheduleRequest struct {
	FeeCode   string `json:"fee_code"`
	FeeName   string `json:"fee_name"`
	FeeType   string `json:"fee_type"`
	Nature    string `json:"nature"`
	Scope     string `json:"scope"`
	CalcType  string `json:"calc_type"`
	CalcMode  string `json:"calc_mode"`
	CalcBasis string `json:"calc_basis"`
	Channel   string `json:"channel"`
	OrderSide string `json:"order_side"`
	Status    string `json:"status"`
	VersionID int64  `json:"version_id"`
	MinFee    string `json:"min_fee"`
	MaxFee    string `json:"max_fee"`
	FeeValue  string `json:"fee_value"`
	// Ngày ISO `YYYY-MM-DD` (client hiển thị DD/MM/YYYY).
	EffectiveDate string `json:"effective_date"`
	ExpiryDate    string `json:"expiry_date"`
	// Details = con trỏ: nil = client KHÔNG gửi ⇒ giữ nguyên chi tiết đang lưu
	// (form tab 1 không sửa chi tiết — gửi mảng rỗng sẽ XOÁ SẠCH chi tiết).
	Details *[]feeDetailInput `json:"details"`
}

// feeDetailInput là dòng chi tiết của biểu phí; `fee_value` là CHUỖI decimal
// (Rule #1) vì đây là tiền/biểu phí. `id` KHÔNG nhận từ client - server sinh.
type feeDetailInput struct {
	RefType  string `json:"ref_type"`
	RefCode  string `json:"ref_code"`
	FeeValue string `json:"fee_value"`
}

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

func (h *ParamsHandler) SaveFeeSchedule(w http.ResponseWriter, r *http.Request) {
	var req saveFeeScheduleRequest
	if !decodeBody(w, r, &req) {
		return
	}
	fid := r.PathValue("id")
	f, ok := loadOrNew(w, r, fid, h.repo.GetFeeSchedule, func() *entity.FeeScheduleConfig {
		// 09-44: rổ mới ⇒ set TƯỜNG MINH theo default của DB (Facts #1) vì INSERT
		// liệt kê đủ cột ⇒ default của DB KHÔNG bao giờ được dùng.
		return &entity.FeeScheduleConfig{
			ID: fid, Status: "ACTIVE", FeeType: "TRADING_FEE", Nature: "NORMAL",
			Scope: "ALL", CalcType: "FIXED", CalcMode: "FIXED_VALUE",
			CalcBasis: "TRANSACTION_QTY", Channel: "ALL", OrderSide: "ALL",
		}
	})
	if !ok {
		return
	}
	isNew := f.VersionID == 0
	if !requireVersion(w, isNew, req.VersionID) {
		return
	}
	if !isNew && req.VersionID != f.VersionID {
		WriteError(w, http.StatusConflict, ErrCodeParamsConflict,
			"version_id lệch: bản ghi đã thay đổi từ khi bạn đọc, vui lòng tải lại")
		return
	}
	var oldData any
	if !isNew {
		if ob, merr := json.Marshal(f); merr == nil {
			oldData = json.RawMessage(ob)
		}
	}
	before := *f

	// ── merge (giữ pattern cũ: chỉ ghi khi client gửi giá trị khác rỗng) ──
	if req.FeeCode != "" {
		f.FeeCode = strings.TrimSpace(req.FeeCode)
	}
	if req.FeeName != "" {
		f.FeeName = strings.TrimSpace(req.FeeName)
	}
	if req.FeeType != "" {
		f.FeeType = strings.TrimSpace(req.FeeType)
	}
	if req.Nature != "" {
		f.Nature = strings.TrimSpace(req.Nature)
	}
	if req.Scope != "" {
		f.Scope = strings.TrimSpace(req.Scope)
	}
	if req.CalcType != "" {
		f.CalcType = strings.TrimSpace(req.CalcType)
	}
	if req.CalcMode != "" {
		f.CalcMode = strings.TrimSpace(req.CalcMode)
	}
	if req.CalcBasis != "" {
		f.CalcBasis = strings.TrimSpace(req.CalcBasis)
	}
	if req.Channel != "" {
		f.Channel = strings.TrimSpace(req.Channel)
	}
	if req.OrderSide != "" {
		f.OrderSide = strings.TrimSpace(req.OrderSide)
	}
	if req.Status != "" {
		f.Status = strings.TrimSpace(req.Status)
	}
	// Ngày: ISO `YYYY-MM-DD` (client hiển thị DD/MM/YYYY).
	if raw := strings.TrimSpace(req.EffectiveDate); raw != "" {
		d, perr := time.Parse("2006-01-02", raw)
		if perr != nil {
			paramsBadRequest(w, "Ngày hiệu lực phải là ngày YYYY-MM-DD")
			return
		}
		f.EffectiveDate = &d
	}
	if raw := strings.TrimSpace(req.ExpiryDate); raw != "" {
		d, perr := time.Parse("2006-01-02", raw)
		if perr != nil {
			paramsBadRequest(w, "Ngày hết hạn phải là ngày YYYY-MM-DD")
			return
		}
		f.ExpiryDate = &d
	}

	// 09-44: mã biểu phí là **khoá của dòng** (id = mã trong đường dẫn) ⇒ không
	// được đổi sau khi tạo (giống 09-41/09-42) ⇒ lệch ⇒ 400.
	if code := strings.TrimSpace(req.FeeCode); code != "" && code != fid {
		paramsBadRequest(w, "Mã biểu phí không khớp với mã trong đường dẫn")
		return
	}
	// 09-44: mã tự do nhưng **không** được chứa ký tự điều khiển (NUL ⇒ PG
	// từ chối VARCHAR ⇒ lỗi thô 500).
	if strings.ContainsFunc(f.FeeCode, func(r rune) bool { return r < 0x20 || r == 0x7f }) {
		paramsBadRequest(w, "Mã biểu phí không được chứa ký tự điều khiển")
		return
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
		if d.Exponent() < -maxFeeDecimalScale {
			paramsBadRequest(w, label+" tối đa 4 chữ số thập phân (cột NUMERIC(18,4))")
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
	if req.Details != nil {
		details := make([]entity.FeeScheduleItem, 0, len(*req.Details))
		seen := map[string]bool{}
		for i, it := range *req.Details {
			refType := strings.TrimSpace(strings.ToUpper(it.RefType))
			if !feeRefTypes[refType] {
				paramsBadRequest(w, "Dòng "+itoa(i+1)+": loại tham chiếu không hợp lệ (COMMODITY | CONTRACT)")
				return
			}
			refCode := strings.TrimSpace(it.RefCode)
			if refCode == "" {
				paramsBadRequest(w, "Dòng "+itoa(i+1)+": mã tham chiếu là bắt buộc")
				return
			}
			key := refType + "|" + refCode
			if seen[key] {
				paramsBadRequest(w, "Dòng "+itoa(i+1)+": mã tham chiếu bị lặp trong biểu phí: "+refCode)
				return
			}
			seen[key] = true
			d, perr := decimal.NewFromString(strings.TrimSpace(it.FeeValue))
			if perr != nil {
				paramsBadRequest(w, "Dòng "+itoa(i+1)+": giá trị phải là số thập phân dạng chuỗi")
				return
			}
			if d.Exponent() < -maxFeeDecimalScale {
				paramsBadRequest(w, "Dòng "+itoa(i+1)+": giá trị tối đa 4 chữ số thập phân (cột NUMERIC(18,4))")
				return
			}
			// 09-44: `id` dòng chi tiết do SERVER sinh - client không gửi ⇒
			// không lo trùng PK (23505 do `id=''`).
			details = append(details, entity.FeeScheduleItem{
				ID:            feeDetailID(f.ID, refType, refCode),
				FeeScheduleID: f.ID,
				RefType:       refType,
				RefCode:       refCode,
				FeeValue:      d,
			})
		}
		f.Details = details
	}

	// 09-44: `maker_id` = NGƯỜI VỪA GHI (từ token), không lấy từ body.
	f.CheckerID = ""
	if actor := actorFrom(r).UserID; actor != "" {
		f.MakerID = actor
	}

	// ── validate nghiệp vụ (chỉ trường đã đổi) ──
	if msg := h.validateFeeSchedule(r.Context(), f, before, isNew); msg != "" {
		paramsBadRequest(w, msg)
		return
	}

	if err := h.ensureNoPending(r.Context(), "FEE_SCHEDULE", fid); err != nil {
		writeParamsDomainError(w, err)
		return
	}

	f.VersionID = req.VersionID
	transCode := entity.TransCodeEdit
	if isNew {
		transCode = entity.TransCodeAdd
	}
	tx, err := h.pcs.SubmitApprovalTransaction(
		r.Context(), transCode, "FEE_SCHEDULE", fid, oldData, f, actorFrom(r))
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	if isNew {
		WriteCreated(w, tx)
		return
	}
	WriteSuccess(w, tx)
}

// validateFeeSchedule kiểm nghiệp vụ biểu phí (09-44).
//
// Quy tắc: **chỉ kiểm trường ĐÃ ĐỔI** so với dòng đang lưu (giống 09-39) ⇒
// dòng cũ không bị chặn oan; khi TẠO thì mọi trường là "đã đổi" ⇒ kiểm hết.
// Trả về chuỗi lỗi (rỗng = hợp lệ).
func (h *ParamsHandler) validateFeeSchedule(ctx context.Context, f *entity.FeeScheduleConfig, before entity.FeeScheduleConfig, isNew bool) string {
	changed := map[string]bool{
		"fee_code":       f.FeeCode != before.FeeCode,
		"fee_name":       f.FeeName != before.FeeName,
		"fee_type":       f.FeeType != before.FeeType,
		"nature":         f.Nature != before.Nature,
		"scope":          f.Scope != before.Scope,
		"calc_type":      f.CalcType != before.CalcType,
		"calc_mode":      f.CalcMode != before.CalcMode,
		"calc_basis":     f.CalcBasis != before.CalcBasis,
		"channel":        f.Channel != before.Channel,
		"order_side":     f.OrderSide != before.OrderSide,
		"status":         f.Status != before.Status,
		"min_fee":        !f.MinFee.Equal(before.MinFee),
		"max_fee":        !f.MaxFee.Equal(before.MaxFee),
		"fee_value":      !f.FeeValue.Equal(before.FeeValue),
		"effective_date": !sameContractDate(f.EffectiveDate, before.EffectiveDate),
		"expiry_date":    !sameContractDate(f.ExpiryDate, before.ExpiryDate),
	}
	if isNew {
		for k := range changed {
			changed[k] = true
		}
	}
	anyChanged := func(keys ...string) bool {
		for _, k := range keys {
			if changed[k] {
				return true
			}
		}
		return false
	}

	if anyChanged("fee_code") {
		if f.FeeCode == "" {
			return "Mã biểu phí là bắt buộc"
		}
		if len([]rune(f.FeeCode)) > maxFeeCodeLen {
			return "Mã biểu phí tối đa 50 ký tự"
		}
	}
	if anyChanged("fee_name") {
		if f.FeeName == "" {
			return "Tên biểu phí là bắt buộc"
		}
	}
	if len([]rune(f.FeeName)) > maxFeeNameLen {
		return "Tên biểu phí tối đa 255 ký tự"
	}
	if anyChanged("fee_type") && !feeTypes[f.FeeType] {
		return "Loại biểu phí không hợp lệ (TRADING_FEE | CASH_INTEREST | IM_INTEREST)"
	}
	if anyChanged("nature") && !feeNatures[f.Nature] {
		return "Tính chất biểu phí không hợp lệ (SYSTEM | NORMAL | CUSTOMER)"
	}
	if anyChanged("scope") && !feeScopes[f.Scope] {
		return "Phạm vi áp dụng không hợp lệ (ALL | COMMODITY | CONTRACT)"
	}
	if anyChanged("calc_type") && !feeCalcTypes[f.CalcType] {
		return "Loại không hợp lệ (FIXED | PROGRESSIVE | TIERED)"
	}
	if anyChanged("calc_mode") && !feeCalcModes[f.CalcMode] {
		return "Cách tính không hợp lệ (FIXED_VALUE | PERCENT | PRESCRIBED)"
	}
	if anyChanged("calc_basis") && !feeCalcBases[f.CalcBasis] {
		return "Tính theo không hợp lệ (TRANSACTION_VALUE | TRANSACTION_QTY)"
	}
	if anyChanged("status") && !feeStatuses[f.Status] {
		return "Trạng thái biểu phí không hợp lệ (ACTIVE | INACTIVE)"
	}
	if anyChanged("channel") && !feeChannels[f.Channel] {
		return "Kênh giao dịch không hợp lệ (ALL | ONLINE | FLOOR | CALL_CENTER | MOBILE | OPEN_API)"
	}
	if anyChanged("order_side") && !feeOrderSides[f.OrderSide] {
		return "Loại lệnh không hợp lệ (ALL | BUY | SELL)"
	}
	if f.MinFee.Sign() < 0 {
		return "Giá trị tối thiểu không được nhỏ hơn 0"
	}
	if f.MaxFee.Sign() < 0 {
		return "Giá trị tối đa không được nhỏ hơn 0"
	}
	if f.MaxFee.Sign() > 0 && f.MinFee.Sign() > 0 && f.MaxFee.LessThan(f.MinFee) {
		return "Giá trị tối đa phải lớn hơn hoặc bằng giá trị tối thiểu"
	}
	if f.FeeValue.Sign() < 0 {
		return "Giá trị quy định không được nhỏ hơn 0"
	}
	if f.EffectiveDate == nil {
		return "Ngày hiệu lực là bắt buộc"
	}
	// Đặc tả: ngày hiệu lực phải **lớn hơn hoặc bằng** ngày hệ thống.
	if f.EffectiveDate.Format("2006-01-02") < time.Now().Format("2006-01-02") {
		return "Ngày hiệu lực không được nhỏ hơn ngày hiện tại của hệ thống"
	}
	if f.ExpiryDate != nil {
		if !f.ExpiryDate.After(*f.EffectiveDate) && f.ExpiryDate.Format("2006-01-02") != f.EffectiveDate.Format("2006-01-02") {
			return "Ngày hết hạn phải lớn hơn hoặc bằng ngày hiệu lực"
		}
	}
	// Dòng chi tiết: mã tham chiếu phải tồn tại theo loại (cột KHÔNG có FK ⇒
	// validate ở server) + giá trị > 0.
	for i, d := range f.Details {
		switch d.RefType {
		case "COMMODITY":
			if _, err := h.repo.GetCommodity(ctx, d.RefCode); err != nil {
				return "Dòng " + itoa(i+1) + ": mã hàng hóa không tồn tại: " + d.RefCode
			}
		case "CONTRACT":
			if _, err := h.repo.GetContract(ctx, d.RefCode); err != nil {
				return "Dòng " + itoa(i+1) + ": mã hợp đồng không tồn tại: " + d.RefCode
			}
		default:
			return "Dòng " + itoa(i+1) + ": loại tham chiếu không hợp lệ (COMMODITY | CONTRACT)"
		}
		if d.FeeValue.Sign() <= 0 {
			return "Dòng " + itoa(i+1) + ": giá trị phải là số nguyên dương"
		}
	}
	return ""
}

// feeDetailID sinh `id` cho dòng chi tiết biểu phí (09-44).
//
// Cột `fee_schedule_details.id` VARCHAR(50) PK **toàn cục**, NOT NULL, không
// default. Mã biểu phí là mã **tự do** (≤50) + `ref_code` (≤50) ⇒ composite có
// thể dài 111 > 50 ⇒ dùng **digest 32 hex** (cố định ⇒ luôn ≤ 50, không phụ
// thuộc độ dài mã ⇒ vẫn nhập được mã dài theo đặc tả).
//
// Ba điểm (arena 09-44):
//   - hash **PK cha** (`f.ID`) chứ không phải `fee_code` (mã có thể đổi) ⇒ id
//     **bất biến** khi đổi tên biểu phí;
//   - cắt **16 byte** (32 hex) — cắt 64 ký tự sẽ vượt cột ⇒ lỗi 22001;
//   - join bằng `\x00` ⇒ framing **không mơ hồ** (`X`+`COMMODITY`+`CONTRACT-Y`
//     không trùng `X-COMMODITY`+`CONTRACT`+`Y`) ⇒ chặn 23505 do dựng id thủ công.
func feeDetailID(feeScheduleID, refType, refCode string) string {
	sum := sha256.Sum256([]byte(feeScheduleID + "\x00" + refType + "\x00" + refCode))
	return hex.EncodeToString(sum[:16])
}

// DeleteFeeSchedule xoá vật lý một biểu phí (09-44) — version-guard.
//
// Biểu phí còn dòng chi tiết ⇒ **409** (FK `fee_schedule_details.fee_schedule_id`
// NO ACTION ở dev DB nhưng DDL 09_09 khai CASCADE ⇒ chặn ở tầng app).
func (h *ParamsHandler) DeleteFeeSchedule(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if err := appsec.ValidateID(id); err != nil {
		paramsBadRequest(w, "Mã biểu phí không hợp lệ: "+err.Error())
		return
	}
	var req deleteMemberRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if !requireVersion(w, false, req.VersionID) {
		return
	}
	f, err := h.repo.GetFeeSchedule(r.Context(), id)
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	if req.VersionID != f.VersionID {
		WriteError(w, http.StatusConflict, ErrCodeParamsConflict,
			"Biểu phí đã bị thay đổi bởi người dùng khác (version lệch) — vui lòng tải lại trang trước khi xoá")
		return
	}
	if len(f.Details) > 0 {
		WriteError(w, http.StatusConflict, ErrCodeParamsConflict,
			"Biểu phí "+id+" còn "+itoa(len(f.Details))+" dòng chi tiết — không xoá được")
		return
	}
	if err := h.ensureNoPending(r.Context(), "FEE_SCHEDULE", id); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	tx, err := h.pcs.SubmitApprovalTransaction(r.Context(), entity.TransCodeDelete, "FEE_SCHEDULE", id, f, f, actorFrom(r))
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, tx)
}

// NextFeeCode sinh mã biểu phí 4 chữ số kế tiếp **không trùng** (09-44).
//
// Server đảm bảo "không trùng trong hệ thống" (client tự chọn thì race) ⇒
// UNIQUE `fee_code` là backstop ⇒ 409 khi trùng. Mã không phải số bị bỏ qua.
func (h *ParamsHandler) NextFeeCode(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.ListFeeSchedules(r.Context())
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	max := 0
	for _, f := range list {
		if n, cerr := strconv.Atoi(strings.TrimSpace(f.FeeCode)); cerr == nil && n > max {
			max = n
		}
	}
	code := strconv.Itoa(max + 1)
	for len(code) < 4 {
		code = "0" + code
	}
	WriteSuccess(w, map[string]string{"code": code})
}

// ExportFeeSchedulesCSV kết xuất toàn bộ biểu phí ra CSV (09-44).
func (h *ParamsHandler) ExportFeeSchedulesCSV(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.ListFeeSchedules(r.Context())
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	rows := make([][]string, 0, len(list))
	for _, f := range list {
		rows = append(rows, []string{
			f.FeeCode,
			f.FeeName,
			feeTypeLabel(f.FeeType),
			feeNatureLabel(f.Nature),
			feeScopeLabel(f.Scope),
			f.MinFee.StringFixed(maxFeeDecimalScale),
			f.MaxFee.StringFixed(maxFeeDecimalScale),
			feeCalcTypeLabel(f.CalcType),
			feeCalcModeLabel(f.CalcMode),
			f.FeeValue.StringFixed(maxFeeDecimalScale),
			feeStatusLabel(f.Status),
			formatLimitDate(f.EffectiveDate),
			formatLimitDate(f.ExpiryDate),
		})
	}
	writeLimitCSV(w, "bieu-phi.csv",
		[]string{"Mã biểu phí", "Tên biểu phí", "Loại biểu phí", "Tính chất",
			"Phạm vi áp dụng", "Giá trị tối thiểu", "Giá trị tối đa", "Loại",
			"Cách tính", "Giá trị quy định", "Trạng thái",
			"Ngày hiệu lực", "Ngày hết hạn"}, rows)
}

// ExportFeeDetailsCSV kết xuất danh sách chi tiết biểu phí ra CSV (09-44).
//
// Nguồn: details của mọi biểu phí (repo đã nạp details kèm list) ⇒ không cần
// API join mới.
func (h *ParamsHandler) ExportFeeDetailsCSV(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.ListFeeSchedules(r.Context())
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	rows := make([][]string, 0)
	for _, f := range list {
		for _, d := range f.Details {
			rows = append(rows, []string{
				f.FeeCode,
				f.FeeName,
				feeRefTypeLabel(d.RefType),
				d.RefCode,
				d.FeeValue.StringFixed(maxFeeDecimalScale),
			})
		}
	}
	writeLimitCSV(w, "chi-tiet-bieu-phi.csv",
		[]string{"Mã biểu phí", "Tên biểu phí", "Loại tham chiếu", "Mã tham chiếu",
			"Giá trị"}, rows)
}

// feeTypeLabel dịch loại biểu phí sang nhãn tiếng Việt.
func feeTypeLabel(v string) string {
	switch v {
	case "TRADING_FEE":
		return "Phí giao dịch"
	case "CASH_INTEREST":
		return "Lãi tiền gửi (Cash on hand)"
	case "IM_INTEREST":
		return "Lãi tiền gửi (IM)"
	default:
		return v
	}
}

// feeNatureLabel dịch tính chất biểu phí sang nhãn tiếng Việt.
func feeNatureLabel(v string) string {
	switch v {
	case "SYSTEM":
		return "Hệ thống"
	case "NORMAL":
		return "Sản phẩm"
	case "CUSTOMER":
		return "Khách hàng"
	default:
		return v
	}
}

// feeScopeLabel dịch phạm vi áp dụng sang nhãn tiếng Việt.
func feeScopeLabel(v string) string {
	switch v {
	case "ALL":
		return "Toàn bộ"
	case "COMMODITY":
		return "Theo mã hàng hóa"
	case "CONTRACT":
		return "Theo mã hợp đồng"
	default:
		return v
	}
}

// feeCalcTypeLabel dịch loại biểu phí sang nhãn tiếng Việt.
func feeCalcTypeLabel(v string) string {
	switch v {
	case "FIXED":
		return "Cố định"
	case "PROGRESSIVE":
		return "Lũy tiến"
	case "TIERED":
		return "Bậc tháng"
	default:
		return v
	}
}

// feeCalcModeLabel dịch cách tính sang nhãn tiếng Việt.
func feeCalcModeLabel(v string) string {
	switch v {
	case "FIXED_VALUE":
		return "Giá trị cố định"
	case "PERCENT":
		return "Tỷ lệ phần trăm"
	case "PRESCRIBED":
		return "Giá trị quy định"
	default:
		return v
	}
}

// feeStatusLabel dịch trạng thái biểu phí sang nhãn tiếng Việt.
func feeStatusLabel(v string) string {
	switch v {
	case "ACTIVE":
		return "Hoạt động"
	case "INACTIVE":
		return "Không hoạt động"
	default:
		return v
	}
}

// feeRefTypeLabel dịch loại tham chiếu của dòng chi tiết sang nhãn tiếng Việt.
func feeRefTypeLabel(v string) string {
	switch v {
	case "COMMODITY":
		return "Theo Hàng hóa"
	case "CONTRACT":
		return "Theo Hợp đồng"
	default:
		return v
	}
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
// ErrParamsPendingDuplicate — submit trùng yêu cầu PENDING cho cùng mã → 400 (D8)
var ErrParamsPendingDuplicate = errors.New("đã có yêu cầu chờ duyệt cho mã này — chờ CHECKER duyệt hoặc từ chối trước khi submit lại")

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
	case errors.Is(err, persistence.ErrReferenced):
		// 409: dòng đang được tham chiếu (FK 23503) — xoá sẽ gây 500.
		WriteError(w, http.StatusConflict, ErrCodeParamsConflict, msg)
	case errors.Is(err, persistence.ErrDuplicateKey):
		// 409: khoá tự nhiên (mã) đã tồn tại — trùng UNIQUE ở DB (23505).
		// Trước đây rơi vào nhánh default ⇒ 500 (09-36 reflect).
		WriteError(w, http.StatusConflict, ErrCodeParamsConflict, msg)
	case errors.Is(err, ErrParamsPendingDuplicate):
		// 400: submit trùng yêu cầu PENDING cho cùng mã (D8 09-47) — cần 400
		// rõ ràng để UI hiện "đã có GD chờ duyệt", không phải 500.
		WriteError(w, http.StatusBadRequest, ErrCodeParamsValidation, msg)
	default:
		WriteError(w, http.StatusInternalServerError, CodeInternalError,
			"lỗi nội bộ, vui lòng báo lại mã trace_id")
	}
}

// itoa đánh số dòng trong thông báo lỗi chi tiết biểu phí.
func itoa(i int) string { return strconv.Itoa(i) }
