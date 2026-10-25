package customer_test

import (
	"context"
	"testing"
	"time"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/security"
	"fcom-trading-platform/internal/usecase/customer"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupService() (*customer.CustomerService, *inmemory.InMemoryCustomerRepository, *customer.MockEventPublisher, *customer.MockMXVClient) {
	repo := inmemory.NewInMemoryCustomerRepository()
	subAccRepo := inmemory.NewInMemorySubAccountRepository()
	rbacGuard := security.NewRBACGuard(nil)
	publisher := &customer.MockEventPublisher{}
	mxvClient := &customer.MockMXVClient{}

	svc := customer.NewCustomerService(repo, subAccRepo, rbacGuard, publisher, mxvClient)
	return svc, repo, publisher, mxvClient
}

func TestCustomerService_CreateCustomer_Success(t *testing.T) {
	svc, _, publisher, _ := setupService()
	ctx := context.Background()

	dob := time.Now().AddDate(-25, 0, 0)
	maker := security.Actor{
		UserID:   "1001",
		Username: "maker1",
		Role:     security.RoleMaker,
	}

	req := customer.CreateCustomerRequest{
		FullName:        "Nguyễn Văn A",
		Gender:          "MALE",
		DOB:             &dob,
		CustomerType:    entity.CustomerTypeIndividual,
		ResidentStatus:  "DOMESTIC",
		IDType:          "CCCD",
		IDNumber:        "012345678901",
		Email:           "nguyenvana@example.com",
		PhoneNumber:     "0901234567",
		Address:         "123 Lê Lợi, Q1, TP.HCM",
		IsOnlineTrading: true,
		Actor:           maker,
	}

	cust, err := svc.CreateCustomer(ctx, req)
	require.NoError(t, err)
	assert.NotEmpty(t, cust.CustomerID)
	assert.Equal(t, "Nguyễn Văn A", cust.FullName)
	assert.Equal(t, string(entity.CustomerStatusPendingKYC), cust.Status)
	assert.Equal(t, int64(1001), cust.MakerID)

	assert.Contains(t, publisher.Events, "backoffice.customer.created")
}

func TestCustomerService_CreateCustomer_ValidationError(t *testing.T) {
	svc, _, _, _ := setupService()
	ctx := context.Background()

	maker := security.Actor{
		UserID:   "1001",
		Username: "maker1",
		Role:     security.RoleMaker,
	}

	// Missing FullName
	req := customer.CreateCustomerRequest{
		FullName:     "",
		CustomerType: entity.CustomerTypeIndividual,
		IDNumber:     "012345678901",
		Email:        "a@example.com",
		Actor:        maker,
	}

	_, err := svc.CreateCustomer(ctx, req)
	require.Error(t, err)
	assert.Equal(t, entity.ErrInvalidCustomerName, err)
}

func TestCustomerService_Approve_SoD_Enforcement(t *testing.T) {
	svc, _, _, _ := setupService()
	ctx := context.Background()

	dob := time.Now().AddDate(-25, 0, 0)
	maker := security.Actor{
		UserID:   "1001",
		Username: "maker1",
		Role:     security.RoleMaker,
	}

	cust, err := svc.CreateCustomer(ctx, customer.CreateCustomerRequest{
		FullName:     "Lê Văn B",
		DOB:          &dob,
		CustomerType: entity.CustomerTypeIndividual,
		IDNumber:     "012345678902",
		Email:        "b@example.com",
		Actor:        maker,
	})
	require.NoError(t, err)

	// Maker attempts to approve own request (SoD violation)
	sameMakerAsChecker := security.Actor{
		UserID:   "1001",
		Username: "maker1",
		Role:     security.RoleChecker,
	}

	err = svc.ApproveCustomer(ctx, cust.CustomerID, sameMakerAsChecker, "Tự duyệt")
	require.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrUnauthorizedChecker)

	// Valid Checker approves (Different UserID)
	validChecker := security.Actor{
		UserID:   "1002",
		Username: "checker1",
		Role:     security.RoleChecker,
	}

	err = svc.ApproveCustomer(ctx, cust.CustomerID, validChecker, "Đủ điều kiện KYC")
	require.NoError(t, err)

	detail, err := svc.GetCustomerDetail(ctx, cust.CustomerID)
	require.NoError(t, err)
	assert.Equal(t, string(entity.CustomerStatusActive), detail.Customer.Status)
	assert.Equal(t, int64(1002), detail.Customer.CheckerID)
}

