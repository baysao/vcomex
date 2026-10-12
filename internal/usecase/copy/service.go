package copy

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/security"
	"fcom-trading-platform/internal/usecase/order"
)

var (
	ErrMasterExists      = errors.New("master đã tồn tại")
	ErrMasterNotFound    = errors.New("không thấy master")
	ErrMasterNotApproved = errors.New("master chưa duyệt: không nhận follower/fan-out")
	ErrSubExists         = errors.New("follower đã bám master này")
	ErrSubNotFound       = errors.New("không thấy subscription")
	ErrCopyInvalid       = errors.New("tham số copy sai")
)

// MasterStore/SubStore/BroadcastStore là seam lưu trữ: mem dùng cho
// unit/handler-test, PG (`copy_store.go`) dùng khi DB_HOST có.
type MasterStore interface {
	SaveMaster(ctx context.Context, m *CopyMaster) error
	GetMaster(ctx context.Context, id string) (*CopyMaster, error)
	// ListDiscoverableMasters trả APPROVED + RETIRED (chết vẫn hiện, AC-4).
	ListDiscoverableMasters(ctx context.Context) ([]*CopyMaster, error)
}

type SubStore interface {
	SaveSub(ctx context.Context, s *CopySubscription) error
	GetSub(ctx context.Context, id string) (*CopySubscription, error)
	ListActiveSubs(ctx context.Context, masterID string) ([]*CopySubscription, error)
	UpdateSub(ctx context.Context, s *CopySubscription) error
}

type BroadcastStore interface {
	AppendBroadcast(ctx context.Context, r BroadcastRecord) error
	ListByMasterIntent(ctx context.Context, intentID string) ([]BroadcastRecord, error)
	FindByFollowerOrder(ctx context.Context, clientOrderID string) (*BroadcastRecord, error)
}

// CopyAlerter báo skip-pause/CSL (mẫu HaltAlerter của KillSwitch; nil-safe).
type CopyAlerter interface {
	SendCopyAlert(ctx context.Context, sub, reason string) error
}

// CopyService điều phối copy paper-only (16-05): duyệt master, bám, fan-out,
// guard, CSL. Mọi lệnh đặt qua OMS với Paper=true — không venue call nào.
type CopyService struct {
	mu        sync.Mutex
	masters   MasterStore
	subs      SubStore
	broadcast BroadcastStore
	placeUC   *order.PlaceOrderUseCase
	cancelUC  *order.CancelOrderUseCase
	orderRepo port.OrderRepository
	guard     *security.RBACGuard
	alerter   CopyAlerter
	lotStep   int64
	minLots   int64
	// ordSeq cộng dồn vào UnixNano khi sinh OrderID: `Execute` dùng nanos
	// khi input.OrderID = 0, mà 2 lệnh trong cùng 1 tick Windows cho cùng ID
	// ⇒ ghi đè thầm trong repo (mất leg). Cộng monotonic giữ duy nhất nội
	// tiến trình mà vẫn giữ thứ tự thời gian tương đối.
	ordSeq atomic.Int64
}

func NewCopyService(masters MasterStore, subs SubStore, broadcast BroadcastStore,
	placeUC *order.PlaceOrderUseCase, cancelUC *order.CancelOrderUseCase,
	orderRepo port.OrderRepository, guard *security.RBACGuard, alerter CopyAlerter,
	lotStep, minLots int64) *CopyService {
	if lotStep <= 0 {
		lotStep = 1
	}
	if minLots <= 0 {
		minLots = 1
	}
	return &CopyService{masters: masters, subs: subs, broadcast: broadcast,
		placeUC: placeUC, cancelUC: cancelUC, orderRepo: orderRepo,
		guard: guard, alerter: alerter, lotStep: lotStep, minLots: minLots}
}

