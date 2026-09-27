package http

// Test của 14-06 cho REST nghiệp vụ vay.
//
// Dùng repo in-memory THẬT, không mock: handler là nơi ghép 3 use case + rule
// chuyển đổi tiền, mock ở đây sẽ chứng minh "handler gọi đúng hàm" chứ không
// chứng minh "luồng chạy được". Mọi khẳng định tiền đều so **chuỗi 4 chữ số
// thập phân** — `decimal` không bao giờ bằng `string`, và `StringFixed` là thứ
// duy nhất khớp `NUMERIC(18,4)`.

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"sort"
	"strconv"
	"testing"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/security"
	"fcom-trading-platform/internal/usecase/loan"
)

const (
	apiMaker      = "MK-001"
	apiChecker    = "CK-002"
	apiSubNo      = "045C10000-1"
	apiSubNo2     = "045C10000-2"
	apiProduct    = "VAY_KQ01"
	apiStartCash  = "1000000000.0000"
	apiPrincipal  = "100000000.0000"
	apiMinAmount  = "1000000.0000"
	apiMaxAmount  = "1000000000.0000"
	apiTotalAbove = "1200000000.0000"
)

// apiEnv là bộ dựng handler + repo cho test.
type apiEnv struct {
	mux          *http.ServeMux
	facilityRepo *inmemory.InMemoryLoanFacilityRepository
	subRepo      *inmemory.InMemorySubAccountRepository
}

func newAPIEnv(t *testing.T) *apiEnv {
	t.Helper()

	productRepo := inmemory.NewInMemoryLoanProductRepository()
	facilityRepo := inmemory.NewInMemoryLoanFacilityRepository()
	loanTxRepo := inmemory.NewInMemoryLoanTransactionRepository()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	cashTxRepo := inmemory.NewInMemoryCashTransactionRepository()
	guard := security.NewRBACGuard(nil)

	ctx := context.Background()
	if err := productRepo.Save(ctx, &entity.LoanProduct{
		ProductCode:     apiProduct,
		ProductName:     "Vay ký quỹ tiêu chuẩn (test)",
		AnnualRate:      decimal.RequireFromString("0.120000"),
		MinAmount:       decimal.RequireFromString(apiMinAmount),
		MaxAmount:       decimal.RequireFromString(apiMaxAmount),
		TenorDays:       90,
		DayCountBasis:   entity.DayCountBasisACT365,
		RepaymentMethod: entity.RepaymentMethodBullet,
		Status:          "ACTIVE",
		MakerID:         apiMaker,
		VersionID:       1,
	}); err != nil {
		t.Fatalf("seed loan product: %v", err)
	}

	for _, no := range []string{apiSubNo, apiSubNo2} {
		if err := subRepo.Save(ctx, &entity.SubAccount{
			SubAccountNo:    no,
			AccountNumber:   "045C100001",
			SubAccountType:  entity.SubAccountStandard,
			CashBalanceTVKD: decimal.RequireFromString(apiStartCash),
			CashBalanceMXV:  decimal.RequireFromString("0.0000"),
			VersionID:       1,
			Status:          "ACTIVE",
		}); err != nil {
			t.Fatalf("seed sub-account %s: %v", no, err)
		}
	}

	h := NewLoanHandler(
		loan.NewOriginationService(productRepo, facilityRepo, loanTxRepo, subRepo, cashTxRepo, guard),
		loan.NewServicingService(facilityRepo, loanTxRepo, subRepo, cashTxRepo, guard),
		loan.NewCreditRiskService(facilityRepo, loanTxRepo),
	)
	mux := http.NewServeMux()
	h.Register(mux)

	return &apiEnv{mux: mux, facilityRepo: facilityRepo, subRepo: subRepo}
}

// call gửi request và trả về status + body đã giải mã.
func (e *apiEnv) call(t *testing.T, method, path, body string, headers map[string]string) (int, map[string]any) {
	t.Helper()

	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, path, nil)
	} else {
		r = httptest.NewRequest(method, path, bytes.NewBufferString(body))
	}
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	rr := httptest.NewRecorder()
	e.mux.ServeHTTP(rr, r)

	raw := decodeEnvelopeBody(t, rr)
	// (i) Mọi response — kể cả lỗi — phải là envelope đầy đủ và có timestamp.
	// Đây là hợp đồng quan trọng nhất của Rule #5: client chỉ cần một parser.
	requireKeys(t, raw, "code", "message", "data", "timestamp", "trace_id")
	if ts, _ := raw["timestamp"].(string); ts == "" {
		t.Errorf("%s %s: timestamp rỗng", method, path)
	}
	return rr.Code, raw
}

// dataMap lấy `data` dạng object.
func dataMap(t *testing.T, body map[string]any) map[string]any {
	t.Helper()
	m, ok := body["data"].(map[string]any)
	if !ok {
		t.Fatalf("data phải là object, thực tế %T (%v)", body["data"], body["data"])
	}
	return m
}

// createFacility tạo hồ sơ qua HTTP và trả về facility_id.
func (e *apiEnv) createFacility(t *testing.T, facilityID, subNo, amount string) string {
	t.Helper()
	status, body := e.call(t, http.MethodPost, "/api/v1/backoffice/loans",
		`{"facility_id":"`+facilityID+`","sub_account_no":"`+subNo+`","product_code":"`+apiProduct+`","amount":"`+amount+`"}`,
		map[string]string{"X-User-ID": apiMaker})
	if status != http.StatusCreated {
		t.Fatalf("create %s: status=%d body=%v", facilityID, status, body)
	}
	return facilityID
}

// approveAndDisburse đưa một hồ sơ tới ACTIVE qua HTTP.
func (e *apiEnv) approveAndDisburse(t *testing.T, facilityID, amount string) {
	t.Helper()
	status, body := e.call(t, http.MethodPost, "/api/v1/backoffice/loans/"+facilityID+"/approve", "",
		map[string]string{"X-User-ID": apiChecker})
	if status != http.StatusOK {
		t.Fatalf("approve %s: status=%d body=%v", facilityID, status, body)
	}
	status, body = e.call(t, http.MethodPost, "/api/v1/backoffice/loans/"+facilityID+"/disburse",
		`{"amount":"`+amount+`"}`, map[string]string{"X-User-ID": apiChecker})
	if status != http.StatusOK {
		t.Fatalf("disburse %s: status=%d body=%v", facilityID, status, body)
	}
}

