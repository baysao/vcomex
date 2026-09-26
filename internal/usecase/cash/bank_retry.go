package cash

import (
	"context"
	"fmt"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// RetryConfig cấu hình retry engine: exponential backoff có giới hạn — không lặp vô hạn.
type RetryConfig struct {
	BaseDelay   time.Duration
	MaxDelay    time.Duration
	MaxAttempts int
}

const (
	defaultRetryBaseDelay = 500 * time.Millisecond
	defaultRetryMaxDelay  = 5 * time.Second
	defaultRetryMaxAtt    = 5
)

// DefaultRetryConfig backoff 500ms → 1s → 2s → 4s → cap 5s, tối đa 5 lần thử (quyết định 11-03).
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		BaseDelay:   defaultRetryBaseDelay,
		MaxDelay:    defaultRetryMaxDelay,
		MaxAttempts: defaultRetryMaxAtt,
	}
}

// errParkedMaxAttempts sentinel đánh dấu instruction đã park terminal do quá số lần retry —
// RetryStuck lượt sau bỏ qua (không lặp vô hạn, không retry chỉ lệnh đã park).
const errParkedMaxAttempts = "max retry attempts exceeded — parked (manual intervention)"

// BankRetryUseCase retry chỉ lệnh kẹt/thất bại tạm thời với backoff idempotent:
// re-issue cùng IdempotencyKey (provider trả lại ref cũ — không nhân bản chỉ lệnh), poll bằng code path
// của BankGatewayService (guard exactly-once của postSettled 11-02). Quá MaxAttempts → FAILED (park).
//
// Phân biệt "tạm thời" vs "terminal": gateway 11-02 ghi text cố định cho FAILED nên không thể phân biệt
// qua LastError; 11-03 chọn cơ chế ATTEMPT-BOUNDED + park-sentinel — mọi instruction FAILED / PENDING-lỗi
// được retry tối đa MaxAttempts rồi park vĩnh viễn (sentinel), đảm bảo không retry tuần hoàn.
type BankRetryUseCase struct {
	instrRepo  port.BankInstructionRepository
	cashTxRepo port.CashTransactionRepository
	gateway    *BankGatewayService
	provider   port.BankProvider
	cfg        RetryConfig
}

// NewBankRetryUseCase khởi tạo retry engine.
func NewBankRetryUseCase(
	instrRepo port.BankInstructionRepository,
	cashTxRepo port.CashTransactionRepository,
	gateway *BankGatewayService,
	provider port.BankProvider,
	cfg RetryConfig,
) *BankRetryUseCase {
	return &BankRetryUseCase{
		instrRepo:  instrRepo,
		cashTxRepo: cashTxRepo,
		gateway:    gateway,
		provider:   provider,
		cfg:        cfg,
	}
}

// RetryResult kết quả một lượt RetryStuck.
type RetryResult struct {
	Scanned  int
	Settled  int
	Attempts int
	Parked   int
	Skipped  int
}

// RetryStuck retry các instruction có thể phục hồi:
//   - SUBMITTED quá terminal timeout (đang in-flight, chưa settle) — poll tiếp qua gateway;
//   - FAILED (chưa park) / PENDING có LastError (nộp lỗi tạm) — reset về PENDING rồi re-issue cùng key.
//
// Mỗi lần settle đi qua guard exactly-once của postSettled (11-02) — không double-post khi restart/retry.
func (uc *BankRetryUseCase) RetryStuck(ctx context.Context) (*RetryResult, error) {
	candidates, err := uc.stuckCandidates(ctx)
	if err != nil {
		return nil, err
	}
	res := &RetryResult{Scanned: len(candidates)}

	for _, instr := range candidates {
		tx, err := uc.cashTxRepo.FindByID(ctx, instr.CashTransID)
		if err != nil {
			res.Skipped++
			continue
		}
		if tx.Status != entity.TransStatusApproved {
			res.Skipped++ // chưa APPROVED hoặc đã COMPLETED → không phải việc của retry
			continue
		}

		settled := false
		for attempt := 1; attempt <= uc.cfg.MaxAttempts; attempt++ {
			if instr.Status == entity.BankTxFailed || instr.Status == entity.BankTxPending {
				// Nộp lại từ đầu (lỗi tạm thời): cùng IdempotencyKey → provider trả ref cũ, không nhân bản
				instr.Status = entity.BankTxPending
				instr.ProviderRef = nil
				instr.LastError = ""
				if err := uc.instrRepo.Update(ctx, instr); err != nil {
					break
				}
			}

			doneTx, execErr := uc.gateway.ExecuteAfterApproval(ctx, tx)
			res.Attempts++
			if execErr == nil && doneTx != nil && doneTx.Status == entity.TransStatusCompleted {
				settled = true
				res.Settled++
				break
			}

			if attempt < uc.cfg.MaxAttempts {
				time.Sleep(uc.backoffDelay(attempt))
			}
		}
		if !settled {
			uc.park(ctx, instr)
			res.Parked++
		}
	}
	return res, nil
}

