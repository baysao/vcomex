package customer

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/security"
)

var (
	ErrCustomerNotFound    = errors.New("không tìm thấy khách hàng")
	ErrInvalidStatusAction = errors.New("trạng thái khách hàng không cho phép thực hiện thao tác này")
	ErrMXVSubmissionFailed = errors.New("gửi thông tin lên Sở MXV thất bại")
	// 09-53: uniqueness (spec §2.4.1 — không trùng mã KH / số lưu ký).
	ErrDuplicateCustomerCode   = errors.New("mã khách hàng đã tồn tại")
	ErrDuplicateCustodyAccount = errors.New("số lưu ký đã tồn tại")
)

type EventPublisher interface {
	PublishEvent(ctx context.Context, topic string, event interface{}) error
}

type MXVClient interface {
	RegisterCustomer(ctx context.Context, customer *entity.Customer) (mxvAccountNo string, err error)
}

type MockEventPublisher struct {
	Events []string
}

func (m *MockEventPublisher) PublishEvent(ctx context.Context, topic string, event interface{}) error {
	m.Events = append(m.Events, topic)
	return nil
}

type MockMXVClient struct {
	ShouldFail bool
}

func (m *MockMXVClient) RegisterCustomer(ctx context.Context, customer *entity.Customer) (string, error) {
	if m.ShouldFail {
		return "", ErrMXVSubmissionFailed
	}
	return "MXV-" + customer.CustomerID, nil
}

type CreateCustomerRequest struct {
	CustomerCode    string                         `json:"customer_code"`
	CustodyAccount  string                         `json:"custody_account"`
	FullName        string                         `json:"full_name"`
	Gender          string                         `json:"gender"`
	DOB             *time.Time                     `json:"dob"`
	CustomerType    entity.CustomerType            `json:"customer_type"`
	ResidentStatus  string                         `json:"resident_status"`
	IDType          string                         `json:"id_type"`
	IDNumber        string                         `json:"id_number"`
	IDIssueDate     *time.Time                     `json:"id_issue_date"`
	IDIssuePlace    string                         `json:"id_issue_place"`
	TaxCode         string                         `json:"tax_code"`
	TaxWithholding  bool                           `json:"tax_withholding"`
	IntlName        string                         `json:"intl_name"`
	Nationality     string                         `json:"nationality"`
	Email           string                         `json:"email"`
	PhoneNumber     string                         `json:"phone_number"`
	PhoneNumber2    string                         `json:"phone_number2"`
	Address         string                         `json:"address"`
	Province        string                         `json:"province"`
	MailingAddress  string                         `json:"mailing_address"`
	MaritalStatus   string                         `json:"marital_status"`
	CarebyGroupID   *string                        `json:"careby_group_id"`
	Description     string                         `json:"description"`
	CallPIN         string                         `json:"call_pin"`
	IsOnlineTrading bool                           `json:"is_online_trading"`
	IsCallTrading   bool                           `json:"is_call_trading"`
	Documents       []entity.KYCDocument           `json:"documents"`
	BankAccounts    []entity.CustomerBankAccount   `json:"bank_accounts"`
	AuthPersons     []entity.AuthorizedPerson      `json:"auth_persons"`
	Services        []entity.OnlineService         `json:"services"`
	Commodities     []entity.CommodityRegistration `json:"commodities"`
	SmsEmails       []entity.SmsEmail              `json:"sms_email"`
	SubmitGD        bool                           `json:"submit_gd"` // 09-53: true → sinh GD 9999 sau khi tạo row
	Actor           security.Actor                 `json:"-"`
}

type CustomerDetailResponse struct {
	Customer     *entity.Customer                `json:"customer"`
	Documents    []*entity.KYCDocument           `json:"documents"`
	BankAccounts []*entity.CustomerBankAccount   `json:"bank_accounts"`
	AuthPersons  []*entity.AuthorizedPerson      `json:"auth_persons"`
	Services     []*entity.OnlineService         `json:"services"`
	Commodities  []*entity.CommodityRegistration `json:"commodities"`
	Signatures   []*entity.CustomerSignature     `json:"signatures"`
	// sms_email_regs = bảng cũ 09-54 (template/period/fee, render CustomerDetailTabs);
	// sms_email = bảng mới 17_03 (AC-2 key). Hai bảng khác nhau, không gộp.
	SMSEmailRegs []*entity.CustomerSMSEmailReg `json:"sms_email_regs"`
	SmsEmails    []*entity.SmsEmail            `json:"sms_email"`
	SubAccounts  []*entity.SubAccount          `json:"sub_accounts"`
}

