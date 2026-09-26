package entity_test

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/domain/entity"
)

func validBankInstruction() *entity.BankInstruction {
	return &entity.BankInstruction{
		IdempotencyKey:     "DT60-1001",
		CashTransID:        1001,
		SubAccountNo:       "045C100001-1",
		Amount:             decimal.NewFromInt(10000000),
		BankCode:           entity.BankCodeVCB,
		BeneficiaryAccount: "0071000102030",
		BeneficiaryBank:    "VCB",
		BeneficiaryName:    "NGUYEN VAN A",
		Status:             entity.BankTxPending,
	}
}

func TestBankInstruction_Validate_OK(t *testing.T) {
	ins := validBankInstruction()
	require.NoError(t, ins.Validate())
}

func TestBankInstruction_Validate_RejectsInvalidAmount(t *testing.T) {
	ins := validBankInstruction()
	ins.Amount = decimal.Zero
	assert.ErrorIs(t, ins.Validate(), entity.ErrInvalidAmount)

	ins.Amount = decimal.NewFromInt(-1000)
	assert.ErrorIs(t, ins.Validate(), entity.ErrInvalidAmount)
}

func TestBankInstruction_Validate_RequiresIdempotencyKey(t *testing.T) {
	ins := validBankInstruction()
	ins.IdempotencyKey = ""
	err := ins.Validate()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "idempotency_key")
}

func TestBankInstruction_Validate_RejectsInvalidBankCode(t *testing.T) {
	ins := validBankInstruction()
	ins.BankCode = "TECHCOMBANK"
	err := ins.Validate()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "bank_code")
}

func TestBankInstruction_Validate_RejectsUnknownStatus(t *testing.T) {
	ins := validBankInstruction()
	ins.Status = "DISPATCHED"
	err := ins.Validate()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "status")
}

func TestBankInstruction_CanTransitionTo_Matrix(t *testing.T) {
	// PENDING → chỉ SUBMITTED
	ins := validBankInstruction()
	assert.True(t, ins.CanTransitionTo(entity.BankTxSubmitted))
	assert.False(t, ins.CanTransitionTo(entity.BankTxSettled))
	assert.False(t, ins.CanTransitionTo(entity.BankTxFailed))

	// SUBMITTED → SETTLED | FAILED
	ins.Status = entity.BankTxSubmitted
	assert.True(t, ins.CanTransitionTo(entity.BankTxSettled))
	assert.True(t, ins.CanTransitionTo(entity.BankTxFailed))
	assert.False(t, ins.CanTransitionTo(entity.BankTxPending))

	// Terminal (SETTLED / FAILED) bất biến
	ins.Status = entity.BankTxSettled
	assert.False(t, ins.CanTransitionTo(entity.BankTxSubmitted))
	assert.False(t, ins.CanTransitionTo(entity.BankTxFailed))

	ins.Status = entity.BankTxFailed
	assert.False(t, ins.CanTransitionTo(entity.BankTxSettled))
	assert.False(t, ins.CanTransitionTo(entity.BankTxSubmitted))
}

func TestBankInstruction_SupportsThreeBanksAsConfig(t *testing.T) {
	for _, code := range []entity.BankCode{entity.BankCodeVCB, entity.BankCodeBIDV, entity.BankCodeVPBank} {
		ins := validBankInstruction()
		ins.BankCode = code
		assert.NoError(t, ins.Validate())
	}
}
