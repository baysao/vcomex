package cash

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// GatewayConfig cấu hình polling cho BankGatewayService.
type GatewayConfig struct {
	PollInterval    time.Duration   // khoảng cách giữa 2 lần QueryStatus
	TerminalTimeout time.Duration   // thời gian tối đa chờ terminal trước khi "in-flight" chờ resume
	BankCode        entity.BankCode // ngân hàng gateway phục vụ (config swap — VCB/BIDV/VPBank)
}

const (
	defaultPollInterval    = 500 * time.Millisecond
	defaultTerminalTimeout = 45 * time.Second
)

// DefaultGatewayConfig cấu hình mặc định (quyết định 11-01): poll 500ms, terminal timeout 45s (< 1 phút).
func DefaultGatewayConfig(bankCode entity.BankCode) GatewayConfig {
	return GatewayConfig{
		PollInterval:    defaultPollInterval,
		TerminalTimeout: defaultTerminalTimeout,
		BankCode:        bankCode,
	}
}

// BankGatewayService tự động thực thi chỉ lệnh ngân hàng sau khi DT60 được approve (EPC-08):
// issue instruction (idempotent theo key "DT60-{TransID}") → poll tới terminal → khi settle
// gạch nợ PendingWithdrawBank (optimistic lock) và post DT62/COMPLETED + BankRefNo.
// Thuần hàm synchronous (không goroutine/ticker) — restart-safe qua ResumeInFlight.
type BankGatewayService struct {
	provider    port.BankProvider
	instrRepo   port.BankInstructionRepository
	subAcctRepo port.SubAccountRepository
	cashTxRepo  port.CashTransactionRepository
	cfg         GatewayConfig
}

func NewBankGatewayService(
	provider port.BankProvider,
	instrRepo port.BankInstructionRepository,
	subAcctRepo port.SubAccountRepository,
	cashTxRepo port.CashTransactionRepository,
	cfg GatewayConfig,
) *BankGatewayService {
	return &BankGatewayService{
		provider:    provider,
		instrRepo:   instrRepo,
		subAcctRepo: subAcctRepo,
		cashTxRepo:  cashTxRepo,
		cfg:         cfg,
	}
}

// instructionKey tạo IdempotencyKey: "DT60-{TransID}" — retry/restart dùng lại instruction cũ.
func instructionKey(transID int64) string {
	return "DT60-" + strconv.FormatInt(transID, 10)
}

// ExecuteAfterApproval phát chỉ lệnh ngân hàng cho DT60 đã APPROVED và poll tới trạng thái terminal.
//
// Kết quả:
//   - Settled  → gạch nợ PendingWithdrawBank (optimistic lock) + post DT62/COMPLETED + BankRefNo (AC-1).
//   - Failed   → instruction FAILED + LastError; tx giữ APPROVED; return error (park — không đảo sổ, AC-3).
//   - Timeout  → instruction giữ SUBMITTED; tx giữ APPROVED; return error (in-flight — ResumeInFlight).
//
// Idempotent: key = "DT60-{TransID}"; guard tx.Status != COMPLETED trước khi post (AC-2).
func (s *BankGatewayService) ExecuteAfterApproval(ctx context.Context, tx *entity.CashTransaction) (*entity.CashTransaction, error) {
	if tx.Status == entity.TransStatusCompleted {
		return tx, nil // đã post DT62 — idempotent
	}
	if tx.Status != entity.TransStatusApproved {
		return nil, fmt.Errorf("bank gateway: transaction %d must be APPROVED before execution, current=%s", tx.TransID, tx.Status)
	}

	key := instructionKey(tx.TransID)

	// 1. Nạp instruction theo IdempotencyKey — chưa có thì tạo mới (Pending)
	instr, err := s.instrRepo.FindByIdempotencyKey(ctx, key)
	if err != nil && !errors.Is(err, entity.ErrInstructionNotFound) {
		return nil, fmt.Errorf("bank gateway: load instruction %s: %w", key, err)
	}
	if instr == nil {
		instr = &entity.BankInstruction{
			IdempotencyKey:     key,
			CashTransID:        tx.TransID,
			SubAccountNo:       tx.SubAccountNo,
			Amount:             tx.Amount,
			BankCode:           s.cfg.BankCode,
			BeneficiaryAccount: tx.BeneficiaryAccount,
			BeneficiaryBank:    tx.BeneficiaryBank,
			BeneficiaryName:    tx.BeneficiaryName,
			Status:             entity.BankTxPending,
		}
		if err := s.instrRepo.Save(ctx, instr); err != nil && !errors.Is(err, entity.ErrInstructionExists) {
			return nil, fmt.Errorf("bank gateway: save instruction %s: %w", key, err)
		}
	}

	// 2. Issue nếu chưa có ProviderRef (idempotent — retry/restart dùng lại ref cũ, không nhân bản)
	if instr.ProviderRef == nil || *instr.ProviderRef == "" {
		ref, err := s.provider.IssueInstruction(ctx, instr)
		if err != nil {
			instr.LastError = err.Error()
			instr.Attempts++
			_ = s.instrRepo.Update(ctx, instr)
			return nil, fmt.Errorf("bank gateway: issue instruction %s: %w", key, err)
		}
		instr.ProviderRef = &ref
		instr.Status = entity.BankTxSubmitted
		now := time.Now()
		instr.SubmittedAt = &now
		instr.Attempts++
		if err := s.instrRepo.Update(ctx, instr); err != nil {
			return nil, fmt.Errorf("bank gateway: persist instruction %s: %w", key, err)
		}
	}

	// 3. Poll tới terminal hoặc hết TerminalTimeout (timeout → in-flight, chờ ResumeInFlight)
	interval := s.cfg.PollInterval
	if interval <= 0 {
		interval = defaultPollInterval
	}
	timeout := s.cfg.TerminalTimeout
	if timeout <= 0 {
		timeout = defaultTerminalTimeout
	}
	deadline := time.Now().Add(timeout)

	for {
		status, bankRefNo, err := s.provider.QueryStatus(ctx, *instr.ProviderRef)
		if err != nil {
			instr.LastError = err.Error()
			instr.Attempts++
			_ = s.instrRepo.Update(ctx, instr)
			if time.Now().After(deadline) {
				return nil, fmt.Errorf("bank gateway: query instruction %s error within %s: %w", key, timeout, err)
			}
			time.Sleep(interval)
			continue
		}

		switch status {
		case entity.BankTxSettled:
			return s.postSettled(ctx, tx, instr, bankRefNo)
		case entity.BankTxFailed:
			instr.Status = entity.BankTxFailed
			instr.LastError = "bank reported FAILED for instruction"
			instr.Attempts++
			_ = s.instrRepo.Update(ctx, instr)
			// Park: tx giữ APPROVED, tiền vẫn PendingWithdrawBank — không auto-reversal (AC-3)
			return nil, fmt.Errorf("bank gateway: instruction %s FAILED by bank (parked — manual intervention)", key)
		default: // SUBMITTED / PENDING — tiếp tục poll
		}

		if time.Now().After(deadline) {
			// In-flight: instruction vẫn SUBMITTED, tx APPROVED — ResumeInFlight poll tiếp (AC-4)
			return nil, fmt.Errorf("bank gateway: instruction %s not terminal within %s (in-flight — ResumeInFlight)", key, timeout)
		}
		time.Sleep(interval)
	}
}

