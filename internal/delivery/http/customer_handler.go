package http

// ==============================================================================
// 09-22 - REST Backoffice cho khách hàng (customers)
//
// `customer_handler.go` trước đây trả shape legacy `{success, error}` và chỉ
// có đúng một route đi vào RAM. Handler này đưa toàn bộ miền Customer lên
// envelope §1.3, đăng ký CRUD + 6 route phụ + approve/reject/submit/complete
// theo khuôn `groups_handler.go` (literal trước `{id}`).
// ==============================================================================

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/security"
	appsec "fcom-trading-platform/internal/security"
	"fcom-trading-platform/internal/usecase/customer"
	"fcom-trading-platform/internal/usecase/param"
)

// Mã lỗi nghiệp vụ theo convention `ERR_<MIỀN>_NNN` (giống user/groups).
const (
	// ErrCodeCustomerValidation - đầu vào sai, enum sai. → 400
	ErrCodeCustomerValidation = "ERR_CUST_001"
	// ErrCodeCustomerNotFound - không tìm thấy khách hàng. → 404
	ErrCodeCustomerNotFound = "ERR_CUST_002"
	// ErrCodeCustomerBusinessRule - SoD, sai trạng thái, RBAC. → 403/422
	ErrCodeCustomerBusinessRule = "ERR_CUST_003"
	// ErrCodeCustomerConflict - trùng mã KH/số TK/đã có GD PENDING (09-53). → 409
	ErrCodeCustomerConflict = "ERR_CUST_004"
)

// CustomerHandler phục vụ các endpoint Backoffice của khách hàng.
type CustomerHandler struct {
	service *customer.CustomerService
	pcs     *param.ProductConfigService // optional — lane 9999/9998/9997 (09-53)
}

// NewCustomerHandler khởi tạo handler với CustomerService.
func NewCustomerHandler(service *customer.CustomerService) *CustomerHandler {
	return &CustomerHandler{service: service}
}

// SetApprovalService gán ProductConfigService cho lane duyệt CUSTOMER
// (setter pattern house — tránh đổi constructor).
func (h *CustomerHandler) SetApprovalService(pcs *param.ProductConfigService) {
	h.pcs = pcs
}

// Register gắn toàn bộ route customers vào mux.
func (h *CustomerHandler) Register(mux *http.ServeMux) {
	// 09-53: literal `/next-code` + `/next-custody-account` phải đứng TRƯỚC
	// wildcard `/{id}` (ServeMux 1.22+ ưu tiên literal, thứ tự ở đây để đọc).
	mux.HandleFunc("GET /api/v1/backoffice/customers/next-code", h.NextCustomerCode)
	mux.HandleFunc("GET /api/v1/backoffice/customers/next-custody-account", h.NextCustodyAccount)
	// 09-65: lookup auto-fill form người ủy quyền — literal single-segment
	// (query param) để không đụng multi-segment `{id}/documents`.
	mux.HandleFunc("GET /api/v1/backoffice/customers/lookup-by-id-number", h.LookupCustomerByIDNumber)
	// 09-69: listing tiểu khoản kèm khách hàng — literal trước wildcard {id}.
	mux.HandleFunc("GET /api/v1/backoffice/customers/sub-accounts", h.ListSubAccounts)
	mux.HandleFunc("POST /api/v1/backoffice/customers", h.CreateCustomer)
	mux.HandleFunc("GET /api/v1/backoffice/customers", h.ListCustomers)
	mux.HandleFunc("GET /api/v1/backoffice/customers/{id}", h.GetCustomerDetail)
	mux.HandleFunc("PUT /api/v1/backoffice/customers/{id}", h.UpdateCustomer)
	// 09-53: DELETE = sinh GD 9997 (soft-close khi Checker duyệt), không xóa cứng.
	mux.HandleFunc("DELETE /api/v1/backoffice/customers/{id}", h.DeleteCustomer)
	mux.HandleFunc("POST /api/v1/backoffice/customers/{id}/submit", h.SubmitToMXV)
	mux.HandleFunc("POST /api/v1/backoffice/customers/{id}/approve", h.ApproveCustomer)
	mux.HandleFunc("POST /api/v1/backoffice/customers/{id}/reject", h.RejectCustomer)
	mux.HandleFunc("POST /api/v1/backoffice/customers/{id}/complete", h.CompleteAccountOpening)
	mux.HandleFunc("GET /api/v1/backoffice/customers/{id}/documents", h.GetDocuments)
	mux.HandleFunc("POST /api/v1/backoffice/customers/{id}/documents", h.AddDocument)
	mux.HandleFunc("GET /api/v1/backoffice/customers/{id}/bank-accounts", h.GetBankAccounts)
	mux.HandleFunc("POST /api/v1/backoffice/customers/{id}/bank-accounts", h.AddBankAccount)
	mux.HandleFunc("GET /api/v1/backoffice/customers/{id}/authorized-persons", h.GetAuthorizedPersons)
	mux.HandleFunc("POST /api/v1/backoffice/customers/{id}/authorized-persons", h.AddAuthorizedPerson)
	mux.HandleFunc("GET /api/v1/backoffice/customers/{id}/online-services", h.GetOnlineServices)
	mux.HandleFunc("POST /api/v1/backoffice/customers/{id}/online-services", h.RegisterOnlineService)
	mux.HandleFunc("GET /api/v1/backoffice/customers/{id}/commodity-registrations", h.GetCommodityRegistrations)
	mux.HandleFunc("POST /api/v1/backoffice/customers/{id}/commodity-registrations", h.RegisterCommodity)
	// 09-54: PUT/DELETE mở rộng sub-resource cũ.
	mux.HandleFunc("PUT /api/v1/backoffice/customers/{id}/bank-accounts/{bankId}", h.UpdateBankAccount)
	mux.HandleFunc("DELETE /api/v1/backoffice/customers/{id}/bank-accounts/{bankId}", h.DeleteBankAccount)
	mux.HandleFunc("PUT /api/v1/backoffice/customers/{id}/authorized-persons/{authId}", h.UpdateAuthorizedPerson)
	mux.HandleFunc("DELETE /api/v1/backoffice/customers/{id}/authorized-persons/{authId}", h.DeleteAuthorizedPerson)
	mux.HandleFunc("PUT /api/v1/backoffice/customers/{id}/online-services/{svcId}", h.UpdateOnlineService)
	mux.HandleFunc("DELETE /api/v1/backoffice/customers/{id}/online-services/{svcId}", h.DeleteOnlineService)
	mux.HandleFunc("PUT /api/v1/backoffice/customers/{id}/commodity-registrations/{regId}", h.UpdateCommodityRegistration)
	mux.HandleFunc("DELETE /api/v1/backoffice/customers/{id}/commodity-registrations/{regId}", h.DeleteCommodityRegistration)
	// 09-54: chữ ký + SMS/Email CRUD.
	mux.HandleFunc("GET /api/v1/backoffice/customers/{id}/signatures", h.GetSignatures)
	mux.HandleFunc("POST /api/v1/backoffice/customers/{id}/signatures", h.AddSignature)
	mux.HandleFunc("PUT /api/v1/backoffice/customers/{id}/signatures/{sigId}", h.UpdateSignature)
	mux.HandleFunc("DELETE /api/v1/backoffice/customers/{id}/signatures/{sigId}", h.DeleteSignature)
	mux.HandleFunc("GET /api/v1/backoffice/customers/{id}/sms-email-regs", h.GetSMSEmailRegs)
	mux.HandleFunc("POST /api/v1/backoffice/customers/{id}/sms-email-regs", h.AddSMSEmailReg)
	mux.HandleFunc("PUT /api/v1/backoffice/customers/{id}/sms-email-regs/{regId}", h.UpdateSMSEmailReg)
	mux.HandleFunc("DELETE /api/v1/backoffice/customers/{id}/sms-email-regs/{regId}", h.DeleteSMSEmailReg)
	// 09-57: CRUD tiểu khoản (listing 18 cột + form lưới A/L/F/S).
	mux.HandleFunc("POST /api/v1/backoffice/customers/{id}/sub-accounts", h.CreateSubAccount)
	mux.HandleFunc("PUT /api/v1/backoffice/customers/{id}/sub-accounts/{subAccountNo}", h.UpdateSubAccount)
	mux.HandleFunc("DELETE /api/v1/backoffice/customers/{id}/sub-accounts/{subAccountNo}", h.DeleteSubAccount)
	// 09-54: multipart upload + serve file.
	mux.HandleFunc("POST /api/v1/backoffice/customers/{id}/documents/upload", h.UploadDocument)
	mux.HandleFunc("GET /api/v1/backoffice/customers/{id}/documents/{docId}/file", h.ServeDocumentFile)
}

