package cash

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/security"

	"github.com/shopspring/decimal"
)

// Sentinel errors cho Backoffice Approval
var (
	ErrTransactionNotFound              = errors.New("cash transaction not found")
	ErrTransactionNotPending            = errors.New("transaction is not in pending status")
	ErrMakerCannotApproveOwnTransaction = errors.New("SoD violation: maker cannot approve own transaction")
)

// CashTransactionRepository interface truy vấn giao dịch tiền
type CashTransactionRepository interface {
	FindByID(ctx context.Context, transID int64) (*entity.CashTransaction, error)
	FindPending(ctx context.Context, filter PendingFilter) ([]entity.CashTransaction, error)
	UpdateStatus(ctx context.Context, trans *entity.CashTransaction) error
}

// SubAccountRepository interface cập nhật số dư tiểu khoản
type SubAccountRepository interface {
	FindByNo(ctx context.Context, subAccountNo string) (*entity.SubAccount, error)
	UpdateWithVersionCheck(ctx context.Context, account *entity.SubAccount, expectedVersion int64) error
}

// PendingFilter bộ lọc truy vấn giao dịch chờ duyệt
type PendingFilter struct {
	Status       *entity.TransStatus
	TransCode    *entity.TransCode
	SubAccountNo *string
}

// CashApprovalUseCase quản lý hàng đợi duyệt giao dịch tiền Maker-Checker
type CashApprovalUseCase struct {
	txnRepo     CashTransactionRepository
	acctRepo    SubAccountRepository
	rbacGuard   *security.RBACGuard
	bankGateway *BankGatewayService
}

// NewCashApprovalUseCase khởi tạo use case duyệt tiền Backoffice (bankGateway: tự động thực thi DT60 khi approve — EPC-08)
func NewCashApprovalUseCase(
	txnRepo CashTransactionRepository,
	acctRepo SubAccountRepository,
	rbacGuard *security.RBACGuard,
	bankGateway *BankGatewayService,
) *CashApprovalUseCase {
	return &CashApprovalUseCase{
		txnRepo:     txnRepo,
		acctRepo:    acctRepo,
		rbacGuard:   rbacGuard,
		bankGateway: bankGateway,
	}
}

// logSoDBreach ghi vết vi phạm maker-tự-duyệt vào chuỗi audit bất biến.
//
// Dùng `EnforceSoD` như **side-effect**: nó trả lỗi khi `checkerID == makerID` —
// đúng trường hợp ta đang ở — và ghi bản ghi SEV-1 trước khi trả. Bỏ qua giá
// trị về (`_ =`) vì caller đã tự trả `ErrMakerCannotApproveOwnTransaction` để
// giữ nguyên contract HTTP.
func (uc *CashApprovalUseCase) logSoDBreach(checkerID, resource, resourceID string) {
	if uc.rbacGuard == nil {
		return
	}
	_ = uc.rbacGuard.EnforceSoD(checkerID, checkerID, resource+"/"+resourceID)
}

// GetPendingTransactions truy vấn giao dịch có trạng thái PENDING/PENDING_APPROVAL
func (uc *CashApprovalUseCase) GetPendingTransactions(ctx context.Context, filter PendingFilter) ([]entity.CashTransaction, error) {
	return uc.txnRepo.FindPending(ctx, filter)
}