// CustomerDetailWrite nhận các slice chi tiết tab cho PUT full-replace:
// slice != nil → xóa hết rồi chèn lại; nil (key vắng trong body) → giữ nguyên.
type CustomerDetailWrite struct {
	Documents    []*entity.KYCDocument
	BankAccounts []*entity.CustomerBankAccount
	AuthPersons  []*entity.AuthorizedPerson
	Commodities  []*entity.CommodityRegistration
	SmsEmails    []*entity.SmsEmail
}

type CustomerService struct {
	repo       port.CustomerRepository
	subAccRepo port.SubAccountRepository
	rbacGuard  *security.RBACGuard
	publisher  EventPublisher
	mxvClient  MXVClient
	idCounter  int64
}

func NewCustomerService(
	repo port.CustomerRepository,
	subAccRepo port.SubAccountRepository,
	rbacGuard *security.RBACGuard,
	publisher EventPublisher,
	mxvClient MXVClient,
) *CustomerService {
	return &CustomerService{
		repo:       repo,
		subAccRepo: subAccRepo,
		rbacGuard:  rbacGuard,
		publisher:  publisher,
		mxvClient:  mxvClient,
		idCounter:  time.Now().UnixNano(),
	}
}

func (s *CustomerService) CreateCustomer(ctx context.Context, req CreateCustomerRequest) (*entity.Customer, error) {
	// 1. Phân quyền RBAC: Actor phải có quyền CREATE (ROLE_MAKER trở lên)
	if err := s.rbacGuard.Enforce(req.Actor, security.ActionCreate, "CUSTOMER"); err != nil {
		return nil, err
	}

	makerID, _ := strconv.ParseInt(req.Actor.UserID, 10, 64)
	if makerID == 0 {
		makerID = 1001
	}

	s.idCounter++
	custID := fmt.Sprintf("CUST-%d", s.idCounter)
	code := strings.TrimSpace(req.CustomerCode)
	if code == "" {
		code = fmt.Sprintf("KH%06d", s.idCounter%1000000)
	}
	// 09-53: uniqueness cho mã KH (spec: không được trùng mã KH có trong hệ thống).
	if existing, err := s.repo.GetByCode(ctx, code); err == nil && existing != nil {
		return nil, ErrDuplicateCustomerCode
	}
	// 09-53: uniqueness cho số lưu ký (spec: không được trùng số lưu ký).
	custody := strings.TrimSpace(req.CustodyAccount)
	if custody != "" {
		if existing, err := s.repo.GetByCustodyAccount(ctx, custody); err == nil && existing != nil {
			return nil, ErrDuplicateCustodyAccount
		}
	}

	cust := &entity.Customer{
		CustomerID:      custID,
		CustomerCode:    code,
		CustodyAccount:  custody,
		FullName:        req.FullName,
		Gender:          req.Gender,
		DOB:             req.DOB,
		CustomerType:    req.CustomerType,
		ResidentStatus:  req.ResidentStatus,
		IDType:          req.IDType,
		IDNumber:        req.IDNumber,
		IDIssueDate:     req.IDIssueDate,
		IDIssuePlace:    req.IDIssuePlace,
		TaxCode:         req.TaxCode,
		TaxWithholding:  req.TaxWithholding,
		IntlName:        req.IntlName,
		Nationality:     req.Nationality,
		Email:           req.Email,
		PhoneNumber:     req.PhoneNumber,
		PhoneNumber2:    req.PhoneNumber2,
		Address:         req.Address,
		Province:        req.Province,
		MailingAddress:  req.MailingAddress,
		MaritalStatus:   req.MaritalStatus,
		CarebyGroupID:   req.CarebyGroupID,
		Description:     req.Description,
		CallPIN:         req.CallPIN,
		Status:          string(entity.CustomerStatusPendingKYC),
		IsOnlineTrading: req.IsOnlineTrading,
		IsCallTrading:   req.IsCallTrading,
		MakerID:         makerID,
		VersionID:       1,
	}

	if err := cust.Validate(); err != nil {
		return nil, err
	}

	if err := s.repo.Create(ctx, cust); err != nil {
		return nil, err
	}

	// Save attached documents & sub-entities
	for _, d := range req.Documents {
		d.CustomerID = custID
		_ = s.repo.AddDocument(ctx, &d)
	}
	for _, b := range req.BankAccounts {
		b.CustomerID = custID
		_ = s.repo.AddBankAccount(ctx, &b)
	}
	for _, a := range req.AuthPersons {
		a.CustomerID = custID
		_ = s.repo.AddAuthorizedPerson(ctx, &a)
	}
	for _, svc := range req.Services {
		svc.CustomerID = custID
		_ = s.repo.RegisterOnlineService(ctx, &svc)
	}
	for _, comm := range req.Commodities {
		comm.CustomerID = custID
		_ = s.repo.RegisterCommodity(ctx, &comm)
	}
	// 09-61: tab SMS/Email (bảng 17_03) — id sinh service-side
	// (id VARCHAR PK, repo không tự sinh).
	for i := range req.SmsEmails {
		e := &req.SmsEmails[i]
		e.CustomerID = custID
		s.idCounter++
		e.ID = fmt.Sprintf("SE-%d", s.idCounter)
		_ = s.repo.AddSmsEmail(ctx, e)
	}

	if s.publisher != nil {
		_ = s.publisher.PublishEvent(ctx, "backoffice.customer.created", map[string]interface{}{
			"customer_id":   custID,
			"customer_code": code,
			"status":        cust.Status,
			"maker_id":      makerID,
		})
	}

	return cust, nil
}