// ==============================================================================
// (a) Happy path
// ==============================================================================

func TestLoanHandler_CreateFacility_HappyPath(t *testing.T) {
	env := newAPIEnv(t)

	status, body := env.call(t, http.MethodPost, "/api/v1/backoffice/loans",
		`{"facility_id":"FAC-CR-001","sub_account_no":"`+apiSubNo+`","product_code":"`+apiProduct+`","amount":"`+apiPrincipal+`"}`,
		map[string]string{"X-User-ID": apiMaker})

	if status != http.StatusCreated {
		t.Fatalf("status = %d, muốn 201; body=%v", status, body)
	}
	if body["code"] != CodeSuccess {
		t.Errorf("code = %v, muốn SUCCESS", body["code"])
	}
	data := dataMap(t, body)
	if id, _ := data["facility_id"].(string); id == "" {
		t.Errorf("data.facility_id rỗng: %v", data)
	}
	if data["status"] != string(entity.LoanStatusPendingApproval) {
		t.Errorf("status = %v, muốn PENDING_APPROVAL", data["status"])
	}
	if data["maker_id"] != apiMaker {
		t.Errorf("maker_id = %v, muốn %s", data["maker_id"], apiMaker)
	}
}

// ==============================================================================
// (b)(c) AC-2 — tiền vào BẮT BUỘC là decimal string
// ==============================================================================

func TestLoanHandler_DuplicateFacilityID_RejectedAndOriginalUntouched(t *testing.T) {
	// BUG THẬT do 14-06 phát hiện khi smoke test HTTP (không phải khi đọc unit
	// test): `facility_id` là khóa tự nhiên do caller cấp, còn `Save` GHI ĐÈ.
	// Trước khi chặn, `POST` trùng `facility_id` trả 201 và âm thầm thay bản
	// ghi — tức một khoản vay `ACTIVE` đã giải ngân bị quay về
	// `PENDING_APPROVAL` với `disbursed_amount = 0`, mất tiền thật.
	env := newAPIEnv(t)
	const dup = "FAC-CR-DUP"

	// Đưa hồ sơ gốc tới ACTIVE + đã giải ngân: đây là trạng thái có tiền thật,
	// nên nếu bị ghi đè thì test bắt được ngay.
	env.createFacility(t, dup, apiSubNo, apiPrincipal)
	env.approveAndDisburse(t, dup, apiPrincipal)

	status, body := env.call(t, http.MethodPost, "/api/v1/backoffice/loans",
		`{"facility_id":"`+dup+`","sub_account_no":"`+apiSubNo+`","product_code":"`+apiProduct+`","amount":"`+apiPrincipal+`"}`,
		map[string]string{"X-User-ID": apiMaker})
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("POST trùng facility_id: status = %d, muốn 422; body=%v", status, body)
	}
	if body["code"] != ErrCodeBusinessRule {
		t.Errorf("code = %v, muốn %s", body["code"], ErrCodeBusinessRule)
	}

	// Bản ghi gốc phải CÒN NGUYÊN: vẫn ACTIVE, vẫn còn gốc đã giải ngân, số dư
	// tiền mặt khách hàng không bị đụng tới lần nữa.
	status, detail := env.call(t, http.MethodGet, "/api/v1/backoffice/loans/"+dup, "", nil)
	if status != http.StatusOK {
		t.Fatalf("GET lại hồ sơ gốc: status = %d, body=%v", status, detail)
	}
	detailData := dataMap(t, detail)
	facility, ok := detailData["facility"].(map[string]any)
	if !ok {
		t.Fatalf("data.facility phải là object: %v", detailData)
	}
	if facility["status"] != string(entity.LoanStatusActive) {
		t.Errorf("status = %v, muốn ACTIVE — POST trùng đã ghi đè hồ sơ", facility["status"])
	}
	if facility["disbursed_amount"] != apiPrincipal {
		t.Errorf("disbursed_amount = %v, muốn %s", facility["disbursed_amount"], apiPrincipal)
	}
	outstanding, ok := detailData["outstanding"].(map[string]any)
	if !ok {
		t.Fatalf("data.outstanding phải là object: %v", detailData)
	}
	if outstanding["principal_outstanding"] != apiPrincipal {
		t.Errorf("principal_outstanding = %v, muốn %s", outstanding["principal_outstanding"], apiPrincipal)
	}
}

func TestLoanHandler_AmountAsJSONNumber_Rejected400(t *testing.T) {
	// Chốt chặn Rule #1 Ở BIÊN. Gửi số JSON thô phải bị chặn TRƯỚC khi chạm
	// nghiệp vụ — nếu lọt, số đã bị làm tròn mất chính xác trước khi ai kịp
	// nhìn thấy.
	env := newAPIEnv(t)

	status, body := env.call(t, http.MethodPost, "/api/v1/backoffice/loans",
		`{"facility_id":"FAC-CR-002","sub_account_no":"`+apiSubNo+`","product_code":"`+apiProduct+`","amount":50000000}`,
		map[string]string{"X-User-ID": apiMaker})

	if status != http.StatusBadRequest {
		t.Fatalf("status = %d, muốn 400 cho amount dạng số JSON; body=%v", status, body)
	}
	if body["code"] != ErrCodeValidation {
		t.Errorf("code = %v, muốn %s", body["code"], ErrCodeValidation)
	}
	if msg, _ := body["message"].(string); !contains(msg, "amount") {
		t.Errorf("message phải nêu đúng trường lỗi, thực tế %q", msg)
	}
}

func TestLoanHandler_AmountUnparseable_Rejected400(t *testing.T) {
	// "1e5" là cách viết của float — `decimal.Parse` tự nó CHẤP NHẬN, nên
	// `ValidateAmount` phải chặn ở tầng whitelist trước khi parse.
	env := newAPIEnv(t)

	for _, bad := range []string{`"1e5"`, `"abc"`, `""`, `"1,000"`, `"NaN"`} {
		t.Run(bad, func(t *testing.T) {
			status, body := env.call(t, http.MethodPost, "/api/v1/backoffice/loans",
				`{"facility_id":"FAC-CR-003","sub_account_no":"`+apiSubNo+`","product_code":"`+apiProduct+`","amount":`+bad+`}`,
				map[string]string{"X-User-ID": apiMaker})
			if status != http.StatusBadRequest {
				t.Errorf("amount=%s: status = %d, muốn 400; body=%v", bad, status, body)
			}
		})
	}
}

