package cash

import (
	"context"
	"fmt"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/usecase/margin"
)

// InitiateWithdrawMXVInput tham số lập yêu cầu rút ký quỹ từ MXV về TVKD (DT31)
type InitiateWithdrawMXVInput struct {
	TransID      int64
	SubAccountNo string
	Amount       decimal.Decimal
	MakerID      string
	Description  string
}

// ApproveWithdrawMXVInput tham số phê duyệt rút ký quỹ MXV (DT33)
type ApproveWithdrawMXVInput struct {
	TransID   int64
	CheckerID string
}

// RejectWithdrawMXVInput tham số từ chối rút ký quỹ MXV (DT32)
type RejectWithdrawMXVInput struct {
	TransID      int64
	CheckerID    string
	RejectReason string
}

// WithdrawMXVUseCase điều phối quy trình rút tiền ký quỹ từ MXV về TVKD tích hợp Safety Margin Check
type WithdrawMXVUseCase struct {
	subAccountRepo port.SubAccountRepository
	cashTxRepo     port.CashTransactionRepository
	marginEngine   *margin.MarginEngineService
}

// NewWithdrawMXVUseCase khởi tạo WithdrawMXVUseCase
func NewWithdrawMXVUseCase(
	subAccountRepo port.SubAccountRepository,
	cashTxRepo port.CashTransactionRepository,
	marginEngine *margin.MarginEngineService,
) *WithdrawMXVUseCase {
	return &WithdrawMXVUseCase{
		subAccountRepo: subAccountRepo,
		cashTxRepo:     cashTxRepo,
		marginEngine:   marginEngine,
	}
}

// InitiateWithdraw lập yêu cầu rút ký quỹ MXV sau khi vượt qua Safety Margin Check (DT31)
// Quy tắc TC_CASH_003: Nếu số tiền rút làm vi phạm Tỷ lệ ký quỹ (Margin Ratio < 100%), từ chối ngay lập tức
func (uc *WithdrawMXVUseCase) InitiateWithdraw(ctx context.Context, input InitiateWithdrawMXVInput) (*entity.CashTransaction, error) {
	if !input.Amount.IsPositive() {
		return nil, fmt.Errorf("%w: amount=%s", entity.ErrInvalidAmount, input.Amount)
	}

	// 1. Kiểm tra an toàn ký quỹ (Safety Margin Check)
	allowed, err := uc.marginEngine.ValidateWithdrawalAllowed(ctx, input.SubAccountNo, input.Amount)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, entity.ErrWithdrawalViolatesMargin
	}

	// 2. Tra cứu tiểu khoản
	subAccount, err := uc.subAccountRepo.FindBySubAccountNo(ctx, input.SubAccountNo)
	if err != nil {
		return nil, fmt.Errorf("lookup sub-account %s: %w", input.SubAccountNo, err)
	}

	expectedVersion := subAccount.VersionID
	beforeBalance := subAccount.CashBalanceMXV

	// 3. Chuyển tiền từ CashBalanceMXV sang PendingWithdrawMXV
	if err := subAccount.TransferToPendingWithdrawMXV(input.Amount); err != nil {
		return nil, fmt.Errorf("transfer to pending withdraw mxv: %w", err)
	}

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
		TransCode:     entity.TransCodeDT31,
		Status:        entity.TransStatusPendingApproval,
		Amount:        input.Amount,
		FeeAmount:     decimal.Zero,
		BeforeBalance: beforeBalance,
		AfterBalance:  subAccount.CashBalanceMXV,
		MakerID:       input.MakerID,
		Description:   input.Description,
		CreatedAt:     now,
	}

	if err := uc.cashTxRepo.Save(ctx, cashTx); err != nil {
		return nil, fmt.Errorf("save cash transaction: %w", err)
	}

	return cashTx, nil
}

// ApproveWithdraw cán bộ Backoffice Checker phê duyệt rút ký quỹ thành công (DT33)
func (uc *WithdrawMXVUseCase) ApproveWithdraw(ctx context.Context, input ApproveWithdrawMXVInput) (*entity.CashTransaction, error) {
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

	// Hoàn tất rút tiền: PendingWithdrawMXV -> CashBalanceTVKD
	if err := subAccount.ConfirmWithdrawMXV(tx.Amount); err != nil {
		return nil, fmt.Errorf("confirm withdraw mxv on entity: %w", err)
	}

	if err := uc.subAccountRepo.UpdateBalanceWithVersion(ctx, subAccount, expectedVersion); err != nil {
		return nil, fmt.Errorf("optimistic lock update failed: %w", err)
	}

	now := time.Now()
	tx.TransCode = entity.TransCodeDT33
	tx.Status = entity.TransStatusCompleted
	tx.CheckerID = &input.CheckerID
	tx.ApprovedAt = &now

	if err := uc.cashTxRepo.Save(ctx, tx); err != nil {
		return nil, fmt.Errorf("update cash transaction: %w", err)
	}

	return tx, nil
}

// RejectWithdraw cán bộ Backoffice Checker từ chối rút tiền ký quỹ, hoàn trả lại MXV (DT32)
func (uc *WithdrawMXVUseCase) RejectWithdraw(ctx context.Context, input RejectWithdrawMXVInput) (*entity.CashTransaction, error) {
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

	// Hoàn trả lại tiền về CashBalanceMXV
	if err := subAccount.RejectWithdrawMXV(tx.Amount); err != nil {
		return nil, fmt.Errorf("reject withdraw mxv on entity: %w", err)
	}

	if err := uc.subAccountRepo.UpdateBalanceWithVersion(ctx, subAccount, expectedVersion); err != nil {
		return nil, fmt.Errorf("optimistic lock update failed: %w", err)
	}

	tx.TransCode = entity.TransCodeDT32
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