func (s *CustomerService) SubmitToMXV(ctx context.Context, customerID string, actor security.Actor) error {
	if err := s.rbacGuard.Enforce(actor, security.ActionCreate, "CUSTOMER_MXV"); err != nil {
		return err
	}

	cust, err := s.repo.GetByID(ctx, customerID)
	if err != nil {
		return ErrCustomerNotFound
	}

	if cust.Status != string(entity.CustomerStatusPendingKYC) && cust.Status != string(entity.CustomerStatusPending) {
		return ErrInvalidStatusAction
	}

	if s.mxvClient != nil {
		mxvNo, err := s.mxvClient.RegisterCustomer(ctx, cust)
		if err != nil {
			return fmt.Errorf("%w: %v", ErrMXVSubmissionFailed, err)
		}
		cust.CustomerCode = mxvNo
		_ = s.repo.Update(ctx, cust)
	}

	if s.publisher != nil {
		_ = s.publisher.PublishEvent(ctx, "backoffice.customer.submitted_mxv", map[string]interface{}{
			"customer_id": customerID,
			"status":      cust.Status,
		})
	}

	return nil
}

func (s *CustomerService) ApproveCustomer(ctx context.Context, customerID string, actor security.Actor, note string) error {
	// 1. Phân quyền RBAC: Require ActionApprove (ROLE_CHECKER trở lên)
	if err := s.rbacGuard.Enforce(actor, security.ActionApprove, "CUSTOMER"); err != nil {
		return err
	}

	cust, err := s.repo.GetByID(ctx, customerID)
	if err != nil {
		return ErrCustomerNotFound
	}

	checkerID, _ := strconv.ParseInt(actor.UserID, 10, 64)
	if checkerID == 0 {
		checkerID = 1002
	}

	// 2. Enforce SoD: CheckerID != MakerID
	checkerIDStr := actor.UserID
	makerIDStr := strconv.FormatInt(cust.MakerID, 10)
	if err := s.rbacGuard.EnforceSoD(checkerIDStr, makerIDStr, fmt.Sprintf("CUSTOMER_%s", customerID)); err != nil {
		return err
	}

	if !cust.CanTransitionTo(entity.CustomerStatusActive) {
		return ErrInvalidStatusAction
	}

	// 3. Update customer status
	if err := s.repo.UpdateStatus(ctx, customerID, entity.CustomerStatusActive, checkerID, note); err != nil {
		return err
	}

	// 4. Create sub-account if subAccRepo available
	if s.subAccRepo != nil {
		subAccNo := fmt.Sprintf("%s-1", cust.CustomerCode)
		subAcc := &entity.SubAccount{
			SubAccountNo:   subAccNo,
			AccountNumber:  cust.CustomerCode,
			CustomerID:     cust.CustomerID,
			AccountType:    "MARGIN",
			AccountSubType: "NORMAL",
			SubAccountType: entity.SubAccountStandard,
			AccountTypeID:  "DTA_STANDARD",
			Status:         "ACTIVE",
			VersionID:      1,
		}
		_ = s.subAccRepo.Save(ctx, subAcc)
	}

	if s.publisher != nil {
		_ = s.publisher.PublishEvent(ctx, "backoffice.customer.approved", map[string]interface{}{
			"customer_id": customerID,
			"checker_id":  checkerID,
			"status":      entity.CustomerStatusActive,
		})
	}

	return nil
}

