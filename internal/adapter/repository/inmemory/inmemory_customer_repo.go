package inmemory

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

var ErrCustomerNotFound = errors.New("không tìm thấy khách hàng")

type InMemoryCustomerRepository struct {
	mu               sync.RWMutex
	customers        map[string]*entity.Customer
	documents        map[string][]*entity.KYCDocument
	bankAccounts     map[string][]*entity.CustomerBankAccount
	authPersons      map[string][]*entity.AuthorizedPerson
	services         map[string][]*entity.OnlineService
	commodities      map[string][]*entity.CommodityRegistration
	signatures       map[string][]*entity.CustomerSignature
	smsEmailRegs     map[string][]*entity.CustomerSMSEmailReg
	tradingTerms     map[string][]*entity.TradingTerm
	smsEmails        map[string][]*entity.SmsEmail
	docIDCounter     int64
	bankIDCounter    int64
	authIDCounter    int64
	svcIDCounter     int64
	commIDCounter    int64
	sigIDCounter     int64
	smsIDCounter     int64
	tradingIDCounter int64
	smsEmailCounter  int64
}

func NewInMemoryCustomerRepository() *InMemoryCustomerRepository {
	return &InMemoryCustomerRepository{
		customers:    make(map[string]*entity.Customer),
		documents:    make(map[string][]*entity.KYCDocument),
		bankAccounts: make(map[string][]*entity.CustomerBankAccount),
		authPersons:  make(map[string][]*entity.AuthorizedPerson),
		services:     make(map[string][]*entity.OnlineService),
		commodities:  make(map[string][]*entity.CommodityRegistration),
		signatures:   make(map[string][]*entity.CustomerSignature),
		smsEmailRegs: make(map[string][]*entity.CustomerSMSEmailReg),
		tradingTerms: make(map[string][]*entity.TradingTerm),
		smsEmails:    make(map[string][]*entity.SmsEmail),
	}
}

func (r *InMemoryCustomerRepository) Create(ctx context.Context, customer *entity.Customer) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if customer.CustomerID == "" {
		return errors.New("customer_id is required")
	}

	copied := *customer
	copied.CreatedAt = time.Now()
	copied.UpdatedAt = time.Now()
	if copied.VersionID == 0 {
		copied.VersionID = 1
	}

	r.customers[customer.CustomerID] = &copied
	return nil
}

func (r *InMemoryCustomerRepository) GetByID(ctx context.Context, id string) (*entity.Customer, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	cust, ok := r.customers[id]
	if !ok {
		return nil, ErrCustomerNotFound
	}
	copied := *cust
	return &copied, nil
}

func (r *InMemoryCustomerRepository) GetByCode(ctx context.Context, code string) (*entity.Customer, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	codeUpper := strings.ToUpper(strings.TrimSpace(code))
	for _, cust := range r.customers {
		if strings.ToUpper(cust.CustomerCode) == codeUpper {
			copied := *cust
			return &copied, nil
		}
	}
	return nil, ErrCustomerNotFound
}

func (r *InMemoryCustomerRepository) GetByIdNumber(ctx context.Context, idNumber string) (*entity.Customer, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	idUpper := strings.ToUpper(strings.TrimSpace(idNumber))
	for _, cust := range r.customers {
		if strings.ToUpper(cust.IDNumber) == idUpper {
			copied := *cust
			return &copied, nil
		}
	}
	return nil, ErrCustomerNotFound
}

func (r *InMemoryCustomerRepository) GetByCustodyAccount(ctx context.Context, custody string) (*entity.Customer, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	custUpper := strings.ToUpper(strings.TrimSpace(custody))
	for _, cust := range r.customers {
		if strings.ToUpper(cust.CustodyAccount) == custUpper {
			copied := *cust
			return &copied, nil
		}
	}
	return nil, ErrCustomerNotFound
}

