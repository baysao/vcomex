package cash_test

import (
	"context"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/security"
	"fcom-trading-platform/internal/usecase/cash"
)

func setupMoneyService() (*cash.MoneyOperationsService, *inmemory.InMemoryCashRepository) {
	repo := inmemory.NewInMemoryCashRepository()
	guard := security.NewRBACGuard(nil)
	svc := cash.NewMoneyOperationsService(repo, guard)
	return svc, repo
}

func TestMoneyOperations_DepositTVKD_Success(t *testing.T) {
	svc, repo := setupMoneyService()
	ctx := context.Background()

	subAcc := "045C000123-1"
	tx, err := svc.CreateDepositTVKD(ctx, cash.DepositTVKDRequest{
		SubAccountNo: subAcc,
		Amount:       decimal.NewFromInt(100000000), // 100M VND
		MakerID:      "1001",
		Description:  "Nop tien mat TVKD",
	})
	require.NoError(t, err)
	assert.Equal(t, entity.TransCodeDT01, tx.TransCode)
	assert.Equal(t, entity.TransStatusCompleted, tx.Status)

	bal, err := repo.GetBalance(ctx, subAcc)
	require.NoError(t, err)
	assert.True(t, decimal.NewFromInt(100000000).Equal(bal.TVKDBalance))
	assert.True(t, decimal.NewFromInt(100000000).Equal(bal.UsableBalanceTVKD))
}

func TestMoneyOperations_DepositMXV_FullFlow(t *testing.T) {
	svc, repo := setupMoneyService()
	ctx := context.Background()
	subAcc := "045C000123-1"

	// Initial TVKD Deposit
	_, err := svc.CreateDepositTVKD(ctx, cash.DepositTVKDRequest{
		SubAccountNo: subAcc,
		Amount:       decimal.NewFromInt(100000000),
		MakerID:      "1001",
	})
	require.NoError(t, err)

	// Step 1: Create Deposit MXV (DT02)
	tx, err := svc.CreateDepositMXV(ctx, cash.DepositMXVRequest{
		SubAccountNo: subAcc,
		Amount:       decimal.NewFromInt(40000000),
		MakerID:      "1001",
		Description:  "Chuyen sang ky quy MXV",
	})
	require.NoError(t, err)
	assert.Equal(t, entity.TransStatusPending, tx.Status)

	bal, _ := repo.GetBalance(ctx, subAcc)
	assert.True(t, decimal.NewFromInt(40000000).Equal(bal.PendingDepositMargin))

	// Step 2: SoD Violation (Maker 1001 tries to approve)
	err = svc.CompleteDepositMXV(ctx, tx.TransID, "1001")
	require.Error(t, err)

	// Step 3: Checker 1002 completes Deposit MXV (DT04)
	err = svc.CompleteDepositMXV(ctx, tx.TransID, "1002")
	require.NoError(t, err)

	updatedBal, _ := repo.GetBalance(ctx, subAcc)
	assert.True(t, decimal.NewFromInt(60000000).Equal(updatedBal.TVKDBalance))
	assert.True(t, decimal.NewFromInt(40000000).Equal(updatedBal.MXVBalance))
	assert.True(t, decimal.Zero.Equal(updatedBal.PendingDepositMargin))
}

func TestMoneyOperations_WithdrawalNH_FeeInAndOut(t *testing.T) {
	svc, repo := setupMoneyService()
	ctx := context.Background()
	subAcc := "045C000123-1"

	// Initial balance: 100M VND
	_, _ = svc.CreateDepositTVKD(ctx, cash.DepositTVKDRequest{
		SubAccountNo: subAcc,
		Amount:       decimal.NewFromInt(100000000),
		MakerID:      "1001",
	})

	// Case 1: Fee OUT (Rút 10M, Phí 11k ngoài)
	tx, err := svc.CreateWithdrawalNH(ctx, cash.WithdrawNHRequest{
		SubAccountNo:       subAcc,
		Amount:             decimal.NewFromInt(10000000),
		FeeAmount:          decimal.NewFromInt(11000),
		FeeType:            entity.FeeTypeOut,
		BeneficiaryAccount: "1903123456",
		BeneficiaryBank:    "TCB",
		BeneficiaryName:    "NGUYEN VAN AN",
		MakerID:            "1001",
	})
	require.NoError(t, err)

	// Complete by Checker 1002
	err = svc.CompleteTransferNH(ctx, tx.TransID, "1002")
	require.NoError(t, err)

	bal, _ := repo.GetBalance(ctx, subAcc)
	expectedTVKDBalance := decimal.NewFromInt(100000000).Sub(decimal.NewFromInt(10011000))
	assert.True(t, expectedTVKDBalance.Equal(bal.TVKDBalance))
}

func TestMoneyOperations_AdjustBalance_DC04(t *testing.T) {
	svc, repo := setupMoneyService()
	ctx := context.Background()
	subAcc := "045C000123-1"

	_, err := svc.AdjustBalance(ctx, cash.AdjustBalanceRequest{
		SubAccountNo: subAcc,
		TVKDBalance:  decimal.NewFromInt(150000000),
		MXVBalance:   decimal.NewFromInt(50000000),
		MakerID:      "1001",
		Description:  "Dieu chinh kiem ke dau ky",
	})
	require.NoError(t, err)

	bal, _ := repo.GetBalance(ctx, subAcc)
	assert.True(t, decimal.NewFromInt(150000000).Equal(bal.TVKDBalance))
	assert.True(t, decimal.NewFromInt(50000000).Equal(bal.MXVBalance))
}

func TestMoneyOperations_UpdatePositionCost_DC05(t *testing.T) {
	svc, repo := setupMoneyService()
	ctx := context.Background()
	subAcc := "045C000123-1"

	err := svc.UpdatePositionCost(ctx, cash.UpdatePositionCostRequest{
		SubAccountNo: subAcc,
		ContractCode: "ZCEU26",
		LongQty:      5,
		ShortQty:     0,
		AvgLongCost:  decimal.NewFromFloat(650.25),
		MakerID:      "1001",
	})
	require.NoError(t, err)

	pc, err := repo.GetPositionCostBasis(ctx, subAcc, "ZCEU26")
	require.NoError(t, err)
	assert.Equal(t, int32(5), pc.LongQty)
	assert.True(t, decimal.NewFromFloat(650.25).Equal(pc.AvgLongCost))
}
