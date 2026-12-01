package cash

import (
	"context"
	"errors"
	"testing"
	"time"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/bank"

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

// --- port.CashTransactionRepository view (gateway dùng chung store với approval) ---

func (m *mockCashTxnRepo) Save(_ context.Context, tx *entity.CashTransaction) error {
	m.transactions[tx.TransID] = tx
	return nil
}

func (m *mockCashTxnRepo) FindPendingApproval(_ context.Context, limit int) ([]*entity.CashTransaction, error) {
	var result []*entity.CashTransaction
	for _, tx := range m.transactions {
		if tx.Status == entity.TransStatusPending || tx.Status == entity.TransStatusPendingApproval {
			copied := *tx
			result = append(result, &copied)
			if limit > 0 && len(result) >= limit {
				break
			}
		}
	}
	return result, nil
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

// --- port.SubAccountRepository view (gateway dùng chung store với approval) ---
// Lưu ý: trả về bản sao (giống InMemorySubAccountRepository) — tránh tự ghi đè trong postSettled.

func (m *mockSubAcctRepo) FindBySubAccountNo(_ context.Context, no string) (*entity.SubAccount, error) {
	a, ok := m.accounts[no]
	if !ok {
		return nil, errors.New("not found")
	}
	copied := *a
	return &copied, nil
}

func (m *mockSubAcctRepo) Save(_ context.Context, a *entity.SubAccount) error {
	copied := *a
	m.accounts[a.SubAccountNo] = &copied
	return nil
}

func (m *mockSubAcctRepo) ListByCustomerID(_ context.Context, customerID string) ([]*entity.SubAccount, error) {
	list := make([]*entity.SubAccount, 0)
	for _, a := range m.accounts {
		if a.CustomerID == customerID {
			copied := *a
			list = append(list, &copied)
		}
	}
	return list, nil
}

func (m *mockSubAcctRepo) UpdateBalanceWithVersion(_ context.Context, account *entity.SubAccount, expectedVersion int64) error {
	current, ok := m.accounts[account.SubAccountNo]
	if !ok {
		return errors.New("not found")
	}
	if current.VersionID != expectedVersion {
		return entity.ErrOptimisticLockConflict
	}
	copied := *account
	m.accounts[account.SubAccountNo] = &copied
	return nil
}

// CreateSubAccount, UpdateSubAccount, DeleteSubAccount — implement port.SubAccountRepository (09-57).
func (m *mockSubAcctRepo) CreateSubAccount(_ context.Context, a *entity.SubAccount) error {
	m.accounts[a.SubAccountNo] = a
	return nil
}
func (m *mockSubAcctRepo) UpdateSubAccount(_ context.Context, a *entity.SubAccount, _ int64) error {
	m.accounts[a.SubAccountNo] = a
	return nil
}
func (m *mockSubAcctRepo) DeleteSubAccount(_ context.Context, _, no string) error {
	delete(m.accounts, no)
	return nil
}

// ListPagedWithCustomer — 09-69. Mock không có customer data → fields rỗng.
func (m *mockSubAcctRepo) ListPagedWithCustomer(_ context.Context, _ port.SubAccountFilter) ([]*entity.SubAccountWithCustomer, int, error) {
	list := make([]*entity.SubAccountWithCustomer, 0)
	for _, a := range m.accounts {
		copied := *a
		list = append(list, &entity.SubAccountWithCustomer{SubAccount: copied})
	}
	return list, len(list), nil
}

// newBackofficeGateway dựng gateway fake-provider VCB (auto-settle) dùng chung 2 mock store với approval UC.
func newBackofficeGateway(txnRepo *mockCashTxnRepo, acctRepo *mockSubAcctRepo, provider *bank.FakeProvider) (*BankGatewayService, *inmemory.InMemoryBankInstructionRepository) {
	instrRepo := inmemory.NewInMemoryBankInstructionRepository()
	return NewBankGatewayService(provider, instrRepo, acctRepo, txnRepo, DefaultGatewayConfig(entity.BankCodeVCB)), instrRepo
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

	uc := NewCashApprovalUseCase(txnRepo, acctRepo, nil, nil)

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

	// Wire gateway (fake auto-settle): approve chuyển DT60 sang gateway — DT62 xảy ra khi ngân hàng settle
	gw, _ := newBackofficeGateway(txnRepo, acctRepo, bank.NewFakeProvider(entity.BankCodeVCB))
	uc := NewCashApprovalUseCase(txnRepo, acctRepo, nil, gw)

	err := uc.ApproveTransaction(context.Background(), 1002, "checker-002", "")
	require.NoError(t, err)

	updated := txnRepo.transactions[1002]
	assert.Equal(t, entity.TransCodeDT62, updated.TransCode)
	assert.Equal(t, entity.TransStatusCompleted, updated.Status)
	require.NotNil(t, updated.BankRefNo, "DT62 phải ghi BankRefNo từ gateway")
	assert.NotEmpty(t, *updated.BankRefNo)
	assert.NotNil(t, updated.CheckerID)

	// PendingWithdrawBank gạch nợ tại terminal settle: 30M - 20M = 10M, VersionID 1->2
	reloaded, err := acctRepo.FindBySubAccountNo(context.Background(), "045C000123-1")
	require.NoError(t, err)
	assert.Equal(t, decimal.NewFromInt(10_000_000), reloaded.PendingWithdrawBank)
	assert.Equal(t, int64(2), reloaded.VersionID)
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

	uc := NewCashApprovalUseCase(txnRepo, acctRepo, nil, nil)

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

	uc := NewCashApprovalUseCase(txnRepo, acctRepo, nil, nil)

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

	uc := NewCashApprovalUseCase(txnRepo, acctRepo, nil, nil)

	err := uc.RejectTransaction(context.Background(), 1005, "user-same", "Self reject test")
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrMakerCannotApproveOwnTransaction)
}

// AC-3 (đường CashApprovalUseCase): ngân hàng báo FAILED → approve trả error, tx giữ APPROVED,
// tiền park ở PendingWithdrawBank (không auto-reversal), instruction FAILED + LastError.
func TestApproveTransaction_DT60_FailNextParks(t *testing.T) {
	txnRepo := newMockCashTxnRepo()
	acctRepo := newMockSubAcctRepo()

	account := makeTestAccount("045C000123-1")
	acctRepo.accounts["045C000123-1"] = account

	txn := &entity.CashTransaction{
		TransID:      1006,
		SubAccountNo: "045C000123-1",
		TransCode:    entity.TransCodeDT60,
		Status:       entity.TransStatusPendingApproval,
		Amount:       decimal.NewFromInt(20_000_000),
		MakerID:      "maker-006",
		CreatedAt:    time.Now(),
	}
	txnRepo.transactions[1006] = txn

	provider := bank.NewFakeProvider(entity.BankCodeVCB)
	provider.FailNext(1)
	gw, instrRepo := newBackofficeGateway(txnRepo, acctRepo, provider)
	uc := NewCashApprovalUseCase(txnRepo, acctRepo, nil, gw)

	err := uc.ApproveTransaction(context.Background(), 1006, "checker-006", "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "FAILED")

	// tx vẫn APPROVED, chưa post DT62
	updated := txnRepo.transactions[1006]
	assert.Equal(t, entity.TransCodeDT60, updated.TransCode)
	assert.Equal(t, entity.TransStatusApproved, updated.Status)

	// Số dư park: PendingWithdrawBank giữ 30M, VersionID không đổi (không đảo sổ)
	assert.True(t, account.PendingWithdrawBank.Equal(decimal.NewFromInt(30_000_000)))
	assert.Equal(t, int64(1), account.VersionID)

	instr, err := instrRepo.FindByIdempotencyKey(context.Background(), "DT60-1006")
	require.NoError(t, err)
	assert.Equal(t, entity.BankTxFailed, instr.Status)
	assert.NotEmpty(t, instr.LastError)
}