// NextCustomerCode trả về mã KH kế tiếp dạng KH%06d chưa tồn tại.
func (r *InMemoryCustomerRepository) NextCustomerCode(ctx context.Context) (string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	max := 0
	for _, cust := range r.customers {
		code := cust.CustomerCode
		if len(code) == 8 && strings.HasPrefix(code, "KH") {
			var n int
			if _, err := fmt.Sscanf(code, "KH%d", &n); err == nil && n > max {
				max = n
			}
		}
	}
	return fmt.Sprintf("KH%06d", max+1), nil
}

// NextCustodyAccount trả về số lưu ký kế tiếp dạng TK%06d chưa tồn tại.
func (r *InMemoryCustomerRepository) NextCustodyAccount(ctx context.Context) (string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	max := 0
	for _, cust := range r.customers {
		code := cust.CustodyAccount
		if len(code) == 8 && strings.HasPrefix(code, "TK") {
			var n int
			if _, err := fmt.Sscanf(code, "TK%d", &n); err == nil && n > max {
				max = n
			}
		}
	}
	return fmt.Sprintf("TK%06d", max+1), nil
}

func (r *InMemoryCustomerRepository) List(ctx context.Context, filter port.CustomerFilter) ([]*entity.Customer, int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*entity.Customer
	q := strings.ToLower(strings.TrimSpace(filter.SearchQuery))

	for _, cust := range r.customers {
		if filter.Status != nil && cust.Status != string(*filter.Status) {
			continue
		}
		if filter.CustomerType != nil && cust.CustomerType != *filter.CustomerType {
			continue
		}
		if q != "" {
			matchCode := strings.Contains(strings.ToLower(cust.CustomerCode), q)
			matchName := strings.Contains(strings.ToLower(cust.FullName), q)
			matchID := strings.Contains(strings.ToLower(cust.IDNumber), q)
			matchEmail := strings.Contains(strings.ToLower(cust.Email), q)
			if !matchCode && !matchName && !matchID && !matchEmail {
				continue
			}
		}
		copied := *cust
		result = append(result, &copied)
	}

	total := len(result)
	if filter.Offset >= total {
		return []*entity.Customer{}, total, nil
	}

	end := filter.Offset + filter.Limit
	if filter.Limit <= 0 || end > total {
		end = total
	}

	return result[filter.Offset:end], total, nil
}

func (r *InMemoryCustomerRepository) Update(ctx context.Context, customer *entity.Customer) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	existing, ok := r.customers[customer.CustomerID]
	if !ok {
		return ErrCustomerNotFound
	}

	copied := *customer
	copied.UpdatedAt = time.Now()
	copied.VersionID = existing.VersionID + 1
	r.customers[customer.CustomerID] = &copied
	return nil
}

func (r *InMemoryCustomerRepository) UpdateStatus(ctx context.Context, id string, status entity.CustomerStatus, checkerID int64, reason string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	existing, ok := r.customers[id]
	if !ok {
		return ErrCustomerNotFound
	}

	now := time.Now()
	existing.Status = string(status)
	existing.CheckerID = checkerID
	existing.UpdatedAt = now
	existing.VersionID++

	if status == entity.CustomerStatusActive {
		existing.ApprovedAt = &now
	} else if status == entity.CustomerStatusRejected {
		existing.RejectedAt = &now
		existing.RejectReason = reason
	} else if status == entity.CustomerStatusClosed && reason != "" {
		existing.RejectReason = reason
	}

	return nil
}

func (r *InMemoryCustomerRepository) AddDocument(ctx context.Context, doc *entity.KYCDocument) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.docIDCounter++
	copied := *doc
	copied.ID = r.docIDCounter
	copied.CreatedAt = time.Now()

	r.documents[doc.CustomerID] = append(r.documents[doc.CustomerID], &copied)
	doc.ID = copied.ID // write-back
	return nil
}

func (r *InMemoryCustomerRepository) GetDocumentsByCustomerID(ctx context.Context, customerID string) ([]*entity.KYCDocument, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	docs := r.documents[customerID]
	var res []*entity.KYCDocument
	for _, d := range docs {
		copied := *d
		res = append(res, &copied)
	}
	return res, nil
}