// writeCustomerDomainError phân loại lỗi service → mã HTTP, giữ nguyên
// status code mà test đã chốt (201 tạo mới, 403 SoD, 400 id xấu, 404 thiếu).
func writeCustomerDomainError(w http.ResponseWriter, err error) {
	msg := err.Error()
	switch {
	case errors.Is(err, customer.ErrCustomerNotFound):
		WriteError(w, http.StatusNotFound, ErrCodeCustomerNotFound, msg)
	case errors.Is(err, customer.ErrDuplicateCustomerCode) ||
		errors.Is(err, customer.ErrDuplicateCustodyAccount) ||
		errors.Is(err, ErrParamsPendingDuplicate) ||
		strings.Contains(msg, "đã có yêu cầu chờ duyệt"):
		// 09-53: trùng mã/số TK/đã có GD PENDING → 409 (không phải lỗi đầu vào).
		WriteError(w, http.StatusConflict, ErrCodeCustomerConflict, msg)
	case errors.Is(err, entity.ErrInvalidCustomerName) ||
		errors.Is(err, entity.ErrInvalidCustomerType) ||
		errors.Is(err, entity.ErrInvalidIDNumber) ||
		errors.Is(err, entity.ErrInvalidAge) ||
		errors.Is(err, entity.ErrInvalidTaxCode) ||
		errors.Is(err, entity.ErrInvalidEmail) ||
		errors.Is(err, entity.ErrInvalidCallPIN):
		WriteError(w, http.StatusBadRequest, ErrCodeCustomerValidation, msg)
	case errors.Is(err, param.ErrSoDViolation):
		WriteError(w, http.StatusForbidden, ErrCodeCustomerBusinessRule, msg)
	case errors.Is(err, entity.ErrOptimisticLockConflict):
		// 09-57: sub-account version mismatch không chứa chuỗi "version conflict" → 409 ERR_CUST_004.
		WriteError(w, http.StatusConflict, ErrCodeCustomerConflict, msg)
	case strings.Contains(msg, "version conflict"):
		// 09-54: version-guard lệch (D2) → 409, không phải 404/500.
		WriteError(w, http.StatusConflict, ErrCodeCustomerConflict, msg)
	case errors.Is(err, security.ErrForbidden) ||
		strings.Contains(msg, "SoD") ||
		strings.Contains(msg, "separation") ||
		strings.Contains(msg, "checker_id") ||
		strings.Contains(msg, "maker_id"):
		WriteError(w, http.StatusForbidden, ErrCodeCustomerBusinessRule, msg)
	case errors.Is(err, security.ErrUnauthorized):
		WriteError(w, http.StatusUnauthorized, ErrCodeAuthInvalidCredentials, msg)
	case errors.Is(err, entity.ErrInvalidCustomerName) ||
		errors.Is(err, entity.ErrInvalidCustomerType) ||
		errors.Is(err, entity.ErrInvalidIDNumber) ||
		errors.Is(err, entity.ErrInvalidAge) ||
		errors.Is(err, entity.ErrInvalidTaxCode) ||
		errors.Is(err, entity.ErrInvalidEmail) ||
		strings.Contains(msg, "invalid ") ||
		strings.Contains(msg, "not valid") ||
		strings.Contains(msg, "already exists") ||
		strings.Contains(msg, "required") ||
		strings.Contains(msg, "exceeds") ||
		strings.Contains(msg, "phải đủ 18 tuổi") ||
		strings.Contains(msg, "định dạng email") ||
		strings.Contains(msg, "PIN"):
		WriteError(w, http.StatusBadRequest, ErrCodeCustomerValidation, msg)
	case errors.Is(err, customer.ErrInvalidStatusAction):
		WriteError(w, http.StatusUnprocessableEntity, ErrCodeCustomerBusinessRule, msg)
	case strings.Contains(msg, "cannot ") ||
		strings.Contains(msg, "not allowed"):
		WriteError(w, http.StatusUnprocessableEntity, ErrCodeCustomerBusinessRule, msg)
	default:
		WriteError(w, http.StatusInternalServerError, CodeInternalError, "lỗi nội bộ, vui lòng báo lại mã trace_id")
	}
}

