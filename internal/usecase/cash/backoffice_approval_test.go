package cash

import (
	"context"
	"errors"
	"testing"
	"time"

	"fcom-trading-platform/internal/domain/entity"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- Mock Repositories ---

type mockCashTxnRepo struct {
	transactions map[int64]*entity.CashTransaction
	pending      []entity.CashTransaction
}

func newMockCashTxnRepo() *mockCashTxnRepo {
	return &mockCashTxnRepo{transactions: make(map[int64]*entity.CashTransaction)}
}

func (m *mockCashTxnRepo) FindByID(_ context.Context, transID int64) (*entity.CashTransaction, error) {
	t, ok := m.transactions[transID]
	if !ok {
		return nil, errors.New("not found")
	}
	return t, nil
}

func (m *mockCashTxnRepo) FindPending(_ context.Context, _ PendingFilter) ([]entity.CashTransaction, error) {
	return m.pending, nil
}

func (m *mockCashTxnRepo) UpdateStatus(_ context.Context, trans *entity.CashTransaction) error {
	m.transactions[trans.TransID] = trans
	return nil
}

type mockSubAcctRepo struct {
	accounts map[string]*entity.SubAccount
}

func newMockSubAcctRepo() *mockSubAcctRepo {
	return &mockSubAcctRepo{accounts: make(map[string]*entity.SubAccount)}
}

func (m *mockSubAcctRepo) FindByNo(_ context.Context, no string) (*entity.SubAccount, error) {
	a, ok := m.accounts[no]
	if !ok {
		return nil, errors.New("not found")
	}
	return a, nil
}

func (m *mockSubAcctRepo) UpdateWithVersionCheck(_ context.Context, account *entity.SubAccount, expectedVersion int64) error {
	if account.VersionID-1 < expectedVersion {
		return entity.ErrOptimisticLockConflict
	}
	m.accounts[account.SubAccountNo] = account
	return nil
}

// --- Mock Audit Logger ---

type noopAuditLogger struct{}

func (n *noopAuditLogger) LogSecurityViolation(_ interface{}) error { return nil }

// --- Tests ---

func makeTestAccount(subAcctNo string) *entity.SubAccount {
	return &entity.SubAccount{
		SubAccountNo:        subAcctNo,
		AccountNumber:       "045C000123",
		SubAccountType:      entity.SubAccountStandard,
		CashBalanceTVKD:     decimal.NewFromInt(500_000_000),
		CashBalanceMXV:      decimal.NewFromInt(200_000_000),
		PendingDepositMXV:   decimal.NewFromInt(100_000_000),
		PendingWithdrawMXV:  decimal.NewFromInt(50_000_000),
		PendingWithdrawBank: decimal.NewFromInt(30_000_000),
		VersionID:           1,
		Status:              "ACTIVE",
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
	}
}

func TestApproveTransaction_DT01_to_DT02_Success(t *testing.T) {
	txnRepo := newMockCashTxnRepo()
	acctRepo := newMockSubAcctRepo()

	account := makeTestAccount("045C000123-1")
	acctRepo.accounts["045C000123-1"] = account

	txn := &entity.CashTransaction{
		TransID:      1001,
		SubAccountNo: "045C000123-1",
		TransCode:    entity.TransCodeDT01,
		Status:       entity.TransStatusPending,
		Amount:       decimal.NewFromInt(50_000_000),
		MakerID:      "maker-001",
		CreatedAt:    time.Now(),
	}
	txnRepo.transactions[1001] = txn

	uc := NewCashApprovalUseCase(txnRepo, acctRepo, nil)

	err := uc.ApproveTransaction(context.Background(), 1001, "checker-001", "Approved deposit")
	require.NoError(t, err)

	// Verify transaction state
	updated := txnRepo.transactions[1001]
	assert.Equal(t, entity.TransCodeDT02, updated.TransCode)
	assert.Equal(t, entity.TransStatusApproved, updated.Status)
	assert.NotNil(t, updated.CheckerID)
	assert.Equal(t, "checker-001", *updated.CheckerID)
	assert.NotNil(t, updated.ApprovedAt)

	// Verify account: PendingDepositMXV decreased, CashBalanceMXV increased
	assert.Equal(t, decimal.NewFromInt(50_000_000), account.PendingDepositMXV) // 100M - 50M
	assert.Equal(t, decimal.NewFromInt(250_000_000), account.CashBalanceMXV)   // 200M + 50M
}

func TestApproveTransaction_DT60_to_DT62_Success(t *testing.T) {
	txnRepo := newMockCashTxnRepo()
	acctRepo := newMockSubAcctRepo()

	account := makeTestAccount("045C000123-1")
	acctRepo.accounts["045C000123-1"] = account

	txn := &entity.CashTransaction{
		TransID:      1002,
		SubAccountNo: "045C000123-1",
		TransCode:    entity.TransCodeDT60,
		Status:       entity.TransStatusPendingApproval,
		Amount:       decimal.NewFromInt(20_000_000),
		MakerID:      "maker-002",
		CreatedAt:    time.Now(),
	}
	txnRepo.transactions[1002] = txn

	uc := NewCashApprovalUseCase(txnRepo, acctRepo, nil)

	err := uc.ApproveTransaction(context.Background(), 1002, "checker-002", "")
	require.NoError(t, err)

	updated := txnRepo.transactions[1002]
	assert.Equal(t, entity.TransCodeDT62, updated.TransCode)
	assert.Equal(t, entity.TransStatusApproved, updated.Status)

	// PendingWithdrawBank: 30M - 20M = 10M
	assert.Equal(t, decimal.NewFromInt(10_000_000), account.PendingWithdrawBank)
}

func TestApproveTransaction_SoD_MakerCannotSelfApprove(t *testing.T) {
	txnRepo := newMockCashTxnRepo()
	acctRepo := newMockSubAcctRepo()

	txn := &entity.CashTransaction{
		TransID:      1003,
		SubAccountNo: "045C000123-1",
		TransCode:    entity.TransCodeDT01,
		Status:       entity.TransStatusPending,
		Amount:       decimal.NewFromInt(10_000_000),
		MakerID:      "user-same",
		CreatedAt:    time.Now(),
	}
	txnRepo.transactions[1003] = txn

	uc := NewCashApprovalUseCase(txnRepo, acctRepo, nil)

	err := uc.ApproveTransaction(context.Background(), 1003, "user-same", "")
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrMakerCannotApproveOwnTransaction)
}

