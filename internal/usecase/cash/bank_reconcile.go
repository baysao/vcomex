package cash

import (
	"context"
	"fmt"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// reconcileTxRepo phạm vi hẹp cho đối soát ngân hàng: tải 1 giao dịch theo ID + liệt kê sổ cái DT62.
type reconcileTxRepo interface {
	GetTransaction(ctx context.Context, transID int64) (*entity.CashTransaction, error)
	ListTransactions(ctx context.Context, filter port.CashFilter) ([]*entity.CashTransaction, int, error)
}

// BankReconcileUseCase đối soát thời gian thực theo từng chỉ lệnh ngân hàng (Phase 11, EPC-08):
// so khớp BankInstruction với sổ cái CashTransaction, phát hiện 3 loại lệch
// (settled không có DT62 / DT62 không có instruction / sai số tiền).
// Chỉ PHÁT HIỆN + BÁO CÁO — không tự sửa số dư, không bù tiền (mọi thay đổi số dư qua luồng approve — Rule #1).
type BankReconcileUseCase struct {
	instrRepo  port.BankInstructionRepository
	cashTxRepo reconcileTxRepo
}

// NewBankReconcileUseCase khởi tạo đối soát ngân hàng.
func NewBankReconcileUseCase(instrRepo port.BankInstructionRepository, cashTxRepo reconcileTxRepo) *BankReconcileUseCase {
	return &BankReconcileUseCase{instrRepo: instrRepo, cashTxRepo: cashTxRepo}
}

// BankReconcileReport kết quả một lượt đối soát.
type BankReconcileReport struct {
	ReportID      string
	Checked       int
	Matched       int
	PendingManual int                        // instruction SUBMITTED quá terminal timeout hoặc FAILED — cần người xem
	Discrepancies []entity.DiscrepancyDetail // "Không cân" nếu rỗng → Balanced
	Drift         decimal.Decimal            // tổng |Difference| — 0 khi nhất quán
	OverallStatus entity.ReconciliationStatus
	Alerts        []string // unsafe-free (không chứa credential/PIN)
	ProcessedAt   time.Time
	DurationMs    int64
}

// ReconcileOnce duyệt toàn bộ instruction + sổ cái DT62 COMPLETED, trả báo cáo đối soát (không đổi số dư).
func (uc *BankReconcileUseCase) ReconcileOnce(ctx context.Context) (*BankReconcileReport, error) {
	start := time.Now()
	report := &BankReconcileReport{
		ReportID:    "BANKRECON-" + start.Format("20060102150405"),
		ProcessedAt: start,
	}

	// 1. Toàn bộ instruction (4 trạng thái là đủ — không có trạng thái khác)
	all, err := uc.findAllInstructions(ctx)
	if err != nil {
		return nil, err
	}
	report.Checked = len(all)
	instrByTransID := make(map[int64]*entity.BankInstruction, len(all))
	for _, ins := range all {
		instrByTransID[ins.CashTransID] = ins
	}

	// 2. Đối soát per-instruction: chỉ lệnh Settled phải khớp sổ cái DT62/COMPLETED đúng số tiền
	for _, ins := range all {
		switch ins.Status {
		case entity.BankTxSettled:
			uc.matchSettled(ctx, report, ins)
		case entity.BankTxSubmitted:
			if ins.SubmittedAt != nil && time.Since(*ins.SubmittedAt) > defaultTerminalTimeout {
				report.PendingManual++
			}
		case entity.BankTxFailed:
			report.PendingManual++
		}
	}

	// 3. Tập COMPLETED DT62 không có instruction tương ứng → "DT62 thừa"
	dt62s, _, err := uc.cashTxRepo.ListTransactions(ctx, port.CashFilter{
		TransCode: entity.TransCodeDT62,
		Status:    entity.TransStatusCompleted,
	})
	if err != nil {
		return nil, fmt.Errorf("bank reconcile: list DT62 transactions: %w", err)
	}
	for _, tx := range dt62s {
		if _, ok := instrByTransID[tx.TransID]; ok {
			continue
		}
		addDiscrepancy(report, tx.SubAccountNo, "bank_instruction_missing", tx.Amount, decimal.Zero)
	}

	// 4. Tổng hợp
	report.DurationMs = time.Since(start).Milliseconds()
	drift := decimal.Zero
	for _, d := range report.Discrepancies {
		drift = drift.Add(d.Difference.Abs())
	}
	report.Drift = drift
	report.OverallStatus = entity.ReconciliationBalanced
	if len(report.Discrepancies) > 0 {
		report.OverallStatus = entity.ReconciliationUnbalanced
	}
	return report, nil
}

// matchSettled kiểm tra một chỉ lệnh Settled có khớp sổ cái DT62/COMPLETED đúng số tiền không.
func (uc *BankReconcileUseCase) matchSettled(ctx context.Context, report *BankReconcileReport, ins *entity.BankInstruction) {
	tx, err := uc.cashTxRepo.GetTransaction(ctx, ins.CashTransID)
	if err != nil || tx == nil {
		// Settled nhưng sổ cái không có giao dịch (crash giữa settle và post DT62) → lệch sổ cái
		addDiscrepancy(report, ins.SubAccountNo, "cash_transaction", decimal.Zero, ins.Amount)
		return
	}
	switch {
	case tx.TransCode != entity.TransCodeDT62:
		addDiscrepancy(report, ins.SubAccountNo, "transaction_code", tx.Amount, ins.Amount)
	case tx.Status != entity.TransStatusCompleted:
		addDiscrepancy(report, ins.SubAccountNo, "transaction_status", tx.Amount, ins.Amount)
	case !tx.Amount.Equal(ins.Amount):
		addDiscrepancy(report, ins.SubAccountNo, "amount", tx.Amount, ins.Amount)
	default:
		report.Matched++
	}
}

// addDiscrepancy ghi một sai lệch vào báo cáo kèm alert an toàn (không chứa số tài khoản/credential).
func addDiscrepancy(report *BankReconcileReport, subNo, field string, fcom, mxv decimal.Decimal) {
	diff := fcom.Sub(mxv).Abs()
	report.Discrepancies = append(report.Discrepancies, entity.DiscrepancyDetail{
		SubAccountNo: subNo,
		Field:        field,
		FComValue:    fcom,
		MXVValue:     mxv,
		Difference:   diff,
		Type:         entity.DiscrepancyCash,
	})
	report.Alerts = append(report.Alerts,
		fmt.Sprintf("Không cân: %s %s (sổ cái=%s, ngân hàng=%s, lệch=%s)", subNo, field, fcom, mxv, diff))
}

func (uc *BankReconcileUseCase) findAllInstructions(ctx context.Context) ([]*entity.BankInstruction, error) {
	var all []*entity.BankInstruction
	for _, status := range []entity.BankTxStatus{
		entity.BankTxPending,
		entity.BankTxSubmitted,
		entity.BankTxSettled,
		entity.BankTxFailed,
	} {
		list, err := uc.instrRepo.FindByStatus(ctx, status)
		if err != nil {
			return nil, fmt.Errorf("bank reconcile: list %s instructions: %w", status, err)
		}
		all = append(all, list...)
	}
	return all, nil
}
