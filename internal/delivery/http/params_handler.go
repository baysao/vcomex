package http

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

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
	repo persistence.ProductConfigRepository
}

// NewParamsHandler khởi tạo handler với ProductConfigRepository.
func NewParamsHandler(repo persistence.ProductConfigRepository) *ParamsHandler {
	return &ParamsHandler{repo: repo}
}

// Register gắn route tham số vào mux. Segment literal trước wildcard.
func (h *ParamsHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/backoffice/params/system", h.ListSystemParams)
	// 09-28: literal `/system/export` phải đứng trước wildcard `/system/{key}`
	// (ServeMux 1.22+ tự ưu tiên literal, thứ tự ở đây chỉ để đọc rõ ý).
	mux.HandleFunc("GET /api/v1/backoffice/params/system/export", h.ExportSystemParamsCSV)
	mux.HandleFunc("GET /api/v1/backoffice/params/system/{key}", h.GetSystemParam)
	mux.HandleFunc("PUT /api/v1/backoffice/params/system/{key}", h.SaveSystemParam)
	// 09-34: DELETE = XOÁ VẬT LÝ (không còn vòng duyệt của tham số hệ thống).
	mux.HandleFunc("DELETE /api/v1/backoffice/params/system/{key}", h.DeleteSystemParam)
	// 09-34: gỡ route `POST /system/{key}/approve` — gỡ luôn maker-checker.

	mux.HandleFunc("GET /api/v1/backoffice/params/currency", h.ListFXRates)
	// 09-33: literal `/currency/export` đứng TRƯỚC wildcard `/currency/{code}`
	// (ServeMux 1.22+ tự ưu tiên literal, thứ tự ở đây chỉ để đọc rõ ý).
	mux.HandleFunc("GET /api/v1/backoffice/params/currency/export", h.ExportFXRatesCSV)
	mux.HandleFunc("GET /api/v1/backoffice/params/currency/{code}", h.GetFXRate)
	mux.HandleFunc("PUT /api/v1/backoffice/params/currency/{code}", h.SaveFXRate)
	mux.HandleFunc("DELETE /api/v1/backoffice/params/currency/{code}", h.DeleteFXRate)

	mux.HandleFunc("GET /api/v1/backoffice/params/members", h.ListTradingMembers)
	// 09-36: literal `/members/export` đứng TRƯỚC wildcard `/members/{code}`
	// (ServeMux 1.22+ tự ưu tiên literal, thứ tự ở đây chỉ để đọc rõ ý).
	mux.HandleFunc("GET /api/v1/backoffice/params/members/export", h.ExportTradingMembersCSV)
	// Khoá đường dẫn là **Mã thành viên** (`member_code`), không phải cột `id`.
	mux.HandleFunc("GET /api/v1/backoffice/params/members/{code}", h.GetTradingMember)
	mux.HandleFunc("PUT /api/v1/backoffice/params/members/{code}", h.SaveTradingMember)
	mux.HandleFunc("DELETE /api/v1/backoffice/params/members/{code}", h.DeleteTradingMember)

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

	// 09-27 Task 5: 3 aggregate đã gỡ blocker (migration `09_27_…` thêm cột bộ
	// `09_09`). Đường ghi dùng **PUT** theo khoá nghiệp vụ, giống 7 aggregate
	// sạch phía trên: `PUT /commodities/{code}` vừa tạo mới (201) vừa sửa (200).
	mux.HandleFunc("GET /api/v1/backoffice/params/commodities", h.ListCommodities)
	// 09-38: literal `/commodities/export` đứng TRƯỚC wildcard `/commodities/{code}`
	// (ServeMux 1.22+ tự ưu tiên literal; thứ tự ở đây chỉ để đọc rõ ý).
	mux.HandleFunc("GET /api/v1/backoffice/params/commodities/export", h.ExportCommoditiesCSV)
	mux.HandleFunc("GET /api/v1/backoffice/params/commodities/{code}", h.GetCommodity)
	mux.HandleFunc("PUT /api/v1/backoffice/params/commodities/{code}", h.SaveCommodity)
	mux.HandleFunc("DELETE /api/v1/backoffice/params/commodities/{code}", h.DeleteCommodity)

	mux.HandleFunc("GET /api/v1/backoffice/params/contracts", h.ListContracts)
	// 09-39: literal `/contracts/export` đứng TRƯỚC wildcard `/contracts/{code}`.
	mux.HandleFunc("GET /api/v1/backoffice/params/contracts/export", h.ExportContractsCSV)
	mux.HandleFunc("GET /api/v1/backoffice/params/contracts/{code}", h.GetContract)
	mux.HandleFunc("PUT /api/v1/backoffice/params/contracts/{code}", h.SaveContract)
	mux.HandleFunc("DELETE /api/v1/backoffice/params/contracts/{code}", h.DeleteContract)

	mux.HandleFunc("GET /api/v1/backoffice/params/account-types", h.ListAccountTypes)
	mux.HandleFunc("GET /api/v1/backoffice/params/account-types/{code}", h.GetAccountType)
	mux.HandleFunc("PUT /api/v1/backoffice/params/account-types/{code}", h.SaveAccountType)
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
	// (client kiểm soát được ⇒ mất vết người sửa). Không có maker-checker cho
	// nhóm tham số (đồng bộ 09-33/09-34/09-36).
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
	if err := h.repo.SaveCommodity(r.Context(), comm); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	if isNew {
		WriteCreated(w, comm)
		return
	}
	WriteSuccess(w, comm)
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

// DeleteCommodity xoá vật lý dòng hàng hóa (09-38) — version-guard.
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
	// 09-39: hàng hóa còn hợp đồng tham chiếu (FK `contracts_commodity_code`)
	// ⇒ chặn xoá 409 (thay vì 500 từ DB).
	contracts, err := h.repo.ListContracts(r.Context(), code)
	if err != nil {
		writeParamsDomainError(w, err)
		return
	}
	if len(contracts) > 0 {
		WriteError(w, http.StatusConflict, ErrCodeParamsConflict,
			"Mã hàng hóa "+code+" còn "+itoa(len(contracts))+" hợp đồng tham chiếu — không xoá được")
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
	if err := h.repo.DeleteCommodity(r.Context(), code, req.VersionID); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, comm)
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
	devSeedContractCode = "ZLEK25"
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
	// 09-39: snapshot dòng ĐANG LƯU để biết field nào client thực sự đổi ⇒
	// chỉ validate phần đổi (dòng cũ `ZLEK25` có `status='ACTIVE'` ngoài enum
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
	// (client kiểm soát được ⇒ mất vết người sửa).
	contract.CheckerID = ""
	if actor := actorFrom(r).UserID; actor != "" {
		contract.MakerID = actor
	}

	contract.VersionID = req.VersionID
	if err := h.repo.SaveContract(r.Context(), contract); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	if isNew {
		WriteCreated(w, contract)
		return
	}
	WriteSuccess(w, contract)
}