// stuckCandidates tập hợp instruction cần retry (SUBMITTED quá hạn + FAILED chưa park + PENDING từng lỗi).
func (uc *BankRetryUseCase) stuckCandidates(ctx context.Context) ([]*entity.BankInstruction, error) {
	var out []*entity.BankInstruction

	submitted, err := uc.instrRepo.FindByStatus(ctx, entity.BankTxSubmitted)
	if err != nil {
		return nil, fmt.Errorf("bank retry: list SUBMITTED instructions: %w", err)
	}
	for _, ins := range submitted {
		if ins.SubmittedAt != nil && time.Since(*ins.SubmittedAt) > uc.gateway.cfg.TerminalTimeout {
			out = append(out, ins) // quá terminal timeout chưa settle — poll tiếp
		}
	}

	failed, err := uc.instrRepo.FindByStatus(ctx, entity.BankTxFailed)
	if err != nil {
		return nil, fmt.Errorf("bank retry: list FAILED instructions: %w", err)
	}
	for _, ins := range failed {
		if ins.LastError == errParkedMaxAttempts {
			continue // đã park terminal — không retry (decision #3)
		}
		out = append(out, ins)
	}

	pending, err := uc.instrRepo.FindByStatus(ctx, entity.BankTxPending)
	if err != nil {
		return nil, fmt.Errorf("bank retry: list PENDING instructions: %w", err)
	}
	for _, ins := range pending {
		if ins.LastError == "" {
			continue // instruction mới chưa từng nộp — không phải "kẹt"
		}
		out = append(out, ins) // nộp chỉ lệnh lỗi (issue error) — retry
	}
	return out, nil
}

// backoffDelay exponential: BaseDelay * 2^(attempt-1), cap MaxDelay (500ms → 1s → 2s → 4s → cap 5s).
func (uc *BankRetryUseCase) backoffDelay(attempt int) time.Duration {
	base := uc.cfg.BaseDelay
	if base <= 0 {
		base = defaultRetryBaseDelay
	}
	max := uc.cfg.MaxDelay
	if max <= 0 {
		max = defaultRetryMaxDelay
	}
	d := base * time.Duration(1<<(attempt-1))
	if d > max {
		d = max
	}
	return d
}

// park chuyển instruction về FAILED terminal với sentinel — chờ can thiệp thủ công, không lặp vô hạn.
func (uc *BankRetryUseCase) park(ctx context.Context, instr *entity.BankInstruction) {
	instr.Status = entity.BankTxFailed
	instr.LastError = errParkedMaxAttempts
	_ = uc.instrRepo.Update(ctx, instr)
}

// AutomationStats chỉ số tự động hóa ngân hàng: AutoSettled / Total > 98% (exit criteria Phase 11).
type AutomationStats struct {
	Total              int
	AutoSettled        int
	ManualIntervention int // FAILED — cần can thiệp thủ công
}

// AutomationRate tỷ lệ tự động hóa = AutoSettled / Total; Total = 0 → 1 (quy ước: không có chỉ lệnh → 100%).
func (s AutomationStats) AutomationRate() decimal.Decimal {
	if s.Total == 0 {
		return decimal.NewFromInt(1)
	}
	return decimal.NewFromInt(int64(s.AutoSettled)).Div(decimal.NewFromInt(int64(s.Total)))
}

// CollectAutomationStats đếm từ instruction repo: Settled → AutoSettled, Failed → ManualIntervention.
func (uc *BankRetryUseCase) CollectAutomationStats(ctx context.Context) (*AutomationStats, error) {
	settled, err := uc.instrRepo.FindByStatus(ctx, entity.BankTxSettled)
	if err != nil {
		return nil, fmt.Errorf("bank retry: stats settled: %w", err)
	}
	failed, err := uc.instrRepo.FindByStatus(ctx, entity.BankTxFailed)
	if err != nil {
		return nil, fmt.Errorf("bank retry: stats failed: %w", err)
	}
	submitted, err := uc.instrRepo.FindByStatus(ctx, entity.BankTxSubmitted)
	if err != nil {
		return nil, fmt.Errorf("bank retry: stats submitted: %w", err)
	}
	pending, err := uc.instrRepo.FindByStatus(ctx, entity.BankTxPending)
	if err != nil {
		return nil, fmt.Errorf("bank retry: stats pending: %w", err)
	}
	return &AutomationStats{
		Total:              len(settled) + len(failed) + len(submitted) + len(pending),
		AutoSettled:        len(settled),
		ManualIntervention: len(failed),
	}, nil
}
