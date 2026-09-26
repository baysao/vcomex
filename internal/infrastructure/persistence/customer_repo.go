package persistence

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"fcom-trading-platform/internal/domain/entity"
)

type CustomerFilter struct {
	Status       entity.CustomerStatus
	CustomerType entity.CustomerType
	Query        string
	Limit        int
	Offset       int
}

type CustomerRepository interface {
	Create(ctx context.Context, customer *entity.Customer) error
	GetByID(ctx context.Context, id string) (*entity.Customer, error)
	GetByCode(ctx context.Context, code string) (*entity.Customer, error)
	List(ctx context.Context, filter CustomerFilter) ([]*entity.Customer, int, error)
	Update(ctx context.Context, customer *entity.Customer) error
	UpdateStatus(ctx context.Context, id string, status entity.CustomerStatus, checkerID int64, reason string) error
	AddDocument(ctx context.Context, doc *entity.KYCDocument) error
	AddBankAccount(ctx context.Context, bankAcc *entity.CustomerBankAccount) error
	AddAuthorizedPerson(ctx context.Context, person *entity.AuthorizedPerson) error
	RegisterCommodity(ctx context.Context, reg *entity.CommodityRegistration) error
	RegisterOnlineService(ctx context.Context, svc *entity.OnlineService) error
	GetPendingKYCCustomersOlderThan(ctx context.Context, cutoff time.Time) ([]*entity.Customer, error)
}

type PostgresCustomerRepository struct {
	db *sql.DB
}

func NewPostgresCustomerRepository(db *sql.DB) *PostgresCustomerRepository {
	return &PostgresCustomerRepository{db: db}
}

// MemoryCustomerRepository provides an in-memory repository implementation for unit testing
type MemoryCustomerRepository struct {
	customers map[string]*entity.Customer
}

func NewMemoryCustomerRepository() *MemoryCustomerRepository {
	return &MemoryCustomerRepository{
		customers: make(map[string]*entity.Customer),
	}
}

func (r *MemoryCustomerRepository) Create(ctx context.Context, customer *entity.Customer) error {
	if customer.CustomerID == "" {
		customer.CustomerID = fmt.Sprintf("CUST_%d", time.Now().UnixNano())
	}
	customer.CreatedAt = time.Now()
	customer.UpdatedAt = time.Now()
	customer.VersionID = 1
	r.customers[customer.CustomerID] = customer
	return nil
}

func (r *MemoryCustomerRepository) GetByID(ctx context.Context, id string) (*entity.Customer, error) {
	c, exists := r.customers[id]
	if !exists {
		return nil, errors.New("customer not found")
	}
	return c, nil
}

func (r *MemoryCustomerRepository) GetByCode(ctx context.Context, code string) (*entity.Customer, error) {
	for _, c := range r.customers {
		if c.CustomerCode == code {
			return c, nil
		}
	}
	return nil, errors.New("customer not found")
}

func (r *MemoryCustomerRepository) List(ctx context.Context, filter CustomerFilter) ([]*entity.Customer, int, error) {
	var result []*entity.Customer
	for _, c := range r.customers {
		if filter.Status != "" && c.Status != string(filter.Status) {
			continue
		}
		if filter.CustomerType != "" && c.CustomerType != filter.CustomerType {
			continue
		}
		result = append(result, c)
	}
	return result, len(result), nil
}

func (r *MemoryCustomerRepository) Update(ctx context.Context, customer *entity.Customer) error {
	existing, exists := r.customers[customer.CustomerID]
	if !exists {
		return errors.New("customer not found")
	}
	customer.VersionID = existing.VersionID + 1
	customer.UpdatedAt = time.Now()
	r.customers[customer.CustomerID] = customer
	return nil
}

func (r *MemoryCustomerRepository) UpdateStatus(ctx context.Context, id string, status entity.CustomerStatus, checkerID int64, reason string) error {
	c, exists := r.customers[id]
	if !exists {
		return errors.New("customer not found")
	}
	c.Status = string(status)
	c.CheckerID = checkerID
	now := time.Now()
	if status == entity.CustomerStatusActive {
		c.ApprovedAt = &now
	} else if status == entity.CustomerStatusRejected {
		c.RejectedAt = &now
		c.RejectReason = reason
	}
	c.VersionID++
	c.UpdatedAt = now
	return nil
}

func (r *MemoryCustomerRepository) AddDocument(ctx context.Context, doc *entity.KYCDocument) error {
	_, exists := r.customers[doc.CustomerID]
	if !exists {
		return errors.New("customer not found")
	}
	doc.ID = int64(time.Now().UnixNano())
	doc.CreatedAt = time.Now()
	return nil
}

func (r *MemoryCustomerRepository) AddBankAccount(ctx context.Context, bankAcc *entity.CustomerBankAccount) error {
	_, exists := r.customers[bankAcc.CustomerID]
	if !exists {
		return errors.New("customer not found")
	}
	bankAcc.ID = int64(time.Now().UnixNano())
	bankAcc.CreatedAt = time.Now()
	return nil
}

func (r *MemoryCustomerRepository) AddAuthorizedPerson(ctx context.Context, person *entity.AuthorizedPerson) error {
	_, exists := r.customers[person.CustomerID]
	if !exists {
		return errors.New("customer not found")
	}
	person.ID = int64(time.Now().UnixNano())
	person.CreatedAt = time.Now()
	return nil
}

func (r *MemoryCustomerRepository) RegisterCommodity(ctx context.Context, reg *entity.CommodityRegistration) error {
	_, exists := r.customers[reg.CustomerID]
	if !exists {
		return errors.New("customer not found")
	}
	reg.ID = int64(time.Now().UnixNano())
	reg.RegisteredAt = time.Now()
	return nil
}

func (r *MemoryCustomerRepository) RegisterOnlineService(ctx context.Context, svc *entity.OnlineService) error {
	_, exists := r.customers[svc.CustomerID]
	if !exists {
		return errors.New("customer not found")
	}
	svc.ID = int64(time.Now().UnixNano())
	svc.RegisteredAt = time.Now()
	return nil
}

func (r *MemoryCustomerRepository) GetPendingKYCCustomersOlderThan(ctx context.Context, cutoff time.Time) ([]*entity.Customer, error) {
	var result []*entity.Customer
	for _, c := range r.customers {
		if (c.Status == string(entity.CustomerStatusPendingKYC) || c.Status == string(entity.CustomerStatusPending)) && c.CreatedAt.Before(cutoff) {
			result = append(result, c)
		}
	}
	return result, nil
}