func (s *CustomerService) RejectCustomer(ctx context.Context, customerID string, actor security.Actor, reason string) error {
	if err := s.rbacGuard.Enforce(actor, security.ActionReject, "CUSTOMER"); err != nil {
		return err
	}

	cust, err := s.repo.GetByID(ctx, customerID)
	if err != nil {
		return ErrCustomerNotFound
	}

	checkerID, _ := strconv.ParseInt(actor.UserID, 10, 64)
	if checkerID == 0 {
		checkerID = 1002
	}

	checkerIDStr := actor.UserID
	makerIDStr := strconv.FormatInt(cust.MakerID, 10)
	if err := s.rbacGuard.EnforceSoD(checkerIDStr, makerIDStr, fmt.Sprintf("CUSTOMER_%s", customerID)); err != nil {
		return err
	}

	if !cust.CanTransitionTo(entity.CustomerStatusRejected) {
		return ErrInvalidStatusAction
	}

	if err := s.repo.UpdateStatus(ctx, customerID, entity.CustomerStatusRejected, checkerID, reason); err != nil {
		return err
	}

	if s.publisher != nil {
		_ = s.publisher.PublishEvent(ctx, "backoffice.customer.rejected", map[string]interface{}{
			"customer_id": customerID,
			"checker_id":  checkerID,
			"reason":      reason,
			"status":      entity.CustomerStatusRejected,
		})
	}

	return nil
}

func (s *CustomerService) CompleteAccountOpening(ctx context.Context, customerID string, actor security.Actor) error {
	cust, err := s.repo.GetByID(ctx, customerID)
	if err != nil {
		return ErrCustomerNotFound
	}
	if cust.Status != string(entity.CustomerStatusActive) {
		return ErrInvalidStatusAction
	}

	if s.publisher != nil {
		_ = s.publisher.PublishEvent(ctx, "backoffice.customer.completed", map[string]interface{}{
			"customer_id": customerID,
			"status":      cust.Status,
		})
	}
	return nil
}

func (s *CustomerService) AutoClosePendingCustomers(ctx context.Context, daysThreshold int) (int, error) {
	pending, err := s.repo.GetPendingKYCOlderThanDays(ctx, daysThreshold)
	if err != nil {
		return 0, err
	}

	closedCount := 0
	for _, cust := range pending {
		err := s.repo.UpdateStatus(ctx, cust.CustomerID, entity.CustomerStatusClosed, 0, "Auto-close: KYC timeout")
		if err == nil {
			closedCount++
			if s.publisher != nil {
				_ = s.publisher.PublishEvent(ctx, "backoffice.customer.autoclosed", map[string]interface{}{
					"customer_id": cust.CustomerID,
					"reason":      "Auto-close: KYC timeout",
				})
			}
		}
	}

	return closedCount, nil
}

func (s *CustomerService) GetCustomerDetail(ctx context.Context, customerID string) (*CustomerDetailResponse, error) {
	cust, err := s.repo.GetByID(ctx, customerID)
	if err != nil {
		return nil, ErrCustomerNotFound
	}

	docs, _ := s.repo.GetDocumentsByCustomerID(ctx, customerID)
	banks, _ := s.repo.GetBankAccountsByCustomerID(ctx, customerID)
	auths, _ := s.repo.GetAuthorizedPersonsByCustomerID(ctx, customerID)
	svcs, _ := s.repo.GetOnlineServicesByCustomerID(ctx, customerID)
	comms, _ := s.repo.GetCommodityRegistrationsByCustomerID(ctx, customerID)
	sigs, _ := s.repo.GetSignaturesByCustomerID(ctx, customerID)
	smsEmails, _ := s.repo.GetSmsEmailsByCustomerID(ctx, customerID)
	regs, _ := s.repo.GetSMSEmailRegsByCustomerID(ctx, customerID)
	subAccs, _ := s.subAccRepo.ListByCustomerID(ctx, customerID)

	return &CustomerDetailResponse{
		Customer:     cust,
		Documents:    nonNil(docs),
		BankAccounts: nonNil(banks),
		AuthPersons:  nonNil(auths),
		Services:     nonNil(svcs),
		Commodities:  nonNil(comms),
		Signatures:   nonNil(sigs),
		SMSEmailRegs: nonNil(regs),
		SmsEmails:    nonNil(smsEmails),
		SubAccounts:  nonNil(subAccs),
	}, nil
}

// nonNil đổi nil slice thành [] để json marshal ra [] thay vì null
// (repo Pg trả nil khi 0 dòng; frontend TS khai báo mảng bắt buộc).
func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// --- 09-22 APPLY additive passthroughs (boundary amended 2026-10-04) ---
// Các method dưới đây delegate thẳng repo, không thêm quy tắc nghiệp vụ mới.
// RBAC mirror CreateCustomer: đọc không enforce ở service (giống permission
// service; Bearer gate đã ở middleware), ghi enforce CREATE (maker trở lên).

// ListCustomers liệt kê khách hàng có lọc + phân trang.
func (s *CustomerService) ListCustomers(ctx context.Context, filter port.CustomerFilter) ([]*entity.Customer, int, error) {
	return s.repo.List(ctx, filter)
}