// SubmitMaster đăng ký master (maker), trạng thái PENDING — chưa discoverable.
func (s *CopyService) SubmitMaster(ctx context.Context, id, ownerSub, strategy, symbol, makerID string) (*CopyMaster, error) {
	if id == "" || ownerSub == "" || makerID == "" {
		return nil, fmt.Errorf("%w: id/sub/maker trống", ErrCopyInvalid)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.masters.GetMaster(ctx, id); err == nil {
		return nil, fmt.Errorf("%w: %s", ErrMasterExists, id)
	}
	m := &CopyMaster{ID: id, OwnerSubNo: ownerSub, StrategyID: strategy,
		Symbol: symbol, Status: MasterPending, MakerID: makerID, VersionID: 1}
	if err := s.masters.SaveMaster(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}

// ApproveMaster checker duyệt master. Tự duyệt bị chặn bởi EnforceSoD
// (ghi audit SEV-1 như mọi maker-checker khác).
func (s *CopyService) ApproveMaster(ctx context.Context, id, checkerID string) (*CopyMaster, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, err := s.masters.GetMaster(ctx, id)
	if err != nil {
		return nil, err
	}
	if s.guard != nil {
		if err := s.guard.EnforceSoD(checkerID, m.MakerID, "copy-master:"+id); err != nil {
			return nil, err
		}
	} else if checkerID == m.MakerID {
		return nil, fmt.Errorf("tự duyệt master của mình")
	}
	m.Status = MasterApproved
	m.CheckerID = checkerID
	m.VersionID++
	if err := s.masters.SaveMaster(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}

// Subscribe cho follower bám master đã APPROVED.
func (s *CopyService) Subscribe(ctx context.Context, sub *CopySubscription) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, err := s.masters.GetMaster(ctx, sub.MasterID)
	if err != nil {
		return err
	}
	if m.Status != MasterApproved {
		return fmt.Errorf("%w: %s", ErrMasterNotApproved, m.ID)
	}
	sub.VersionID = 1
	return s.subs.SaveSub(ctx, sub)
}

// MasterFillEvent là 1 leg master đã fill, cần nở ra followers.
type MasterFillEvent struct {
	MasterIntentID string
	MasterID       string
	ContractCode   string
	Side           entity.OrderSide
	MasterLots     int64
	MasterPrice    decimal.Decimal
	MasterEquity   decimal.Decimal
}

// LegResult là kết quả 1 follower leg (placed hoặc skipped có lý do —
// partial fan-out là trạng thái hợp lệ, reconcile lộ ra).
type LegResult struct {
	SubNo         string
	ClientOrderID string
	Lots          int64
	Skipped       bool
	Reason        string
}

// FanOutReport gom legs của 1 intent.
type FanOutReport struct {
	Legs []LegResult
}

// FanOut nở fill master ra followers: sizing → idempotent place (paper) → log.
// Lỗi 1 leg không chặn leg khác.
func (s *CopyService) FanOut(ctx context.Context, ev MasterFillEvent) (FanOutReport, error) {
	var rep FanOutReport
	s.mu.Lock()
	defer s.mu.Unlock()
	m, err := s.masters.GetMaster(ctx, ev.MasterID)
	if err != nil {
		return rep, err
	}
	if m.Status != MasterApproved {
		return rep, fmt.Errorf("%w: %s", ErrMasterNotApproved, m.ID)
	}
	subs, err := s.subs.ListActiveSubs(ctx, ev.MasterID)
	if err != nil {
		return rep, err
	}
	for _, sub := range subs {
		if sub.Paused {
			rep.Legs = append(rep.Legs, LegResult{SubNo: sub.FollowerSubNo, Skipped: true, Reason: "paused: không mở mới"})
			continue
		}
		leg := LegResult{SubNo: sub.FollowerSubNo,
			ClientOrderID: "CP-" + ev.MasterIntentID + "-" + sub.FollowerSubNo}
		lots, err := s.sizeLeg(sub, ev)
		if err != nil {
			leg.Skipped, leg.Reason = true, err.Error()
			rep.Legs = append(rep.Legs, leg)
			continue
		}
		if _, err := s.orderRepo.FindByClientOrderID(ctx, leg.ClientOrderID); err == nil {
			leg.Skipped, leg.Reason, leg.Lots = true, "đã đặt (idempotent)", lots
			rep.Legs = append(rep.Legs, leg)
			continue
		}
		out, err := s.placeUC.Execute(ctx, order.PlaceOrderInput{
			OrderID:       time.Now().UnixNano() + s.ordSeq.Add(1),
			ClientOrderID: leg.ClientOrderID, SubAccountNo: sub.FollowerSubNo,
			ContractCode: ev.ContractCode, Side: ev.Side, OrderType: entity.OrderTypeLO,
			Price: ev.MasterPrice, Quantity: lots, Paper: true,
		})
		if err != nil || out == nil {
			leg.Skipped, leg.Reason = true, fmt.Sprintf("đặt thất bại: %v", err)
			rep.Legs = append(rep.Legs, leg)
			continue
		}
		leg.Lots = lots
		rep.Legs = append(rep.Legs, leg)
		if err := s.broadcast.AppendBroadcast(ctx, BroadcastRecord{
			MasterIntentID: ev.MasterIntentID, MasterID: ev.MasterID,
			FollowerSubNo: sub.FollowerSubNo, FollowerClientOrder: leg.ClientOrderID,
			Side: string(ev.Side), Quantity: lots, MasterPrice: ev.MasterPrice,
		}); err != nil {
			return rep, err
		}
	}
	return rep, nil
}

func (s *CopyService) sizeLeg(sub *CopySubscription, ev MasterFillEvent) (int64, error) {
	if sub.Mode == SubModeFixed {
		return SizeFixed(sub.Amount, ev.MasterPrice, s.lotStep, s.minLots)
	}
	return SizeRatio(ev.MasterLots, ev.MasterEquity, sub.Equity, s.lotStep, s.minLots)
}

// OnFollowerFill ghi nhận fill follower: so slippage với giá master; breach
// thì skip-đếm, lần 3 liên tiếp → auto-pause + alert; fill tốt reset đếm.
func (s *CopyService) OnFollowerFill(ctx context.Context, followerClientOrderID string, fillPrice decimal.Decimal) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, err := s.broadcast.FindByFollowerOrder(ctx, followerClientOrderID)
	if err != nil {
		return err
	}
	sub, err := s.FindSub(ctx, rec.MasterID, rec.FollowerSubNo)
	if err != nil {
		return err
	}
	slip, err := SlippageBps(rec.MasterPrice, fillPrice, entity.OrderSide(rec.Side))
	if err != nil {
		return err
	}
	if slip.GreaterThan(sub.MaxSlippageBps) {
		sub.ConsecutiveSkips++
		if sub.ConsecutiveSkips >= 3 && !sub.Paused {
			sub.Paused = true
			if s.alerter != nil {
				_ = s.alerter.SendCopyAlert(ctx, sub.FollowerSubNo,
					fmt.Sprintf("copy pause: trượt %s bps quá %s (3 lần liên tiếp)", slip.StringFixed(1), sub.MaxSlippageBps))
			}
		}
	} else {
		sub.ConsecutiveSkips = 0
	}
	sub.VersionID++
	return s.subs.UpdateSub(ctx, sub)
}

// PropagateCancel lan hủy master tới mọi follower leg của intent (AC-3 nửa cancel).
func (s *CopyService) PropagateCancel(ctx context.Context, masterIntentID string) ([]LegResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	recs, err := s.broadcast.ListByMasterIntent(ctx, masterIntentID)
	if err != nil {
		return nil, err
	}
	var out []LegResult
	for _, r := range recs {
		leg := LegResult{SubNo: r.FollowerSubNo, ClientOrderID: r.FollowerClientOrder, Lots: r.Quantity}
		ord, err := s.cancelUC.Execute(ctx, order.CancelOrderInput{ClientOrderID: r.FollowerClientOrder})
		if err != nil {
			leg.Skipped, leg.Reason = true, err.Error()
		} else if err := s.closePaperLeg(ctx, ord); err != nil {
			leg.Skipped, leg.Reason = true, err.Error()
		}
		out = append(out, leg)
	}
	return out, nil
}

// CheckCSL: equity copy rơi quá csl% dưới HWM → flatten + detach, chặn mở mới.
// HWM chưa armed (<=0) thì không làm gì.
func (s *CopyService) CheckCSL(ctx context.Context, subID string, equity decimal.Decimal) (flattened int, detached bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sub, err := s.subs.GetSub(ctx, subID)
	if err != nil {
		return 0, false, err
	}
	if sub.CslPct.LessThanOrEqual(decimal.Zero) || sub.HWM.LessThanOrEqual(decimal.Zero) {
		return 0, false, nil
	}
	dd := sub.HWM.Sub(equity).Div(sub.HWM).Mul(decimal.NewFromInt(100))
	if dd.LessThan(sub.CslPct) {
		return 0, false, nil
	}
	pendings, err := s.orderRepo.ListPendingBySubAccount(ctx, sub.FollowerSubNo)
	if err != nil {
		return 0, false, err
	}
	for _, p := range pendings {
		ord, err := s.cancelUC.Execute(ctx, order.CancelOrderInput{ClientOrderID: p.ClientOrderID})
		if err != nil {
			continue
		}
		if err := s.closePaperLeg(ctx, ord); err == nil {
			flattened++
		}
	}
	sub.Detached, sub.Paused = true, true
	sub.VersionID++
	if err := s.subs.UpdateSub(ctx, sub); err != nil {
		return flattened, false, err
	}
	if s.alerter != nil {
		_ = s.alerter.SendCopyAlert(ctx, sub.FollowerSubNo,
			fmt.Sprintf("CSL: rơi %s%% quá ngưỡng %s%% — flatten %d + detach", dd.StringFixed(2), sub.CslPct, flattened))
	}
	return flattened, true, nil
}

// SettleCopy chạy settle 1 kỳ cho sub: payout + HWM mới, lưu HWM.
func (s *CopyService) SettleCopy(ctx context.Context, subID string, net, shareBps decimal.Decimal) (payout, newHWM decimal.Decimal, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sub, err := s.subs.GetSub(ctx, subID)
	if err != nil {
		return decimal.Zero, decimal.Zero, err
	}
	if shareBps.LessThanOrEqual(decimal.Zero) {
		shareBps = decimal.RequireFromString(DefaultShareBps)
	}
	payout, newHWM, err = SettleWeek(net, sub.HWM, shareBps)
	if err != nil {
		return decimal.Zero, sub.HWM, err
	}
	if payout.IsPositive() {
		sub.HWM = newHWM
		sub.VersionID++
		if err := s.subs.UpdateSub(ctx, sub); err != nil {
			return decimal.Zero, sub.HWM, err
		}
	}
	return payout, newHWM, nil
}

// ListDiscoverable ủy quyền thẳng store (APPROVED + RETIRED, AC-4).
func (s *CopyService) ListDiscoverable(ctx context.Context) ([]*CopyMaster, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.masters.ListDiscoverableMasters(ctx)
}

// BoardMasterScores trả score risk-adjusted theo master (AC-4: chết vẫn
// hiện — RETIRED có trong discoverable nên có entry khi còn subs để tính;
// master chưa có sub/equity thì vắng khỏi map, caller hiện "0").
func (s *CopyService) BoardMasterScores(ctx context.Context) (map[string]decimal.Decimal, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	masters, err := s.masters.ListDiscoverableMasters(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[string]decimal.Decimal, len(masters))
	for _, m := range masters {
		subs, err := s.subs.ListActiveSubs(ctx, m.ID)
		if err != nil {
			return nil, err
		}
		var entries []BoardEntry
		for _, sub := range subs {
			if sub.HWM.LessThanOrEqual(decimal.Zero) {
				continue
			}
			ret := sub.Equity.Sub(sub.HWM).Div(sub.HWM).Mul(decimal.NewFromInt(100))
			dd := decimal.Zero
			if sub.Equity.LessThan(sub.HWM) {
				dd = sub.HWM.Sub(sub.Equity).Div(sub.HWM).Mul(decimal.NewFromInt(100))
			}
			trades := 0
			if recs, err := s.broadcast.ListByMasterIntent(ctx, m.ID); err == nil {
				trades = len(recs)
			}
			entries = append(entries, BoardEntry{MasterID: m.ID, ReturnPct: ret,
				MDDPct:     dd,
				Trades:     trades,
				Alive:      m.Status == MasterApproved,
				Martingale: DetectMartingale(s.martingaleOf(sub)),
			})
		}
		if ranked := ScoreBoard(entries); len(ranked) > 0 {
			out[m.ID] = ranked[0].Score
		}
	}
	return out, nil
}

// martingaleOf suy dấu hiệu từ state sub (heuristic paper: skip-dồn +
// đòn bẩy ước qua equity/HWM — cờ để người xem tự quyết, không auto-loại).
func (s *CopyService) martingaleOf(sub *CopySubscription) MartingaleSignals {
	return MartingaleSignals{
		AveragingLosers: sub.ConsecutiveSkips >= 3,
		HoldingLosers:   sub.Paused && !sub.Detached,
		LeverageCreep:   !sub.Equity.IsZero() && sub.HWM.Div(sub.Equity).GreaterThan(decimal.NewFromInt(2)),
	}
}

// UpdateEquity cập nhật equity snapshot follower (caller resolve từ số dư).
func (s *CopyService) UpdateEquity(ctx context.Context, subID string, equity decimal.Decimal) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	sub, err := s.subs.GetSub(ctx, subID)
	if err != nil {
		return err
	}
	sub.Equity = equity
	sub.VersionID++
	return s.subs.UpdateSub(ctx, sub)
}

// closePaperLeg chuyển leg paper sang CANCELED sau khi cancel request gửi
// xong. Leg paper không bao giờ nhận execution report từ venue nên không thể
// chờ ack như lệnh live (mẫu KillSwitch.Halt: Cancel + Save tại chỗ).
func (s *CopyService) closePaperLeg(ctx context.Context, ord *entity.Order) error {
	if ord == nil {
		return fmt.Errorf("leg rỗng")
	}
	if err := ord.Cancel(); err != nil {
		return err
	}
	return s.orderRepo.Save(ctx, ord)
}

func (s *CopyService) FindSub(ctx context.Context, masterID, followerSub string) (*CopySubscription, error) {
	subs, err := s.subs.ListActiveSubs(ctx, masterID)
	if err != nil {
		return nil, err
	}
	for _, sub := range subs {
		if sub.FollowerSubNo == followerSub {
			return sub, nil
		}
	}
	return nil, fmt.Errorf("%w: %s/%s", ErrSubNotFound, masterID, followerSub)
}
