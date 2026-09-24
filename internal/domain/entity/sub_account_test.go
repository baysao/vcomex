package entity

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSubAccount_DepositTVKD(t *testing.T) {
	tests := []struct {
		name            string
		initialBalance  decimal.Decimal
		initialVersion  int64
		depositAmount   decimal.Decimal
		status          string
		expectedBalance decimal.Decimal
		expectedVersion int64
		expectedErr     error
	}{
		{
			name:            "Successful deposit with exact financial precision",
			initialBalance:  decimal.RequireFromString("1000000.5000"),
			initialVersion:  1,
			depositAmount:   decimal.RequireFromString("500000.2550"),
			status:          "ACTIVE",
			expectedBalance: decimal.RequireFromString("1500000.7550"),
			expectedVersion: 2,
			expectedErr:     nil,
		},
		{
			name:            "Reject non-positive deposit amount",
			initialBalance:  decimal.RequireFromString("1000000.0000"),
			initialVersion:  1,
			depositAmount:   decimal.RequireFromString("0.0000"),
			status:          "ACTIVE",
			expectedBalance: decimal.RequireFromString("1000000.0000"),
			expectedVersion: 1,
			expectedErr:     ErrInvalidAmount,
		},
		{
			name:            "Reject negative deposit amount",
			initialBalance:  decimal.RequireFromString("1000000.0000"),
			initialVersion:  1,
			depositAmount:   decimal.RequireFromString("-100.0000"),
			status:          "ACTIVE",
			expectedBalance: decimal.RequireFromString("1000000.0000"),
			expectedVersion: 1,
			expectedErr:     ErrInvalidAmount,
		},
		{
			name:            "Reject deposit on locked sub-account",
			initialBalance:  decimal.RequireFromString("1000000.0000"),
			initialVersion:  1,
			depositAmount:   decimal.RequireFromString("50000.0000"),
			status:          "LOCKED",
			expectedBalance: decimal.RequireFromString("1000000.0000"),
			expectedVersion: 1,
			expectedErr:     ErrAccountLocked,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			acc := &SubAccount{
				SubAccountNo:    "045C000123-1",
				CashBalanceTVKD: tt.initialBalance,
				VersionID:       tt.initialVersion,
				Status:          tt.status,
			}

			err := acc.DepositTVKD(tt.depositAmount)
			if tt.expectedErr != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.expectedErr)
				assert.Equal(t, tt.expectedVersion, acc.VersionID)
			} else {
				require.NoError(t, err)
				assert.True(t, acc.CashBalanceTVKD.Equal(tt.expectedBalance), "Balance should match exactly: got %s, want %s", acc.CashBalanceTVKD, tt.expectedBalance)
				assert.Equal(t, tt.expectedVersion, acc.VersionID)
			}
		})
	}
}

func TestSubAccount_WithdrawTVKD(t *testing.T) {
	tests := []struct {
		name            string
		initialBalance  decimal.Decimal
		initialVersion  int64
		withdrawAmount  decimal.Decimal
		status          string
		expectedBalance decimal.Decimal
		expectedVersion int64
		expectedErr     error
	}{
		{
			name:            "Successful withdrawal within balance",
			initialBalance:  decimal.RequireFromString("5000000.0000"),
			initialVersion:  5,
			withdrawAmount:  decimal.RequireFromString("2000000.0000"),
			status:          "ACTIVE",
			expectedBalance: decimal.RequireFromString("3000000.0000"),
			expectedVersion: 6,
			expectedErr:     nil,
		},
		{
			name:            "Reject withdrawal exceeding available balance",
			initialBalance:  decimal.RequireFromString("1000000.0000"),
			initialVersion:  5,
			withdrawAmount:  decimal.RequireFromString("2000000.0000"),
			status:          "ACTIVE",
			expectedBalance: decimal.RequireFromString("1000000.0000"),
			expectedVersion: 5,
			expectedErr:     ErrInsufficientBalance,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			acc := &SubAccount{
				SubAccountNo:    "045C000123-1",
				CashBalanceTVKD: tt.initialBalance,
				VersionID:       tt.initialVersion,
				Status:          tt.status,
			}

			err := acc.WithdrawTVKD(tt.withdrawAmount)
			if tt.expectedErr != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.expectedErr)
			} else {
				require.NoError(t, err)
				assert.True(t, acc.CashBalanceTVKD.Equal(tt.expectedBalance))
				assert.Equal(t, tt.expectedVersion, acc.VersionID)
			}
		})
	}
}

func TestSubAccount_OptimisticLocking(t *testing.T) {
	acc := &SubAccount{
		SubAccountNo: "045C000123-1",
		VersionID:    10,
	}

	// Version matches
	err := acc.CheckVersion(10)
	assert.NoError(t, err)

	// Version mismatch triggers ErrOptimisticLockConflict
	err = acc.CheckVersion(9)
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrOptimisticLockConflict)
}

func TestCashTransaction_Validation(t *testing.T) {
	validTx := CashTransaction{
		SubAccountNo: "045C000123-1",
		TransCode:    TransCodeDT01,
		Status:       TransStatusPending,
		Amount:       decimal.RequireFromString("10000000.0000"),
		MakerID:      "MAKER001",
	}
	assert.NoError(t, validTx.Validate())

	// Invalid amount
	invalidAmountTx := validTx
	invalidAmountTx.Amount = decimal.Zero
	assert.ErrorIs(t, invalidAmountTx.Validate(), ErrInvalidAmount)

	// Invalid trans code
	invalidCodeTx := validTx
	invalidCodeTx.TransCode = "INVALID_CODE"
	assert.ErrorIs(t, invalidCodeTx.Validate(), ErrInvalidTransCode)
}