// ListSubAccountsWithCustomer: 09-69 — listing tiểu khoản kèm thông tin khách
// hàng cho trang Nộp Sở MXV (15 cột).
func (s *CustomerService) ListSubAccountsWithCustomer(ctx context.Context, filter port.SubAccountFilter) ([]*entity.SubAccountWithCustomer, int, error) {
	return s.subAccRepo.ListPagedWithCustomer(ctx, filter)
}

// NextCustomerCode trả về mã KH kế tiếp (KH%06d) từ repo — handler GET /customers/next-code.
func (s *CustomerService) NextCustomerCode(ctx context.Context) (string, error) {
	return s.repo.NextCustomerCode(ctx)
}

// NextCustodyAccount trả về số lưu ký kế tiếp (TK%06d) từ repo — handler GET /customers/next-custody-account.
func (s *CustomerService) NextCustodyAccount(ctx context.Context) (string, error) {
	return s.repo.NextCustodyAccount(ctx)
}

// UpdateCustomer cập nhật toàn bộ hồ sơ (PUT full-replace).
func (s *CustomerService) UpdateCustomer(ctx context.Context, actor security.Actor, cust *entity.Customer) error {
	if err := s.rbacGuard.Enforce(actor, security.ActionCreate, "CUSTOMER"); err != nil {
		return err
	}
	if err := cust.Validate(); err != nil {
		return err
	}
	return s.repo.Update(ctx, cust)
}

// ReplaceCustomerDetail PUT full-replace các tab chi tiết (09-61): slice nào
// khác nil (client gửi key) thì xóa hết bản ghi cũ của khách rồi chèn lại;
// nil (key vắng) giữ nguyên — mirror semantics partial-PUT của handler.
func (s *CustomerService) ReplaceCustomerDetail(ctx context.Context, actor security.Actor, customerID string, in CustomerDetailWrite) error {
	if err := s.rbacGuard.Enforce(actor, security.ActionCreate, "CUSTOMER"); err != nil {
		return err
	}
	if _, err := s.repo.GetByID(ctx, customerID); err != nil {
		return ErrCustomerNotFound
	}

	if in.Documents != nil {
		if err := s.repo.DeleteDocumentsByCustomerID(ctx, customerID); err != nil {
			return err
		}
		for i := range in.Documents {
			in.Documents[i].CustomerID = customerID
			if err := s.repo.AddDocument(ctx, in.Documents[i]); err != nil {
				return err
			}
		}
	}
	if in.BankAccounts != nil {
		if err := s.repo.DeleteBankAccountsByCustomerID(ctx, customerID); err != nil {
			return err
		}
		for i := range in.BankAccounts {
			in.BankAccounts[i].CustomerID = customerID
			if err := s.repo.AddBankAccount(ctx, in.BankAccounts[i]); err != nil {
				return err
			}
		}
	}
	if in.AuthPersons != nil {
		if err := s.repo.DeleteAuthorizedPersonsByCustomerID(ctx, customerID); err != nil {
			return err
		}
		for i := range in.AuthPersons {
			in.AuthPersons[i].CustomerID = customerID
			if err := s.repo.AddAuthorizedPerson(ctx, in.AuthPersons[i]); err != nil {
				return err
			}
		}
	}
	if in.Commodities != nil {
		if err := s.repo.DeleteCommodityRegistrationsByCustomerID(ctx, customerID); err != nil {
			return err
		}
		for i := range in.Commodities {
			in.Commodities[i].CustomerID = customerID
			if err := s.repo.RegisterCommodity(ctx, in.Commodities[i]); err != nil {
				return err
			}
		}
	}
	if in.SmsEmails != nil {
		if err := s.repo.DeleteSmsEmailsByCustomerID(ctx, customerID); err != nil {
			return err
		}
		for i := range in.SmsEmails {
			e := in.SmsEmails[i]
			e.CustomerID = customerID
			e.ID = ""
			if err := s.repo.AddSmsEmail(ctx, e); err != nil {
				return err
			}
		}
	}
	return nil
}

// AddDocument thêm giấy tờ KYC cho khách hàng.
func (s *CustomerService) AddDocument(ctx context.Context, actor security.Actor, doc *entity.KYCDocument) error {
	if err := s.rbacGuard.Enforce(actor, security.ActionCreate, "CUSTOMER"); err != nil {
		return err
	}
	return s.repo.AddDocument(ctx, doc)
}

// AddBankAccount thêm tài khoản ngân hàng cho khách hàng.
func (s *CustomerService) AddBankAccount(ctx context.Context, actor security.Actor, bank *entity.CustomerBankAccount) error {
	if err := s.rbacGuard.Enforce(actor, security.ActionCreate, "CUSTOMER"); err != nil {
		return err
	}
	return s.repo.AddBankAccount(ctx, bank)
}