func TestLoanHandler_AmountOutOfProductRange_422(t *testing.T) {
	// (e) Vi phạm quy tắc nghiệp vụ ⇒ 422, KHÔNG phải 400: cú pháp request hợp
	// lệ, chỉ là dữ liệu không thuộc sản phẩm.
	env := newAPIEnv(t)

	status, body := env.call(t, http.MethodPost, "/api/v1/backoffice/loans",
		`{"facility_id":"FAC-CR-004","sub_account_no":"`+apiSubNo+`","product_code":"`+apiProduct+`","amount":"1.0000"}`,
		map[string]string{"X-User-ID": apiMaker})

	if status != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, muốn 422; body=%v", status, body)
	}
	if body["code"] != ErrCodeBusinessRule {
		t.Errorf("code = %v, muốn %s", body["code"], ErrCodeBusinessRule)
	}
}

// ==============================================================================
// (d) AC-3 — maker tự duyệt
// ==============================================================================

func TestLoanHandler_ApproveByMaker_422(t *testing.T) {
	env := newAPIEnv(t)
	env.createFacility(t, "FAC-CR-010", apiSubNo, apiPrincipal)

	// Không gửi `checker_id` trong body ⇒ resolveChecker lấy từ actor ⇒
	// chính là maker. Đây là cách gọi tự nhiên nhất của UI nên phải chặn được.
	status, body := env.call(t, http.MethodPost, "/api/v1/backoffice/loans/FAC-CR-010/approve", "",
		map[string]string{"X-User-ID": apiMaker})

	if status != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, muốn 422; body=%v", status, body)
	}
	if body["code"] != ErrCodeBusinessRule {
		t.Errorf("code = %v, muốn %s", body["code"], ErrCodeBusinessRule)
	}
	if msg, _ := body["message"].(string); !contains(msg, "checker") {
		t.Errorf("message phải nói rõ lỗi SoD, thực tế %q", msg)
	}
}

func TestLoanHandler_ApproveWithoutCheckerAnywhere_400(t *testing.T) {
	// `EnforceSoD` chỉ so sánh hai chuỗi: cả hai rỗng thì "không vi phạm" — một
	// kết quả đúng về hình thức, sai về kiểm soát. Biên phải chặn non-empty.
	env := newAPIEnv(t)
	env.createFacility(t, "FAC-CR-011", apiSubNo, apiPrincipal)

	status, body := env.call(t, http.MethodPost, "/api/v1/backoffice/loans/FAC-CR-011/approve", "", nil)
	if status != http.StatusBadRequest {
		t.Fatalf("status = %d, muốn 400 khi không xác định được checker; body=%v", status, body)
	}
}

func TestLoanHandler_ApproveWithDifferentChecker_200(t *testing.T) {
	env := newAPIEnv(t)
	env.createFacility(t, "FAC-CR-012", apiSubNo, apiPrincipal)

	status, body := env.call(t, http.MethodPost, "/api/v1/backoffice/loans/FAC-CR-012/approve",
		`{"checker_id":"`+apiChecker+`"}`, map[string]string{"X-User-ID": apiMaker})
	if status != http.StatusOK {
		t.Fatalf("status = %d, muốn 200; body=%v", status, body)
	}
	if body["code"] != CodeSuccess {
		t.Errorf("code = %v, muốn SUCCESS", body["code"])
	}
}

func TestLoanHandler_RejectByMaker_422(t *testing.T) {
	env := newAPIEnv(t)
	env.createFacility(t, "FAC-CR-013", apiSubNo, apiPrincipal)

	status, body := env.call(t, http.MethodPost, "/api/v1/backoffice/loans/FAC-CR-013/reject",
		`{"reason":"hồ sơ chưa đủ hồ sơ tài chính"}`, map[string]string{"X-User-ID": apiMaker})
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, muốn 422; body=%v", status, body)
	}
}

// ==============================================================================
// (f) AC-4 — phân trang
// ==============================================================================

func TestLoanHandler_ListFacilities_Pagination(t *testing.T) {
	env := newAPIEnv(t)
	const total = 12
	for i := 1; i <= total; i++ {
		sub := apiSubNo
		if i%2 == 0 {
			sub = apiSubNo2
		}
		env.createFacility(t, "FAC-CR-"+pad3(i), sub, apiPrincipal)
	}

	status, body := env.call(t, http.MethodGet, "/api/v1/backoffice/loans?page=2&limit=10", "", nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, muốn 200; body=%v", status, body)
	}

	meta, ok := body["meta"].(map[string]any)
	if !ok {
		t.Fatalf("danh sách phải có meta, thực tế %T", body["meta"])
	}
	if meta["page"] != float64(2) {
		t.Errorf("meta.page = %v, muốn 2", meta["page"])
	}
	if meta["limit"] != float64(10) {
		t.Errorf("meta.limit = %v, muốn 10", meta["limit"])
	}
	if meta["total_records"] != float64(total) {
		t.Errorf("meta.total_records = %v, muốn %d", meta["total_records"], total)
	}
	// 12 bản ghi / 10 mỗi trang ⇒ 2 trang (trang 2 có 2 dòng).
	if meta["total_pages"] != float64(2) {
		t.Errorf("meta.total_pages = %v, muốn 2", meta["total_pages"])
	}

	items, ok := body["data"].([]any)
	if !ok {
		t.Fatalf("data phải là mảng, thực tế %T", body["data"])
	}
	if len(items) != 2 {
		t.Errorf("trang 2 có %d dòng, muốn 2 (12 - 10)", len(items))
	}
}

func TestLoanHandler_ListFacilities_SortedByFacilityIDAcrossPages(t *testing.T) {
	// Thứ tự phải ỔN ĐỊNH giữa các trang, nếu không trang 2 sẽ lặp hoặc mất
	// dòng so với trang 1 — mà người dùng chỉ biết khi cuộn tới đó.
	env := newAPIEnv(t)
	for i := 1; i <= 5; i++ {
		env.createFacility(t, "FAC-CR-"+pad3(i), apiSubNo, apiPrincipal)
	}

	_, body := env.call(t, http.MethodGet, "/api/v1/backoffice/loans?page=1&limit=3", "", nil)
	first, _ := body["data"].([]any)
	_, body = env.call(t, http.MethodGet, "/api/v1/backoffice/loans?page=2&limit=3", "", nil)
	second, _ := body["data"].([]any)

	var ids []string
	for _, page := range [][]any{first, second} {
		for _, raw := range page {
			row, _ := raw.(map[string]any)
			id, _ := row["facility_id"].(string)
			ids = append(ids, id)
		}
	}
	if !sort.StringsAreSorted(ids) {
		t.Errorf("facility_id phải tăng dần xuyên các trang, thực tế %v", ids)
	}
	if len(ids) != 5 {
		t.Errorf("lấy được %d dòng, muốn 5", len(ids))
	}
}