// ensureNoPending chặn submit trùng (09-68: generalize từ ensureNoPendingCustomer,
// mirror `params_handler.ensureNoPending` — filter theo entityType + entityID).
func (h *CustomerHandler) ensureNoPending(ctx context.Context, entityType, entityID string) error {
	if h.pcs == nil {
		return errors.New("approval service chưa được cấu hình")
	}
	list, err := h.pcs.GetPendingApprovalQueue(ctx)
	if err != nil {
		return err
	}
	for _, tx := range list {
		if tx.EntityType == entityType && tx.EntityID == entityID {
			if entityType == "CUSTOMER" {
				return errors.New("đã có yêu cầu chờ duyệt cho khách hàng này — chờ CHECKER duyệt hoặc từ chối trước khi submit lại")
			}
			return errors.New("đã có yêu cầu chờ duyệt")
		}
	}
	return nil
}

// submitCustomerApproval sinh GD 9999/9998/9997 cho KH (lane 09-53).
func (h *CustomerHandler) submitCustomerApproval(w http.ResponseWriter, r *http.Request, transCode, entityID string, oldData, newData any) bool {
	if h.pcs == nil {
		WriteError(w, http.StatusInternalServerError, CodeInternalError, "approval service chưa được cấu hình")
		return false
	}
	if err := h.ensureNoPending(r.Context(), "CUSTOMER", entityID); err != nil {
		writeCustomerDomainError(w, err)
		return false
	}
	tx, err := h.pcs.SubmitApprovalTransaction(r.Context(), transCode, "CUSTOMER", entityID, oldData, newData, actorFrom(r))
	if err != nil {
		writeCustomerDomainError(w, err)
		return false
	}
	WriteCreated(w, tx)
	return true
}

// customerID lấy id từ đường dẫn và chặn traversal/ID xấu.
func (h *CustomerHandler) customerID(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := strings.TrimSpace(r.PathValue("id"))
	if err := appsec.ValidateID(id); err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeCustomerValidation, err.Error())
		return "", false
	}
	return id, true
}

// jsonDecodeLenient giải mã body tùy chọn (note/reason): lỗi thì bỏ qua mà
// không ghi response — khác decodeBody dùng cho body bắt buộc.
func jsonDecodeLenient(r *http.Request, dst any) bool {
	if r.Body == nil {
		return false
	}
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		return false
	}
	return true
}

func (h *CustomerHandler) CreateCustomer(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	var req customer.CreateCustomerRequest
	if !decodeBody(w, r, &req) {
		return
	}
	req.Actor = actorFrom(r)

	cust, err := h.service.CreateCustomer(r.Context(), req)
	if err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	// 09-53 F13: submit_gd=true → row đã tạo (PENDING_KYC) + sinh GD 9999
	// chờ CHECKER; không gửi flag thì giữ 201 customer như cũ (09-22).
	if req.SubmitGD {
		if !h.submitCustomerApproval(w, r, entity.TransCodeAdd, cust.CustomerID, nil, cust) {
			return
		}
		return
	}
	WriteCreated(w, cust)
}

// NextCustomerCode trả về mã KH kế tiếp (KH%06d) — @ button trên form (AC-1).
func (h *CustomerHandler) NextCustomerCode(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	code, err := h.service.NextCustomerCode(r.Context())
	if err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteSuccess(w, map[string]string{"customer_code": code})
}

// NextCustodyAccount trả về số lưu ký kế tiếp (TK%06d) — @ button trên form (AC-1).
func (h *CustomerHandler) NextCustodyAccount(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	code, err := h.service.NextCustodyAccount(r.Context())
	if err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteSuccess(w, map[string]string{"custody_account": code})
}

// LookupCustomerByIDNumber tra cứu KH theo số CMT/HC/ĐKKD để auto-fill form
// người ủy quyền (09-65). Query param id_number. 200 với 6 field hoặc 404.
func (h *CustomerHandler) LookupCustomerByIDNumber(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	idNumber := strings.TrimSpace(r.URL.Query().Get("id_number"))
	result, err := h.service.LookupCustomerByIDNumber(r.Context(), idNumber)
	if err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteSuccess(w, result)
}