func TestCustomerService_Reject_Success(t *testing.T) {
	svc, _, publisher, _ := setupService()
	ctx := context.Background()

	dob := time.Now().AddDate(-25, 0, 0)
	maker := security.Actor{
		UserID:   "1001",
		Username: "maker1",
		Role:     security.RoleMaker,
	}

	cust, err := svc.CreateCustomer(ctx, customer.CreateCustomerRequest{
		FullName:     "Trần Thị C",
		DOB:          &dob,
		CustomerType: entity.CustomerTypeIndividual,
		IDNumber:     "012345678903",
		Email:        "c@example.com",
		Actor:        maker,
	})
	require.NoError(t, err)

	checker := security.Actor{
		UserID:   "1002",
		Username: "checker1",
		Role:     security.RoleChecker,
	}

	err = svc.RejectCustomer(ctx, cust.CustomerID, checker, "CCCD bị mờ không nhìn rõ")
	require.NoError(t, err)

	detail, err := svc.GetCustomerDetail(ctx, cust.CustomerID)
	require.NoError(t, err)
	assert.Equal(t, string(entity.CustomerStatusRejected), detail.Customer.Status)
	assert.Equal(t, "CCCD bị mờ không nhìn rõ", detail.Customer.RejectReason)

	assert.Contains(t, publisher.Events, "backoffice.customer.rejected")
}

func TestCustomerService_SubmitToMXV(t *testing.T) {
	svc, _, publisher, mxvClient := setupService()
	ctx := context.Background()

	dob := time.Now().AddDate(-25, 0, 0)
	maker := security.Actor{
		UserID:   "1001",
		Username: "maker1",
		Role:     security.RoleMaker,
	}

	cust, err := svc.CreateCustomer(ctx, customer.CreateCustomerRequest{
		FullName:     "Phạm Văn D",
		DOB:          &dob,
		CustomerType: entity.CustomerTypeIndividual,
		IDNumber:     "012345678904",
		Email:        "d@example.com",
		Actor:        maker,
	})
	require.NoError(t, err)

	err = svc.SubmitToMXV(ctx, cust.CustomerID, maker)
	require.NoError(t, err)

	assert.Contains(t, publisher.Events, "backoffice.customer.submitted_mxv")

	// Test MXV Failure
	mxvClient.ShouldFail = true
	err = svc.SubmitToMXV(ctx, cust.CustomerID, maker)
	require.Error(t, err)
	assert.ErrorIs(t, err, customer.ErrMXVSubmissionFailed)
}

func TestCustomerService_GetCustomerDetail(t *testing.T) {
	svc, _, _, _ := setupService()
	ctx := context.Background()

	dob := time.Now().AddDate(-25, 0, 0)
	maker := security.Actor{
		UserID:   "1001",
		Username: "maker1",
		Role:     security.RoleMaker,
	}

	cust, err := svc.CreateCustomer(ctx, customer.CreateCustomerRequest{
		FullName:     "Hoàng Văn E",
		DOB:          &dob,
		CustomerType: entity.CustomerTypeIndividual,
		IDNumber:     "012345678905",
		Email:        "e@example.com",
		Documents: []entity.KYCDocument{
			{DocType: entity.DocTypeCCCD, DocNumber: "012345678905"},
		},
		BankAccounts: []entity.CustomerBankAccount{
			{AccountNumber: "99998888", BankName: "MBBank"},
		},
		Actor: maker,
	})
	require.NoError(t, err)

	detail, err := svc.GetCustomerDetail(ctx, cust.CustomerID)
	require.NoError(t, err)
	assert.Equal(t, cust.CustomerID, detail.Customer.CustomerID)
	assert.Len(t, detail.Documents, 1)
	assert.Len(t, detail.BankAccounts, 1)
}

func TestCustomerService_GetCustomerDetail_KhongCoSubRowTraVeMangRong(t *testing.T) {
	svc, _, _, _ := setupService()
	ctx := context.Background()

	dob := time.Now().AddDate(-30, 0, 0)
	maker := security.Actor{
		UserID:   "1001",
		Username: "maker1",
		Role:     security.RoleMaker,
	}

	cust, err := svc.CreateCustomer(ctx, customer.CreateCustomerRequest{
		FullName:     "Lý Văn F",
		DOB:          &dob,
		CustomerType: entity.CustomerTypeIndividual,
		IDNumber:     "012345678906",
		Email:        "f@example.com",
		Actor:        maker,
	})
	require.NoError(t, err)

	detail, err := svc.GetCustomerDetail(ctx, cust.CustomerID)
	require.NoError(t, err)

	assert.NotNil(t, detail.Documents)
	assert.NotNil(t, detail.BankAccounts)
	assert.NotNil(t, detail.AuthPersons)
	assert.NotNil(t, detail.Services)
	assert.NotNil(t, detail.Commodities)
	assert.Len(t, detail.Documents, 0)
	assert.Len(t, detail.BankAccounts, 0)
	assert.Len(t, detail.AuthPersons, 0)
	assert.Len(t, detail.Services, 0)
	assert.Len(t, detail.Commodities, 0)
}
