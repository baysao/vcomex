package persistence

import (
	"context"
	"testing"
	"time"

	"fcom-trading-platform/internal/domain/entity"
)

func TestMemoryCustomerRepository_CRUD(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryCustomerRepository()

	makerID := int64(101)
	dob := time.Date(1990, 5, 15, 0, 0, 0, 0, time.UTC)

	cust := &entity.Customer{
		CustomerCode: "KH0001",
		FullName:     "Nguyen Van A",
		Gender:       "NAM",
		DOB:          &dob,
		CustomerType: entity.CustomerTypeIndividual,
		Nationality:  "VN",
		Email:        "nguyenvana@example.com",
		PhoneNumber:  "0901234567",
		Address:      "Hanoi, Vietnam",
		Status:       string(entity.CustomerStatusPendingKYC),
		MakerID:      makerID,
	}

	err := repo.Create(ctx, cust)
	if err != nil {
		t.Fatalf("failed to create customer: %v", err)
	}

	if cust.CustomerID == "" {
		t.Errorf("expected customer ID to be assigned")
	}

	fetched, err := repo.GetByID(ctx, cust.CustomerID)
	if err != nil {
		t.Fatalf("failed to get customer by ID: %v", err)
	}
	if fetched.FullName != "Nguyen Van A" {
		t.Errorf("expected FullName 'Nguyen Van A', got %s", fetched.FullName)
	}

	byCode, err := repo.GetByCode(ctx, "KH0001")
	if err != nil {
		t.Fatalf("failed to get customer by code: %v", err)
	}
	if byCode.CustomerID != cust.CustomerID {
		t.Errorf("expected ID %s, got %s", cust.CustomerID, byCode.CustomerID)
	}

	checkerID := int64(102)
	err = repo.UpdateStatus(ctx, cust.CustomerID, entity.CustomerStatusActive, checkerID, "")
	if err != nil {
		t.Fatalf("failed to update status: %v", err)
	}

	updated, _ := repo.GetByID(ctx, cust.CustomerID)
	if updated.Status != string(entity.CustomerStatusActive) {
		t.Errorf("expected status ACTIVE, got %s", updated.Status)
	}
	if updated.CheckerID != checkerID {
		t.Errorf("expected CheckerID %d, got %d", checkerID, updated.CheckerID)
	}
}

func TestMemoryCustomerRepository_DocumentsAndBankAccounts(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryCustomerRepository()

	cust := &entity.Customer{
		FullName:     "Cong Ty ABC",
		CustomerType: entity.CustomerTypeCorporate,
		TaxCode:      "0101234567",
		Email:        "contact@abc.vn",
		Status:       string(entity.CustomerStatusPendingKYC),
	}
	_ = repo.Create(ctx, cust)

	doc := &entity.KYCDocument{
		CustomerID: cust.CustomerID,
		DocType:    entity.DocTypeBusinessLicense,
		DocNumber:  "0101234567",
	}
	err := repo.AddDocument(ctx, doc)
	if err != nil {
		t.Fatalf("failed to add document: %v", err)
	}

	bankAcc := &entity.CustomerBankAccount{
		CustomerID:    cust.CustomerID,
		AccountNumber: "19031234567011",
		AccountHolder: "CONG TY ABC",
		BankCode:      "TCB",
		BankName:      "Techcombank",
		IsDefault:     true,
	}
	err = repo.AddBankAccount(ctx, bankAcc)
	if err != nil {
		t.Fatalf("failed to add bank account: %v", err)
	}
}