func (r *InMemoryCustomerRepository) AddBankAccount(ctx context.Context, bank *entity.CustomerBankAccount) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.bankIDCounter++
	copied := *bank
	copied.ID = r.bankIDCounter
	copied.CreatedAt = time.Now()

	r.bankAccounts[bank.CustomerID] = append(r.bankAccounts[bank.CustomerID], &copied)
	bank.ID = copied.ID // write-back như PG RETURNING id
	return nil
}

func (r *InMemoryCustomerRepository) GetBankAccountsByCustomerID(ctx context.Context, customerID string) ([]*entity.CustomerBankAccount, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	banks := r.bankAccounts[customerID]
	var res []*entity.CustomerBankAccount
	for _, b := range banks {
		copied := *b
		res = append(res, &copied)
	}
	return res, nil
}

func (r *InMemoryCustomerRepository) AddAuthorizedPerson(ctx context.Context, auth *entity.AuthorizedPerson) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.authIDCounter++
	copied := *auth
	copied.ID = r.authIDCounter
	copied.CreatedAt = time.Now()
	if copied.VersionID == 0 {
		copied.VersionID = 1 // mirror PG default
	}

	r.authPersons[auth.CustomerID] = append(r.authPersons[auth.CustomerID], &copied)
	auth.ID = copied.ID // write-back
	auth.VersionID = copied.VersionID
	return nil
}

func (r *InMemoryCustomerRepository) GetAuthorizedPersonsByCustomerID(ctx context.Context, customerID string) ([]*entity.AuthorizedPerson, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	auths := r.authPersons[customerID]
	var res []*entity.AuthorizedPerson
	for _, a := range auths {
		copied := *a
		res = append(res, &copied)
	}
	return res, nil
}

func (r *InMemoryCustomerRepository) RegisterOnlineService(ctx context.Context, svc *entity.OnlineService) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.svcIDCounter++
	copied := *svc
	copied.ID = r.svcIDCounter
	copied.RegisteredAt = time.Now()

	r.services[svc.CustomerID] = append(r.services[svc.CustomerID], &copied)
	svc.ID = copied.ID // write-back
	return nil
}

func (r *InMemoryCustomerRepository) GetOnlineServicesByCustomerID(ctx context.Context, customerID string) ([]*entity.OnlineService, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	svcs := r.services[customerID]
	var res []*entity.OnlineService
	for _, s := range svcs {
		copied := *s
		res = append(res, &copied)
	}
	return res, nil
}

func (r *InMemoryCustomerRepository) RegisterCommodity(ctx context.Context, reg *entity.CommodityRegistration) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.commIDCounter++
	copied := *reg
	copied.ID = r.commIDCounter
	copied.RegisteredAt = time.Now()

	r.commodities[reg.CustomerID] = append(r.commodities[reg.CustomerID], &copied)
	reg.ID = copied.ID // write-back
	return nil
}

func (r *InMemoryCustomerRepository) GetCommodityRegistrationsByCustomerID(ctx context.Context, customerID string) ([]*entity.CommodityRegistration, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	comms := r.commodities[customerID]
	var res []*entity.CommodityRegistration
	for _, c := range comms {
		copied := *c
		res = append(res, &copied)
	}
	return res, nil
}

func (r *InMemoryCustomerRepository) GetPendingKYCOlderThanDays(ctx context.Context, days int) ([]*entity.Customer, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	threshold := time.Now().AddDate(0, 0, -days)
	var res []*entity.Customer

	for _, cust := range r.customers {
		if (cust.Status == string(entity.CustomerStatusPendingKYC) || cust.Status == string(entity.CustomerStatusPending)) && cust.CreatedAt.Before(threshold) {
			copied := *cust
			res = append(res, &copied)
		}
	}

	return res, nil
}

// --- 09-54: chữ ký -----------------------------------------------------------

func (r *InMemoryCustomerRepository) AddSignature(ctx context.Context, sig *entity.CustomerSignature) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sigIDCounter++
	copied := *sig
	copied.ID = r.sigIDCounter
	copied.CreatedAt = time.Now()
	copied.UpdatedAt = time.Now()
	if copied.VersionID == 0 {
		copied.VersionID = 1
	}
	if copied.Status == "" {
		copied.Status = "ACTIVE"
	}
	r.signatures[sig.CustomerID] = append(r.signatures[sig.CustomerID], &copied)
	sig.ID = copied.ID // write-back
	return nil
}