func TestLoanHandler_ListFacilities_RejectsBadPaging(t *testing.T) {
	env := newAPIEnv(t)

	for _, q := range []string{"?page=0", "?page=abc", "?limit=0", "?limit=99999", "?limit=-1"} {
		t.Run(q, func(t *testing.T) {
			status, body := env.call(t, http.MethodGet, "/api/v1/backoffice/loans"+q, "", nil)
			if status != http.StatusBadRequest {
				t.Errorf("status = %d, muốn 400 cho %s; body=%v", status, q, body)
			}
			if body["code"] != ErrCodeBadQuery {
				t.Errorf("code = %v, muốn %s", body["code"], ErrCodeBadQuery)
			}
		})
	}
}

func TestLoanHandler_ListFacilities_EmptyPageIsNotAnError(t *testing.T) {
	// Trang vượt quá số trang trả mảng rỗng + 200, KHÔNG phải 404/500. Đây là
	// hành vi chuẩn của phân trang.
	env := newAPIEnv(t)
	env.createFacility(t, "FAC-CR-020", apiSubNo, apiPrincipal)

	status, body := env.call(t, http.MethodGet, "/api/v1/backoffice/loans?page=9&limit=10", "", nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, muốn 200; body=%v", status, body)
	}
	items, ok := body["data"].([]any)
	if !ok || len(items) != 0 {
		t.Errorf("data phải là mảng rỗng, thực tế %v", body["data"])
	}
	meta, _ := body["meta"].(map[string]any)
	if meta["total_records"] != float64(1) {
		t.Errorf("total_records = %v, muốn 1 (vẫn phải báo tổng thật)", meta["total_records"])
	}
}

// ==============================================================================
// (g) 404 + tra cứu chi tiết
// ==============================================================================

func TestLoanHandler_GetFacility_NotFound_404(t *testing.T) {
	env := newAPIEnv(t)

	status, body := env.call(t, http.MethodGet, "/api/v1/backoffice/loans/FAC-CR-NOPE", "", nil)
	if status != http.StatusNotFound {
		t.Fatalf("status = %d, muốn 404; body=%v", status, body)
	}
	if body["code"] != ErrCodeNotFound {
		t.Errorf("code = %v, muốn %s", body["code"], ErrCodeNotFound)
	}
}

func TestLoanHandler_GetFacility_RejectsBadID_400(t *testing.T) {
	env := newAPIEnv(t)

	// ID chứa ký tự ngoài whitelist ⇒ chặn trước khi vào repo (A03 injection).
	status, body := env.call(t, http.MethodGet, "/api/v1/backoffice/loans/FAC-CR-1%27%20OR%201=1", "", nil)
	if status != http.StatusBadRequest {
		t.Fatalf("status = %d, muốn 400; body=%v", status, body)
	}
}

func TestLoanHandler_GetFacility_ReturnsOutstanding(t *testing.T) {
	env := newAPIEnv(t)
	env.createFacility(t, "FAC-CR-030", apiSubNo, apiPrincipal)
	env.approveAndDisburse(t, "FAC-CR-030", apiPrincipal)

	status, body := env.call(t, http.MethodGet, "/api/v1/backoffice/loans/FAC-CR-030", "", nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, muốn 200; body=%v", status, body)
	}
	data := dataMap(t, body)

	fac, ok := data["facility"].(map[string]any)
	if !ok {
		t.Fatalf("data.facility phải là object, thực tế %T", data["facility"])
	}
	out, ok := data["outstanding"].(map[string]any)
	if !ok {
		t.Fatalf("data.outstanding phải là object, thực tế %T", data["outstanding"])
	}

	if got := fac["outstanding_principal"]; got != apiPrincipal {
		t.Errorf("outstanding_principal = %v, muốn %s", got, apiPrincipal)
	}
	if got := out["principal_outstanding"]; got != apiPrincipal {
		t.Errorf("outstanding.principal_outstanding = %v, muốn %s", got, apiPrincipal)
	}
	if got := out["dpd_bucket"]; got != float64(0) {
		t.Errorf("dpd_bucket = %v, muốn 0 (chưa quá hạn)", got)
	}
	if label, _ := out["dpd_bucket_label"].(string); label == "" {
		t.Error("dpd_bucket_label rỗng — nhãn phải lấy từ tầng domain")
	}
}

func TestLoanHandler_MoneyOutIsStringWith4Decimals(t *testing.T) {
	// AC-2: tiền ra là STRING. Nếu là số JSON, JS sẽ đọc thành float64 và mất
	// chính xác ở tầng UI — đúng thứ Rule #1 cấm.
	env := newAPIEnv(t)
	env.createFacility(t, "FAC-CR-031", apiSubNo, apiPrincipal)
	env.approveAndDisburse(t, "FAC-CR-031", apiPrincipal)

	_, body := env.call(t, http.MethodGet, "/api/v1/backoffice/loans/FAC-CR-031", "", nil)
	fac, _ := body["data"].(map[string]any)["facility"].(map[string]any)

	for _, field := range []string{
		"approved_amount", "disbursed_amount", "outstanding_principal",
		"accrued_interest", "total_payable",
	} {
		raw, has := fac[field]
		if !has {
			t.Errorf("thiếu trường %q", field)
			continue
		}
		s, isString := raw.(string)
		if !isString {
			t.Errorf("%s phải là STRING, thực tế %T (%v) — số JSON mất chính xác ở JS", field, raw, raw)
			continue
		}
		if !hasFourDecimals(s) {
			t.Errorf("%s = %q, phải có đúng 4 chữ số thập phân (khớp NUMERIC(18,4))", field, s)
		}
	}
}

// ==============================================================================
// (h) Tổng hợp dư nợ
// ==============================================================================