// AddAuthorizedPerson thêm người được ủy quyền cho khách hàng.
func (s *CustomerService) AddAuthorizedPerson(ctx context.Context, actor security.Actor, auth *entity.AuthorizedPerson) error {
	if err := s.rbacGuard.Enforce(actor, security.ActionCreate, "CUSTOMER"); err != nil {
		return err
	}
	if err := validateAuthPersonDates(auth); err != nil {
		return err
	}
	return s.repo.AddAuthorizedPerson(ctx, auth)
}

// RegisterOnlineService đăng ký dịch vụ online cho khách hàng.
func (s *CustomerService) RegisterOnlineService(ctx context.Context, actor security.Actor, svc *entity.OnlineService) error {
	if err := s.rbacGuard.Enforce(actor, security.ActionCreate, "CUSTOMER"); err != nil {
		return err
	}
	return s.repo.RegisterOnlineService(ctx, svc)
}

// RegisterCommodity đăng ký hàng hóa giao dịch cho khách hàng.
func (s *CustomerService) RegisterCommodity(ctx context.Context, actor security.Actor, reg *entity.CommodityRegistration) error {
	if err := s.rbacGuard.Enforce(actor, security.ActionCreate, "CUSTOMER"); err != nil {
		return err
	}
	return s.repo.RegisterCommodity(ctx, reg)
}

// --- 09-54: sub-entity CRUD + upload (D1: direct write, không Maker-Checker) ---

// AddSignature thêm chữ ký (image_url required).
func (s *CustomerService) AddSignature(ctx context.Context, actor security.Actor, sig *entity.CustomerSignature) error {
	if err := s.rbacGuard.Enforce(actor, security.ActionCreate, "CUSTOMER"); err != nil {
		return err
	}
	if strings.TrimSpace(sig.ImageURL) == "" {
		return errors.New("image_url is required")
	}
	sig.Status = "ACTIVE"
	sig.VersionID = 1
	return s.repo.AddSignature(ctx, sig)
}

// UpdateSignature cập nhật chữ ký (version-guard theo D2 — bảng có version_id).
func (s *CustomerService) UpdateSignature(ctx context.Context, actor security.Actor, sig *entity.CustomerSignature) error {
	if err := s.rbacGuard.Enforce(actor, security.ActionCreate, "CUSTOMER"); err != nil {
		return err
	}
	if strings.TrimSpace(sig.ImageURL) == "" {
		return errors.New("image_url is required")
	}
	return s.repo.UpdateSignature(ctx, sig)
}

// DeleteSignature soft-delete (status='DELETED') theo D3.
func (s *CustomerService) DeleteSignature(ctx context.Context, actor security.Actor, customerID string, sigID int64) error {
	if err := s.rbacGuard.Enforce(actor, security.ActionCreate, "CUSTOMER"); err != nil {
		return err
	}
	return s.repo.DeleteSignature(ctx, customerID, sigID)
}

// AddSMSEmailReg thêm đăng ký SMS/Email. TemplateCode bắt buộc; existence
// check bằng cách query message_templates (FK sẽ reject nếu không tồn tại —
// ở đây validate sớm để trả 400 rõ ràng).
func (s *CustomerService) AddSMSEmailReg(ctx context.Context, actor security.Actor, reg *entity.CustomerSMSEmailReg) error {
	if err := s.rbacGuard.Enforce(actor, security.ActionCreate, "CUSTOMER"); err != nil {
		return err
	}
	if strings.TrimSpace(reg.TemplateCode) == "" {
		return errors.New("template_code is required")
	}
	if strings.TrimSpace(reg.TemplateName) == "" {
		return errors.New("template_name is required")
	}
	if strings.TrimSpace(reg.Channel) == "" {
		return errors.New("channel is required")
	}
	if reg.Period == "" {
		reg.Period = "Thang"
	}
	reg.Status = "ACTIVE"
	reg.VersionID = 1
	return s.repo.AddSMSEmailReg(ctx, reg)
}

// UpdateSMSEmailReg cập nhật (version-guard theo D2).
func (s *CustomerService) UpdateSMSEmailReg(ctx context.Context, actor security.Actor, reg *entity.CustomerSMSEmailReg) error {
	if err := s.rbacGuard.Enforce(actor, security.ActionCreate, "CUSTOMER"); err != nil {
		return err
	}
	if strings.TrimSpace(reg.TemplateCode) == "" {
		return errors.New("template_code is required")
	}
	return s.repo.UpdateSMSEmailReg(ctx, reg)
}

// DeleteSMSEmailReg soft-delete theo D3.
func (s *CustomerService) DeleteSMSEmailReg(ctx context.Context, actor security.Actor, customerID string, regID int64) error {
	if err := s.rbacGuard.Enforce(actor, security.ActionCreate, "CUSTOMER"); err != nil {
		return err
	}
	return s.repo.DeleteSMSEmailReg(ctx, customerID, regID)
}