func (h *CustomerHandler) ListCustomers(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	q := r.URL.Query()

	var filter port.CustomerFilter
	if s := strings.TrimSpace(q.Get("status")); s != "" {
		st := entity.CustomerStatus(strings.ToUpper(s))
		switch st {
		case entity.CustomerStatusPendingKYC, entity.CustomerStatusPending,
			entity.CustomerStatusActive, entity.CustomerStatusRejected,
			entity.CustomerStatusClosed:
			filter.Status = &st
		default:
			WriteError(w, http.StatusBadRequest, ErrCodeCustomerValidation, "invalid status: "+s)
			return
		}
	}
	if t := strings.TrimSpace(q.Get("type")); t != "" {
		ct := entity.CustomerType(strings.ToUpper(t))
		switch ct {
		case entity.CustomerTypeIndividual, entity.CustomerTypeCorporate,
			entity.CustomerTypeOrganization:
			filter.CustomerType = &ct
		default:
			WriteError(w, http.StatusBadRequest, ErrCodeCustomerValidation, "invalid type: "+t)
			return
		}
	}
	filter.SearchQuery = strings.TrimSpace(q.Get("q"))
	limit := 20
	if s := strings.TrimSpace(q.Get("limit")); s != "" {
		v, err := strconv.Atoi(s)
		if err != nil || v < 1 || v > 100 {
			WriteError(w, http.StatusBadRequest, ErrCodeCustomerValidation, "invalid limit: "+s)
			return
		}
		limit = v
	}
	offset := 0
	if s := strings.TrimSpace(q.Get("offset")); s != "" {
		v, err := strconv.Atoi(s)
		if err != nil || v < 0 {
			WriteError(w, http.StatusBadRequest, ErrCodeCustomerValidation, "invalid offset: "+s)
			return
		}
		offset = v
	}
	filter.Limit = limit
	filter.Offset = offset

	items, total, err := h.service.ListCustomers(r.Context(), filter)
	if err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	if items == nil {
		items = []*entity.Customer{}
	}
	totalPages := 0
	if limit > 0 {
		totalPages = (total + limit - 1) / limit
	}
	WritePaged(w, items, &Meta{
		Page:         offset/limit + 1,
		Limit:        limit,
		TotalRecords: total,
		TotalPages:   totalPages,
	})
}

// ListSubAccounts: 09-69 — GET /api/v1/backoffice/customers/sub-accounts
// Listing tiểu khoản kèm thông tin khách hàng (15 cột) cho trang Nộp Sở MXV.
func (h *CustomerHandler) ListSubAccounts(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	q := r.URL.Query()

	var filter port.SubAccountFilter
	if s := strings.TrimSpace(q.Get("sub_account_type")); s != "" {
		st := entity.SubAccountType(strings.ToUpper(s))
		switch st {
		case entity.SubAccountStandard, entity.SubAccountNano, entity.SubAccountLME, entity.SubAccountSpread:
			filter.SubAccountType = &st
		default:
			WriteError(w, http.StatusBadRequest, ErrCodeCustomerValidation, "invalid sub_account_type: "+s)
			return
		}
	}
	if s := strings.TrimSpace(q.Get("status")); s != "" {
		st := strings.ToUpper(s)
		switch st {
		case "ACTIVE", "LOCKED", "CLOSED":
			filter.Status = &st
		default:
			WriteError(w, http.StatusBadRequest, ErrCodeCustomerValidation, "invalid status: "+s)
			return
		}
	}
	filter.SearchQuery = strings.TrimSpace(q.Get("q"))
	limit := 20
	if s := strings.TrimSpace(q.Get("limit")); s != "" {
		v, err := strconv.Atoi(s)
		if err != nil || v < 1 || v > 100 {
			WriteError(w, http.StatusBadRequest, ErrCodeCustomerValidation, "invalid limit: "+s)
			return
		}
		limit = v
	}
	offset := 0
	if s := strings.TrimSpace(q.Get("offset")); s != "" {
		v, err := strconv.Atoi(s)
		if err != nil || v < 0 {
			WriteError(w, http.StatusBadRequest, ErrCodeCustomerValidation, "invalid offset: "+s)
			return
		}
		offset = v
	}
	filter.Limit = limit
	filter.Offset = offset

	items, total, err := h.service.ListSubAccountsWithCustomer(r.Context(), filter)
	if err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	if items == nil {
		items = []*entity.SubAccountWithCustomer{}
	}
	totalPages := 0
	if limit > 0 {
		totalPages = (total + limit - 1) / limit
	}
	WritePaged(w, items, &Meta{
		Page:         offset/limit + 1,
		Limit:        limit,
		TotalRecords: total,
		TotalPages:   totalPages,
	})
}

func (h *CustomerHandler) GetCustomerDetail(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}

	detail, err := h.service.GetCustomerDetail(r.Context(), id)
	if err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteSuccess(w, detail)
}