func (r *InMemoryCustomerRepository) GetSignaturesByCustomerID(ctx context.Context, customerID string) ([]*entity.CustomerSignature, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var res []*entity.CustomerSignature
	for _, s := range r.signatures[customerID] {
		if s.Status == "DELETED" {
			continue // soft-delete D3: ẩn khỏi list
		}
		copied := *s
		res = append(res, &copied)
	}
	return res, nil
}

func (r *InMemoryCustomerRepository) UpdateSignature(ctx context.Context, sig *entity.CustomerSignature) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	list := r.signatures[sig.CustomerID]
	for _, s := range list {
		if s.ID == sig.ID {
			if sig.VersionID != 0 && s.VersionID != sig.VersionID {
				return errors.New("version conflict")
			}
			s.ImageURL = sig.ImageURL
			s.UpdatedAt = time.Now()
			s.VersionID++
			return nil
		}
	}
	return ErrCustomerNotFound
}

func (r *InMemoryCustomerRepository) DeleteSignature(ctx context.Context, customerID string, sigID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, s := range r.signatures[customerID] {
		if s.ID == sigID {
			s.Status = "DELETED"
			s.UpdatedAt = time.Now()
			s.VersionID++
			return nil
		}
	}
	return ErrCustomerNotFound
}

// --- 09-54: SMS/Email --------------------------------------------------------

func (r *InMemoryCustomerRepository) AddSMSEmailReg(ctx context.Context, reg *entity.CustomerSMSEmailReg) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.smsIDCounter++
	copied := *reg
	copied.ID = r.smsIDCounter
	copied.CreatedAt = time.Now()
	copied.UpdatedAt = time.Now()
	if copied.VersionID == 0 {
		copied.VersionID = 1
	}
	if copied.Status == "" {
		copied.Status = "ACTIVE"
	}
	r.smsEmailRegs[reg.CustomerID] = append(r.smsEmailRegs[reg.CustomerID], &copied)
	reg.ID = copied.ID // write-back
	return nil
}

func (r *InMemoryCustomerRepository) GetSMSEmailRegsByCustomerID(ctx context.Context, customerID string) ([]*entity.CustomerSMSEmailReg, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var res []*entity.CustomerSMSEmailReg
	for _, s := range r.smsEmailRegs[customerID] {
		if s.Status == "DELETED" {
			continue // soft-delete D3: ẩn khỏi list
		}
		copied := *s
		res = append(res, &copied)
	}
	return res, nil
}

func (r *InMemoryCustomerRepository) UpdateSMSEmailReg(ctx context.Context, reg *entity.CustomerSMSEmailReg) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, s := range r.smsEmailRegs[reg.CustomerID] {
		if s.ID == reg.ID {
			if reg.VersionID != 0 && s.VersionID != reg.VersionID {
				return errors.New("version conflict")
			}
			s.TemplateCode = reg.TemplateCode
			s.TemplateName = reg.TemplateName
			s.Channel = reg.Channel
			s.Period = reg.Period
			s.HasFee = reg.HasFee
			s.UpdatedAt = time.Now()
			s.VersionID++
			return nil
		}
	}
	return ErrCustomerNotFound
}

func (r *InMemoryCustomerRepository) DeleteSMSEmailReg(ctx context.Context, customerID string, regID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, s := range r.smsEmailRegs[customerID] {
		if s.ID == regID {
			s.Status = "DELETED"
			s.UpdatedAt = time.Now()
			s.VersionID++
			return nil
		}
	}
	return ErrCustomerNotFound
}

// --- 09-54: PUT/DELETE mở rộng sub-resource cũ -------------------------------

func (r *InMemoryCustomerRepository) UpdateBankAccount(ctx context.Context, bank *entity.CustomerBankAccount) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, b := range r.bankAccounts[bank.CustomerID] {
		if b.ID == bank.ID {
			b.AccountNumber = bank.AccountNumber
			b.AccountHolder = bank.AccountHolder
			b.BankCode = bank.BankCode
			b.BankName = bank.BankName
			b.IsDefault = bank.IsDefault
			return nil
		}
	}
	return ErrCustomerNotFound
}

