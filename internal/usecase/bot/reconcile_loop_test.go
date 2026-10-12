package bot_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/usecase/bot"
)

var errVenueDown = errors.New("venue down")

type fakeVenue struct {
	opens []bot.VenueOrderState
	err   error
}

func (f *fakeVenue) ListOpenOrders(ctx context.Context, sub string) ([]bot.VenueOrderState, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.opens, nil
}

func seedReconcileOrder(t *testing.T, repo *inmemory.InMemoryOrderRepository, id int64, cid string) {
	t.Helper()
	ord, err := entity.NewOrder(id, cid, "045C000123-1", "ZLEK25", entity.SideBuy,
		entity.OrderTypeLO, decimal.RequireFromString("62.5000"), 1)
	if err != nil {
		t.Fatalf("NewOrder: %v", err)
	}
	if err := ord.MarkSent("MXV-" + cid); err != nil {
		t.Fatalf("MarkSent: %v", err)
	}
	if err := repo.Save(context.Background(), ord); err != nil {
		t.Fatalf("Save: %v", err)
	}
}

// TestReconciler_ClassifiesOrphanGhostClean phân loại đúng 3 trường hợp:
// match (im lặng), ghost (local có/venue không), orphan (venue có/local không).
func TestReconciler_ClassifiesOrphanGhostClean(t *testing.T) {
	ctx := context.Background()
	repo := inmemory.NewInMemoryOrderRepository()
	seedReconcileOrder(t, repo, 701, "CL-RC-MATCH")
	seedReconcileOrder(t, repo, 702, "CL-RC-GHOST")

	venue := &fakeVenue{opens: []bot.VenueOrderState{
		{ClientOrderID: "CL-RC-MATCH", Exists: true},
		{ClientOrderID: "CL-RC-ORPHAN", Exists: true},
	}}
	r := bot.NewReconciler(repo, venue)
	rep, err := r.ReconcileOnce(ctx, "045C000123-1")
	if err != nil {
		t.Fatalf("ReconcileOnce: %v", err)
	}
	if rep.Checked != 2 {
		t.Fatalf("checked phải 2, nhận %d", rep.Checked)
	}
	if len(rep.Ghosts) != 1 || rep.Ghosts[0] != "CL-RC-GHOST" {
		t.Fatalf("ghost phải [CL-RC-GHOST], nhận %v", rep.Ghosts)
	}
	if len(rep.Orphans) != 1 || rep.Orphans[0] != "CL-RC-ORPHAN" {
		t.Fatalf("orphan phải [CL-RC-ORPHAN], nhận %v", rep.Orphans)
	}
}

// TestReconciler_VenueErrorSurfaces: venue lỗi ⇒ reconcile lỗi (không bao giờ
// coi "không đọc được" là "sạch" — fail-closed).
func TestReconciler_VenueErrorSurfaces(t *testing.T) {
	ctx := context.Background()
	repo := inmemory.NewInMemoryOrderRepository()
	venue := &fakeVenue{err: errVenueDown}
	r := bot.NewReconciler(repo, venue)
	if _, err := r.ReconcileOnce(ctx, "045C000123-1"); err == nil {
		t.Fatal("venue lỗi phải trả lỗi, không được báo sạch")
	}
}

// TestQuoteStaleness: chưa tick ⇒ stale; tick mới ⇒ fresh; quá hạn ⇒ stale.
func TestQuoteStaleness(t *testing.T) {
	var q bot.QuoteStaleness
	now := time.Now()
	if !q.IsStale(now, time.Minute) {
		t.Fatal("chưa tick nào phải stale (fail-closed)")
	}
	q.MarkTick(now)
	if q.IsStale(now.Add(30*time.Second), time.Minute) {
		t.Fatal("tick mới phải fresh")
	}
	if !q.IsStale(now.Add(61*time.Second), time.Minute) {
		t.Fatal("quá hạn phải stale")
	}
}