func (h *CustomerHandler) UpdateCustomer(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}

	// PUT nhận body partial (frontend chỉ gửi các trường sửa): đọc customer
	// hiện có rồi overlay các key xuất hiện trong body — thiếu key giữ nguyên,
	// nhờ vậy Validate() và repo.Update (full-replace, kể cả call_pin json:"-")
	// không mất dữ liệu cũ.
	// 09-61: decode qua wrapper để nhận thêm slice chi tiết tab (documents,
	// bank_accounts, auth_persons, commodities, sms_email);
	// decodeBody không DisallowUnknownFields nên key lạ (sub_accounts, …)
	// bị bỏ qua an toàn.
	detail, err := h.service.GetCustomerDetail(r.Context(), id)
	if err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	var payload struct {
		entity.Customer
		Documents    []*entity.KYCDocument           `json:"documents"`
		BankAccounts []*entity.CustomerBankAccount   `json:"bank_accounts"`
		AuthPersons  []*entity.AuthorizedPerson      `json:"auth_persons"`
		Commodities  []*entity.CommodityRegistration `json:"commodities"`
		SmsEmails    []*entity.SmsEmail              `json:"sms_email"`
	}
	payload.Customer = *detail.Customer
	if !decodeBody(w, r, &payload) {
		return
	}
	cust := payload.Customer
	cust.CustomerID = id

	// 09-56 — PUT là full-replace entity (PgCustomerRepository.Update ghi cả 35
	// cột), trong khi body từ form chỉ mang trường nghiệp vụ. Không merge thì
	// status (NOT NULL) / maker_id / customer_code bị ghi đè bằng zero-value.
	// CallPIN còn là `json:"-"` nên client không thể gửi — luôn giữ của bản ghi
	// hiện tại. Các cột audit (checker/approved/rejected) cũng không thuộc client.
	cur := detail.Customer
	if strings.TrimSpace(cust.CustomerCode) == "" {
		cust.CustomerCode = cur.CustomerCode
	}
	cust.UserID = cur.UserID
	cust.CallPIN = cur.CallPIN
	cust.Status = cur.Status
	cust.MakerID = cur.MakerID
	cust.CheckerID = cur.CheckerID
	cust.ApprovedAt = cur.ApprovedAt
	cust.RejectedAt = cur.RejectedAt
	cust.RejectReason = cur.RejectReason

	// 09-53: ?submit_gd=true → không ghi thẳng, sinh GD 9998 chờ duyệt
	// (AC-4: customers chưa đổi). Mặc định giữ PUT full-replace 09-22.
	if strings.TrimSpace(r.URL.Query().Get("submit_gd")) == "true" {
		if err := cust.Validate(); err != nil {
			WriteError(w, http.StatusBadRequest, ErrCodeCustomerValidation, err.Error())
			return
		}
		if !h.submitCustomerApproval(w, r, entity.TransCodeEdit, id, cur, &cust) {
			return
		}
		return
	}

	if err := h.service.UpdateCustomer(r.Context(), actorFrom(r), &cust); err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	// 09-61: ghi chi tiết tab (xóa-all + chèn lại các slice có trong body).
	if err := h.service.ReplaceCustomerDetail(r.Context(), actorFrom(r), id, customer.CustomerDetailWrite{
		Documents:    payload.Documents,
		BankAccounts: payload.BankAccounts,
		AuthPersons:  payload.AuthPersons,
		Commodities:  payload.Commodities,
		SmsEmails:    payload.SmsEmails,
	}); err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	updated, err := h.service.GetCustomerDetail(r.Context(), id)
	if err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteSuccess(w, updated.Customer)
}

// DeleteCustomer sinh GD 9997 (chấm dứt hồ sơ) — Checker duyệt → soft-close
// CLOSED (AC-4/AC-6). Không xóa cứng để bảo toàn FK sub-accounts/documents.
func (h *CustomerHandler) DeleteCustomer(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	detail, err := h.service.GetCustomerDetail(r.Context(), id)
	if err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	// new_data bắt buộc (jsonb NOT NULL) — 9997 không có payload "mới", chỉ ra {} để
	// PgProductConfigRepository.SaveApprovalTransaction không từ chối JSON rỗng.
	if !h.submitCustomerApproval(w, r, entity.TransCodeDelete, id, detail.Customer, map[string]any{}) {
		return
	}
}

func (h *CustomerHandler) SubmitToMXV(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}

	// 09-68: chuyển từ direct-push → sinh GD DC01 chờ CHECKER duyệt (HDSD §2.3.2).
	// Checker approve trên Trang chủ → ApproveTransaction case "SUB_ACCOUNT" → push MXV thật.
	if h.pcs == nil {
		WriteError(w, http.StatusInternalServerError, CodeInternalError, "approval service chưa được cấu hình")
		return
	}
	if err := h.ensureNoPending(r.Context(), "SUB_ACCOUNT", id); err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	// new_data bắt buộc (jsonb NOT NULL) — DC01 không có payload dữ liệu, chỉ ra {}.
	tx, err := h.pcs.SubmitApprovalTransaction(r.Context(), entity.TransCodeDC01, "SUB_ACCOUNT", id, nil, map[string]any{}, actorFrom(r))
	if err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteCreated(w, tx)
}

func (h *CustomerHandler) ApproveCustomer(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}

	var body struct {
		Note string `json:"note"`
	}
	_ = jsonDecodeLenient(r, &body)
	body.Note = appsec.SanitizeText(body.Note, appsec.MaxFreeTextLen)

	if err := h.service.ApproveCustomer(r.Context(), id, actorFrom(r), body.Note); err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	detail, err := h.service.GetCustomerDetail(r.Context(), id)
	if err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteSuccess(w, detail.Customer)
}

func (h *CustomerHandler) RejectCustomer(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}

	var body struct {
		Reason string `json:"reason"`
	}
	_ = jsonDecodeLenient(r, &body)
	body.Reason = appsec.SanitizeText(body.Reason, appsec.MaxFreeTextLen)

	if err := h.service.RejectCustomer(r.Context(), id, actorFrom(r), body.Reason); err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	detail, err := h.service.GetCustomerDetail(r.Context(), id)
	if err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteSuccess(w, detail.Customer)
}

func (h *CustomerHandler) CompleteAccountOpening(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}

	if err := h.service.CompleteAccountOpening(r.Context(), id, actorFrom(r)); err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	detail, err := h.service.GetCustomerDetail(r.Context(), id)
	if err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteSuccess(w, detail.Customer)
}

func (h *CustomerHandler) GetDocuments(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	detail, err := h.service.GetCustomerDetail(r.Context(), id)
	if err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	items := detail.Documents
	if items == nil {
		items = []*entity.KYCDocument{}
	}
	WriteSuccess(w, items)
}

func (h *CustomerHandler) AddDocument(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	var doc entity.KYCDocument
	if !decodeBody(w, r, &doc) {
		return
	}
	doc.CustomerID = id
	if err := h.service.AddDocument(r.Context(), actorFrom(r), &doc); err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteCreated(w, &doc)
}

