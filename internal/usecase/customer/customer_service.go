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
	Nationality     string                         `json:"nationality"`
	Email           string                         `json:"email"`
	PhoneNumber     string                         `json:"phone_number"`
	Address         string                         `json:"address"`
	MailingAddress  string                         `json:"mailing_address"`
	MaritalStatus   string                         `json:"marital_status"`
	CallPIN         string                         `json:"call_pin"`
	IsOnlineTrading bool                           `json:"is_online_trading"`
	IsCallTrading   bool                           `json:"is_call_trading"`
	Documents       []entity.KYCDocument           `json:"documents"`
	BankAccounts    []entity.CustomerBankAccount   `json:"bank_accounts"`
	AuthPersons     []entity.AuthorizedPerson      `json:"auth_persons"`
	Services        []entity.OnlineService         `json:"services"`
	Commodities     []entity.CommodityRegistration `json:"commodities"`
	Actor           security.Actor                 `json:"-"`
}

type CustomerDetailResponse struct {
	Customer     *entity.Customer                `json:"customer"`
	Documents    []*entity.KYCDocument           `json:"documents"`
	BankAccounts []*entity.CustomerBankAccount   `json:"bank_accounts"`
	AuthPersons  []*entity.AuthorizedPerson      `json:"auth_persons"`
	Services     []*entity.OnlineService         `json:"services"`
	Commodities  []*entity.CommodityRegistration `json:"commodities"`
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
	code := req.CustomerCode
	if strings.TrimSpace(code) == "" {
		code = fmt.Sprintf("KH%06d", s.idCounter%1000000)
	}

	cust := &entity.Customer{
		CustomerID:      custID,
		CustomerCode:    code,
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
		Nationality:     req.Nationality,
		Email:           req.Email,
		PhoneNumber:     req.PhoneNumber,
		Address:         req.Address,
		MailingAddress:  req.MailingAddress,
		MaritalStatus:   req.MaritalStatus,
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

	return &CustomerDetailResponse{
		Customer:     cust,
		Documents:    nonNil(docs),
		BankAccounts: nonNil(banks),
		AuthPersons:  nonNil(auths),
		Services:     nonNil(svcs),
		Commodities:  nonNil(comms),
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
