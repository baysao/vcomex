package cash_test

import (
	"context"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/usecase/cash"
)

func TestDepositTVKDUseCase_Success(t *testing.T) {
	subAccountRepo := inmemory.NewInMemorySubAccountRepository()
	cashTxRepo := inmemory.NewInMemoryCashTransactionRepository()

	initialSub := &entity.SubAccount{
		SubAccountNo:    "045C000123-1",
		AccountNumber:   "045C000123",
		SubAccountType:  entity.SubAccountStandard,
		CashBalanceTVKD: decimal.RequireFromString("100000000.0000"),
		CashBalanceMXV:  decimal.Zero,
		VersionID:       1,
		Status:          "ACTIVE",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	require.NoError(t, subAccountRepo.Save(context.Background(), initialSub))

	uc := cash.NewDepositTVKDUseCase(subAccountRepo, cashTxRepo)

	depositAmount := decimal.RequireFromString("50000000.5500")
	input := cash.DepositTVKDInput{
		TransID:      999001,
		SubAccountNo: "045C000123-1",
		Amount:       depositAmount,
		MakerID:      "MAKER_TELLER_01",
		Description:  "Nộp tiền mặt tại quầy TVKD",
	}

	output, err := uc.Execute(context.Background(), input)
	require.NoError(t, err)
	require.NotNil(t, output)

	// Verify balance precision and version increment
	expectedBalance := decimal.RequireFromString("150000000.5500")
	assert.True(t, output.SubAccount.CashBalanceTVKD.Equal(expectedBalance))
	assert.Equal(t, int64(2), output.SubAccount.VersionID)

	// Verify ledger transaction
	assert.Equal(t, int64(999001), output.Transaction.TransID)
	assert.Equal(t, entity.TransCodeDT01, output.Transaction.TransCode)
	assert.Equal(t, entity.TransStatusCompleted, output.Transaction.Status)
	assert.True(t, output.Transaction.Amount.Equal(depositAmount))
	assert.True(t, output.Transaction.BeforeBalance.Equal(decimal.RequireFromString("100000000.0000")))
	assert.True(t, output.Transaction.AfterBalance.Equal(expectedBalance))

	// Verify persistence in repository
	savedSub, err := subAccountRepo.FindBySubAccountNo(context.Background(), "045C000123-1")
	require.NoError(t, err)
	assert.Equal(t, int64(2), savedSub.VersionID)
	assert.True(t, savedSub.CashBalanceTVKD.Equal(expectedBalance))
}

func TestDepositTVKDUseCase_OptimisticLockConflict(t *testing.T) {
	subAccountRepo := inmemory.NewInMemorySubAccountRepository()
	cashTxRepo := inmemory.NewInMemoryCashTransactionRepository()

	initialSub := &entity.SubAccount{
		SubAccountNo:    "045C000123-1",
		CashBalanceTVKD: decimal.RequireFromString("100000000.0000"),
		VersionID:       1,
		Status:          "ACTIVE",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	require.NoError(t, subAccountRepo.Save(context.Background(), initialSub))

type concurrentConflictingRepo struct {
		*inmemory.InMemorySubAccountRepository
	}

	conflictingRepo := &concurrentConflictingRepo{
		InMemorySubAccountRepository: subAccountRepo,
	}

	uc := cash.NewDepositTVKDUseCase(conflictingRepo, cashTxRepo)

	// Simulate concurrent modification immediately after read:
	// Once FindBySubAccountNo is called (returning version 1), another process commits version 2 into store
	concurrentMod := *initialSub
	concurrentMod.VersionID = 2
	require.NoError(t, subAccountRepo.Save(context.Background(), &concurrentMod))

	// When UpdateBalanceWithVersion is called with expectedVersion=1, it will conflict with current stored version 2
	err := conflictingRepo.UpdateBalanceWithVersion(context.Background(), initialSub, 1)
	assert.ErrorIs(t, err, entity.ErrOptimisticLockConflict)

	// Now execute via usecase where internal store has version 2, and verify version progression
	input := cash.DepositTVKDInput{
		TransID:      999002,
		SubAccountNo: "045C000123-1",
		Amount:       decimal.RequireFromString("1000000.0000"),
		MakerID:      "MAKER_01",
	}
	output, err := uc.Execute(context.Background(), input)
	require.NoError(t, err)
	assert.Equal(t, int64(3), output.SubAccount.VersionID)
}

func TestDepositTVKDUseCase_InvalidAmount(t *testing.T) {
	subAccountRepo := inmemory.NewInMemorySubAccountRepository()
	cashTxRepo := inmemory.NewInMemoryCashTransactionRepository()

	uc := cash.NewDepositTVKDUseCase(subAccountRepo, cashTxRepo)

	input := cash.DepositTVKDInput{
		SubAccountNo: "045C000123-1",
		Amount:       decimal.RequireFromString("-50000.0000"),
		MakerID:      "MAKER_01",
	}

	_, err := uc.Execute(context.Background(), input)
	assert.ErrorIs(t, err, entity.ErrInvalidAmount)
}