func (h *CustomerHandler) GetBankAccounts(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	detail, err := h.service.GetCustomerDetail(r.Context(), id)
	if err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	items := detail.BankAccounts
	if items == nil {
		items = []*entity.CustomerBankAccount{}
	}
	WriteSuccess(w, items)
}

func (h *CustomerHandler) AddBankAccount(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	var bank entity.CustomerBankAccount
	if !decodeBody(w, r, &bank) {
		return
	}
	bank.CustomerID = id
	if err := h.service.AddBankAccount(r.Context(), actorFrom(r), &bank); err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteCreated(w, &bank)
}

func (h *CustomerHandler) GetAuthorizedPersons(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	detail, err := h.service.GetCustomerDetail(r.Context(), id)
	if err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	items := detail.AuthPersons
	if items == nil {
		items = []*entity.AuthorizedPerson{}
	}
	WriteSuccess(w, items)
}

func (h *CustomerHandler) AddAuthorizedPerson(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	var auth entity.AuthorizedPerson
	if !decodeBody(w, r, &auth) {
		return
	}
	auth.CustomerID = id
	if err := h.service.AddAuthorizedPerson(r.Context(), actorFrom(r), &auth); err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteCreated(w, &auth)
}

func (h *CustomerHandler) GetOnlineServices(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	detail, err := h.service.GetCustomerDetail(r.Context(), id)
	if err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	items := detail.Services
	if items == nil {
		items = []*entity.OnlineService{}
	}
	WriteSuccess(w, items)
}

func (h *CustomerHandler) RegisterOnlineService(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	var svc entity.OnlineService
	if !decodeBody(w, r, &svc) {
		return
	}
	svc.CustomerID = id
	if err := h.service.RegisterOnlineService(r.Context(), actorFrom(r), &svc); err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteCreated(w, &svc)
}

func (h *CustomerHandler) GetCommodityRegistrations(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	detail, err := h.service.GetCustomerDetail(r.Context(), id)
	if err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	items := detail.Commodities
	if items == nil {
		items = []*entity.CommodityRegistration{}
	}
	WriteSuccess(w, items)
}

func (h *CustomerHandler) RegisterCommodity(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	var reg entity.CommodityRegistration
	if !decodeBody(w, r, &reg) {
		return
	}
	reg.CustomerID = id
	if err := h.service.RegisterCommodity(r.Context(), actorFrom(r), &reg); err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteCreated(w, &reg)
}

// --- 09-54: PUT/DELETE mở rộng sub-resource cũ -------------------------------

// subIDParam đọc id con từ path + validate (appsec.ValidateID chặn traversal).
func subIDParam(w http.ResponseWriter, r *http.Request, name string) (int64, bool) {
	raw := strings.TrimSpace(r.PathValue(name))
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		WriteError(w, http.StatusBadRequest, ErrCodeCustomerValidation, "invalid "+name+": "+raw)
		return 0, false
	}
	return id, true
}

func (h *CustomerHandler) UpdateBankAccount(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	bankID, ok := subIDParam(w, r, "bankId")
	if !ok {
		return
	}
	var bank entity.CustomerBankAccount
	if !decodeBody(w, r, &bank) {
		return
	}
	bank.CustomerID = id
	bank.ID = bankID
	if err := h.service.UpdateBankAccount(r.Context(), actorFrom(r), &bank); err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteSuccess(w, &bank)
}

func (h *CustomerHandler) DeleteBankAccount(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	bankID, ok := subIDParam(w, r, "bankId")
	if !ok {
		return
	}
	if err := h.service.DeleteBankAccount(r.Context(), actorFrom(r), id, bankID); err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteSuccess(w, map[string]bool{"deleted": true})
}

func (h *CustomerHandler) UpdateAuthorizedPerson(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	authID, ok := subIDParam(w, r, "authId")
	if !ok {
		return
	}
	var auth entity.AuthorizedPerson
	if !decodeBody(w, r, &auth) {
		return
	}
	auth.CustomerID = id
	auth.ID = authID
	if err := h.service.UpdateAuthorizedPerson(r.Context(), actorFrom(r), &auth); err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteSuccess(w, &auth)
}

func (h *CustomerHandler) DeleteAuthorizedPerson(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	authID, ok := subIDParam(w, r, "authId")
	if !ok {
		return
	}
	if err := h.service.DeleteAuthorizedPerson(r.Context(), actorFrom(r), id, authID); err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteSuccess(w, map[string]bool{"deleted": true})
}

func (h *CustomerHandler) UpdateOnlineService(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	svcID, ok := subIDParam(w, r, "svcId")
	if !ok {
		return
	}
	var svc entity.OnlineService
	if !decodeBody(w, r, &svc) {
		return
	}
	svc.CustomerID = id
	svc.ID = svcID
	if err := h.service.UpdateOnlineService(r.Context(), actorFrom(r), &svc); err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteSuccess(w, &svc)
}

func (h *CustomerHandler) DeleteOnlineService(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	svcID, ok := subIDParam(w, r, "svcId")
	if !ok {
		return
	}
	if err := h.service.DeleteOnlineService(r.Context(), actorFrom(r), id, svcID); err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteSuccess(w, map[string]bool{"deleted": true})
}

func (h *CustomerHandler) UpdateCommodityRegistration(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	regID, ok := subIDParam(w, r, "regId")
	if !ok {
		return
	}
	var reg entity.CommodityRegistration
	if !decodeBody(w, r, &reg) {
		return
	}
	reg.CustomerID = id
	reg.ID = regID
	if err := h.service.UpdateCommodityRegistration(r.Context(), actorFrom(r), &reg); err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteSuccess(w, &reg)
}

func (h *CustomerHandler) DeleteCommodityRegistration(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	regID, ok := subIDParam(w, r, "regId")
	if !ok {
		return
	}
	if err := h.service.DeleteCommodityRegistration(r.Context(), actorFrom(r), id, regID); err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteSuccess(w, map[string]bool{"deleted": true})
}