func TestLoanHandler_Exposure_MatchesSumOfFacilities(t *testing.T) {
	env := newAPIEnv(t)
	ids := []string{"FAC-CR-040", "FAC-CR-041", "FAC-CR-042"}
	for _, id := range ids {
		env.createFacility(t, id, apiSubNo, apiPrincipal)
		env.approveAndDisburse(t, id, apiPrincipal)
	}

	status, body := env.call(t, http.MethodGet, "/api/v1/backoffice/loans/risk/exposure", "", nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, muốn 200; body=%v", status, body)
	}
	data := dataMap(t, body)

	// 3 hồ sơ × 100.000.000 = 300.000.000 gốc còn lại, lãi 0 (chưa chạy job
	// tích lũy) ⇒ tổng dư nợ đúng bằng tổng gốc.
	const wantTotal = "300000000.0000"
	if got := data["total_outstanding"]; got != wantTotal {
		t.Errorf("total_outstanding = %v, muốn %s", got, wantTotal)
	}
	if got := data["total_exposure"]; got != wantTotal {
		t.Errorf("total_exposure = %v, muốn %s (lãi = 0 nên bằng gốc)", got, wantTotal)
	}
	if data["facility_count"] != float64(3) {
		t.Errorf("facility_count = %v, muốn 3", data["facility_count"])
	}

	// Mỗi chiều phải CỘNG LẠI được về tổng — đây là bất biến mà 14-05 cam kết.
	for _, dim := range []string{"by_product", "by_sub_account", "by_status"} {
		rows, _ := data[dim].([]any)
		if len(rows) == 0 {
			t.Errorf("%s rỗng", dim)
			continue
		}
		if got := sumExposureRows(t, rows); got != wantTotal {
			t.Errorf("tổng %s = %s, muốn %s", dim, got, wantTotal)
		}
	}
}

func TestLoanHandler_Exposure_DimensionsAreSortedAndLabelled(t *testing.T) {
	// 14-05 trả map[string]Decimal — Go duyệt map NGẪU NHIÊN. Ở biên này phải
	// sắp xếp, nếu không thứ tự dòng trên UI đổi mỗi lần bấm tải lại.
	env := newAPIEnv(t)
	for i := 1; i <= 3; i++ {
		id := "FAC-CR-05" + strconv.Itoa(i)
		env.createFacility(t, id, apiSubNo, apiPrincipal)
		env.approveAndDisburse(t, id, apiPrincipal)
	}

	_, body := env.call(t, http.MethodGet, "/api/v1/backoffice/loans/risk/exposure", "", nil)
	data, _ := body["data"].(map[string]any)

	for _, dim := range []string{"by_product", "by_sub_account", "by_status"} {
		rows, _ := data[dim].([]any)
		var keys []string
		for _, raw := range rows {
			row, _ := raw.(map[string]any)
			key, _ := row["key"].(string)
			keys = append(keys, key)
		}
		if !sort.StringsAreSorted(keys) {
			t.Errorf("%s chưa sắp xếp: %v", dim, keys)
		}
	}

	// Thang quá hạn phải đủ 6 mức (kể cả giá trị 0) và mang nhãn từ domain.
	buckets, _ := data["by_dpd_bucket"].([]any)
	if len(buckets) != 6 {
		t.Errorf("by_dpd_bucket có %d mức, muốn 6 (thang HĐTD đầy đủ)", len(buckets))
	}
	var lastBucket = -1
	for _, raw := range buckets {
		row, _ := raw.(map[string]any)
		n, err := strconv.Atoi(row["key"].(string))
		if err != nil {
			t.Errorf("khoá bậc không phải số: %v", row["key"])
			continue
		}
		if n <= lastBucket {
			t.Errorf("bậc không tăng dần: %d sau %d", n, lastBucket)
		}
		lastBucket = n
		if label, _ := row["label"].(string); label == "" {
			t.Errorf("bậc %d thiếu nhãn — UI không được phải hardcode lại thang", n)
		}
	}
}

func TestLoanHandler_Exposure_ExcludesUndisbursedFacilities(t *testing.T) {
	// Hồ sơ mới lập CHƯA có tiền thật. Gộp vào dư nợ sẽ khiến hồ sơ chờ xét
	// duyệt hiện ra như đang nợ — 14-05 đã chốt phạm vi là ACTIVE + DEFAULTED.
	env := newAPIEnv(t)
	env.createFacility(t, "FAC-CR-060", apiSubNo, apiPrincipal)
	env.createFacility(t, "FAC-CR-061", apiSubNo, apiPrincipal)
	env.approveAndDisburse(t, "FAC-CR-061", apiPrincipal)

	_, body := env.call(t, http.MethodGet, "/api/v1/backoffice/loans/risk/exposure", "", nil)
	data, _ := body["data"].(map[string]any)

	if data["facility_count"] != float64(1) {
		t.Errorf("facility_count = %v, muốn 1 (chỉ hồ sơ đã giải ngân)", data["facility_count"])
	}
	if got := data["total_outstanding"]; got != apiPrincipal {
		t.Errorf("total_outstanding = %v, muốn %s", got, apiPrincipal)
	}
}

func TestLoanHandler_PortfolioRisk_ReturnsDPDPerFacility(t *testing.T) {
	env := newAPIEnv(t)
	env.createFacility(t, "FAC-CR-070", apiSubNo, apiPrincipal)
	env.approveAndDisburse(t, "FAC-CR-070", apiPrincipal)

	status, body := env.call(t, http.MethodGet, "/api/v1/backoffice/loans/risk/portfolio", "", nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, muốn 200; body=%v", status, body)
	}
	data := dataMap(t, body)
	rows, _ := data["facilities"].([]any)
	if len(rows) != 1 {
		t.Fatalf("facilities có %d dòng, muốn 1", len(rows))
	}
	row, _ := rows[0].(map[string]any)
	if row["facility_id"] != "FAC-CR-070" {
		t.Errorf("facility_id = %v", row["facility_id"])
	}
	if row["days_past_due"] != float64(0) {
		t.Errorf("days_past_due = %v, muốn 0 (chưa quá hạn)", row["days_past_due"])
	}
	if row["exposure"] != apiPrincipal {
		t.Errorf("exposure = %v, muốn %s", row["exposure"], apiPrincipal)
	}
}

// ==============================================================================
// Vòng đời đầy đủ qua HTTP
// ==============================================================================