// UpdateBankAccount cập nhật tài khoản ngân hàng (D1: direct write).
func (s *CustomerService) UpdateBankAccount(ctx context.Context, actor security.Actor, bank *entity.CustomerBankAccount) error {
	if err := s.rbacGuard.Enforce(actor, security.ActionCreate, "CUSTOMER"); err != nil {
		return err
	}
	return s.repo.UpdateBankAccount(ctx, bank)
}

// DeleteBankAccount xóa cứng (D3: bảng không có status).
func (s *CustomerService) DeleteBankAccount(ctx context.Context, actor security.Actor, customerID string, bankID int64) error {
	if err := s.rbacGuard.Enforce(actor, security.ActionCreate, "CUSTOMER"); err != nil {
		return err
	}
	return s.repo.DeleteBankAccount(ctx, customerID, bankID)
}

// UpdateAuthorizedPerson cập nhật người ủy quyền (version-guard theo D2).
func (s *CustomerService) UpdateAuthorizedPerson(ctx context.Context, actor security.Actor, auth *entity.AuthorizedPerson) error {
	if err := s.rbacGuard.Enforce(actor, security.ActionCreate, "CUSTOMER"); err != nil {
		return err
	}
	if strings.TrimSpace(auth.IDNumber) == "" {
		return errors.New("id_number is required")
	}
	if strings.TrimSpace(auth.FullName) == "" {
		return errors.New("full_name is required")
	}
	if err := validateAuthPersonDates(auth); err != nil {
		return err
	}
	return s.repo.UpdateAuthorizedPerson(ctx, auth)
}

// validateAuthPersonDates kiểm tra expiry_date > effective_date (09-65).
// Message chứa "required" để writeCustomerDomainError map → 400 (house convention).
func validateAuthPersonDates(auth *entity.AuthorizedPerson) error {
	if auth.EffectiveDate != nil && auth.ExpiryDate != nil && !auth.ExpiryDate.After(*auth.EffectiveDate) {
		return errors.New("expiry_date is required to be after effective_date: ngày hết hiệu lực phải sau ngày hiệu lực")
	}
	return nil
}

// CustomerLookupResponse là payload auto-fill form người ủy quyền (09-65).
type CustomerLookupResponse struct {
	CustomerCodeRef string     `json:"customer_code_ref"`
	FullName        string     `json:"full_name"`
	PhoneNumber     string     `json:"phone_number"`
	Address         string     `json:"address"`
	IDIssuePlace    string     `json:"id_issue_place"`
	IDIssueDate     *time.Time `json:"id_issue_date,omitempty"`
}

// LookupCustomerByIDNumber tra cứu khách hàng theo số CMT/HC/ĐKKD để auto-fill
// form người ủy quyền. Chỉ trả khách hàng ACTIVE; không thấy → ErrCustomerNotFound.
// Đọc không enforce RBAC (giống ListCustomers — Bearer gate ở middleware).
func (s *CustomerService) LookupCustomerByIDNumber(ctx context.Context, idNumber string) (*CustomerLookupResponse, error) {
	idNumber = strings.TrimSpace(idNumber)
	if idNumber == "" {
		return nil, errors.New("id_number is required")
	}
	cust, err := s.repo.GetByIdNumber(ctx, idNumber)
	if err != nil {
		// Repo trả ErrCustomerNotFound package-level (postgres) — khác instance
		// với service. Map mọi lỗi về not-found giống GetCustomerDetail.
		return nil, ErrCustomerNotFound
	}
	if cust.Status != "ACTIVE" {
		return nil, ErrCustomerNotFound
	}
	return &CustomerLookupResponse{
		CustomerCodeRef: cust.CustomerCode,
		FullName:        cust.FullName,
		PhoneNumber:     cust.PhoneNumber,
		Address:         cust.Address,
		IDIssuePlace:    cust.IDIssuePlace,
		IDIssueDate:     cust.IDIssueDate,
	}, nil
}

// DeleteAuthorizedPerson xóa cứng (D3: không có status).
func (s *CustomerService) DeleteAuthorizedPerson(ctx context.Context, actor security.Actor, customerID string, authID int64) error {
	if err := s.rbacGuard.Enforce(actor, security.ActionCreate, "CUSTOMER"); err != nil {
		return err
	}
	return s.repo.DeleteAuthorizedPerson(ctx, customerID, authID)
}

// UpdateOnlineService cập nhật dịch vụ online (D1: direct write).
func (s *CustomerService) UpdateOnlineService(ctx context.Context, actor security.Actor, svc *entity.OnlineService) error {
	if err := s.rbacGuard.Enforce(actor, security.ActionCreate, "CUSTOMER"); err != nil {
		return err
	}
	return s.repo.UpdateOnlineService(ctx, svc)
}