// --- 09-54: chữ ký -----------------------------------------------------------

func (h *CustomerHandler) GetSignatures(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	detail, err := h.service.GetCustomerDetail(r.Context(), id)
	if err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	items := detail.Signatures
	if items == nil {
		items = []*entity.CustomerSignature{}
	}
	WriteSuccess(w, items)
}

func (h *CustomerHandler) AddSignature(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	var sig entity.CustomerSignature
	if !decodeBody(w, r, &sig) {
		return
	}
	sig.CustomerID = id
	if err := h.service.AddSignature(r.Context(), actorFrom(r), &sig); err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteCreated(w, &sig)
}

func (h *CustomerHandler) UpdateSignature(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	sigID, ok := subIDParam(w, r, "sigId")
	if !ok {
		return
	}
	var sig entity.CustomerSignature
	if !decodeBody(w, r, &sig) {
		return
	}
	sig.CustomerID = id
	sig.ID = sigID
	if err := h.service.UpdateSignature(r.Context(), actorFrom(r), &sig); err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteSuccess(w, &sig)
}

func (h *CustomerHandler) DeleteSignature(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	sigID, ok := subIDParam(w, r, "sigId")
	if !ok {
		return
	}
	if err := h.service.DeleteSignature(r.Context(), actorFrom(r), id, sigID); err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteSuccess(w, map[string]bool{"deleted": true})
}

// --- 09-54: SMS/Email --------------------------------------------------------

func (h *CustomerHandler) GetSMSEmailRegs(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	detail, err := h.service.GetCustomerDetail(r.Context(), id)
	if err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	items := detail.SMSEmailRegs
	if items == nil {
		items = []*entity.CustomerSMSEmailReg{}
	}
	WriteSuccess(w, items)
}

func (h *CustomerHandler) AddSMSEmailReg(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	var reg entity.CustomerSMSEmailReg
	if !decodeBody(w, r, &reg) {
		return
	}
	reg.CustomerID = id
	if err := h.service.AddSMSEmailReg(r.Context(), actorFrom(r), &reg); err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteCreated(w, &reg)
}

func (h *CustomerHandler) UpdateSMSEmailReg(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	regID, ok := subIDParam(w, r, "regId")
	if !ok {
		return
	}
	var reg entity.CustomerSMSEmailReg
	if !decodeBody(w, r, &reg) {
		return
	}
	reg.CustomerID = id
	reg.ID = regID
	if err := h.service.UpdateSMSEmailReg(r.Context(), actorFrom(r), &reg); err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteSuccess(w, &reg)
}

func (h *CustomerHandler) DeleteSMSEmailReg(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	regID, ok := subIDParam(w, r, "regId")
	if !ok {
		return
	}
	if err := h.service.DeleteSMSEmailReg(r.Context(), actorFrom(r), id, regID); err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteSuccess(w, map[string]bool{"deleted": true})
}

// --- 09-57: SubAccount CRUD (tab "Tiểu khoản") -----------------------------

func (h *CustomerHandler) CreateSubAccount(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	var subAcc entity.SubAccount
	if !decodeBody(w, r, &subAcc) {
		return
	}
	subAcc.CustomerID = id
	// AC-5 (09-57): account_type_id phải tồn tại trong bảng account_types
	// (nhận theo id hoặc account_type_code) — chặn ghi tiểu khoản gắn loại hình
	// không có thật. Bỏ qua khi handler chưa wiring ProductConfigService.
	if h.pcs != nil {
		key := strings.TrimSpace(subAcc.AccountTypeID)
		if key == "" {
			WriteError(w, http.StatusBadRequest, ErrCodeCustomerValidation, "invalid account_type_id: required")
			return
		}
		if _, err := h.pcs.GetAccountType(r.Context(), key); err != nil {
			WriteError(w, http.StatusBadRequest, ErrCodeCustomerValidation, "invalid account_type_id: "+key)
			return
		}
	}
	// 09-57: KHÔNG sinh tạm ở handler — để service sinh {customer_code}-N
	// server-side (pre-fill "-0" làm code service thành dead branch).
	if err := h.service.CreateSubAccount(r.Context(), actorFrom(r), &subAcc); err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteCreated(w, subAcc)
}

func (h *CustomerHandler) UpdateSubAccount(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	subAccountNo := strings.TrimSpace(r.PathValue("subAccountNo"))
	if err := appsec.ValidateID(subAccountNo); err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeCustomerValidation, "invalid subAccountNo: "+subAccountNo)
		return
	}
	var subAcc entity.SubAccount
	if !decodeBody(w, r, &subAcc) {
		return
	}
	subAcc.SubAccountNo = subAccountNo
	subAcc.CustomerID = id
	expectedVersion := subAcc.VersionID
	if err := h.service.UpdateSubAccount(r.Context(), actorFrom(r), &subAcc, expectedVersion); err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteSuccess(w, &subAcc)
}

func (h *CustomerHandler) DeleteSubAccount(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	subAccountNo := strings.TrimSpace(r.PathValue("subAccountNo"))
	if err := appsec.ValidateID(subAccountNo); err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeCustomerValidation, "invalid subAccountNo: "+subAccountNo)
		return
	}
	if err := h.service.DeleteSubAccount(r.Context(), actorFrom(r), id, subAccountNo); err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteSuccess(w, map[string]bool{"deleted": true})
}

// --- 09-54: multipart upload + serve -----------------------------------------

// uploadDir là thư mục gốc chứa file upload (env FCUSTOMER_UPLOAD_DIR để test
// tách biệt; mặc định ./data/uploads/customers).
func uploadDir() string {
	if d := strings.TrimSpace(os.Getenv("FCUSTOMER_UPLOAD_DIR")); d != "" {
		return d
	}
	return filepath.Join(".", "data", "uploads", "customers")
}