func TestLoanHandler_FullLifecycle_RepayThenSettle(t *testing.T) {
	env := newAPIEnv(t)
	env.createFacility(t, "FAC-CR-080", apiSubNo, apiPrincipal)
	env.approveAndDisburse(t, "FAC-CR-080", apiPrincipal)

	// Trả một phần gốc.
	status, body := env.call(t, http.MethodPost, "/api/v1/backoffice/loans/FAC-CR-080/repay",
		`{"principal_part":"40000000.0000","interest_part":"0","maker_id":"`+apiMaker+`","checker_id":"`+apiChecker+`"}`,
		map[string]string{"X-User-ID": apiMaker})
	if status != http.StatusOK {
		t.Fatalf("repay: status=%d body=%v", status, body)
	}
	data := dataMap(t, body)
	if data["principal_paid"] != "40000000.0000" {
		t.Errorf("principal_paid = %v", data["principal_paid"])
	}
	if data["principal_outstanding"] != "60000000.0000" {
		t.Errorf("principal_outstanding = %v, muốn 60000000.0000", data["principal_outstanding"])
	}

	// Tất toán sớm phần còn lại.
	status, body = env.call(t, http.MethodPost, "/api/v1/backoffice/loans/FAC-CR-080/settle-early",
		`{"maker_id":"`+apiMaker+`","checker_id":"`+apiChecker+`"}`,
		map[string]string{"X-User-ID": apiMaker})
	if status != http.StatusOK {
		t.Fatalf("settle-early: status=%d body=%v", status, body)
	}
	data = dataMap(t, body)
	if data["status"] != string(entity.LoanStatusSettled) {
		t.Errorf("status = %v, muốn SETTLED", data["status"])
	}
	if data["principal_outstanding"] != "0.0000" {
		t.Errorf("principal_outstanding = %v, muốn 0.0000 sau tất toán", data["principal_outstanding"])
	}
	if data["total_payable"] != "0.0000" {
		t.Errorf("total_payable = %v, muốn 0.0000", data["total_payable"])
	}
}

func TestLoanHandler_RepayRejectsEmptyBothParts(t *testing.T) {
	env := newAPIEnv(t)
	env.createFacility(t, "FAC-CR-081", apiSubNo, apiPrincipal)
	env.approveAndDisburse(t, "FAC-CR-081", apiPrincipal)

	// Không trả gì cả ⇒ 422, không phải 200 với 0 đồng.
	status, body := env.call(t, http.MethodPost, "/api/v1/backoffice/loans/FAC-CR-081/repay",
		`{"maker_id":"`+apiMaker+`","checker_id":"`+apiChecker+`"}`,
		map[string]string{"X-User-ID": apiMaker})
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, muốn 422; body=%v", status, body)
	}
}

func TestLoanHandler_RepayRejectsSelfApproval(t *testing.T) {
	env := newAPIEnv(t)
	env.createFacility(t, "FAC-CR-082", apiSubNo, apiPrincipal)
	env.approveAndDisburse(t, "FAC-CR-082", apiPrincipal)

	status, body := env.call(t, http.MethodPost, "/api/v1/backoffice/loans/FAC-CR-082/repay",
		`{"principal_part":"1000.0000","maker_id":"`+apiMaker+`","checker_id":"`+apiMaker+`"}`,
		map[string]string{"X-User-ID": apiMaker})
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, muốn 422 khi maker tự duyệt phiếu thu; body=%v", status, body)
	}
}

func TestLoanHandler_DisburseBeyondApprovedLimit_422(t *testing.T) {
	// Hạn mức 100tr, thử giải ngân 200tr ⇒ từ chối TRƯỚC khi ghi bất cứ thứ gì.
	env := newAPIEnv(t)
	env.createFacility(t, "FAC-CR-083", apiSubNo, apiPrincipal)
	status, _ := env.call(t, http.MethodPost, "/api/v1/backoffice/loans/FAC-CR-083/approve", "",
		map[string]string{"X-User-ID": apiChecker})
	if status != http.StatusOK {
		t.Fatalf("approve thất bại: %d", status)
	}

	status, body := env.call(t, http.MethodPost, "/api/v1/backoffice/loans/FAC-CR-083/disburse",
		`{"amount":"200000000.0000"}`, map[string]string{"X-User-ID": apiChecker})
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, muốn 422; body=%v", status, body)
	}

	// Và hồ sơ phải vẫn nguyên trạng thái APPROVED, chưa chuyển sang ACTIVE.
	facility, err := env.facilityRepo.GetByID(context.Background(), "FAC-CR-083")
	if err != nil {
		t.Fatalf("đọc lại hồ sơ: %v", err)
	}
	if facility.Status != entity.LoanStatusApproved {
		t.Errorf("status = %s, muốn APPROVED (giải ngân lỗi không được để lại ACTIVE)", facility.Status)
	}
}

func TestLoanHandler_DisburseRejectsBadTradeDate(t *testing.T) {
	env := newAPIEnv(t)
	env.createFacility(t, "FAC-CR-084", apiSubNo, apiPrincipal)
	env.call(t, http.MethodPost, "/api/v1/backoffice/loans/FAC-CR-084/approve", "",
		map[string]string{"X-User-ID": apiChecker})

	status, body := env.call(t, http.MethodPost, "/api/v1/backoffice/loans/FAC-CR-084/disburse",
		`{"amount":"`+apiPrincipal+`","trade_date":"27/09/2026"}`, map[string]string{"X-User-ID": apiChecker})
	if status != http.StatusBadRequest {
		t.Fatalf("status = %d, muốn 400 cho trade_date sai định dạng; body=%v", status, body)
	}
}

func TestLoanHandler_TradeDateISO_AcceptedNotRejectedAtBoundary(t *testing.T) {
	// Phân biệt hai lớp lỗi là điều cần ghim: `trade_date` ISO hợp lệ phải
	// đi qua được BIÊN, và lỗi phát sinh phía dưới (0 đồng) phải là 422 của
	// nghiệp vụ chứ không phải 400 của biên. Nếu biên nuốt luôn ngày hợp lệ thì
	// mọi lỗi nghiệp vụ sẽ bị chẩn đoán nhầm là lỗi định dạng.
	env := newAPIEnv(t)
	env.createFacility(t, "FAC-CR-085", apiSubNo, apiPrincipal)
	env.approveAndDisburse(t, "FAC-CR-085", apiPrincipal)

	status, body := env.call(t, http.MethodPost, "/api/v1/backoffice/loans/FAC-CR-085/repay",
		`{"interest_part":"0","trade_date":"2026-09-27","maker_id":"`+apiMaker+`","checker_id":"`+apiChecker+`"}`,
		map[string]string{"X-User-ID": apiMaker})

	if status == http.StatusBadRequest {
		t.Fatalf("trade_date ISO hợp lệ bị từ chối ở tầng biên: %v", body)
	}
	if status != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, muốn 422 (0 đồng là lỗi nghiệp vụ, không phải lỗi biên)", status)
	}
}

