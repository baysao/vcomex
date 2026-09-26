package bank_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/bank"
)

// Compile-time assert: cả 2 provider đều implement port.BankProvider
var _ port.BankProvider = (*bank.FakeProvider)(nil)
var _ port.BankProvider = (*bank.SandboxProvider)(nil)

func fakeInstruction(key string, bankCode entity.BankCode) *entity.BankInstruction {
	return &entity.BankInstruction{
		IdempotencyKey:     key,
		CashTransID:        1001,
		SubAccountNo:       "045C100001-1",
		Amount:             decimal.NewFromInt(10000000),
		BankCode:           bankCode,
		BeneficiaryAccount: "0071000102030",
		BeneficiaryBank:    string(bankCode),
		BeneficiaryName:    "NGUYEN VAN A",
		Status:             entity.BankTxPending,
	}
}

func TestFakeProvider_IssueIsIdempotent(t *testing.T) {
	ctx := context.Background()
	p := bank.NewFakeProvider(entity.BankCodeVCB)

	ins := fakeInstruction("DT60-1", entity.BankCodeVCB)
	ref1, err := p.IssueInstruction(ctx, ins)
	require.NoError(t, err)
	ref2, err := p.IssueInstruction(ctx, ins)
	require.NoError(t, err)
	assert.Equal(t, ref1, ref2)
	assert.Equal(t, "FAKE-DT60-1", ref1)
}

func TestFakeProvider_AutoSettle(t *testing.T) {
	ctx := context.Background()
	p := bank.NewFakeProvider(entity.BankCodeBIDV)

	ref, err := p.IssueInstruction(ctx, fakeInstruction("DT60-2", entity.BankCodeBIDV))
	require.NoError(t, err)

	status, bankRefNo, err := p.QueryStatus(ctx, ref)
	require.NoError(t, err)
	assert.Equal(t, entity.BankTxSettled, status)
	assert.NotEmpty(t, bankRefNo)
}

func TestFakeProvider_SettleAfterPolling(t *testing.T) {
	ctx := context.Background()
	p := bank.NewFakeProvider(entity.BankCodeVPBank)

	ref, err := p.IssueInstruction(ctx, fakeInstruction("DT60-3", entity.BankCodeVPBank))
	require.NoError(t, err)

	p.SettleAfter(ref, 3) // settle sau 3 lượt poll SUBMITTED

	status, _, err := p.QueryStatus(ctx, ref)
	require.NoError(t, err)
	assert.Equal(t, entity.BankTxSubmitted, status)
	status, _, err = p.QueryStatus(ctx, ref)
	require.NoError(t, err)
	assert.Equal(t, entity.BankTxSubmitted, status)
	status, _, err = p.QueryStatus(ctx, ref)
	require.NoError(t, err)
	assert.Equal(t, entity.BankTxSubmitted, status)

	status, bankRefNo, err := p.QueryStatus(ctx, ref)
	require.NoError(t, err)
	assert.Equal(t, entity.BankTxSettled, status)
	assert.NotEmpty(t, bankRefNo)
}

func TestFakeProvider_FailNext(t *testing.T) {
	ctx := context.Background()
	p := bank.NewFakeProvider(entity.BankCodeVCB)

	p.FailNext(1)
	ref, err := p.IssueInstruction(ctx, fakeInstruction("DT60-4", entity.BankCodeVCB))
	require.NoError(t, err)

	status, _, err := p.QueryStatus(ctx, ref)
	require.NoError(t, err)
	assert.Equal(t, entity.BankTxFailed, status)
}

func TestFakeProvider_BankCodeIsConfigSwap(t *testing.T) {
	ctx := context.Background()
	p := bank.NewFakeProvider(entity.BankCodeVCB)

	// chỉ lệnh thuộc ngân hàng khác → bị từ chối (một instance phục vụ một bank)
	_, err := p.IssueInstruction(ctx, fakeInstruction("DT60-5", entity.BankCodeBIDV))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "bank code")

	assert.Equal(t, entity.BankCodeVCB, p.BankCode())
}

func TestFakeProvider_SetOutcome(t *testing.T) {
	ctx := context.Background()
	p := bank.NewFakeProvider(entity.BankCodeVCB)

	ref, err := p.IssueInstruction(ctx, fakeInstruction("DT60-6", entity.BankCodeVCB))
	require.NoError(t, err)

	p.SetOutcome(ref, entity.BankTxFailed)
	status, _, err := p.QueryStatus(ctx, ref)
	require.NoError(t, err)
	assert.Equal(t, entity.BankTxFailed, status)
}

func TestSandboxProvider_IssueInstruction(t *testing.T) {
	const apiKey = "sandbox-key-12345"
	var gotMethod, gotPath, gotAuth string
	var gotBody map[string]interface{}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		require.NoError(t, json.NewDecoder(r.Body).Decode(&gotBody))
		_ = json.NewEncoder(w).Encode(map[string]string{"provider_ref": "SANDBOX-REF-1"})
	}))
	defer srv.Close()

	p := bank.NewSandboxProvider(srv.URL, apiKey, entity.BankCodeVCB)
	ref, err := p.IssueInstruction(context.Background(), fakeInstruction("DT60-7", entity.BankCodeVCB))
	require.NoError(t, err)
	assert.Equal(t, "SANDBOX-REF-1", ref)

	assert.Equal(t, http.MethodPost, gotMethod)
	assert.Equal(t, "/instructions", gotPath)
	assert.Contains(t, gotAuth, apiKey)
	assert.Equal(t, "DT60-7", gotBody["idempotency_key"])
}

func TestSandboxProvider_QueryStatus(t *testing.T) {
	var gotMethod, gotEscapedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotEscapedPath = r.URL.EscapedPath()
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "SETTLED", "bank_ref_no": "BANKREF-1"})
	}))
	defer srv.Close()

	p := bank.NewSandboxProvider(srv.URL, "k", entity.BankCodeVCB)
	status, bankRefNo, err := p.QueryStatus(context.Background(), "REF/1")
	require.NoError(t, err)
	assert.Equal(t, http.MethodGet, gotMethod)
	assert.Equal(t, "/instructions/REF%2F1", gotEscapedPath)
	assert.Equal(t, entity.BankTxSettled, status)
	assert.Equal(t, "BANKREF-1", bankRefNo)
}

func TestSandboxProvider_ErrorDoesNotLeakAPIKey(t *testing.T) {
	const apiKey = "super-secret-sandbox-key-abc"
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer srv.Close()

	p := bank.NewSandboxProvider(srv.URL, apiKey, entity.BankCodeVCB)
	_, err := p.IssueInstruction(context.Background(), fakeInstruction("DT60-8", entity.BankCodeVCB))
	require.Error(t, err)
	assert.Contains(t, gotAuth, apiKey) // key đi qua header
	assert.False(t, strings.Contains(err.Error(), apiKey), "error must not contain API key")

	_, _, err = p.QueryStatus(context.Background(), "REF-9")
	require.Error(t, err)
	assert.False(t, strings.Contains(err.Error(), apiKey), "error must not contain API key")
}
