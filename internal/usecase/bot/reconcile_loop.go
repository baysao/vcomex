package bot

import (
	"context"
	"fmt"
	"sync"
	"time"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// VenueOrderState là ảnh một lệnh phía venue (16-03 AC-3). Adapter thật
// (inquiry SACT) thuộc follow-up; ở đây là port để loop test được mà không
// cần venue.
type VenueOrderState struct {
	ClientOrderID string
	Exists        bool
	FilledQty     int64
}

// VenueStateReader đọc trạng thái venue cho reconcile. Triển khai thật đọc
// `GET /inq/.../order|getOpenposition` (chưa wire — backlog 16-01 U-path).
type VenueStateReader interface {
	ListOpenOrders(ctx context.Context, subAccountNo string) ([]VenueOrderState, error)
}

// ReconcileReport là kết quả một vòng đối chiếu (16-03 AC-3).
type ReconcileReport struct {
	Checked int
	// Orphans là clientOrderID venue có, local không — caller (16-05 venue
	// cancel path, hoặc operator) quyết adopt/cancel; reconciler không tự hủy
	// thứ nó không tạo (cấm đoán mù).
	Orphans []string
	// Ghosts là clientOrderID local có, venue không — chỉ báo, không tự xóa
	// (thiếu fill-history để phân biệt cancel-ngoài vs chưa-send).
	Ghosts []string
}

// Reconciler đối chiếu local vs venue (16-03 AC-3): chạy định kỳ, sau
// reconnect, và sau start (restart protocol) — trade chỉ mở lại khi sạch.
type Reconciler struct {
	orderRepo port.OrderRepository
	venue     VenueStateReader
}

// NewReconciler khởi tạo vòng reconcile.
func NewReconciler(orderRepo port.OrderRepository, venue VenueStateReader) *Reconciler {
	return &Reconciler{orderRepo: orderRepo, venue: venue}
}

// ReconcileOnce chạy một vòng: local pendings vs venue opens.
func (r *Reconciler) ReconcileOnce(ctx context.Context, subAccountNo string) (ReconcileReport, error) {
	var rep ReconcileReport
	local, err := r.orderRepo.ListPendingBySubAccount(ctx, subAccountNo)
	if err != nil {
		return rep, fmt.Errorf("reconcile list local: %w", err)
	}
	remote, err := r.venue.ListOpenOrders(ctx, subAccountNo)
	if err != nil {
		return rep, fmt.Errorf("reconcile list venue: %w", err)
	}
	rep.Checked = len(local)
	remoteByCID := make(map[string]VenueOrderState, len(remote))
	for _, v := range remote {
		remoteByCID[v.ClientOrderID] = v
	}
	localCIDs := make(map[string]struct{}, len(local))
	for _, ord := range local {
		if ord.Status != entity.OrderStatusSent && ord.Status != entity.OrderStatusPartialFilled {
			continue
		}
		localCIDs[ord.ClientOrderID] = struct{}{}
		if _, ok := remoteByCID[ord.ClientOrderID]; !ok {
			rep.Ghosts = append(rep.Ghosts, ord.ClientOrderID)
		}
	}
	for _, v := range remote {
		if _, ok := localCIDs[v.ClientOrderID]; ok {
			continue
		}
		rep.Orphans = append(rep.Orphans, v.ClientOrderID)
	}
	return rep, nil
}

// QuoteStaleness gác quote cũ (16-03 AC-3): WS im quá ngưỡng ⇒ engine pause
// (caller quyết), không tự trade trên giá chết.
type QuoteStaleness struct {
	mu       sync.Mutex
	lastTick time.Time
	set      bool
}

// MarkTick ghi nhận tick mới nhất.
func (q *QuoteStaleness) MarkTick(at time.Time) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.lastTick = at
	q.set = true
}

// IsStale trả true khi quá maxAge không tick (chưa tick nào ⇒ stale để
// fail-closed — không trade khi chưa từng thấy giá).
func (q *QuoteStaleness) IsStale(now time.Time, maxAge time.Duration) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if !q.set {
		return true
	}
	return now.Sub(q.lastTick) > maxAge
}
