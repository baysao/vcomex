package http

// ==============================================================================
// 14-06 — REST Backoffice cho nghiệp vụ tín dụng
//
// BA NGUYÊN TẮC ĐƯỢC GHI VÀO CODE (không chỉ vào comment):
//
// (A) TIỀN VÀO LUÔN LÀ DECIMAL STRING, TIỀN RA LUÔN LÀ STRING.
//     `request.amount` khai bằng `string` ⇒ `encoding/json` TỪ CHỐI số JSON
//     ngay lúc decode (`json: cannot unmarshal number into ... of type string`)
//     ⇒ 400 trước khi chạm nghiệp vụ. Đó là chốt chặn Rule #1 Ở BIÊN, không
//     phải kiểm tra thủ công dễ quên.
//     Chiều ra dùng DTO riêng với `StringFixed(4)` thay vì trả thẳng entity:
//     `decimal.Decimal` marshal ra `"50000000"` (bỏ số 0 cuối), mất vị trí thập
//     phân ⇒ UI không thể căn cột bằng `tabular-nums` (Rule #4) và không thể
//     chèn dấu phẩy nghìn mà không cộng tay.
//
// (B) PHÂN TRANG LÀ KHÁI NIỆM VẬN CHUYỂN. `meta` của envelope §1.3 do tầng
//     delivery dựng; use case chỉ trả danh sách đã có thứ tự ổn định.
//
// (C) CHIỀU RA KHÔNG CÒN THỨ TỰ NGẪU NHIÊN. 14-05 trả `by_product` & đồng
//     loạn dưới dạng `map[string]decimal.Decimal` — Go duyệt map NGẪU NHIÊN.
//     Ở đây chuyển thành SLICE ĐÃ SẮP XẾP trước khi xuất JSON, nên thứ tự vòng
//     lặp ở frontend là tất định và không cần `sort` lại ở client.
// ==============================================================================

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/security"
	appsec "fcom-trading-platform/internal/security"
	"fcom-trading-platform/internal/usecase/loan"
)

// Mã lỗi nghiệp vụ theo convention `ERR_<MIEN>_NNN` đã có sẵn trong repo
// (ví dụ `ERR_AUTH_001`). Client tra cứu theo mã, KHÔNG theo HTTP status —
// status mô tả giao thức, mã lỗi mới mô tả nguyên nhân.
const (
	// ErrCodeValidation — lỗi kiểm tra đầu vào (ID/amount/ngày/JSON). → 400
	ErrCodeValidation = "ERR_LOAN_001"
	// ErrCodeNotFound — không tìm thấy hồ sơ vay. → 404
	ErrCodeNotFound = "ERR_LOAN_002"
	// ErrCodeBusinessRule — vi phạm quy tắc nghiệp vụ: vượt hạn mức, maker tự
	// duyệt (SoD), thiếu tiền, sai trạng thái. → 422
	ErrCodeBusinessRule = "ERR_LOAN_003"
	// ErrCodeBadQuery — tham số truy vấn sai định dạng (page/limit/as_of). → 400
	ErrCodeBadQuery = "ERR_LOAN_004"
)

const (
	// dateLayout là định dạng ngày trao đổi ở biên HTTP (ISO ngày, không giờ).
	// Chọn ngày trần cố ý: hồ sơ vay chốt theo NGÀY giao dịch, đưa giờ vào sẽ
	// mở ra lớp lệch múi giờ mà không ai định nghĩa.
	dateLayout = "2006-01-02"

	// defaultPageSize/maxPageSize chặn một client hỏi `limit=1000000` làm đầy
	// bộ nhớ response.
	defaultPageSize = 20
	maxPageSize     = 200
)

// LoanHandler phục vụ các endpoint Backoffice của nghiệp vụ vay.
type LoanHandler struct {
	origination *loan.OriginationService
	servicing   *loan.ServicingService
	risk        *loan.CreditRiskService
}

// NewLoanHandler khởi tạo handler với 3 use case của phase 14.
func NewLoanHandler(
	origination *loan.OriginationService,
	servicing *loan.ServicingService,
	risk *loan.CreditRiskService,
) *LoanHandler {
	return &LoanHandler{origination: origination, servicing: servicing, risk: risk}
}

// Register gắn toàn bộ route của nghiệp vụ vay vào mux.
//
// Dùng pattern method+path của Go 1.22 (`"POST /api/v1/..."`) nên `mux` tự
// trả 405 với method lệch, và `{id}` tự lấy qua `r.PathValue("id")` — không
// cần thư viện router.
//
// THỨ TỰ ƯU TIÊN: `products` là segment LỊNH, `{id}` là wildcard. Theo quy
// tắc của Go 1.22, segment lịnh thắng, nên `/loans/products` vẫn tới
// `ListProducts` chứ không bị nuốt vào `GetFacility` (vốn sẽ trả 404 "không
// tìm thấy hồ sơ tên products"). Hành vi này được ghim bằng test
// `TestLoanHandler_ProductsRouteWinsOverWildcardID` — nếu ai đó đổi pattern
// sang dạng tự viết router, test sẽ đỏ.
func (h *LoanHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/backoffice/loans", h.CreateFacility)
	mux.HandleFunc("GET /api/v1/backoffice/loans", h.ListFacilities)
	mux.HandleFunc("GET /api/v1/backoffice/loans/products", h.ListProducts)
	mux.HandleFunc("GET /api/v1/backoffice/loans/risk/exposure", h.GetExposure)
	mux.HandleFunc("GET /api/v1/backoffice/loans/risk/portfolio", h.GetPortfolioRisk)
	mux.HandleFunc("GET /api/v1/backoffice/loans/{id}", h.GetFacility)
	mux.HandleFunc("POST /api/v1/backoffice/loans/{id}/approve", h.ApproveFacility)
	mux.HandleFunc("POST /api/v1/backoffice/loans/{id}/reject", h.RejectFacility)
	mux.HandleFunc("POST /api/v1/backoffice/loans/{id}/disburse", h.Disburse)
	mux.HandleFunc("POST /api/v1/backoffice/loans/{id}/repay", h.Repay)
	mux.HandleFunc("POST /api/v1/backoffice/loans/{id}/settle-early", h.SettleEarly)
}