// randomHex sinh hex ngẫu nhiên 16 byte làm tên file (uuid thay thế — không
// cần thư viện ngoài; crypto/rand an toàn cho filename).
func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", b), nil
}

// UploadDocument nhận multipart FormFile → lưu disk → insert customer_documents.
// D7: 10MB limit, Content-Type prefix image/ chỉ. Reject → 400 ERR_CUST_001.
func (h *CustomerHandler) UploadDocument(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	// 10MB limit (D7).
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeCustomerValidation, "multipart parse error: "+err.Error())
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeCustomerValidation, "file field is required")
		return
	}
	defer file.Close()

	// D7: chỉ image/* — CreateFormFile luôn set application/octet-stream trên
	// part header (Go stdlib) nên KHÔNG check header; sniff magic bytes của
	// 512 byte đầu (http.DetectContentType) — chắc chắn + chống giả mạo.
	head := make([]byte, 512)
	n, err := io.ReadFull(file, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		WriteError(w, http.StatusBadRequest, ErrCodeCustomerValidation, "cannot read file: "+err.Error())
		return
	}
	head = head[:n]
	if !strings.HasPrefix(http.DetectContentType(head), "image/") {
		WriteError(w, http.StatusBadRequest, ErrCodeCustomerValidation, "chỉ chấp nhận file ảnh (image/*)")
		return
	}

	// Validate doc_type (mở rộng 09-54: PORTRAIT, SIGNATURE, CCCD_FRONT, CCCD_BACK).
	docType := strings.TrimSpace(r.FormValue("doc_type"))
	switch docType {
	case "PORTRAIT", "SIGNATURE", "CCCD_FRONT", "CCCD_BACK", "CCCD", "PASSPORT", "BUSINESS_LICENSE", "OTHER":
	default:
		WriteError(w, http.StatusBadRequest, ErrCodeCustomerValidation, "invalid doc_type: "+docType)
		return
	}

	// Sinh tên file uuid + ext sanitize (filepath.Base chống traversal).
	ext := strings.ToLower(filepath.Ext(header.Filename))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp":
	default:
		WriteError(w, http.StatusBadRequest, ErrCodeCustomerValidation, "unsupported file extension: "+ext)
		return
	}
	uuidHex, err := randomHex(16)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, CodeInternalError, "cannot generate filename")
		return
	}
	relDir := filepath.Join(uploadDir(), id)
	if err := os.MkdirAll(relDir, 0o755); err != nil {
		WriteError(w, http.StatusInternalServerError, CodeInternalError, "cannot create upload dir")
		return
	}
	fname := uuidHex + ext
	absPath := filepath.Join(relDir, fname)

	dst, err := os.Create(absPath)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, CodeInternalError, "cannot create file")
		return
	}
	defer dst.Close()
	// Ghi lại phần head đã sniff + phần còn lại của stream.
	if _, err := dst.Write(head); err != nil {
		WriteError(w, http.StatusInternalServerError, CodeInternalError, "cannot save file")
		return
	}
	if _, err := io.Copy(dst, file); err != nil {
		WriteError(w, http.StatusInternalServerError, CodeInternalError, "cannot save file")
		return
	}

	// Insert customer_documents với file_path relative (không absolute).
	doc := &entity.KYCDocument{
		CustomerID: id,
		DocType:    entity.DocType(docType),
		FilePath:   filepath.Join(id, fname), // relative — serve route sẽ join uploadDir()
	}
	if err := h.service.AddDocument(r.Context(), actorFrom(r), doc); err != nil {
		writeCustomerDomainError(w, err)
		return
	}

	// URL serve: /api/v1/backoffice/customers/{id}/documents/{docId}/file
	url := fmt.Sprintf("/api/v1/backoffice/customers/%s/documents/%d/file", id, doc.ID)
	WriteCreated(w, map[string]any{
		"document_id": doc.ID,
		"url":         url,
		"file_path":   doc.FilePath,
	})
}

// ServeDocumentFile stream file từ disk. Content-Type theo ext whitelist.
func (h *CustomerHandler) ServeDocumentFile(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}
	docIDRaw := strings.TrimSpace(r.PathValue("docId"))
	docID, err := strconv.ParseInt(docIDRaw, 10, 64)
	if err != nil || docID <= 0 {
		WriteError(w, http.StatusBadRequest, ErrCodeCustomerValidation, "invalid docId: "+docIDRaw)
		return
	}

	// Lookup document để lấy file_path (không tin client truyền path).
	detail, err := h.service.GetCustomerDetail(r.Context(), id)
	if err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	var filePath string
	for _, d := range detail.Documents {
		if d.ID == docID {
			filePath = d.FilePath
			break
		}
	}
	if filePath == "" {
		WriteError(w, http.StatusNotFound, ErrCodeCustomerNotFound, "document not found")
		return
	}

	absPath := filepath.Join(uploadDir(), filePath)
	// Path traversal guard: absPath phải nằm trong uploadDir.
	absUpload, _ := filepath.Abs(uploadDir())
	absFile, _ := filepath.Abs(absPath)
	if !strings.HasPrefix(absFile, absUpload) {
		WriteError(w, http.StatusBadRequest, ErrCodeCustomerValidation, "invalid file path")
		return
	}

	// Content-Type theo ext.
	ext := strings.ToLower(filepath.Ext(absPath))
	var ctype string
	switch ext {
	case ".png":
		ctype = "image/png"
	case ".jpg", ".jpeg":
		ctype = "image/jpeg"
	case ".gif":
		ctype = "image/gif"
	case ".webp":
		ctype = "image/webp"
	default:
		ctype = "application/octet-stream"
	}
	w.Header().Set("Content-Type", ctype)
	http.ServeFile(w, r, absPath)
}