func TestRejectTransaction_RestoresPendingBalance(t *testing.T) {
	txnRepo := newMockCashTxnRepo()
	acctRepo := newMockSubAcctRepo()

	account := makeTestAccount("045C000123-1")
	acctRepo.accounts["045C000123-1"] = account

	txn := &entity.CashTransaction{
		TransID:      1004,
		SubAccountNo: "045C000123-1",
		TransCode:    entity.TransCodeDT60,
		Status:       entity.TransStatusPending,
		Amount:       decimal.NewFromInt(30_000_000),
		MakerID:      "maker-003",
		CreatedAt:    time.Now(),
	}
	txnRepo.transactions[1004] = txn

	uc := NewCashApprovalUseCase(txnRepo, acctRepo, nil)

	err := uc.RejectTransaction(context.Background(), 1004, "checker-003", "Insufficient docs")
	require.NoError(t, err)

	updated := txnRepo.transactions[1004]
	assert.Equal(t, entity.TransStatusRejected, updated.Status)
	assert.Contains(t, updated.Description, "Insufficient docs")

	// PendingWithdrawBank: 30M - 30M = 0
	assert.True(t, account.PendingWithdrawBank.Equal(decimal.Zero))
}

func TestRejectTransaction_SoD_MakerCannotSelfReject(t *testing.T) {
	txnRepo := newMockCashTxnRepo()
	acctRepo := newMockSubAcctRepo()

	txn := &entity.CashTransaction{
		TransID:      1005,
		SubAccountNo: "045C000123-1",
		TransCode:    entity.TransCodeDT31,
		Status:       entity.TransStatusPending,
		Amount:       decimal.NewFromInt(5_000_000),
		MakerID:      "user-same",
		CreatedAt:    time.Now(),
	}
	txnRepo.transactions[1005] = txn

	uc := NewCashApprovalUseCase(txnRepo, acctRepo, nil)

	err := uc.RejectTransaction(context.Background(), 1005, "user-same", "Self reject test")
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrMakerCannotApproveOwnTransaction)
}