func TestLoanHandler_ListFacilities_StatusFilter(t *testing.T) {
	// Lọc PHẢI xảy ra trước khi cắt trang. Nếu handler cắt trang rồi mới lọc,
	// trang 2 của `?status=PENDING_APPROVAL` gần như chắc chắn rỗng — người
	// dùng tưởng hệ thống hỏng.
	env := newAPIEnv(t)
	// 3 hồ sơ chờ duyệt...
	for i := 1; i <= 3; i++ {
		env.createFacility(t, "FAC-CR-1"+pad3(i), apiSubNo, apiPrincipal)
	}
	// ...và 2 hồ sơ đã giải ngân.
	for i := 1; i <= 2; i++ {
		id := "FAC-CR-2" + pad3(i)
		env.createFacility(t, id, apiSubNo, apiPrincipal)
		env.approveAndDisburse(t, id, apiPrincipal)
	}

	// Trang 2 của bộ lọc 3 hồ sơ, cỡ trang 2 ⇒ 2 dòng, `total_pages` = 2.
	status, body := env.call(t, http.MethodGet, "/api/v1/backoffice/loans?status=PENDING_APPROVAL&page=2&limit=2", "", nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, muốn 200; body=%v", status, body)
	}
	meta, _ := body["meta"].(map[string]any)
	if meta["total_records"] != float64(3) {
		t.Errorf("total_records = %v, muốn 3 (chỉ hồ sơ chờ duyệt)", meta["total_records"])
	}
	if meta["total_pages"] != float64(2) {
		t.Errorf("total_pages = %v, muốn 2", meta["total_pages"])
	}
	items, _ := body["data"].([]any)
	if len(items) != 1 {
		t.Fatalf("trang 2 (limit 2, 3 bản ghi) có %d dòng, muốn 1", len(items))
	}
	row, _ := items[0].(map[string]any)
	if row["status"] != string(entity.LoanStatusPendingApproval) {
		t.Errorf("status = %v, mọi dòng phải là PENDING_APPROVAL", row["status"])
	}

	// Lọc ACTIVE: 2 hồ sơ, đều đã giải ngân.
	_, body = env.call(t, http.MethodGet, "/api/v1/backoffice/loans?status=ACTIVE", "", nil)
	meta, _ = body["meta"].(map[string]any)
	if meta["total_records"] != float64(2) {
		t.Errorf("ACTIVE: total_records = %v, muốn 2", meta["total_records"])
	}
}

func TestLoanHandler_ListFacilities_StatusFilterUnknown_EmptyNotError(t *testing.T) {
	// Trạng thái không có hồ sơ nào trả 200 + mảng rỗng, KHÔNG phải 400/404.
	env := newAPIEnv(t)

	status, body := env.call(t, http.MethodGet, "/api/v1/backoffice/loans?status=REJECTED", "", nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, muốn 200; body=%v", status, body)
	}
	items, _ := body["data"].([]any)
	if len(items) != 0 {
		t.Errorf("data = %v, muốn mảng rỗng", items)
	}
	meta, _ := body["meta"].(map[string]any)
	if meta["total_records"] != float64(0) {
		t.Errorf("total_records = %v, muốn 0", meta["total_records"])
	}
}

func TestLoanHandler_ListFacilities_RejectsMalformedStatus(t *testing.T) {
	// `status` đi qua cùng whitelist ID với các định danh khác — không thì
	// đây là đường chèn ký tự lạ vào tầng repo (A03).
	env := newAPIEnv(t)

	status, body := env.call(t, http.MethodGet, "/api/v1/backoffice/loans?status=ACTIVE%27%20OR%201", "", nil)
	if status != http.StatusBadRequest {
		t.Fatalf("status = %d, muốn 400; body=%v", status, body)
	}
	if body["code"] != ErrCodeBadQuery {
		t.Errorf("code = %v, muốn %s", body["code"], ErrCodeBadQuery)
	}
}

// ==============================================================================
// Sản phẩm vay
// ==============================================================================

func TestLoanHandler_ListProducts(t *testing.T) {
	env := newAPIEnv(t)

	status, body := env.call(t, http.MethodGet, "/api/v1/backoffice/loans/products", "", nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, muốn 200; body=%v", status, body)
	}
	rows, ok := body["data"].([]any)
	if !ok || len(rows) != 1 {
		t.Fatalf("data phải là mảng 1 phần tử, thực tế %v", body["data"])
	}
	row, _ := rows[0].(map[string]any)
	if row["product_code"] != apiProduct {
		t.Errorf("product_code = %v, muốn %s", row["product_code"], apiProduct)
	}
	// Lãi suất 6 chữ số thập phân: `0.120000`.
	if row["annual_rate"] != "0.120000" {
		t.Errorf("annual_rate = %v, muốn 0.120000", row["annual_rate"])
	}
	if row["min_amount"] != apiMinAmount {
		t.Errorf("min_amount = %v, muốn %s", row["min_amount"], apiMinAmount)
	}
	if row["day_count_basis"] != string(entity.DayCountBasisACT365) {
		t.Errorf("day_count_basis = %v", row["day_count_basis"])
	}
	if row["tenor_days"] != float64(90) {
		t.Errorf("tenor_days = %v, muốn 90", row["tenor_days"])
	}
}

func TestLoanHandler_ProductsRouteWinsOverWildcardID(t *testing.T) {
	// Segment LỊNH phải thắng wildcard `{id}`. Nếu đảo lại, `/loans/products`
	// bị `GetFacility` nuốt và trả 404 "không tìm thấy hồ sơ tên products" —
	// lỗi rất dễ hiểu nhầm là hồ sơ vay bị mất.
	env := newAPIEnv(t)

	status, body := env.call(t, http.MethodGet, "/api/v1/backoffice/loans/products", "", nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, muốn 200; body=%v", status, body)
	}
	if body["code"] != CodeSuccess {
		t.Errorf("code = %v, muốn SUCCESS (không phải 404 của GetFacility)", body["code"])
	}
}

