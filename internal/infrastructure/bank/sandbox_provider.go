package bank

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
)

const sandboxHTTPTimeout = 5 * time.Second

type instructionRequest struct {
	IdempotencyKey     string          `json:"idempotency_key"`
	CashTransID        int64           `json:"cash_trans_id"`
	SubAccountNo       string          `json:"sub_account_no"`
	Amount             decimal.Decimal `json:"amount"`
	BankCode           entity.BankCode `json:"bank_code"`
	BeneficiaryAccount string          `json:"beneficiary_account"`
	BeneficiaryBank    string          `json:"beneficiary_bank"`
	BeneficiaryName    string          `json:"beneficiary_name"`
}

type instructionResponse struct {
	ProviderRef string `json:"provider_ref"`
}

type statusResponse struct {
	Status    string `json:"status"`
	BankRefNo string `json:"bank_ref_no"`
}

// SandboxProvider HTTP client có cấu hình (BaseURL + APIKey từ env/config).
// KHÔNG credential thật; KHÔNG BAO GIỜ log API key (Rule #6) — lỗi chỉ chứa path + status code.
type SandboxProvider struct {
	BaseURL  string
	APIKey   string
	BankCode entity.BankCode
	client   *http.Client
}

func NewSandboxProvider(baseURL, apiKey string, bankCode entity.BankCode) *SandboxProvider {
	return &SandboxProvider{
		BaseURL:  baseURL,
		APIKey:   apiKey,
		BankCode: bankCode,
		client:   &http.Client{Timeout: sandboxHTTPTimeout},
	}
}

// IssueInstruction thực hiện POST {BaseURL}/instructions với Authorization Bearer (API key).
func (p *SandboxProvider) IssueInstruction(ctx context.Context, instruction *entity.BankInstruction) (string, error) {
	if instruction.BankCode != p.BankCode {
		return "", fmt.Errorf("sandbox provider bank code %s does not match instruction bank code %s", p.BankCode, instruction.BankCode)
	}

	body, err := json.Marshal(instructionRequest{
		IdempotencyKey:     instruction.IdempotencyKey,
		CashTransID:        instruction.CashTransID,
		SubAccountNo:       instruction.SubAccountNo,
		Amount:             instruction.Amount,
		BankCode:           instruction.BankCode,
		BeneficiaryAccount: instruction.BeneficiaryAccount,
		BeneficiaryBank:    instruction.BeneficiaryBank,
		BeneficiaryName:    instruction.BeneficiaryName,
	})
	if err != nil {
		return "", fmt.Errorf("sandbox bank: marshal instruction: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(p.BaseURL, "/")+"/instructions", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("sandbox bank: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.APIKey)

	resp, err := p.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("sandbox bank: POST /instructions: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("sandbox bank: POST /instructions -> status %d", resp.StatusCode)
	}

	var out instructionResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", fmt.Errorf("sandbox bank: decode instruction response: %w", err)
	}
	if out.ProviderRef == "" {
		return "", fmt.Errorf("sandbox bank: empty provider_ref in response")
	}
	return out.ProviderRef, nil
}

// QueryStatus thực hiện GET {BaseURL}/instructions/{providerRef}.
func (p *SandboxProvider) QueryStatus(ctx context.Context, providerRef string) (entity.BankTxStatus, string, error) {
	path := "/instructions/" + url.PathEscape(providerRef)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(p.BaseURL, "/")+path, nil)
	if err != nil {
		return "", "", fmt.Errorf("sandbox bank: build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+p.APIKey)

	resp, err := p.client.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("sandbox bank: GET %s: %w", path, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("sandbox bank: GET %s -> status %d", path, resp.StatusCode)
	}

	var out statusResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", "", fmt.Errorf("sandbox bank: decode status response: %w", err)
	}
	status := entity.BankTxStatus(out.Status)
	if !isValidBankTxStatus(status) {
		return "", "", fmt.Errorf("sandbox bank: unknown status %q", out.Status)
	}
	return status, out.BankRefNo, nil
}

func isValidBankTxStatus(s entity.BankTxStatus) bool {
	switch s {
	case entity.BankTxPending, entity.BankTxSubmitted, entity.BankTxSettled, entity.BankTxFailed:
		return true
	}
	return false
}
