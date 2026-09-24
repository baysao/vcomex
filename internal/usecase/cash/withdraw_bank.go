package cash

import (
	"context"
	"fmt"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// InitiateWithdrawBankInput tham số lập yêu cầu rút tiền TVKD ra Ngân hàng (DT60)
type InitiateWithdrawBankInput struct {
	TransID       int64
	SubAccountNo  string
	Amount        decimal.Decimal
	BankAccountNo string
	BankName      string
	MakerID       string
	Description   string
}

// ApproveWithdrawBankInput tham số phê duyệt rút tiền ra Ngân hàng (DT62)
type ApproveWithdrawBankInput struct {
	TransID   int64
	CheckerID string
}

// RejectWithdrawBankInput tham số từ chối rút tiền ra Ngân hàng (DT61)
type RejectWithdrawBankInput struct {
	TransID      int64
	CheckerID    string
	RejectReason string
}

// WithdrawBankUseCase điều phối quy trình rút tiền TVKD ra Ngân hàng thụ hưởng với quy trình Maker-Checker (DT60-DT62)
type WithdrawBankUseCase struct {
	subAccountRepo port.SubAccountRepository
	cashTxRepo     port.CashTransactionRepository
}

// NewWithdrawBankUseCase khởi tạo WithdrawBankUseCase
func NewWithdrawBankUseCase(
	subAccountRepo port.SubAccountRepository,
	cashTxRepo port.CashTransactionRepository,
) *WithdrawBankUseCase {
	return &WithdrawBankUseCase{
		subAccountRepo: subAccountRepo,
		cashTxRepo:     cashTxRepo,
	}
}

// InitiateWithdraw lập yêu cầu rút tiền TVKD ra Ngân hàng (DT60)
func (uc *WithdrawBankUseCase) InitiateWithdraw(ctx context.Context, input InitiateWithdrawBankInput) (*entity.CashTransaction, error) {
	if !input.Amount.IsPositive() {
		return nil, fmt.Errorf("%w: amount=%s", entity.ErrInvalidAmount, input.Amount)
	}

	subAccount, err := uc.subAccountRepo.FindBySubAccountNo(ctx, input.SubAccountNo)
	if err != nil {
		return nil, fmt.Errorf("lookup sub-account %s: %w", input.SubAccountNo, err)
	}

	expectedVersion := subAccount.VersionID
	beforeBalance := subAccount.CashBalanceTVKD

	// Chuyển tiền từ CashBalanceTVKD sang PendingWithdrawBank
	if err := subAccount.TransferToPendingWithdrawBank(input.Amount); err != nil {
		return nil, fmt.Errorf("transfer to pending withdraw bank: %w", err)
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
		TransCode:     entity.TransCodeDT60,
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

// ApproveWithdraw cán bộ Backoffice Checker phê duyệt chuyển khoản ra ngân hàng hoàn tất (DT62)
func (uc *WithdrawBankUseCase) ApproveWithdraw(ctx context.Context, input ApproveWithdrawBankInput) (*entity.CashTransaction, error) {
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

	// Hoàn tất chuyển khoản: trừ dứt điểm PendingWithdrawBank
	if err := subAccount.ConfirmWithdrawBank(tx.Amount); err != nil {
		return nil, fmt.Errorf("confirm withdraw bank on entity: %w", err)
	}

	if err := uc.subAccountRepo.UpdateBalanceWithVersion(ctx, subAccount, expectedVersion); err != nil {
		return nil, fmt.Errorf("optimistic lock update failed: %w", err)
	}

	now := time.Now()
	tx.TransCode = entity.TransCodeDT62
	tx.Status = entity.TransStatusCompleted
	tx.CheckerID = &input.CheckerID
	tx.ApprovedAt = &now

	if err := uc.cashTxRepo.Save(ctx, tx); err != nil {
		return nil, fmt.Errorf("update cash transaction: %w", err)
	}

	return tx, nil
}

// RejectWithdraw cán bộ Backoffice Checker từ chối rút tiền, hoàn trả tiền về số dư TVKD (DT61)
func (uc *WithdrawBankUseCase) RejectWithdraw(ctx context.Context, input RejectWithdrawBankInput) (*entity.CashTransaction, error) {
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

	// Từ chối chuyển khoản: hoàn trả lại CashBalanceTVKD
	if err := subAccount.RejectWithdrawBank(tx.Amount); err != nil {
		return nil, fmt.Errorf("reject withdraw bank on entity: %w", err)
	}

	if err := uc.subAccountRepo.UpdateBalanceWithVersion(ctx, subAccount, expectedVersion); err != nil {
		return nil, fmt.Errorf("optimistic lock update failed: %w", err)
	}

	tx.TransCode = entity.TransCodeDT61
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
