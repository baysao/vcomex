package inmemory

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

var ErrCustomerNotFound = errors.New("không tìm thấy khách hàng")

type InMemoryCustomerRepository struct {
	mu            sync.RWMutex
	customers     map[string]*entity.Customer
	documents     map[string][]*entity.KYCDocument
	bankAccounts  map[string][]*entity.CustomerBankAccount
	authPersons   map[string][]*entity.AuthorizedPerson
	services      map[string][]*entity.OnlineService
	commodities   map[string][]*entity.CommodityRegistration
	docIDCounter  int64
	bankIDCounter int64
	authIDCounter int64
	svcIDCounter  int64
	commIDCounter int64
}

func NewInMemoryCustomerRepository() *InMemoryCustomerRepository {
	return &InMemoryCustomerRepository{
		customers:    make(map[string]*entity.Customer),
		documents:    make(map[string][]*entity.KYCDocument),
		bankAccounts: make(map[string][]*entity.CustomerBankAccount),
		authPersons:  make(map[string][]*entity.AuthorizedPerson),
		services:     make(map[string][]*entity.OnlineService),
		commodities:  make(map[string][]*entity.CommodityRegistration),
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

	r.authPersons[auth.CustomerID] = append(r.authPersons[auth.CustomerID], &copied)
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

var _ port.CustomerRepository = (*InMemoryCustomerRepository)(nil)
