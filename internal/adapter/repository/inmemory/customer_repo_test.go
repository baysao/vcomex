package inmemory_test

import (
	"context"
	"testing"
	"time"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInMemoryCustomerRepository_CRUD(t *testing.T) {
	ctx := context.Background()
	repo := inmemory.NewInMemoryCustomerRepository()

	dob := time.Now().AddDate(-25, 0, 0)
	cust := &entity.Customer{
		CustomerID:      "CUST001",
		CustomerCode:    "KH001",
		FullName:        "Nguyễn Văn A",
		Gender:          "MALE",
		DOB:             &dob,
		CustomerType:    entity.CustomerTypeIndividual,
		IDType:          "CCCD",
		IDNumber:        "012345678901",
		Email:           "nguyenvana@example.com",
		PhoneNumber:     "0901234567",
		Address:         "Hà Nội",
		Status:          string(entity.CustomerStatusPendingKYC),
		IsOnlineTrading: true,
		MakerID:         1001,
	}

	// 1. Create
	err := repo.Create(ctx, cust)
	require.NoError(t, err)

	// 2. GetByID
	fetched, err := repo.GetByID(ctx, "CUST001")
	require.NoError(t, err)
	assert.Equal(t, "Nguyễn Văn A", fetched.FullName)
	assert.Equal(t, string(entity.CustomerStatusPendingKYC), fetched.Status)

	// 3. GetByCode
	fetchedByCode, err := repo.GetByCode(ctx, "kh001")
	require.NoError(t, err)
	assert.Equal(t, "CUST001", fetchedByCode.CustomerID)

	// 4. UpdateStatus Approve (Checker = 1002)
	err = repo.UpdateStatus(ctx, "CUST001", entity.CustomerStatusActive, 1002, "")
	require.NoError(t, err)

	updated, err := repo.GetByID(ctx, "CUST001")
	require.NoError(t, err)
	assert.Equal(t, string(entity.CustomerStatusActive), updated.Status)
	assert.Equal(t, int64(1002), updated.CheckerID)
	assert.NotNil(t, updated.ApprovedAt)
}

func TestInMemoryCustomerRepository_DocumentsAndBankAccounts(t *testing.T) {
	ctx := context.Background()
	repo := inmemory.NewInMemoryCustomerRepository()

	doc := &entity.KYCDocument{
		CustomerID: "CUST001",
		DocType:    entity.DocTypeCCCD,
		DocNumber:  "012345678901",
		IssuePlace: "Cục CSQLHC về TTXH",
		Verified:   true,
	}
	err := repo.AddDocument(ctx, doc)
	require.NoError(t, err)

	docs, err := repo.GetDocumentsByCustomerID(ctx, "CUST001")
	require.NoError(t, err)
	assert.Len(t, docs, 1)
	assert.Equal(t, "012345678901", docs[0].DocNumber)

	bank := &entity.CustomerBankAccount{
		CustomerID:    "CUST001",
		AccountNumber: "1903123456789",
		AccountHolder: "NGUYEN VAN A",
		BankCode:      "TCB",
		BankName:      "Techcombank",
		IsDefault:     true,
	}
	err = repo.AddBankAccount(ctx, bank)
	require.NoError(t, err)

	banks, err := repo.GetBankAccountsByCustomerID(ctx, "CUST001")
	require.NoError(t, err)
	assert.Len(t, banks, 1)
	assert.Equal(t, "Techcombank", banks[0].BankName)
}

func TestInMemoryCustomerRepository_ListFilter(t *testing.T) {
	ctx := context.Background()
	repo := inmemory.NewInMemoryCustomerRepository()

	c1 := &entity.Customer{
		CustomerID:   "CUST001",
		CustomerCode: "KH001",
		FullName:     "Trần Văn B",
		CustomerType: entity.CustomerTypeIndividual,
		IDNumber:     "012345678902",
		Email:        "b@example.com",
		Status:       string(entity.CustomerStatusPendingKYC),
	}
	c2 := &entity.Customer{
		CustomerID:   "CUST002",
		CustomerCode: "KH002",
		FullName:     "Công ty TNHH XYZ",
		CustomerType: entity.CustomerTypeCorporate,
		IDNumber:     "0101234567",
		Email:        "xyz@example.com",
		Status:       string(entity.CustomerStatusActive),
	}
	require.NoError(t, repo.Create(ctx, c1))
	require.NoError(t, repo.Create(ctx, c2))

	pendingStatus := entity.CustomerStatusPendingKYC
	list, total, err := repo.List(ctx, port.CustomerFilter{Status: &pendingStatus})
	require.NoError(t, err)
	assert.Equal(t, 1, total)
	assert.Len(t, list, 1)
	assert.Equal(t, "CUST001", list[0].CustomerID)
}