// validateContract kiểm tra nghiệp vụ hợp đồng (09-39).
//
// Quy tắc: **chỉ kiểm field ĐÃ ĐỔI** so với dòng đang lưu (mã HĐ — vì là
// khoá — luôn được kiểm). Nhờ vậy dòng cũ (`ZLEK25`: `status='ACTIVE'` ngoài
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

// DeleteContract xoá vật lý dòng hợp đồng (09-39) — version-guard.
//
// Mã dev seed (`ZLEK25`) bị CHẶN: market watch + WebSocket giá đọc dòng đó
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
	if err := h.repo.DeleteContract(r.Context(), code, req.VersionID); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, contract)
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
	MakerID              string `json:"maker_id"`
	VersionID            int64  `json:"version_id"`
}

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
			Nature:               "NORMAL_N",
			MaintenanceMarginPct: decimal.RequireFromString("80.00"),
			CallMarginPct:        decimal.RequireFromString("70.00"),
			ForceClosePct:        decimal.RequireFromString("50.00"),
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
	if req.MakerID != "" {
		accType.MakerID = strings.TrimSpace(req.MakerID)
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

	// Thứ tự ngưỡng là bất biến nghiệp vụ: duy trì ≥ gọi ký quỹ ≥ buộc đóng.
	// Kiểm ở BIÊN để trả 400 rõ ràng thay vì đẩy xuống tầng dưới (giống
	// `AccountTypeConfig.Validate`, nhưng lỗi 400 + thông điệp cụ thể hơn).
	if accType.MaintenanceMarginPct.LessThan(accType.CallMarginPct) ||
		accType.CallMarginPct.LessThan(accType.ForceClosePct) {
		paramsBadRequest(w, "thứ tự ngưỡng sai: maintenance_margin_pct phải ≥ call_margin_pct ≥ force_close_pct")
		return
	}

	accType.VersionID = req.VersionID
	if err := h.repo.SaveAccountType(r.Context(), accType); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	if isNew {
		WriteCreated(w, accType)
		return
	}
	WriteSuccess(w, accType)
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
	// 09-34: gỡ trạng thái maker-checker ⇒ tạo/sửa ghi thẳng giá trị ĐANG HIỆU
	// LỰC, không còn "chờ duyệt". `checker_id` bị xoá vì không ai làm checker
	// nữa (bản ghi cũ có thể mang checker của lần duyệt trước).
	p.CheckerID = ""
	// Maker = NGƯỞI VỪA GHI, kến cả khi SỪA (ghi đè maker cũ), trừ khi client chỉ
	// định rõ. Không còn bưục duyệt nên đây là dấu vết người sửa duy nhất bên
	// cạnh `version_id` (khóa lạc quan).
	if req.MakerID == "" {
		if actor := actorFrom(r).UserID; actor != "" {
			p.MakerID = actor
		}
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

type deleteSystemParamRequest struct {
	VersionID int64 `json:"version_id"`
}

// DeleteSystemParam xoá VḭT LÝ tham số (09-34): không còn vòng duyệt
// nêwa đổ tham số hệ thống ⇒ xoá là xoá thật, không phải “yếu cầu xoá”.
//
// Khoá lạc quan: `version_id` phải là version của bản ghi vừa đọc ⇒ sai ⇒ 409,
// không có dòng ⇒ 404. Thứ tự: ValidateID → requireVersion → Get → Delete.
func (h *ParamsHandler) DeleteSystemParam(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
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
	if err := h.repo.DeleteSystemParam(r.Context(), key, req.VersionID); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, p)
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
	MakerID       string `json:"maker_id"`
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
	code := r.PathValue("code")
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

type deleteFXRateRequest struct {
	VersionID int64 `json:"version_id"`
}

// DeleteFXRate xoá vật lý dòng tỷ giá (09-33). Khoá lạc quan: `version_id` phải
// là version của bản ghi vừa đọc ⇒ sai ⇒ 409, không có dòng ⇒ 404.
//
// KHÔNG có bước duyệt như `system_parameters`: tỷ giá có hiệu lực tức thì cho
// tính ký quỹ (`product_config_service.go:160` đọc thẳng dòng này) ⇒ trạng
// thái "chờ duyệt" sẽ là nói dối. Muốn maker-checker cho FX phải có mô hình
// effective-date — plan riêng.
func (h *ParamsHandler) DeleteFXRate(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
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
	if err := h.repo.DeleteFXRate(r.Context(), code, req.VersionID); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, rate)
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
	// 09-36: `maker_id` = người vừa ghi (từ token/header), KHÔNG lấy từ body
	// (client kiểm soát được ⇒ mất vết người sửa). Không có bước duyệt nên
	// `checker_id`/`approved_at` để rỗng (đúng như `params/system` 09-34).
	m.CheckerID = ""
	if actor := actorFrom(r).UserID; actor != "" {
		m.MakerID = actor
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

// DeleteTradingMember xoá vật lý dòng thành viên (09-36) — mirror DeleteFXRate.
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
	if err := h.repo.DeleteTradingMember(r.Context(), code, req.VersionID); err != nil {
		writeParamsDomainError(w, err)
		return
	}
	WriteSuccess(w, member)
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
	case errors.Is(err, persistence.ErrReferenced):
		// 409: dòng đang được tham chiếu (FK 23503) — xoá sẽ gây 500.
		WriteError(w, http.StatusConflict, ErrCodeParamsConflict, msg)
	case errors.Is(err, persistence.ErrDuplicateKey):
		// 409: khoá tự nhiên (mã) đã tồn tại — trùng UNIQUE ở DB (23505).
		// Trước đây rơi vào nhánh default ⇒ 500 (09-36 reflect).
		WriteError(w, http.StatusConflict, ErrCodeParamsConflict, msg)
	default:
		WriteError(w, http.StatusInternalServerError, CodeInternalError,
			"lỗi nội bộ, vui lòng báo lại mã trace_id")
	}
}

// itoa đánh số dòng trong thông báo lỗi chi tiết biểu phí.
func itoa(i int) string { return strconv.Itoa(i) }
