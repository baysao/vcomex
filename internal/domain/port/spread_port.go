package port

import (
	"context"

	"fcom-trading-platform/internal/domain/entity"
)

// Phase 15 - Spread (EPC-11) driven ports.
// UpdateWithVersion nhan expectedVersion TU CALLER (Rule 3, nep loan_port.go).

type SpreadPairRepository interface {
	GetByID(ctx context.Context, pairID string) (*entity.SpreadPair, error)
	GetByLegs(ctx context.Context, legA, legB string) (*entity.SpreadPair, error)
	ListActive(ctx context.Context) ([]*entity.SpreadPair, error)
	Save(ctx context.Context, pair *entity.SpreadPair) error
	UpdateWithVersion(ctx context.Context, pair *entity.SpreadPair, expectedVersion int64) error
}

type SpreadPairApprovalRepository interface {
	Save(ctx context.Context, approval *entity.SpreadPairApproval) error
	ListByPair(ctx context.Context, pairID string) ([]*entity.SpreadPairApproval, error)
}
