package port

import (
	"context"

	"fcom-trading-platform/internal/domain/entity"
)

type OperationsRepository interface {
	GetSystemStatus(ctx context.Context) (*entity.SystemStatus, error)
	UpdateSystemStatus(ctx context.Context, status *entity.SystemStatus) error

	CreateAfterHoursOrder(ctx context.Context, order *entity.AfterHoursOrder) error
	ListAfterHoursOrders(ctx context.Context, status string) ([]*entity.AfterHoursOrder, error)

	CreateEODBatchLog(ctx context.Context, log *entity.EODBatchLog) error
	UpdateEODBatchLog(ctx context.Context, log *entity.EODBatchLog) error
	ListEODBatchLogs(ctx context.Context, batchDate string) ([]*entity.EODBatchLog, error)

	CreateMXVQueryLog(ctx context.Context, log *entity.MXVQueryLog) error

	CreateMXVRequest(ctx context.Context, req *entity.MXVRequest) error
	ListMXVRequests(ctx context.Context, subAccountNo string) ([]*entity.MXVRequest, error)

	SaveReconciliationResult(ctx context.Context, result *entity.ReconciliationResult) error
	ListReconciliationResults(ctx context.Context, reconType entity.ReconType, subAccountNo string) ([]*entity.ReconciliationResult, error)
}