// ApproveTransaction phê duyệt giao dịch tiền theo nguyên tắc Maker-Checker
func (uc *CashApprovalUseCase) ApproveTransaction(
	ctx context.Context,
	transID int64,
	checkerID string,
	note string,
) error {
	// 1. Tải giao dịch
	trans, err := uc.txnRepo.FindByID(ctx, transID)
	if err != nil {
		return fmt.Errorf("%w: id=%d", ErrTransactionNotFound, transID)
	}

	// 2. Kiểm tra nguyên tắc Bất kiêm nhiệm: maker_id != checker_id.
	//
	// 09-28: trước đây so sánh thẳng ở đây, **không** gọi `RBACGuard.EnforceSoD`
	// dù use case đã giữ sẵn `uc.rbacGuard`. Hệ quả: vi phạm SoD bị chặn đúng
	// (HTTP 403) nhưng **không ghi vào `audit_logs`** ⇒ mất dấu vết SEV-1.
	// Gọi guard để có cả chặn lẫn ghi vết; vẫn trả lỗi cũ để không đổi contract
	// HTTP của caller.
	if trans.MakerID == checkerID {
		uc.logSoDBreach(checkerID, "cash_transaction", strconv.FormatInt(transID, 10))
		return ErrMakerCannotApproveOwnTransaction
	}

	// 3. Kiểm tra trạng thái giao dịch
	if trans.Status != entity.TransStatusPending && trans.Status != entity.TransStatusPendingApproval {
		return fmt.Errorf("%w: current=%s", ErrTransactionNotPending, trans.Status)
	}

	// 4. Tải tiểu khoản để cập nhật số dư
	account, err := uc.acctRepo.FindByNo(ctx, trans.SubAccountNo)
	if err != nil {
		return fmt.Errorf("load sub_account %s: %w", trans.SubAccountNo, err)
	}
	expectedVersion := account.VersionID

	// 5. Cập nhật số dư theo mã giao dịch sử dụng domain methods chuẩn (DT60: dời gạch nợ về gateway)
	needsBalanceUpdate := true
	switch trans.TransCode {
	case entity.TransCodeDT01:
		// DT01 -> DT02: Duyệt nộp tiền ký quỹ MXV (pending -> confirmed)
		if err := account.ConfirmDepositMXV(trans.Amount); err != nil {
			return fmt.Errorf("confirm deposit MXV: %w", err)
		}
		trans.TransCode = entity.TransCodeDT02

	case entity.TransCodeDT31:
		// DT31 -> DT33: Duyệt rút tiền ký quỹ MXV về TVKD (pending withdraw -> confirmed)
		if err := account.ConfirmWithdrawMXV(trans.Amount); err != nil {
			return fmt.Errorf("confirm withdraw MXV: %w", err)
		}
		trans.TransCode = entity.TransCodeDT33

	case entity.TransCodeDT60:
		// DT60: approve chỉ phê duyệt — gạch nợ PendingWithdrawBank + DT62 do BankGatewayService thực hiện khi settle (EPC-08)
		needsBalanceUpdate = false

	default:
		return fmt.Errorf("unsupported transaction code for approval: %s", trans.TransCode)
	}

	// 6. Lưu số dư với Optimistic Locking (DT60 không đổi số dư tại approve — gateway gạch nợ khi settle)
	if needsBalanceUpdate {
		if err := uc.acctRepo.UpdateWithVersionCheck(ctx, account, expectedVersion); err != nil {
			return fmt.Errorf("optimistic lock failed: %w", err)
		}
	}

	// 7. Cập nhật trạng thái giao dịch
	now := time.Now()
	trans.Status = entity.TransStatusApproved
	checkerStr := checkerID
	trans.CheckerID = &checkerStr
	trans.ApprovedAt = &now
	if note != "" {
		trans.Description = note
	}

	if err := uc.txnRepo.UpdateStatus(ctx, trans); err != nil {
		return fmt.Errorf("update transaction status: %w", err)
	}

	// 8. DT60: tự động phát chỉ lệnh ngân hàng + poll tới terminal (post DT62 khi settle — AC-1/AC-2)
	if trans.TransCode == entity.TransCodeDT60 {
		if uc.bankGateway == nil {
			return fmt.Errorf("bank gateway is required for DT60 approval")
		}
		if _, err := uc.bankGateway.ExecuteAfterApproval(ctx, trans); err != nil {
			// Park: instruction FAILED/in-flight — tx giữ APPROVED, không đảo sổ (AC-3)
			return fmt.Errorf("bank gateway execute after approval: %w", err)
		}
	}

	return nil
}

// RejectTransaction từ chối giao dịch tiền và hoàn trả phong tỏa
func (uc *CashApprovalUseCase) RejectTransaction(
	ctx context.Context,
	transID int64,
	checkerID string,
	reason string,
) error {
	// 1. Tải giao dịch
	trans, err := uc.txnRepo.FindByID(ctx, transID)
	if err != nil {
		return fmt.Errorf("%w: id=%d", ErrTransactionNotFound, transID)
	}

	// 2. Kiểm tra SoD — gọi guard để ghi vết SEV-1, xem giải thích ở `ApproveTransaction`.
	if trans.MakerID == checkerID {
		uc.logSoDBreach(checkerID, "cash_transaction", strconv.FormatInt(transID, 10))
		return ErrMakerCannotApproveOwnTransaction
	}

	// 3. Kiểm tra trạng thái
	if trans.Status != entity.TransStatusPending && trans.Status != entity.TransStatusPendingApproval {
		return fmt.Errorf("%w: current=%s", ErrTransactionNotPending, trans.Status)
	}

	// 4. Hoàn trả phong tỏa nếu là lệnh rút
	account, err := uc.acctRepo.FindByNo(ctx, trans.SubAccountNo)
	if err != nil {
		return fmt.Errorf("load sub_account: %w", err)
	}
	expectedVersion := account.VersionID

	needsBalanceRestore := false
	switch trans.TransCode {
	case entity.TransCodeDT31:
		// Hoàn trả phong tỏa rút MXV
		account.PendingWithdrawMXV = account.PendingWithdrawMXV.Sub(trans.Amount)
		if account.PendingWithdrawMXV.LessThan(decimal.Zero) {
			account.PendingWithdrawMXV = decimal.Zero
		}
		account.VersionID++
		account.UpdatedAt = time.Now()
		needsBalanceRestore = true

	case entity.TransCodeDT60:
		// Hoàn trả phong tỏa rút NH
		account.PendingWithdrawBank = account.PendingWithdrawBank.Sub(trans.Amount)
		if account.PendingWithdrawBank.LessThan(decimal.Zero) {
			account.PendingWithdrawBank = decimal.Zero
		}
		account.VersionID++
		account.UpdatedAt = time.Now()
		needsBalanceRestore = true
	}

	if needsBalanceRestore {
		if err := uc.acctRepo.UpdateWithVersionCheck(ctx, account, expectedVersion); err != nil {
			return fmt.Errorf("restore balance: %w", err)
		}
	}

	// 5. Cập nhật trạng thái giao dịch
	trans.Status = entity.TransStatusRejected
	checkerStr := checkerID
	trans.CheckerID = &checkerStr
	if reason != "" {
		trans.Description = reason
	}

	if err := uc.txnRepo.UpdateStatus(ctx, trans); err != nil {
		return fmt.Errorf("update transaction status: %w", err)
	}

	return nil
}
