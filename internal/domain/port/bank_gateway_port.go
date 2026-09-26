package port

import (
	"context"

	"fcom-trading-platform/internal/domain/entity"
)

// BankProvider giao diện gọi ngân hàng: phát chỉ lệnh chuyển tiền và truy vấn trạng thái.
// Real banks (VCB/BIDV/VPBank) = config swap (sandbox/fake), không phải code change.
type BankProvider interface {
	// IssueInstruction gửi chỉ lệnh tới ngân hàng, trả providerRef (idempotent theo IdempotencyKey).
	IssueInstruction(ctx context.Context, instruction *entity.BankInstruction) (providerRef string, err error)
	// QueryStatus truy vấn trạng thái chỉ lệnh theo providerRef.
	QueryStatus(ctx context.Context, providerRef string) (status entity.BankTxStatus, bankRefNo string, err error)
}

// BankInstructionRepository lưu trữ chỉ lệnh ngân hàng, idempotent theo IdempotencyKey.
type BankInstructionRepository interface {
	// Save lưu chỉ lệnh mới; trùng IdempotencyKey → entity.ErrInstructionExists, không ghi đè.
	Save(ctx context.Context, instruction *entity.BankInstruction) error
	FindByIdempotencyKey(ctx context.Context, idempotencyKey string) (*entity.BankInstruction, error)
	FindByProviderRef(ctx context.Context, providerRef string) (*entity.BankInstruction, error)
	FindByStatus(ctx context.Context, status entity.BankTxStatus) ([]*entity.BankInstruction, error)
	Update(ctx context.Context, instruction *entity.BankInstruction) error
}
