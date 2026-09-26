package bank

import (
	"context"
	"fmt"
	"sync"

	"fcom-trading-platform/internal/domain/entity"
)

// fakeOutcome trạng thái trả về theo provider ref (deterministic cho test).
type fakeOutcome struct {
	status      entity.BankTxStatus
	bankRefNo   string
	settleAfter int // số lượt QueryStatus trả SUBMITTED trước khi SETTLED (mô phỏng poll nhiều vòng)
}

// FakeProvider implement BankProvider xác định (deterministic) — mẫu fake-provider như Testnet MXV.
// Một instance gắn một BankCode: đổi ngân hàng (VCB/BIDV/VPBank) là config swap.
type FakeProvider struct {
	mu       sync.Mutex
	bankCode entity.BankCode
	refByKey map[string]string       // IdempotencyKey -> ProviderRef (idempotent, không nhân bản)
	outcomes map[string]*fakeOutcome // ProviderRef -> outcome
	failNext int
}

func NewFakeProvider(bankCode entity.BankCode) *FakeProvider {
	return &FakeProvider{
		bankCode: bankCode,
		refByKey: make(map[string]string),
		outcomes: make(map[string]*fakeOutcome),
	}
}

// IssueInstruction trả ref deterministic "FAKE-{IdempotencyKey}"; cùng IdempotencyKey → cùng ref
// (idempotent, không nhân bản chỉ lệnh). Mỗi lần issue — kể cả re-issue cùng key sau FAILED/retry —
// là một lần "nộp chỉ lệnh" mới: outcome được dựng lại; failNext mô phỏng lỗi mạng tạm thời khi nộp
// (retry lần sau nhận outcome mới → có thể phục hồi, đừng nhân bản chỉ lệnh).
func (p *FakeProvider) IssueInstruction(ctx context.Context, instruction *entity.BankInstruction) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if instruction.BankCode != p.bankCode {
		return "", fmt.Errorf("fake provider bank code %s does not match instruction bank code %s", p.bankCode, instruction.BankCode)
	}

	ref, exists := p.refByKey[instruction.IdempotencyKey]
	if !exists {
		ref = "FAKE-" + instruction.IdempotencyKey
		p.refByKey[instruction.IdempotencyKey] = ref
	}

	outcome := &fakeOutcome{status: entity.BankTxSettled, bankRefNo: "BANKREF-" + ref}
	if p.failNext > 0 {
		p.failNext--
		outcome.status = entity.BankTxFailed
	}
	p.outcomes[ref] = outcome
	return ref, nil
}

// QueryStatus replay outcome theo cấu hình (settle ngay / sau n poll / fail).
func (p *FakeProvider) QueryStatus(ctx context.Context, providerRef string) (entity.BankTxStatus, string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	outcome, exists := p.outcomes[providerRef]
	if !exists {
		return "", "", fmt.Errorf("fake provider: unknown provider ref %q", providerRef)
	}
	if outcome.settleAfter > 0 {
		outcome.settleAfter--
		return entity.BankTxSubmitted, "", nil
	}
	switch outcome.status {
	case entity.BankTxSettled:
		return entity.BankTxSettled, outcome.bankRefNo, nil
	case entity.BankTxFailed:
		return entity.BankTxFailed, "", nil
	default:
		return entity.BankTxSubmitted, "", nil
	}
}

// SetOutcome cấu hình trạng thái trả về cho một provider ref cụ thể (test).
func (p *FakeProvider) SetOutcome(providerRef string, status entity.BankTxStatus) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.outcomes[providerRef] = &fakeOutcome{status: status, bankRefNo: "BANKREF-" + providerRef}
}

// SettleAfter cấu hình chỉ lệnh settle sau n lượt poll (mô phỏng ngân hàng xử lý nhiều vòng).
func (p *FakeProvider) SettleAfter(providerRef string, n int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.outcomes[providerRef] = &fakeOutcome{status: entity.BankTxSettled, bankRefNo: "BANKREF-" + providerRef, settleAfter: n}
}

// FailNext khiến n chỉ lệnh tiếp theo được Issue trả về FAILED (mô phỏng thất bại tạm thời).
func (p *FakeProvider) FailNext(n int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.failNext = n
}

// BankCode trả về mã ngân hàng mà instance này đang phục vụ.
func (p *FakeProvider) BankCode() entity.BankCode {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.bankCode
}
