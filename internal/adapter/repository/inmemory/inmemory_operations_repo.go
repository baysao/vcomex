package inmemory

import (
	"context"
	"fmt"
	"sync"
	"time"

	"fcom-trading-platform/internal/domain/entity"
)

type InMemoryOperationsRepository struct {
	mu             sync.RWMutex
	systemStatus   *entity.SystemStatus
	afterHours     map[int64]*entity.AfterHoursOrder
	eodLogs        map[int64]*entity.EODBatchLog
	queryLogs      map[int64]*entity.MXVQueryLog
	mxvRequests    map[int64]*entity.MXVRequest
	reconResults   map[int64]*entity.ReconciliationResult
	nextAfterID    int64
	nextEodID      int64
	nextQueryID    int64
	nextReqID      int64
	nextReconID    int64
}

func NewInMemoryOperationsRepository() *InMemoryOperationsRepository {
	return &InMemoryOperationsRepository{
		systemStatus: &entity.SystemStatus{
			ID:        "MAIN",
			Status:    entity.SystemStateOpen,
			EODDate:   time.Now(),
			EODStatus: entity.EODStatusPending,
			VersionID: 1,
			UpdatedAt: time.Now(),
		},
		afterHours:   make(map[int64]*entity.AfterHoursOrder),
		eodLogs:      make(map[int64]*entity.EODBatchLog),
		queryLogs:    make(map[int64]*entity.MXVQueryLog),
		mxvRequests:  make(map[int64]*entity.MXVRequest),
		reconResults: make(map[int64]*entity.ReconciliationResult),
		nextAfterID:  1,
		nextEodID:    1,
		nextQueryID:  1,
		nextReqID:    1,
		nextReconID:  1,
	}
}

func (r *InMemoryOperationsRepository) GetSystemStatus(ctx context.Context) (*entity.SystemStatus, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	cp := *r.systemStatus
	return &cp, nil
}

func (r *InMemoryOperationsRepository) UpdateSystemStatus(ctx context.Context, status *entity.SystemStatus) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	cp := *status
	r.systemStatus = &cp
	return nil
}

func (r *InMemoryOperationsRepository) CreateAfterHoursOrder(ctx context.Context, order *entity.AfterHoursOrder) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	order.ID = r.nextAfterID
	r.nextAfterID++
	order.QueuedAt = time.Now()

	cp := *order
	r.afterHours[order.ID] = &cp
	return nil
}

func (r *InMemoryOperationsRepository) ListAfterHoursOrders(ctx context.Context, status string) ([]*entity.AfterHoursOrder, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*entity.AfterHoursOrder
	for _, o := range r.afterHours {
		if status != "" && o.Status != status {
			continue
		}
		cp := *o
		result = append(result, &cp)
	}
	return result, nil
}

func (r *InMemoryOperationsRepository) CreateEODBatchLog(ctx context.Context, log *entity.EODBatchLog) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	log.ID = r.nextEodID
	r.nextEodID++
	log.StartedAt = time.Now()

	cp := *log
	r.eodLogs[log.ID] = &cp
	return nil
}

func (r *InMemoryOperationsRepository) UpdateEODBatchLog(ctx context.Context, log *entity.EODBatchLog) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	existing, ok := r.eodLogs[log.ID]
	if !ok {
		return fmt.Errorf("eod log id %d not found", log.ID)
	}
	cp := *log
	existing.Status = cp.Status
	existing.CompletedAt = cp.CompletedAt
	existing.RecordsProcessed = cp.RecordsProcessed
	existing.ErrorMessage = cp.ErrorMessage
	return nil
}

func (r *InMemoryOperationsRepository) ListEODBatchLogs(ctx context.Context, batchDate string) ([]*entity.EODBatchLog, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*entity.EODBatchLog
	for _, l := range r.eodLogs {
		cp := *l
		result = append(result, &cp)
	}
	return result, nil
}

func (r *InMemoryOperationsRepository) CreateMXVQueryLog(ctx context.Context, log *entity.MXVQueryLog) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	log.ID = r.nextQueryID
	r.nextQueryID++
	log.RequestedAt = time.Now()

	cp := *log
	r.queryLogs[log.ID] = &cp
	return nil
}

func (r *InMemoryOperationsRepository) CreateMXVRequest(ctx context.Context, req *entity.MXVRequest) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	req.ID = r.nextReqID
	r.nextReqID++
	req.CreatedAt = time.Now()

	cp := *req
	r.mxvRequests[req.ID] = &cp
	return nil
}

func (r *InMemoryOperationsRepository) ListMXVRequests(ctx context.Context, subAccountNo string) ([]*entity.MXVRequest, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*entity.MXVRequest
	for _, req := range r.mxvRequests {
		if subAccountNo != "" && req.SubAccountNo != subAccountNo {
			continue
		}
		cp := *req
		result = append(result, &cp)
	}
	return result, nil
}

func (r *InMemoryOperationsRepository) SaveReconciliationResult(ctx context.Context, result *entity.ReconciliationResult) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	result.ID = r.nextReconID
	r.nextReconID++
	result.CheckedAt = time.Now()

	cp := *result
	r.reconResults[result.ID] = &cp
	return nil
}

func (r *InMemoryOperationsRepository) ListReconciliationResults(ctx context.Context, reconType entity.ReconType, subAccountNo string) ([]*entity.ReconciliationResult, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var list []*entity.ReconciliationResult
	for _, res := range r.reconResults {
		if reconType != "" && res.ReconciliationType != reconType {
			continue
		}
		if subAccountNo != "" && res.SubAccountNo != subAccountNo {
			continue
		}
		cp := *res
		list = append(list, &cp)
	}
	return list, nil
}