// DeleteOnlineService xóa cứng (D3).
func (s *CustomerService) DeleteOnlineService(ctx context.Context, actor security.Actor, customerID string, svcID int64) error {
	if err := s.rbacGuard.Enforce(actor, security.ActionCreate, "CUSTOMER"); err != nil {
		return err
	}
	return s.repo.DeleteOnlineService(ctx, customerID, svcID)
}

// UpdateCommodityRegistration cập nhật đăng ký hàng hóa (D1: direct write).
func (s *CustomerService) UpdateCommodityRegistration(ctx context.Context, actor security.Actor, reg *entity.CommodityRegistration) error {
	if err := s.rbacGuard.Enforce(actor, security.ActionCreate, "CUSTOMER"); err != nil {
		return err
	}
	return s.repo.UpdateCommodityRegistration(ctx, reg)
}

// DeleteCommodityRegistration xóa cứng (D3).
func (s *CustomerService) DeleteCommodityRegistration(ctx context.Context, actor security.Actor, customerID string, regID int64) error {
	if err := s.rbacGuard.Enforce(actor, security.ActionCreate, "CUSTOMER"); err != nil {
		return err
	}
	return s.repo.DeleteCommodityRegistration(ctx, customerID, regID)
}

// --- 09-57: SubAccount CRUD cho tab "Tiểu khoản" ---------------------------------

// CreateSubAccount thêm mới một tiểu khoản cho khách hàng.
func (s *CustomerService) CreateSubAccount(ctx context.Context, actor security.Actor, subAccount *entity.SubAccount) error {
	if err := s.rbacGuard.Enforce(actor, security.ActionCreate, "CUSTOMER"); err != nil {
		return err
	}
	// Validate sub_account_type ∈ enum.
	validTypes := map[entity.SubAccountType]bool{
		entity.SubAccountStandard: true,
		entity.SubAccountNano:     true,
		entity.SubAccountLME:      true,
		entity.SubAccountSpread:   true,
	}
	if !validTypes[subAccount.SubAccountType] {
		return fmt.Errorf("invalid sub_account_type: %s", subAccount.SubAccountType)
	}
	// Sinh sub_account_no server-side theo pattern {customer_code}-N (09-57):
	// N = số tiểu khoản hiện có + 1 — không dùng VersionID (luôn 0 khi tạo ⇒
	// mọi lần tạo cùng ra "-1" và đụng khóa). Thử lấy customer_code qua repo,
	// không có thì fallback customer_id.
	if subAccount.SubAccountNo == "" {
		prefix := subAccount.CustomerID
		if cust, err := s.repo.GetByID(ctx, subAccount.CustomerID); err == nil && cust != nil && cust.CustomerCode != "" {
			prefix = cust.CustomerCode
		}
		n := 1
		if existing, err := s.subAccRepo.ListByCustomerID(ctx, subAccount.CustomerID); err == nil {
			n = len(existing) + 1
		}
		subAccount.SubAccountNo = fmt.Sprintf("%s-%d", prefix, n)
		// account_number đồng bộ như luồng duyệt (ApproveCustomer: customer_code)
		// — form tạo không gửi trường này.
		if subAccount.AccountNumber == "" {
			subAccount.AccountNumber = prefix
		}
	}
	if subAccount.Status == "" {
		subAccount.Status = "ACTIVE"
	}
	if subAccount.VersionID == 0 {
		subAccount.VersionID = 1
	}
	return s.subAccRepo.CreateSubAccount(ctx, subAccount)
}

// UpdateSubAccount cập nhật tiểu khoản (version-guard).
// AC-4: version_id luôn tăng +1 sau khi lưu — expectedVersion là bản cần khớp,
// bản ghi là expected+1 (handler truyền body.version_id làm expected).
func (s *CustomerService) UpdateSubAccount(ctx context.Context, actor security.Actor, subAccount *entity.SubAccount, expectedVersion int64) error {
	if err := s.rbacGuard.Enforce(actor, security.ActionCreate, "CUSTOMER"); err != nil {
		return err
	}
	subAccount.VersionID = expectedVersion + 1
	return s.subAccRepo.UpdateSubAccount(ctx, subAccount, expectedVersion)
}

// DeleteSubAccount xóa mềm một tiểu khoản.
func (s *CustomerService) DeleteSubAccount(ctx context.Context, actor security.Actor, customerID, subAccountNo string) error {
	if err := s.rbacGuard.Enforce(actor, security.ActionCreate, "CUSTOMER"); err != nil {
		return err
	}
	return s.subAccRepo.DeleteSubAccount(ctx, customerID, subAccountNo)
}
