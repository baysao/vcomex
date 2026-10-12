package bot

import (
	"context"
	"sync"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/port"
)

// Supervisor là composition root runtime của bot (16-03 AC-4): giữ kill-switch,
// daily guard, heartbeat, và báo cáo reconcile cuối. Engine hỏi Gate trước
// mọi entry; status endpoint đọc Snapshot.
type Supervisor struct {
	mu         sync.Mutex
	kill       *KillSwitch
	guard      *DailyLossGuard
	lastBeat   time.Time
	beatSet    bool
	lastReport ReconcileReport
	lastRunAt  time.Time
	hasReport  bool
	orderRepo  port.OrderRepository
}

// NewSupervisor khởi tạo giám sát. kill/guard nil ⇒ coi như không halt (cho
// test cấu phần; production luôn truyền đủ).
func NewSupervisor(orderRepo port.OrderRepository, kill *KillSwitch, guard *DailyLossGuard) *Supervisor {
	return &Supervisor{orderRepo: orderRepo, kill: kill, guard: guard}
}

// Beat ghi nhận nhịp sống (engine/reconcile gọi mỗi vòng).
func (s *Supervisor) Beat(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastBeat = now
	s.beatSet = true
}

// HeartbeatStale trả true khi quá maxAge không Beat (chưa Beat nào ⇒ stale để
// fail-closed — giám sát chưa từng thấy bot sống thì coi như chết).
func (s *Supervisor) HeartbeatStale(now time.Time, maxAge time.Duration) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.beatSet {
		return true
	}
	return now.Sub(s.lastBeat) > maxAge
}

// TradingBlocked trả lý do chặn trade (kill halt / daily halt / cả hai), hoặc
// nil khi được trade. Engine và handler dùng chung một cửa này.
func (s *Supervisor) TradingBlocked() error {
	if s.kill != nil {
		if err := s.kill.CheckAllowed(); err != nil {
			return err
		}
	}
	if s.guard != nil && s.guard.IsHalted() {
		return errDailyHalted
	}
	return nil
}

// SetReconcile lưu báo cáo vòng reconcile cuối (reconcile runner gọi).
func (s *Supervisor) SetReconcile(rep ReconcileReport, at time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastReport = rep
	s.lastRunAt = at
	s.hasReport = true
}

// SupervisorSnapshot là ảnh cho status endpoint.
type SupervisorSnapshot struct {
	Halted       bool
	HaltReason   string
	DailyHalted  bool
	DailyHaltDay string
	LastBeatUTC  time.Time
	HasBeat      bool
	HasReport    bool
	LastRunUTC   time.Time
	Checked      int
	Orphans      int
	Ghosts       int
}

// Snapshot chụp trạng thái giám sát (copy, không giữ lock gọi lâu).
func (s *Supervisor) Snapshot() SupervisorSnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	snap := SupervisorSnapshot{
		LastBeatUTC: s.lastBeat, HasBeat: s.beatSet,
		HasReport: s.hasReport, LastRunUTC: s.lastRunAt,
	}
	if s.hasReport {
		snap.Checked = s.lastReport.Checked
		snap.Orphans = len(s.lastReport.Orphans)
		snap.Ghosts = len(s.lastReport.Ghosts)
	}
	if s.kill != nil && s.kill.IsHalted() {
		snap.Halted = true
		snap.HaltReason = s.kill.Reason()
	}
	if s.guard != nil && s.guard.IsHalted() {
		snap.DailyHalted = true
		snap.DailyHaltDay = s.guard.HaltedDay()
	}
	return snap
}

// ReconcileLoop chạy ReconcileOnce định kỳ tới khi ctx hủy (16-03 AC-3):
// sau start, sau reconnect (caller cancel + chạy lại), và mỗi `every`.
// Mỗi vòng Beat supervisor + lưu báo cáo + gọi onReport (caller alert/log).
type ReconcileLoop struct {
	rec   *Reconciler
	sup   *Supervisor
	every time.Duration
}

// NewReconcileLoop khởi tạo loop (every <=0 ⇒ 60s mặc định).
func NewReconcileLoop(rec *Reconciler, sup *Supervisor, every time.Duration) *ReconcileLoop {
	if every <= 0 {
		every = time.Minute
	}
	return &ReconcileLoop{rec: rec, sup: sup, every: every}
}

// Run chặn tới khi ctx hủy: reconcile ngay 1 vòng đầu (restart protocol —
// trade chỉ mở lại khi sạch, do caller kiểm tra report), rồi lặp theo every.
func (l *ReconcileLoop) Run(ctx context.Context, subAccountNo string, onReport func(ReconcileReport, error)) {
	t := time.NewTicker(l.every)
	defer t.Stop()
	l.once(ctx, subAccountNo, onReport)
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			l.once(ctx, subAccountNo, onReport)
		}
	}
}

func (l *ReconcileLoop) once(ctx context.Context, sub string, onReport func(ReconcileReport, error)) {
	rep, err := l.rec.ReconcileOnce(ctx, sub)
	now := time.Now().UTC()
	if l.sup != nil {
		l.sup.Beat(now)
		l.sup.SetReconcile(rep, now)
	}
	if onReport != nil {
		onReport(rep, err)
	}
}

// FillsCashflow tính PnL cash-flow paper từ matches: ΣSELL(qty·giá) −
// ΣBUY(qty·giá) − fees (16-03 AC-4 stimuli; realized đầy đủ thuộc backtester
// 16-04 — hàm này nói rõ nó là cash-flow, không phải realized).
type FillsCashflow struct {
	Matched int
	Fees    decimal.Decimal
	Net     decimal.Decimal
}

// SummarizeFillsToday gom matches một ngày (caller lọc theo ngày) thành
// cashflow. Side lạ ⇒ bỏ qua kèm đếm riêng (không đoán chiều).
func SummarizeFillsToday(buys, sells []MatchLeg, fees decimal.Decimal) FillsCashflow {
	out := FillsCashflow{Fees: fees}
	proceeds := decimal.Zero
	costs := decimal.Zero
	for _, m := range sells {
		proceeds = proceeds.Add(m.Qty.Mul(m.Price))
		out.Matched++
	}
	for _, m := range buys {
		costs = costs.Add(m.Qty.Mul(m.Price))
		out.Matched++
	}
	out.Net = proceeds.Sub(costs).Sub(fees)
	return out
}

// MatchLeg là một chân fill đã chuẩn hóa cho cashflow.
type MatchLeg struct {
	Qty   decimal.Decimal
	Price decimal.Decimal
}
