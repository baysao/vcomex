package cash

import (
	"context"
	"fmt"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// DepositTVKDInput chứa tham số đầu vào cho giao dịch nộp tiền tại TVKD (DT01)
type DepositTVKDInput struct {
	TransID      int64
	SubAccountNo string
	Amount       decimal.Decimal
	MakerID      string
	Description  string
}

// DepositTVKDOutput chứa kết quả nộp tiền thành công
type DepositTVKDOutput struct {
	Transaction *entity.CashTransaction
	SubAccount  *entity.SubAccount
}

// DepositTVKDUseCase điều phối nghiệp vụ nộp tiền vào tiểu khoản TVKD với khóa lạc quan
type DepositTVKDUseCase struct {
	subAccountRepo port.SubAccountRepository
	cashTxRepo     port.CashTransactionRepository
}

// NewDepositTVKDUseCase khởi tạo Use Case với dependency injection
func NewDepositTVKDUseCase(
	subAccountRepo port.SubAccountRepository,
	cashTxRepo port.CashTransactionRepository,
) *DepositTVKDUseCase {
	return &DepositTVKDUseCase{
		subAccountRepo: subAccountRepo,
		cashTxRepo:     cashTxRepo,
	}
}

// Execute thực thi nộp tiền TVKD và tăng version_id
func (uc *DepositTVKDUseCase) Execute(ctx context.Context, input DepositTVKDInput) (*DepositTVKDOutput, error) {
	// 1. Kiểm tra tham số đầu vào
	if !input.Amount.IsPositive() {
		return nil, fmt.Errorf("%w: amount=%s", entity.ErrInvalidAmount, input.Amount)
	}

	// 2. Tra cứu tiểu khoản hiện tại
	subAccount, err := uc.subAccountRepo.FindBySubAccountNo(ctx, input.SubAccountNo)
	if err != nil {
		return nil, fmt.Errorf("lookup sub-account %s: %w", input.SubAccountNo, err)
	}

	expectedVersion := subAccount.VersionID
	beforeBalance := subAccount.CashBalanceTVKD

	// 3. Thực thi nghiệp vụ trên Domain Entity
	if err := subAccount.DepositTVKD(input.Amount); err != nil {
		return nil, fmt.Errorf("deposit to entity: %w", err)
	}

	// 4. Cập nhật số dư với Optimistic Locking
	if err := uc.subAccountRepo.UpdateBalanceWithVersion(ctx, subAccount, expectedVersion); err != nil {
		return nil, fmt.Errorf("optimistic lock update failed: %w", err)
	}

	// 5. Ghi nhận sổ cái CashTransaction (DT01)
	transID := input.TransID
	if transID == 0 {
		transID = time.Now().UnixNano()
	}

	now := time.Now()
	cashTx := &entity.CashTransaction{
		TransID:       transID,
		SubAccountNo:  input.SubAccountNo,
		TransCode:     entity.TransCodeDT01,
		Status:        entity.TransStatusCompleted,
		Amount:        input.Amount,
		FeeAmount:     decimal.Zero,
		BeforeBalance: beforeBalance,
		AfterBalance:  subAccount.CashBalanceTVKD,
		MakerID:       input.MakerID,
		Description:   input.Description,
		CreatedAt:     now,
	}

	if err := uc.cashTxRepo.Save(ctx, cashTx); err != nil {
		return nil, fmt.Errorf("persist cash transaction: %w", err)
	}

	return &DepositTVKDOutput{
		Transaction: cashTx,
		SubAccount:  subAccount,
	}, nil
}