func TestLoanHandler_NoProductWriteEndpointExists(t *testing.T) {
	// Cấu hình sản phẩm vay quyết định lãi suất khách hàng được ký, nên đường
	// ghi bắt buộc phải có maker-checker + audit. Endpoint ghi chưa tồn tại —
	// test này ghim điều đó, để ai đó thêm POST/PUT phải cố ý xoá test.
	env := newAPIEnv(t)

	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		rr := httptest.NewRecorder()
		env.mux.ServeHTTP(rr, httptest.NewRequest(method, "/api/v1/backoffice/loans/products", nil))
		if rr.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s /loans/products: status = %d, muốn 405 (chưa có đường ghi sản phẩm)",
				method, rr.Code)
		}
	}
}

// ==============================================================================
// Hợp đồng HTTP chung
// ==============================================================================

func TestLoanHandler_WrongMethod_405(t *testing.T) {
	env := newAPIEnv(t)

	rr := httptest.NewRecorder()
	env.mux.ServeHTTP(rr, httptest.NewRequest(http.MethodDelete, "/api/v1/backoffice/loans", nil))
	if rr.Code != http.StatusMethodNotAllowed {
		t.Errorf("DELETE danh sách: status = %d, muốn 405", rr.Code)
	}

	rr = httptest.NewRecorder()
	env.mux.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/v1/backoffice/loans/FAC-CR-080/approve", nil))
	if rr.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET approve: status = %d, muốn 405", rr.Code)
	}
}

func TestLoanHandler_EchoesTraceID(t *testing.T) {
	env := newAPIEnv(t)

	_, body := env.call(t, http.MethodGet, "/api/v1/backoffice/loans", "",
		map[string]string{HeaderTraceID: "req-98f2a10b-4c53-4811"})
	// Handler không tự điền trace_id (không sinh giá trị bịa) — khoá vẫn phải có
	// mặt, giá trị rỗng là tín hiệu "thiếu" rõ ràng cho client.
	if _, has := body["trace_id"]; !has {
		t.Error("thiếu khoá trace_id")
	}
}

func TestLoanHandler_AllMoneyFieldsAcrossEndpointsAreStrings(t *testing.T) {
	// Quét TẤT CẢ response của một kịch bản đầy đủ và khẳng định không con số
	// nào trong `data` mang dạng JSON number. Đây là bảo đảm cơ máy cho Rule #1
	// ở tầng HTTP — khỏi phải tin vào việc đọc từng DTO.
	env := newAPIEnv(t)
	env.createFacility(t, "FAC-CR-090", apiSubNo, apiPrincipal)
	env.approveAndDisburse(t, "FAC-CR-090", apiPrincipal)

	bodies := make([]map[string]any, 0, 6)
	add := func(_ int, b map[string]any) { bodies = append(bodies, b) }

	_, b1 := env.call(t, http.MethodGet, "/api/v1/backoffice/loans", "", nil)
	add(0, b1)
	_, b2 := env.call(t, http.MethodGet, "/api/v1/backoffice/loans/FAC-CR-090", "", nil)
	add(0, b2)
	_, b3 := env.call(t, http.MethodGet, "/api/v1/backoffice/loans/risk/exposure", "", nil)
	add(0, b3)
	_, b4 := env.call(t, http.MethodGet, "/api/v1/backoffice/loans/risk/portfolio", "", nil)
	add(0, b4)
	_, b5 := env.call(t, http.MethodPost, "/api/v1/backoffice/loans/FAC-CR-090/repay",
		`{"principal_part":"1.0000","maker_id":"`+apiMaker+`","checker_id":"`+apiChecker+`"}`,
		map[string]string{"X-User-ID": apiMaker})
	add(0, b5)

	// Các khoá được phép là số: đếm bản ghi, mã bậc, số ngày, version.
	numericOK := map[string]bool{
		"loan_tx_id": true, "version_id": true, "days_past_due": true,
		"dpd_bucket": true, "count": true, "facility_count": true,
		"bad_debt_count": true, "page": true, "limit": true,
		"total_records": true, "total_pages": true,
	}

	for i, body := range bodies {
		assertNoJSONMoneyNumbers(t, i, body["data"], "", numericOK)
	}
}

// ==============================================================================
// Helper
// ==============================================================================

func hasFourDecimals(s string) bool {
	dot := -1
	for i := 0; i < len(s); i++ {
		if s[i] == '.' {
			dot = i
			break
		}
	}
	if dot < 0 {
		return false
	}
	return len(s)-dot-1 == 4
}

func pad3(i int) string {
	if i < 10 {
		return "00" + strconv.Itoa(i)
	}
	return "0" + strconv.Itoa(i)
}

func sumExposureRows(t *testing.T, rows []any) string {
	t.Helper()
	total := decimal.Zero
	for _, raw := range rows {
		row, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("dòng tổng hợp không phải object: %T", raw)
		}
		v, _ := row["value"].(string)
		d, err := decimal.NewFromString(v)
		if err != nil {
			t.Fatalf("value %q không phải decimal: %v", v, err)
		}
		total = total.Add(d)
	}
	return total.StringFixed(4)
}

func contains(haystack, needle string) bool {
	return bytes.Contains([]byte(haystack), []byte(needle))
}

// assertNoJSONMoneyNumbers đệ quy kiểm tra: không khoá nào (ngoài danh sách cho
// phép) mang giá trị JSON number.
func assertNoJSONMoneyNumbers(t *testing.T, bodyIdx int, node any, path string, numericOK map[string]bool) {
	t.Helper()
	switch v := node.(type) {
	case map[string]any:
		for k, child := range v {
			if numericOK[k] {
				continue
			}
			assertNoJSONMoneyNumbers(t, bodyIdx, child, path+"."+k, numericOK)
		}
	case []any:
		for i, child := range v {
			assertNoJSONMoneyNumbers(t, bodyIdx, child, path+"["+strconv.Itoa(i)+"]", numericOK)
		}
	case float64:
		t.Errorf("body[%d] %s là JSON number (%.2f) — tiền phải là STRING", bodyIdx, path, v)
	}
}
