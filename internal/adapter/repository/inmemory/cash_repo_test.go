package inmemory_test

import (
	"context"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

func TestInMemoryCashRepository_TransactionCRUD(t *testing.T) {
	repo := inmemory.NewInMemoryCashRepository()
	ctx := context.Background()

	tx := &entity.CashTransaction{
		SubAccountNo: "045C000123-1",
		TransCode:    entity.TransCodeDT01,
		Status:       entity.TransStatusPending,
		Amount:       decimal.NewFromInt(50000000),
		MakerID:      "1001",
		Description:  "Nop tien TVKD ban dau",
	}

	// Create
	err := repo.CreateTransaction(ctx, tx)
	require.NoError(t, err)
	assert.NotZero(t, tx.TransID)

	// Get
	found, err := repo.GetTransaction(ctx, tx.TransID)
	require.NoError(t, err)
	assert.Equal(t, tx.SubAccountNo, found.SubAccountNo)
	assert.Equal(t, entity.TransCodeDT01, found.TransCode)

	// Update Status
	err = repo.UpdateTransactionStatus(ctx, tx.TransID, entity.TransStatusApproved, "1002", "")
	require.NoError(t, err)

	updated, err := repo.GetTransaction(ctx, tx.TransID)
	require.NoError(t, err)
	assert.Equal(t, entity.TransStatusApproved, updated.Status)
	assert.Equal(t, "1002", *updated.CheckerID)

	// List
	list, total, err := repo.ListTransactions(ctx, port.CashFilter{
		SubAccountNo: "045C000123-1",
		TransCode:    entity.TransCodeDT01,
	})
	require.NoError(t, err)
	assert.Equal(t, 1, total)
	assert.Len(t, list, 1)
}

func TestInMemoryCashRepository_BalanceOptimisticLocking(t *testing.T) {
	repo := inmemory.NewInMemoryCashRepository()
	ctx := context.Background()

	subAcc := "045C000123-1"

	bal, err := repo.GetBalance(ctx, subAcc)
	require.NoError(t, err)
	assert.Equal(t, int32(1), bal.VersionID)

	staleCopy := *bal // Save copy at version 1

	bal.TVKDBalance = decimal.NewFromInt(100000000)
	err = repo.UpdateBalance(ctx, bal)
	require.NoError(t, err)

	// Verify version bumped
	updated, err := repo.GetBalance(ctx, subAcc)
	require.NoError(t, err)
	assert.Equal(t, int32(2), updated.VersionID)
	assert.True(t, decimal.NewFromInt(100000000).Equal(updated.TVKDBalance))

	// Stale update should fail
	staleCopy.TVKDBalance = decimal.NewFromInt(200000000)
	err = repo.UpdateBalance(ctx, &staleCopy)
	require.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrOptimisticLocking)
}