func (r *InMemoryCustomerRepository) DeleteBankAccount(ctx context.Context, customerID string, bankID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	list := r.bankAccounts[customerID]
	for i, b := range list {
		if b.ID == bankID {
			r.bankAccounts[customerID] = append(list[:i], list[i+1:]...)
			return nil
		}
	}
	return ErrCustomerNotFound
}

func (r *InMemoryCustomerRepository) UpdateAuthorizedPerson(ctx context.Context, auth *entity.AuthorizedPerson) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, a := range r.authPersons[auth.CustomerID] {
		if a.ID == auth.ID {
			if auth.VersionID != 0 && a.VersionID != auth.VersionID {
				return errors.New("version conflict")
			}
			a.IDNumber = auth.IDNumber
			a.CustomerCodeRef = auth.CustomerCodeRef
			a.FullName = auth.FullName
			a.Relationship = auth.Relationship
			a.PhoneNumber = auth.PhoneNumber
			a.Address = auth.Address
			a.IDIssuePlace = auth.IDIssuePlace
			a.IDIssueDate = auth.IDIssueDate
			a.EffectiveDate = auth.EffectiveDate
			a.ExpiryDate = auth.ExpiryDate
			a.VersionID++
			return nil
		}
	}
	return ErrCustomerNotFound
}

func (r *InMemoryCustomerRepository) DeleteAuthorizedPerson(ctx context.Context, customerID string, authID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	list := r.authPersons[customerID]
	for i, a := range list {
		if a.ID == authID {
			r.authPersons[customerID] = append(list[:i], list[i+1:]...)
			return nil
		}
	}
	return ErrCustomerNotFound
}

func (r *InMemoryCustomerRepository) UpdateOnlineService(ctx context.Context, svc *entity.OnlineService) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, s := range r.services[svc.CustomerID] {
		if s.ID == svc.ID {
			s.ServiceType = svc.ServiceType
			s.AuthMethod = svc.AuthMethod
			s.Status = svc.Status
			return nil
		}
	}
	return ErrCustomerNotFound
}

func (r *InMemoryCustomerRepository) DeleteOnlineService(ctx context.Context, customerID string, svcID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	list := r.services[customerID]
	for i, s := range list {
		if s.ID == svcID {
			r.services[customerID] = append(list[:i], list[i+1:]...)
			return nil
		}
	}
	return ErrCustomerNotFound
}

func (r *InMemoryCustomerRepository) UpdateCommodityRegistration(ctx context.Context, reg *entity.CommodityRegistration) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, c := range r.commodities[reg.CustomerID] {
		if c.ID == reg.ID {
			c.CommodityGroup = reg.CommodityGroup
			c.CommodityCode = reg.CommodityCode
			return nil
		}
	}
	return ErrCustomerNotFound
}

func (r *InMemoryCustomerRepository) DeleteCommodityRegistration(ctx context.Context, customerID string, regID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	list := r.commodities[customerID]
	for i, c := range list {
		if c.ID == regID {
			r.commodities[customerID] = append(list[:i], list[i+1:]...)
			return nil
		}
	}
	return ErrCustomerNotFound
}

// --- 09-61: 3 tab mới ------------------------------------------------------

func (r *InMemoryCustomerRepository) AddTradingTerm(ctx context.Context, term *entity.TradingTerm) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tradingIDCounter++
	copied := *term
	copied.ID = fmt.Sprintf("%d", r.tradingIDCounter)
	copied.CreatedAt = time.Now()
	copied.UpdatedAt = time.Now()
	if copied.VersionID == 0 {
		copied.VersionID = 1
	}
	r.tradingTerms[term.CustomerID] = append(r.tradingTerms[term.CustomerID], &copied)
	term.ID = copied.ID // write-back
	return nil
}

func (r *InMemoryCustomerRepository) GetTradingTermsByCustomerID(ctx context.Context, customerID string) ([]*entity.TradingTerm, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var res []*entity.TradingTerm
	for _, t := range r.tradingTerms[customerID] {
		copied := *t
		res = append(res, &copied)
	}
	return res, nil
}

