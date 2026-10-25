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
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/security"
	appsec "fcom-trading-platform/internal/security"
	"fcom-trading-platform/internal/usecase/customer"
)

// Mã lỗi nghiệp vụ theo convention `ERR_<MIỀN>_NNN` (giống user/groups).
const (
	// ErrCodeCustomerValidation - đầu vào sai, enum sai, trùng lặp. → 400
	ErrCodeCustomerValidation = "ERR_CUST_001"
	// ErrCodeCustomerNotFound - không tìm thấy khách hàng. → 404
	ErrCodeCustomerNotFound = "ERR_CUST_002"
	// ErrCodeCustomerBusinessRule - SoD, sai trạng thái, RBAC. → 403/422
	ErrCodeCustomerBusinessRule = "ERR_CUST_003"
)

// CustomerHandler phục vụ các endpoint Backoffice của khách hàng.
type CustomerHandler struct {
	service *customer.CustomerService
}

// NewCustomerHandler khởi tạo handler với CustomerService.
func NewCustomerHandler(service *customer.CustomerService) *CustomerHandler {
	return &CustomerHandler{service: service}
}

// Register gắn toàn bộ route customers vào mux.
func (h *CustomerHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/backoffice/customers", h.CreateCustomer)
	mux.HandleFunc("GET /api/v1/backoffice/customers", h.ListCustomers)
	mux.HandleFunc("GET /api/v1/backoffice/customers/{id}", h.GetCustomerDetail)
	mux.HandleFunc("PUT /api/v1/backoffice/customers/{id}", h.UpdateCustomer)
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
}

// writeCustomerDomainError phân loại lỗi service → mã HTTP, giữ nguyên
// status code mà test đã chốt (201 tạo mới, 403 SoD, 400 id xấu, 404 thiếu).
func writeCustomerDomainError(w http.ResponseWriter, err error) {
	msg := err.Error()
	switch {
	case errors.Is(err, customer.ErrCustomerNotFound):
		WriteError(w, http.StatusNotFound, ErrCodeCustomerNotFound, msg)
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
		strings.Contains(msg, "exceeds"):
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
	WriteCreated(w, cust)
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
	detail, err := h.service.GetCustomerDetail(r.Context(), id)
	if err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	cust := *detail.Customer
	if !decodeBody(w, r, &cust) {
		return
	}
	cust.CustomerID = id

	if err := h.service.UpdateCustomer(r.Context(), actorFrom(r), &cust); err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	detail, err = h.service.GetCustomerDetail(r.Context(), id)
	if err != nil {
		writeCustomerDomainError(w, err)
		return
	}
	WriteSuccess(w, detail.Customer)
}

func (h *CustomerHandler) SubmitToMXV(w http.ResponseWriter, r *http.Request) {
	appsec.SetSecurityHeaders(w)
	id, ok := h.customerID(w, r)
	if !ok {
		return
	}

	if err := h.service.SubmitToMXV(r.Context(), id, actorFrom(r)); err != nil {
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