// postSettled gạch nợ PendingWithdrawBank + post DT62/COMPLETED — exactly-once nhờ guard.
func (s *BankGatewayService) postSettled(ctx context.Context, tx *entity.CashTransaction, instr *entity.BankInstruction, bankRefNo string) (*entity.CashTransaction, error) {
	// Guard: nạp lại tx từ repo — đã COMPLETED (poll trùng/restart) thì không post thêm
	fresh, err := s.cashTxRepo.FindByID(ctx, tx.TransID)
	if err != nil {
		return nil, fmt.Errorf("bank gateway: reload transaction %d: %w", tx.TransID, err)
	}
	if fresh.Status == entity.TransStatusCompleted {
		return fresh, nil
	}

	// Gạch nợ PendingWithdrawBank với optimistic locking (Rule #3)
	sub, err := s.subAcctRepo.FindBySubAccountNo(ctx, fresh.SubAccountNo)
	if err != nil {
		return nil, fmt.Errorf("bank gateway: load sub-account %s: %w", fresh.SubAccountNo, err)
	}
	expectedVersion := sub.VersionID
	if err := sub.ConfirmWithdrawBank(fresh.Amount); err != nil {
		return nil, fmt.Errorf("bank gateway: confirm withdraw bank: %w", err)
	}
	if err := s.subAcctRepo.UpdateBalanceWithVersion(ctx, sub, expectedVersion); err != nil {
		return nil, fmt.Errorf("bank gateway: optimistic lock update sub-account: %w", err)
	}

	// Post DT62
	now := time.Now()
	fresh.TransCode = entity.TransCodeDT62
	fresh.Status = entity.TransStatusCompleted
	fresh.BankRefNo = &bankRefNo
	if err := s.cashTxRepo.Save(ctx, fresh); err != nil {
		return nil, fmt.Errorf("bank gateway: save transaction DT62: %w", err)
	}

	// Đánh dấu instruction SETTLED sau khi sổ cái đã post (11-03 đối soát Settled ↔ DT62)
	instr.Status = entity.BankTxSettled
	instr.BankRefNo = &bankRefNo
	instr.SettledAt = &now
	if err := s.instrRepo.Update(ctx, instr); err != nil {
		return nil, fmt.Errorf("bank gateway: persist instruction settled: %w", err)
	}

	return fresh, nil
}

// ResumeInFlight poll tiếp các instruction đang SUBMITTED (restart-safe — exactly-once nhờ guard ở postSettled).
func (s *BankGatewayService) ResumeInFlight(ctx context.Context) (int, error) {
	inflight, err := s.instrRepo.FindByStatus(ctx, entity.BankTxSubmitted)
	if err != nil {
		return 0, fmt.Errorf("bank gateway: list in-flight instructions: %w", err)
	}
	resumed := 0
	for _, instr := range inflight {
		tx, err := s.cashTxRepo.FindByID(ctx, instr.CashTransID)
		if err != nil {
			continue // tx thiếu — không chặn resume hàng loạt
		}
		if tx.Status == entity.TransStatusCompleted {
			continue // đã post — trường hợp này do đối soát 11-03 tự heal
		}
		if _, err := s.ExecuteAfterApproval(ctx, tx); err != nil {
			continue // FAILED/timeout — park, không tính resumed
		}
		resumed++
	}
	return resumed, nil
}