func (r *InMemoryCustomerRepository) UpdateTradingTerm(ctx context.Context, term *entity.TradingTerm) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	list := r.tradingTerms[term.CustomerID]
	for _, t := range list {
		if t.ID == term.ID {
			t.AgreedTerms = term.AgreedTerms
			t.AgreedPrivacy = term.AgreedPrivacy
			t.AgreedMxvSharing = term.AgreedMxvSharing
			t.EffectiveDate = term.EffectiveDate
			t.ExpiryDate = term.ExpiryDate
			t.VersionID++
			return nil
		}
	}
	return ErrCustomerNotFound
}

func (r *InMemoryCustomerRepository) DeleteTradingTermByCustomerID(ctx context.Context, customerID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	list := r.tradingTerms[customerID]
	for i, t := range list {
		if t.ID != "" {
			r.tradingTerms[customerID] = append(list[:i], list[i+1:]...)
			return nil
		}
	}
	return ErrCustomerNotFound
}

// --- SMS/Email (mới cho 09-61) -----------------------------------------------

func (r *InMemoryCustomerRepository) AddSmsEmail(ctx context.Context, sms *entity.SmsEmail) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.smsEmailCounter++
	copied := *sms
	copied.ID = fmt.Sprintf("%d", r.smsEmailCounter)
	copied.CreatedAt = time.Now()
	copied.UpdatedAt = time.Now()
	if copied.VersionID == 0 {
		copied.VersionID = 1
	}
	r.smsEmails[sms.CustomerID] = append(r.smsEmails[sms.CustomerID], &copied)
	sms.ID = copied.ID // write-back
	return nil
}

func (r *InMemoryCustomerRepository) GetSmsEmailsByCustomerID(ctx context.Context, customerID string) ([]*entity.SmsEmail, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var res []*entity.SmsEmail
	for _, s := range r.smsEmails[customerID] {
		copied := *s
		res = append(res, &copied)
	}
	return res, nil
}

func (r *InMemoryCustomerRepository) UpdateSmsEmail(ctx context.Context, sms *entity.SmsEmail) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	list := r.smsEmails[sms.CustomerID]
	for _, s := range list {
		if s.ID == sms.ID {
			s.Channel = sms.Channel
			s.TemplateCode = sms.TemplateCode
			s.Recipient = sms.Recipient
			s.Content = sms.Content
			s.IsActive = sms.IsActive
			s.VersionID++
			return nil
		}
	}
	return ErrCustomerNotFound
}

func (r *InMemoryCustomerRepository) DeleteSmsEmailByCustomerID(ctx context.Context, customerID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	list := r.smsEmails[customerID]
	for i, s := range list {
		if s.ID != "" {
			r.smsEmails[customerID] = append(list[:i], list[i+1:]...)
			return nil
		}
	}
	return ErrCustomerNotFound
}

// --- 09-61: delete-all (PUT full-replace chi tiết tab) -----------------------

func (r *InMemoryCustomerRepository) DeleteDocumentsByCustomerID(ctx context.Context, customerID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.documents, customerID)
	return nil
}

func (r *InMemoryCustomerRepository) DeleteBankAccountsByCustomerID(ctx context.Context, customerID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.bankAccounts, customerID)
	return nil
}

func (r *InMemoryCustomerRepository) DeleteAuthorizedPersonsByCustomerID(ctx context.Context, customerID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.authPersons, customerID)
	return nil
}

func (r *InMemoryCustomerRepository) DeleteCommodityRegistrationsByCustomerID(ctx context.Context, customerID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.commodities, customerID)
	return nil
}

func (r *InMemoryCustomerRepository) DeleteTradingTermsByCustomerID(ctx context.Context, customerID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.tradingTerms, customerID)
	return nil
}

func (r *InMemoryCustomerRepository) DeleteSmsEmailsByCustomerID(ctx context.Context, customerID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.smsEmails, customerID)
	return nil
}

var _ port.CustomerRepository = (*InMemoryCustomerRepository)(nil)