// ==============================================================================
// DTO
// ==============================================================================

// facilityResponse là hình dạng hồ sơ vay ra ngoài.
//
// Mọi trường tiền là `string` cố định 4 chữ số thập phân — khớp `NUMERIC(18,4)`
// ở tầng schema (Rule #1). Trường con trỏ nil biến thành chuỗi rỗng + omitempty.
type facilityResponse struct {
	FacilityID           string `json:"facility_id"`
	SubAccountNo         string `json:"sub_account_no"`
	ProductCode          string `json:"product_code"`
	Status               string `json:"status"`
	ApprovedAmount       string `json:"approved_amount"`
	DisbursedAmount      string `json:"disbursed_amount"`
	OutstandingPrincipal string `json:"outstanding_principal"`
	AccruedInterest      string `json:"accrued_interest"`
	// TotalPayable = gốc còn lại + lãi tích lũy. Cùng công thức và cùng ý
	// nghĩa với `ServicingService.GetOutstanding` (14-03) — hai bên phải khớp.
	TotalPayable   string `json:"total_payable"`
	RateSnapshot   string `json:"rate_snapshot,omitempty"`
	DayCountBasis  string `json:"day_count_basis,omitempty"`
	OriginationDay string `json:"origination_date,omitempty"`
	DueDate        string `json:"due_date,omitempty"`
	MakerID        string `json:"maker_id"`
	CheckerID      string `json:"checker_id,omitempty"`
	VersionID      int64  `json:"version_id"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

// outstandingResponse là ảnh chụp dư nợ kèm thang quá hạn.
type outstandingResponse struct {
	AsOf              string `json:"as_of"`
	PrincipalOut      string `json:"principal_outstanding"`
	AccruedInterest   string `json:"accrued_interest"`
	TotalPayable      string `json:"total_payable"`
	DaysPastDue       int    `json:"days_past_due"`
	DPDBucket         int    `json:"dpd_bucket"`
	DPDBucketLabel    string `json:"dpd_bucket_label"`
	DueDate           string `json:"due_date,omitempty"`
	IsBadDebtEligible bool   `json:"is_bad_debt_eligible"`
}

// loanDetailResponse là chi tiết một hồ sơ: hồ sơ + dư nợ tại thời điểm tra cứu.
type loanDetailResponse struct {
	Facility    facilityResponse    `json:"facility"`
	Outstanding outstandingResponse `json:"outstanding"`
}

// repaymentResponse là kết quả trả nợ / tất toán sớm.
type repaymentResponse struct {
	FacilityID      string `json:"facility_id"`
	Status          string `json:"status"`
	PrincipalPaid   string `json:"principal_paid"`
	InterestPaid    string `json:"interest_paid"`
	TotalPaid       string `json:"total_paid"`
	BalanceBefore   string `json:"cash_balance_before"`
	BalanceAfter    string `json:"cash_balance_after"`
	PrincipalOut    string `json:"principal_outstanding"`
	AccruedInterest string `json:"accrued_interest"`
	TotalPayable    string `json:"total_payable"`
	TradeDate       string `json:"trade_date"`
}

// disbursementResponse là kết quả giải ngân.
type disbursementResponse struct {
	FacilityID      string `json:"facility_id"`
	Status          string `json:"status"`
	Amount          string `json:"amount"`
	DisbursedAmount string `json:"disbursed_amount"`
	BalanceBefore   string `json:"cash_balance_before"`
	BalanceAfter    string `json:"cash_balance_after"`
	PrincipalOut    string `json:"principal_outstanding"`
	TradeDate       string `json:"trade_date"`
}

// exposureItem là một dòng của bảng tổng hợp: khoá + số tiền, ĐÃ SẮP XẾP.
type exposureItem struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// productResponse là cấu hình sản phẩm vay ra ngoài.
//
// CHỈ ĐỌC. Không có endpoint tạo/sửa sản phẩm: cấu hình sản phẩm vay quyết
// định lãi suất mà khách hàng được ký, nên đường ghi bắt buộc phải đi qua
// maker-checker + audit như mọi tham số Backoffice khác. Bổ sung một endpoint
// `POST /loans/products` cho tới lúc đó sẽ là lỗ hổng SoD. Xem backlog.
type productResponse struct {
	ProductCode     string `json:"product_code"`
	ProductName     string `json:"product_name"`
	AnnualRate      string `json:"annual_rate"`
	MinAmount       string `json:"min_amount"`
	MaxAmount       string `json:"max_amount"`
	TenorDays       int    `json:"tenor_days"`
	DayCountBasis   string `json:"day_count_basis"`
	RepaymentMethod string `json:"repayment_method"`
	Status          string `json:"status"`
	VersionID       int64  `json:"version_id"`
}

// dpdBucketItem là một dòng tổng hợp theo bậc quá hạn.
//
// `label` lấy từ `loan.DPDBucketRange` — bảng nhãn nằm ở tầng domain nên
// frontend KHÔNG phải hardcode lại thang 6 mức (chỗ dễ sinh bug "31 ngày rơi
// vào bậc 1 vì nhãn ghi 1-30").
type dpdBucketItem struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Value string `json:"value"`
	Count int    `json:"count"`
}

// exposureResponse là bảng tổng hợp dư nợ 4 chiều, mọi chiều đã sắp xếp.
type exposureResponse struct {
	AsOf                 string          `json:"as_of"`
	FacilityCount        int             `json:"facility_count"`
	TotalOutstanding     string          `json:"total_outstanding"`
	TotalAccruedInterest string          `json:"total_accrued_interest"`
	TotalExposure        string          `json:"total_exposure"`
	ByProduct            []exposureItem  `json:"by_product"`
	BySubAccount         []exposureItem  `json:"by_sub_account"`
	ByStatus             []exposureItem  `json:"by_status"`
	ByDPDBucket          []dpdBucketItem `json:"by_dpd_bucket"`
}

// portfolioRiskResponse là báo cáo rủi ro danh mục từng hạn mức.
type portfolioRiskResponse struct {
	AsOf                 string                 `json:"as_of"`
	FacilityCount        int                    `json:"facility_count"`
	TotalOutstanding     string                 `json:"total_outstanding"`
	TotalAccruedInterest string                 `json:"total_accrued_interest"`
	TotalExposure        string                 `json:"total_exposure"`
	BadDebtCount         int                    `json:"bad_debt_count"`
	Facilities           []facilityRiskResponse `json:"facilities"`
}

// facilityRiskResponse là chi tiết rủi ro của một hạn mức.
type facilityRiskResponse struct {
	FacilityID           string `json:"facility_id"`
	SubAccountNo         string `json:"sub_account_no"`
	ProductCode          string `json:"product_code"`
	Status               string `json:"status"`
	DaysPastDue          int    `json:"days_past_due"`
	DPDBucket            int    `json:"dpd_bucket"`
	DPDBucketLabel       string `json:"dpd_bucket_label"`
	IsBadDebt            bool   `json:"is_bad_debt"`
	OutstandingPrincipal string `json:"outstanding_principal"`
	AccruedInterest      string `json:"accrued_interest"`
	Exposure             string `json:"exposure"`
}

// ---- Request ----

type createFacilityRequest struct {
	FacilityID   string `json:"facility_id"`
	SubAccountNo string `json:"sub_account_no"`
	ProductCode  string `json:"product_code"`
	// Amount là STRING: xem nguyên tắc (A) ở đầu file.
	Amount string `json:"amount"`
}

type disburseRequest struct {
	Amount    string `json:"amount"`
	TradeDate string `json:"trade_date"`
}

type approveRequest struct {
	CheckerID string `json:"checker_id"`
}

type rejectRequest struct {
	CheckerID string `json:"checker_id"`
	Reason    string `json:"reason"`
}

type repayRequest struct {
	PrincipalPart string `json:"principal_part"`
	InterestPart  string `json:"interest_part"`
	TradeDate     string `json:"trade_date"`
	MakerID       string `json:"maker_id"`
	CheckerID     string `json:"checker_id"`
}

type settleEarlyRequest struct {
	TradeDate string `json:"trade_date"`
	MakerID   string `json:"maker_id"`
	CheckerID string `json:"checker_id"`
}

// ==============================================================================
// Handler
// ==============================================================================

// CreateFacility (POST /api/v1/backoffice/loans) — lập hồ sơ vay.
func (h *LoanHandler) CreateFacility(w http.ResponseWriter, r *http.Request) {
	var req createFacilityRequest
	if !decodeBody(w, r, &req) {
		return
	}

	if err := appsec.ValidateID(req.FacilityID); err != nil {
		badRequest(w, "facility_id không hợp lệ: "+err.Error())
		return
	}
	if err := appsec.ValidateID(req.SubAccountNo); err != nil {
		badRequest(w, "sub_account_no không hợp lệ: "+err.Error())
		return
	}
	if err := appsec.ValidateID(req.ProductCode); err != nil {
		badRequest(w, "product_code không hợp lệ: "+err.Error())
		return
	}
	amount, err := appsec.ValidateAmount(req.Amount)
	if err != nil {
		badRequest(w, "amount không hợp lệ: "+err.Error())
		return
	}

	actor := actorFrom(r)
	if actor.UserID == "" {
		badRequest(w, "thiếu X-User-ID hoặc actor trong context (không xác định được maker)")
		return
	}

	facility, err := h.origination.CreateFacility(r.Context(), loan.CreateFacilityInput{
		FacilityID:   strings.TrimSpace(req.FacilityID),
		SubAccountNo: strings.TrimSpace(req.SubAccountNo),
		ProductCode:  strings.TrimSpace(req.ProductCode),
		Amount:       amount,
		MakerID:      actor.UserID,
	})
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	WriteCreated(w, newFacilityResponse(facility))
}

// ListFacilities (GET /api/v1/backoffice/loans) — danh sách có phân trang.
//
// `?status=` lọc TRƯỚC khi cắt trang (xem `ListFacilitiesByStatus` — lọc sau
// khi phân trang sẽ làm trang 2 mất hết dòng cần tìm).
func (h *LoanHandler) ListFacilities(w http.ResponseWriter, r *http.Request) {
	page, limit, ok := parsePaging(w, r)
	if !ok {
		return
	}

	// `?status=` lọc TRƯỚC khi cắt trang. Cố ý dùng `ok` thay vì trả error:
	// khi `status` sai định dạng, `badRequest` ĐÃ ghi response rồi. Nếu ta trả
	// lỗi cho caller xử lý tiếp thì sẽ ghi chồng lên body — `ResponseWriter`
	// ghai hai lan là client nhan JSON dinh nhau va khong parse duoc.
	rawStatus := strings.TrimSpace(r.URL.Query().Get("status"))
	if rawStatus != "" {
		if err := appsec.ValidateID(rawStatus); err != nil {
			WriteError(w, http.StatusBadRequest, ErrCodeBadQuery, "status không hợp lệ: "+err.Error())
			return
		}
	}

	var facilities []*entity.LoanFacility
	var err error
	if rawStatus == "" {
		facilities, err = h.origination.ListFacilities(r.Context())
	} else {
		facilities, err = h.origination.ListFacilitiesByStatus(r.Context(), entity.LoanStatus(rawStatus))
	}
	if err != nil {
		writeInternalError(w, r, err)
		return
	}

	total := len(facilities)
	start := (page - 1) * limit
	if start > total {
		start = total
	}
	end := start + limit
	if end > total {
		end = total
	}

	items := make([]facilityResponse, 0, end-start)
	for _, f := range facilities[start:end] {
		items = append(items, newFacilityResponse(f))
	}
	WritePaged(w, items, NewMeta(page, limit, total))
}

// ListProducts (GET /api/v1/backoffice/loans/products) — cấu hình sản phẩm vay.
func (h *LoanHandler) ListProducts(w http.ResponseWriter, r *http.Request) {
	products, err := h.origination.ListProducts(r.Context())
	if err != nil {
		writeInternalError(w, r, err)
		return
	}

	items := make([]productResponse, 0, len(products))
	for _, p := range products {
		items = append(items, productResponse{
			ProductCode:     p.ProductCode,
			ProductName:     p.ProductName,
			AnnualRate:      p.AnnualRate.StringFixed(6),
			MinAmount:       money(p.MinAmount),
			MaxAmount:       money(p.MaxAmount),
			TenorDays:       p.TenorDays,
			DayCountBasis:   string(p.DayCountBasis),
			RepaymentMethod: string(p.RepaymentMethod),
			Status:          string(p.Status),
			VersionID:       p.VersionID,
		})
	}
	WriteSuccess(w, items)
}

// GetFacility (GET /api/v1/backoffice/loans/{id}) — chi tiết + dư nợ.
func (h *LoanHandler) GetFacility(w http.ResponseWriter, r *http.Request) {
	facilityID, ok := pathFacilityID(w, r)
	if !ok {
		return
	}
	asOf, ok := parseAsOf(w, r)
	if !ok {
		return
	}

	facility, err := h.origination.GetFacility(r.Context(), facilityID)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	out, err := h.servicing.GetOutstanding(r.Context(), facilityID, asOf)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}

	bucket, err := loan.DPDBucketOf(out.DaysPastDue)
	if err != nil {
		// Ngày trễ âm là DỮ LIỆU HỎNG, không phải lỗi request. Báo 500 + log
		// để lộ ra thay vì kẹp về bậc 0 ("chưa quá hạn") — kẹp về 0 biến hồ
		// sơ hỏng thành hồ sơ tốt, đúng cái lỗi 14-05 vừa sửa xong.
		writeInternalError(w, r, err)
		return
	}

	WriteSuccess(w, loanDetailResponse{
		Facility:    newFacilityResponse(facility),
		Outstanding: newOutstandingResponse(out, bucket),
	})
}

// ApproveFacility (POST /api/v1/backoffice/loans/{id}/approve) — checker duyệt.
func (h *LoanHandler) ApproveFacility(w http.ResponseWriter, r *http.Request) {
	facilityID, ok := pathFacilityID(w, r)
	if !ok {
		return
	}
	var req approveRequest
	if !decodeBody(w, r, &req) {
		return
	}
	checkerID, ok := resolveChecker(w, r, req.CheckerID)
	if !ok {
		return
	}

	if err := h.origination.ApproveFacility(r.Context(), facilityID, checkerID); err != nil {
		writeDomainError(w, r, err)
		return
	}
	WriteSuccess(w, map[string]string{"facility_id": facilityID, "status": string(entity.LoanStatusApproved)})
}

// RejectFacility (POST /api/v1/backoffice/loans/{id}/reject) — checker từ chối.
func (h *LoanHandler) RejectFacility(w http.ResponseWriter, r *http.Request) {
	facilityID, ok := pathFacilityID(w, r)
	if !ok {
		return
	}
	var req rejectRequest
	if !decodeBody(w, r, &req) {
		return
	}
	checkerID, ok := resolveChecker(w, r, req.CheckerID)
	if !ok {
		return
	}
	// `reason` hiện chưa được ghi xuống (migration 000010 không có cột
	// `reject_reason`) — đã ghi backlog. Vẫn nhận và sanitize để không để lọt
	// text thô lên tầng trên khi cột này được thêm sau.
	_ = appsec.SanitizeText(req.Reason, appsec.MaxFreeTextLen)

	if err := h.origination.RejectFacility(r.Context(), facilityID, checkerID); err != nil {
		writeDomainError(w, r, err)
		return
	}
	WriteSuccess(w, map[string]string{"facility_id": facilityID, "status": string(entity.LoanStatusRejected)})
}

// Disburse (POST /api/v1/backoffice/loans/{id}/disburse) — giải ngân.
func (h *LoanHandler) Disburse(w http.ResponseWriter, r *http.Request) {
	facilityID, ok := pathFacilityID(w, r)
	if !ok {
		return
	}
	var req disburseRequest
	if !decodeBody(w, r, &req) {
		return
	}
	amount, err := appsec.ValidateAmount(req.Amount)
	if err != nil {
		badRequest(w, "amount không hợp lệ: "+err.Error())
		return
	}
	tradeDate, ok := parseTradeDate(w, r, req.TradeDate)
	if !ok {
		return
	}

	res, err := h.origination.Disburse(r.Context(), loan.DisburseInput{
		FacilityID: facilityID,
		Amount:     amount,
		TradeDate:  tradeDate,
	})
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	WriteSuccess(w, disbursementResponse{
		FacilityID:      res.Facility.FacilityID,
		Status:          string(res.Facility.Status),
		Amount:          money(res.LoanTransaction.Amount),
		DisbursedAmount: money(res.Facility.DisbursedAmount),
		BalanceBefore:   money(res.BalanceBefore),
		BalanceAfter:    money(res.BalanceAfter),
		PrincipalOut:    money(res.Facility.OutstandingPrincipal),
		TradeDate:       formatTime(res.LoanTransaction.TradeDate),
	})
}

// Repay (POST /api/v1/backoffice/loans/{id}/repay) — trả nợ (một phần/toàn phần).
func (h *LoanHandler) Repay(w http.ResponseWriter, r *http.Request) {
	facilityID, ok := pathFacilityID(w, r)
	if !ok {
		return
	}
	var req repayRequest
	if !decodeBody(w, r, &req) {
		return
	}

	// Rỗng = 0 (chỉ trả lãi / chỉ trả gốc) — quy ước của `RepayInput` 14-03.
	principalPart, ok := optionalAmount(w, "principal_part", req.PrincipalPart)
	if !ok {
		return
	}
	interestPart, ok := optionalAmount(w, "interest_part", req.InterestPart)
	if !ok {
		return
	}
	tradeDate, ok := parseTradeDate(w, r, req.TradeDate)
	if !ok {
		return
	}
	actor := actorFrom(r)
	makerID, ok := resolveMaker(w, r, req.MakerID, actor)
	if !ok {
		return
	}
	checkerID, ok := resolveChecker(w, r, req.CheckerID)
	if !ok {
		return
	}

	res, err := h.servicing.Repay(r.Context(), loan.RepayInput{
		FacilityID:    facilityID,
		PrincipalPart: principalPart,
		InterestPart:  interestPart,
		TradeDate:     tradeDate,
		MakerID:       makerID,
		CheckerID:     checkerID,
	})
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	WriteSuccess(w, newRepaymentResponse(res.Facility, res.LoanTransactions, res.PrincipalPaid,
		res.InterestPaid, res.TotalPaid, res.BalanceBefore, res.BalanceAfter))
}

// SettleEarly (POST /api/v1/backoffice/loans/{id}/settle-early) — tất toán sớm.
func (h *LoanHandler) SettleEarly(w http.ResponseWriter, r *http.Request) {
	facilityID, ok := pathFacilityID(w, r)
	if !ok {
		return
	}
	var req settleEarlyRequest
	if !decodeBody(w, r, &req) {
		return
	}
	tradeDate, ok := parseTradeDate(w, r, req.TradeDate)
	if !ok {
		return
	}
	actor := actorFrom(r)
	makerID, ok := resolveMaker(w, r, req.MakerID, actor)
	if !ok {
		return
	}
	checkerID, ok := resolveChecker(w, r, req.CheckerID)
	if !ok {
		return
	}

	res, err := h.servicing.SettleEarly(r.Context(), loan.SettleEarlyInput{
		FacilityID: facilityID,
		TradeDate:  tradeDate,
		MakerID:    makerID,
		CheckerID:  checkerID,
	})
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	// `SettleEarlyResult` mang MỘT bút toán `EARLY_SETTLEMENT` (đã gộp gốc +
	// lãi vào một dòng), khác `RepayResult` có thể hai dòng DT71/DT72.
	WriteSuccess(w, newRepaymentResponse(res.Facility, []*entity.LoanTransaction{res.LoanTransaction},
		res.PrincipalPaid, res.InterestPaid, res.TotalPaid, res.BalanceBefore, res.BalanceAfter))
}

// GetExposure (GET /api/v1/backoffice/loans/risk/exposure) — tổng hợp dư nợ 4 chiều.
func (h *LoanHandler) GetExposure(w http.ResponseWriter, r *http.Request) {
	asOf, ok := parseAsOf(w, r)
	if !ok {
		return
	}

	report, err := h.risk.AggregateExposure(r.Context(), asOf)
	if err != nil {
		writeInternalError(w, r, err)
		return
	}

	WriteSuccess(w, exposureResponse{
		AsOf:                 formatTime(report.AsOf),
		FacilityCount:        report.FacilityCount,
		TotalOutstanding:     money(report.TotalOutstanding),
		TotalAccruedInterest: money(report.TotalAccruedInterest),
		TotalExposure:        money(report.TotalExposure),
		ByProduct:            newExposureItems(report.ByProduct),
		BySubAccount:         newExposureItems(report.BySubAccount),
		ByStatus:             newExposureItems(report.ByStatus),
		ByDPDBucket:          newDPDBucketItems(report.ByDPDBucket, report.ByDPDBucketCount),
	})
}

// GetPortfolioRisk (GET /api/v1/backoffice/loans/risk/portfolio) — rủi ro từng hồ sơ.
//
// Tách khỏi `/risk/exposure` vì hai bản báo cáo khác nhau về bản chất: cái này
// là danh sách để vận hành đi xử lý từng hồ sơ, cái kia là tổng để lãnh đạo
// theo dõi. Gộp chung sẽ phải trả cả hai cùng lúc cho mọi màn hình.
func (h *LoanHandler) GetPortfolioRisk(w http.ResponseWriter, r *http.Request) {
	asOf, ok := parseAsOf(w, r)
	if !ok {
		return
	}

	report, err := h.risk.EvaluatePortfolio(r.Context(), asOf)
	if err != nil {
		writeInternalError(w, r, err)
		return
	}

	items := make([]facilityRiskResponse, 0, len(report.Facilities))
	for _, f := range report.Facilities {
		items = append(items, facilityRiskResponse{
			FacilityID:           f.FacilityID,
			SubAccountNo:         f.SubAccountNo,
			ProductCode:          f.ProductCode,
			Status:               string(f.Status),
			DaysPastDue:          f.DaysPastDue,
			DPDBucket:            f.DPDBucket,
			DPDBucketLabel:       f.DPDBucketLabel,
			IsBadDebt:            f.IsBadDebt,
			OutstandingPrincipal: money(f.OutstandingPrincipal),
			AccruedInterest:      money(f.AccruedInterest),
			Exposure:             money(f.Exposure),
		})
	}

	WriteSuccess(w, portfolioRiskResponse{
		AsOf:                 formatTime(report.AsOf),
		FacilityCount:        report.FacilityCount,
		TotalOutstanding:     money(report.TotalOutstanding),
		TotalAccruedInterest: money(report.TotalAccruedInterest),
		TotalExposure:        money(report.TotalExposure),
		BadDebtCount:         report.BadDebtCount,
		Facilities:           items,
	})
}

// ==============================================================================
// Mapping
// ==============================================================================

func newFacilityResponse(f *entity.LoanFacility) facilityResponse {
	out := facilityResponse{
		FacilityID:           f.FacilityID,
		SubAccountNo:         f.SubAccountNo,
		ProductCode:          f.ProductCode,
		Status:               string(f.Status),
		ApprovedAmount:       money(f.ApprovedAmount),
		DisbursedAmount:      money(f.DisbursedAmount),
		OutstandingPrincipal: money(f.OutstandingPrincipal),
		AccruedInterest:      money(f.AccruedInterest),
		TotalPayable:         money(f.OutstandingPrincipal.Add(f.AccruedInterest)),
		MakerID:              f.MakerID,
		VersionID:            f.VersionID,
		CreatedAt:            formatTime(f.CreatedAt),
		UpdatedAt:            formatTime(f.UpdatedAt),
	}
	if f.RateSnapshot != nil {
		out.RateSnapshot = f.RateSnapshot.StringFixed(6)
	}
	if f.DayCountSnapshot != nil {
		out.DayCountBasis = string(*f.DayCountSnapshot)
	}
	out.OriginationDay = formatOptionalTime(f.OriginationDate)
	out.DueDate = formatOptionalTime(f.DueDate)
	if f.CheckerID != nil {
		out.CheckerID = *f.CheckerID
	}
	return out
}

func newOutstandingResponse(o *loan.Outstanding, bucket int) outstandingResponse {
	return outstandingResponse{
		AsOf:              formatTime(o.AsOf),
		PrincipalOut:      money(o.PrincipalOutstanding),
		AccruedInterest:   money(o.AccruedInterest),
		TotalPayable:      money(o.TotalPayable),
		DaysPastDue:       o.DaysPastDue,
		DPDBucket:         bucket,
		DPDBucketLabel:    dpdLabel(bucket),
		DueDate:           formatOptionalTime(o.DueDate),
		IsBadDebtEligible: o.DaysPastDue >= loan.BadDebtThresholdDays,
	}
}

// newRepaymentResponse dựng body trả nợ / tất toán sớm.
//
// `txs` chỉ dùng để lấy `trade_date` bút toán gốc — lấy từ bút toán thật chứ
// không từ `time.Now()` ở tầng delivery, nếu không số ngày trả tiền ghi ra có
// thể lệch với số ngày đã vào sổ cái.
func newRepaymentResponse(
	facility *entity.LoanFacility,
	txs []*entity.LoanTransaction,
	principalPaid, interestPaid, totalPaid, balanceBefore, balanceAfter decimal.Decimal,
) repaymentResponse {
	out := repaymentResponse{
		FacilityID:      facility.FacilityID,
		Status:          string(facility.Status),
		PrincipalPaid:   money(principalPaid),
		InterestPaid:    money(interestPaid),
		TotalPaid:       money(totalPaid),
		BalanceBefore:   money(balanceBefore),
		BalanceAfter:    money(balanceAfter),
		PrincipalOut:    money(facility.OutstandingPrincipal),
		AccruedInterest: money(facility.AccruedInterest),
		TotalPayable:    money(facility.OutstandingPrincipal.Add(facility.AccruedInterest)),
	}
	if len(txs) > 0 {
		out.TradeDate = formatTime(txs[0].TradeDate)
	}
	return out
}

func newExposureItems(src map[string]decimal.Decimal) []exposureItem {
	items := make([]exposureItem, 0, len(src))
	for k, v := range src {
		items = append(items, exposureItem{Key: k, Value: money(v)})
	}
	// Go duyệt map NGẪU NHIÊN — phải sắp xếp ở đây, nếu không thứ tự dòng trên
	// UI đổi mỗi lần bấm tải lại.
	sort.Slice(items, func(i, j int) bool { return items[i].Key < items[j].Key })
	return items
}

func newDPDBucketItems(values map[string]decimal.Decimal, counts map[string]int) []dpdBucketItem {
	items := make([]dpdBucketItem, 0, len(values))
	for k, v := range values {
		bucket, err := strconv.Atoi(k)
		if err != nil {
			// Khoá không phải số ⇒ không tra được nhãn. Để nhãn rỗng thay vì
			// bỏ dòng: mất dòng là mất dữ liệu, mất nhãn thì người đọc vẫn
			// thấy khoá gốc.
			items = append(items, dpdBucketItem{Key: k, Value: money(v), Count: counts[k]})
			continue
		}
		items = append(items, dpdBucketItem{
			Key:   k,
			Label: dpdLabel(bucket),
			Value: money(v),
			Count: counts[k],
		})
	}
	// Sắp theo mã bậc dạng SỐ (0,1,…,5) chứ không phải so chuỗi, nếu không
	// "10" sẽ nằm trước "2".
	sort.Slice(items, func(i, j int) bool { return dpdBucketOrder(items[i].Key) < dpdBucketOrder(items[j].Key) })
	return items
}

// dpdBucketOrder chuyển khoá bậc sang thứ tự sắp xếp; khoá không phải số thì đẩy
// xuống cuối thay vì trộn vào giữa các bậc hợp lệ.
func dpdBucketOrder(key string) int {
	n, err := strconv.Atoi(key)
	if err != nil {
		return 1 << 30
	}
	return n
}

func dpdLabel(bucket int) string {
	if def, ok := loan.DPDBucketRange(bucket); ok {
		return def.Label
	}
	return ""
}

// money định dạng số tiền ra ngoài: CỐ Ý 4 chữ số thập phân cố định, khớp
// `NUMERIC(18,4)`. Không dùng `d.String()` — hàm đó bỏ số 0 cuối, ra
// `"50000000"`, mất vị trí thập phân ⇒ UI không căn được cột.
func money(d decimal.Decimal) string { return d.StringFixed(4) }

func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func formatOptionalTime(t *time.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// ==============================================================================
// Tiện ích request
// ==============================================================================

// actorFrom lấy cán bộ đang thao tác: ưu tiên actor trong context (middleware
// đã xác thực), thiếu thì fallback header — đúng cách `customer_handler.go` làm.
func actorFrom(r *http.Request) security.Actor {
	actor := security.ActorFromContext(r.Context())
	if actor.UserID == "" {
		actor = security.Actor{
			UserID:   r.Header.Get("X-User-ID"),
			Role:     r.Header.Get("X-User-Role"),
			Username: r.Header.Get("X-User-Name"),
		}
	}
	return actor
}

// decodeBody đọc và giải mã JSON, trả false nếu đã ghi lỗi vào response.
//
// THỨ TỰ KIỂM TRA CÓ CHỦ ĐÍCH:
//  1. `io.EOF` — KHÔNG có body ⇒ coi như "mọi trường để mặc định", KHÔNG phải
//     lỗi. Endpoint approve/reject đọc checker từ header, nên một POST không
//     body là cách gọi hợp lệ và tự nhiên nhất từ UI. Trả 400 ở đây sẽ buộc
//     client gửi `{}` chỉ để né lỗi — vô nghĩa và dễ bị quên.
//  2. Sai kiểu (số JSON cho trường string) — AC-2 của 14-06 ghim đúng hành vi
//     này: gửi `{"amount": 50000000}` phải ra 400 với thông điệp nói rõ tiền
//     không được gửi bằng số JSON.
//  3. Còn lại — JSON hỏng.
func decodeBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	if r.Body == nil {
		return true
	}
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return true
		}
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) && typeErr.Field != "" {
			WriteError(w, http.StatusBadRequest, ErrCodeValidation,
				fmt.Sprintf("field %q phải là STRING, không phải số JSON (Rule #1: tiền chỉ nhận/chuyển dạng decimal string)",
					typeErr.Field))
			return false
		}
		badRequest(w, "body không phải JSON hợp lệ: "+err.Error())
		return false
	}
	return true
}

func pathFacilityID(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := strings.TrimSpace(r.PathValue("id"))
	if err := appsec.ValidateID(id); err != nil {
		badRequest(w, "facility id trong path không hợp lệ: "+err.Error())
		return "", false
	}
	return id, true
}

// resolveChecker lấy checker từ body, thiếu thì lấy từ actor; rỗng cả hai ⇒ 400.
//
// Không tự sinh checker: `EnforceSoD` chỉ so sánh hai chuỗi, nên nếu cả hai đều
// rỗng thì SoD "đạt" một cách vô nghĩa. Bắt buộc non-empty ở biên là cách chặn
// lỗ hổng đó (xem `rbac_guard.go:164`).
func resolveChecker(w http.ResponseWriter, r *http.Request, fromBody string) (string, bool) {
	checkerID := strings.TrimSpace(fromBody)
	if checkerID == "" {
		checkerID = actorFrom(r).UserID
	}
	if err := appsec.ValidateID(checkerID); err != nil {
		badRequest(w, "checker_id không hợp lệ (bắt buộc, không được để rỗng): "+err.Error())
		return "", false
	}
	return checkerID, true
}

// resolveMaker lấy maker từ body, thiếu thì lấy từ actor.
func resolveMaker(w http.ResponseWriter, r *http.Request, fromBody string, actor security.Actor) (string, bool) {
	makerID := strings.TrimSpace(fromBody)
	if makerID == "" {
		makerID = actor.UserID
	}
	if err := appsec.ValidateID(makerID); err != nil {
		badRequest(w, "maker_id không hợp lệ (bắt buộc, không được để rỗng): "+err.Error())
		return "", false
	}
	return makerID, true
}

// optionalAmount đọc một khoản tiền CÓ THỂ rỗng. Rỗng ⇒ 0 (quy ước 14-03:
// `principal_part = 0` nghĩa là chỉ trả lãi). Không rỗng mà sai định dạng ⇒ 400.
func optionalAmount(w http.ResponseWriter, field, raw string) (decimal.Decimal, bool) {
	if strings.TrimSpace(raw) == "" {
		return decimal.Zero, true
	}
	d, err := appsec.ValidateAmount(raw)
	if err != nil {
		badRequest(w, field+" không hợp lệ: "+err.Error())
		return decimal.Zero, false
	}
	return d, true
}

// parseTradeDate đọc ngày giao dịch `YYYY-MM-DD`; rỗng ⇒ zero (use case tự lấy
// ngày hiện tại), sai định dạng ⇒ 400.
func parseTradeDate(w http.ResponseWriter, r *http.Request, raw string) (time.Time, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return time.Time{}, true
	}
	t, err := time.Parse(dateLayout, trimmed)
	if err != nil {
		badRequest(w, fmt.Sprintf("trade_date phải theo định dạng %s, nhận %q", dateLayout, trimmed))
		return time.Time{}, false
	}
	return t.UTC(), true
}

// parseAsOf đọc `?as_of=YYYY-MM-DD` cho các endpoint báo cáo; rỗng ⇒ zero.
func parseAsOf(w http.ResponseWriter, r *http.Request) (time.Time, bool) {
	return parseTradeDate(w, r, r.URL.Query().Get("as_of"))
}

// parsePaging đọc `?page=&limit=`, chặn giá trị vô nghĩa.
func parsePaging(w http.ResponseWriter, r *http.Request) (page, limit int, ok bool) {
	page, limit = 1, defaultPageSize

	if raw := strings.TrimSpace(r.URL.Query().Get("page")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			WriteError(w, http.StatusBadRequest, ErrCodeBadQuery,
				fmt.Sprintf("page phải là số nguyên >= 1, nhận %q", raw))
			return 0, 0, false
		}
		page = n
	}
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > maxPageSize {
			WriteError(w, http.StatusBadRequest, ErrCodeBadQuery,
				fmt.Sprintf("limit phải là số nguyên trong [1, %d], nhận %q", maxPageSize, raw))
			return 0, 0, false
		}
		limit = n
	}
	return page, limit, true
}

// ==============================================================================
// Ghi lỗi
// ==============================================================================

func badRequest(w http.ResponseWriter, message string) {
	WriteError(w, http.StatusBadRequest, ErrCodeValidation, message)
}

// notFound trả 404 với `ERR_LOAN_002`.
func notFound(w http.ResponseWriter, message string) {
	WriteError(w, http.StatusNotFound, ErrCodeNotFound, message)
}

// writeDomainError phân loại lỗi từ tầng nghiệp vụ sang HTTP.
//
// 404 khi không tìm thấy hồ sơ; 422 cho phần còn lại (quy ước của 14-06 theo
// PLAN: vi phạm quy tắc nghiệp vụ — vượt hạn mức, maker tự duyệt, thiếu tiền —
// là 422, KHÔNG phải 500 và KHÔNG phải 400, vì request đã hợp lệ về mặt cú pháp).
func writeDomainError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, entity.ErrLoanFacilityNotFound) {
		notFound(w, "không tìm thấy hồ sơ vay: "+err.Error())
		return
	}
	if errors.Is(err, entity.ErrLoanProductNotFound) {
		notFound(w, "không tìm thấy sản phẩm vay: "+err.Error())
		return
	}
	WriteError(w, http.StatusUnprocessableEntity, ErrCodeBusinessRule, err.Error())
}

// writeInternalError trả 500 với thông điệp KHÔNG lộ chi tiết bên trong, còn
// chi tiết thật ghi log kèm trace_id để vận hành tra cứu được.
//
// Lỗi 500 ở đây gần như chỉ là "dữ liệu hỏng" (ví dụ ngày trễ âm). Trả nguyên
// văn lỗi nội bộ ra ngoài vừa vô ích cho client vừa lộ đường dẫn nội bộ.
func writeInternalError(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("[loan-api] internal error trace_id=%s facility=%q: %v",
		TraceIDFrom(r), r.PathValue("id"), err)
	WriteError(w, http.StatusInternalServerError, CodeInternalError,
		"lỗi nội bộ, vui lòng báo lại mã trace_id")
}
