package inmemory

import (
	"context"
	"sync"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// InMemoryAuditTrailRepository là mock repository lưu trữ audit logs trong bộ nhớ
type InMemoryAuditTrailRepository struct {
	mu     sync.RWMutex
	logs   []*entity.AuditLog
	byUUID map[string]*entity.AuditLog
}

var _ port.AuditTrailRepository = (*InMemoryAuditTrailRepository)(nil)

func NewInMemoryAuditTrailRepository() *InMemoryAuditTrailRepository {
	return &InMemoryAuditTrailRepository{
		logs:   make([]*entity.AuditLog, 0),
		byUUID: make(map[string]*entity.AuditLog),
	}
}

func (r *InMemoryAuditTrailRepository) Append(ctx context.Context, log *entity.AuditLog) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	copied := *log
	copied.LogID = int64(len(r.logs) + 1)
	r.logs = append(r.logs, &copied)
	r.byUUID[log.AuditUUID] = &copied
	return nil
}

func (r *InMemoryAuditTrailRepository) GetLatestLog(ctx context.Context) (*entity.AuditLog, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if len(r.logs) == 0 {
		return nil, nil
	}
	copied := *r.logs[len(r.logs)-1]
	return &copied, nil
}

func (r *InMemoryAuditTrailRepository) GetLogsByResource(ctx context.Context, resource, resourceID string, limit int) ([]*entity.AuditLog, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]*entity.AuditLog, 0)
	for i := len(r.logs) - 1; i >= 0; i-- {
		l := r.logs[i]
		if l.Action.Resource == resource && l.Action.ResourceID == resourceID {
			copied := *l
			list = append(list, &copied)
			if limit > 0 && len(list) >= limit {
				break
			}
		}
	}
	return list, nil
}

func (r *InMemoryAuditTrailRepository) GetPendingWORMBatch(ctx context.Context, limit int) ([]*entity.AuditLog, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]*entity.AuditLog, 0)
	for _, l := range r.logs {
		if l.WORMStatus == entity.WORMStatusPendingUpload {
			copied := *l
			list = append(list, &copied)
			if limit > 0 && len(list) >= limit {
				break
			}
		}
	}
	return list, nil
}

func (r *InMemoryAuditTrailRepository) MarkWORMUploaded(ctx context.Context, logIDs []int64, s3URI string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	idMap := make(map[int64]bool, len(logIDs))
	for _, id := range logIDs {
		idMap[id] = true
	}
	for _, l := range r.logs {
		if idMap[l.LogID] {
			l.WORMStatus = entity.WORMStatusUploaded
			l.WORMS3URI = &s3URI
		}
	}
	return nil
}

// GetChain trả chuỗi băm theo thứ tự mắt xích (cũ → mới), xem `port.AuditTrailRepository.GetChain`.
func (r *InMemoryAuditTrailRepository) GetChain(ctx context.Context, limit int) ([]*entity.AuditLog, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]*entity.AuditLog, 0, len(r.logs))
	for _, l := range r.logs {
		if limit > 0 && len(list) >= limit {
			break
		}
		copied := *l
		list = append(list, &copied)
	}
	return list, nil
}

// GetAll trả về toàn bộ bản ghi audit log
func (r *InMemoryAuditTrailRepository) GetAll() []*entity.AuditLog {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]*entity.AuditLog, len(r.logs))
	for i, l := range r.logs {
		copied := *l
		list[i] = &copied
	}
	return list
}
