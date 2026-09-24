package cash

import (
	"context"
	"fmt"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// InitiateDepositMXVInput tham số lập yêu cầu nộp ký quỹ MXV (DT02)
type InitiateDepositMXVInput struct {
	TransID      int64
	SubAccountNo string
	Amount       decimal.Decimal
	MakerID      string
	Description  string
}

// ApproveDepositMXVInput tham số phê duyệt nộp ký quỹ MXV (DT04)
type ApproveDepositMXVInput struct {
	TransID   int64
	CheckerID string
}

// RejectDepositMXVInput tham số từ chối nộp ký quỹ MXV (DT03)
type RejectDepositMXVInput struct {
	TransID      int64
	CheckerID    string
	RejectReason string
}

// DepositMXVUseCase điều phối quy trình nộp tiền ký quỹ lên Sở MXV với Maker-Checker 2 cấp
type DepositMXVUseCase struct {
	subAccountRepo port.SubAccountRepository
	cashTxRepo     port.CashTransactionRepository
}

// NewDepositMXVUseCase khởi tạo DepositMXVUseCase
func NewDepositMXVUseCase(
	subAccountRepo port.SubAccountRepository,
	cashTxRepo port.CashTransactionRepository,
) *DepositMXVUseCase {
	return &DepositMXVUseCase{
		subAccountRepo: subAccountRepo,
		cashTxRepo:     cashTxRepo,
	}
}

// InitiateDeposit lập yêu cầu chuyển tiền từ TVKD sang chờ nộp ký quỹ MXV (DT02)
func (uc *DepositMXVUseCase) InitiateDeposit(ctx context.Context, input InitiateDepositMXVInput) (*entity.CashTransaction, error) {
	if !input.Amount.IsPositive() {
		return nil, fmt.Errorf("%w: amount=%s", entity.ErrInvalidAmount, input.Amount)
	}

	subAccount, err := uc.subAccountRepo.FindBySubAccountNo(ctx, input.SubAccountNo)
	if err != nil {
		return nil, fmt.Errorf("lookup sub-account %s: %w", input.SubAccountNo, err)
	}

	expectedVersion := subAccount.VersionID
	beforeBalance := subAccount.CashBalanceTVKD

	// 1. Chuyển tiền từ TVKD sang PendingDepositMXV trên entity
	if err := subAccount.TransferToPendingMXV(input.Amount); err != nil {
		return nil, fmt.Errorf("transfer to pending mxv: %w", err)
	}

	// 2. Cập nhật số dư với Optimistic Locking
	if err := uc.subAccountRepo.UpdateBalanceWithVersion(ctx, subAccount, expectedVersion); err != nil {
		return nil, fmt.Errorf("optimistic lock update failed: %w", err)
	}

	transID := input.TransID
	if transID == 0 {
		transID = time.Now().UnixNano()
	}

	now := time.Now()
	cashTx := &entity.CashTransaction{
		TransID:       transID,
		SubAccountNo:  input.SubAccountNo,
		TransCode:     entity.TransCodeDT02,
		Status:        entity.TransStatusPendingApproval,
		Amount:        input.Amount,
		FeeAmount:     decimal.Zero,
		BeforeBalance: beforeBalance,
		AfterBalance:  subAccount.CashBalanceTVKD,
		MakerID:       input.MakerID,
		Description:   input.Description,
		CreatedAt:     now,
	}

	if err := uc.cashTxRepo.Save(ctx, cashTx); err != nil {
		return nil, fmt.Errorf("save cash transaction: %w", err)
	}

	return cashTx, nil
}

// ApproveDeposit cán bộ Backoffice Checker phê duyệt nộp ký quỹ thành công (DT04)
func (uc *DepositMXVUseCase) ApproveDeposit(ctx context.Context, input ApproveDepositMXVInput) (*entity.CashTransaction, error) {
	tx, err := uc.cashTxRepo.FindByID(ctx, input.TransID)
	if err != nil {
		return nil, fmt.Errorf("find cash transaction %d: %w", input.TransID, err)
	}

	if tx.Status != entity.TransStatusPendingApproval {
		return nil, fmt.Errorf("transaction %d is not pending approval, current status=%s", input.TransID, tx.Status)
	}

	// Nguyên tắc Maker-Checker: Người tạo không được tự duyệt
	if tx.MakerID == input.CheckerID {
		return nil, entity.ErrUnauthorizedChecker
	}

	subAccount, err := uc.subAccountRepo.FindBySubAccountNo(ctx, tx.SubAccountNo)
	if err != nil {
		return nil, fmt.Errorf("lookup sub-account %s: %w", tx.SubAccountNo, err)
	}

	expectedVersion := subAccount.VersionID

	// Xác nhận hoàn tất nộp ký quỹ: PendingDepositMXV -> CashBalanceMXV
	if err := subAccount.ConfirmDepositMXV(tx.Amount); err != nil {
		return nil, fmt.Errorf("confirm deposit mxv on entity: %w", err)
	}

	if err := uc.subAccountRepo.UpdateBalanceWithVersion(ctx, subAccount, expectedVersion); err != nil {
		return nil, fmt.Errorf("optimistic lock update failed: %w", err)
	}

	now := time.Now()
	tx.TransCode = entity.TransCodeDT04
	tx.Status = entity.TransStatusCompleted
	tx.CheckerID = &input.CheckerID
	tx.ApprovedAt = &now

	if err := uc.cashTxRepo.Save(ctx, tx); err != nil {
		return nil, fmt.Errorf("update cash transaction: %w", err)
	}

	return tx, nil
}

// RejectDeposit cán bộ Backoffice Checker từ chối nộp ký quỹ, hoàn trả tiền về TVKD (DT03)
func (uc *DepositMXVUseCase) RejectDeposit(ctx context.Context, input RejectDepositMXVInput) (*entity.CashTransaction, error) {
	tx, err := uc.cashTxRepo.FindByID(ctx, input.TransID)
	if err != nil {
		return nil, fmt.Errorf("find cash transaction %d: %w", input.TransID, err)
	}

	if tx.Status != entity.TransStatusPendingApproval {
		return nil, fmt.Errorf("transaction %d is not pending approval, current status=%s", input.TransID, tx.Status)
	}

	if tx.MakerID == input.CheckerID {
		return nil, entity.ErrUnauthorizedChecker
	}

	subAccount, err := uc.subAccountRepo.FindBySubAccountNo(ctx, tx.SubAccountNo)
	if err != nil {
		return nil, fmt.Errorf("lookup sub-account %s: %w", tx.SubAccountNo, err)
	}

	expectedVersion := subAccount.VersionID

	// Từ chối nộp ký quỹ: Hoàn lại tiền từ PendingDepositMXV -> CashBalanceTVKD
	if err := subAccount.RejectDepositMXV(tx.Amount); err != nil {
		return nil, fmt.Errorf("reject deposit mxv on entity: %w", err)
	}

	if err := uc.subAccountRepo.UpdateBalanceWithVersion(ctx, subAccount, expectedVersion); err != nil {
		return nil, fmt.Errorf("optimistic lock update failed: %w", err)
	}

	tx.TransCode = entity.TransCodeDT03
	tx.Status = entity.TransStatusRejected
	tx.CheckerID = &input.CheckerID
	if input.RejectReason != "" {
		tx.Description = fmt.Sprintf("Rejected by %s: %s", input.CheckerID, input.RejectReason)
	}

	if err := uc.cashTxRepo.Save(ctx, tx); err != nil {
		return nil, fmt.Errorf("update cash transaction: %w", err)
	}

	return tx, nil
}
