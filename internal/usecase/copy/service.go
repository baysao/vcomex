package copy

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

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
	ErrCopyForbidden     = errors.New("không có quyền copy")
)

// MasterStore/SubStore/BroadcastStore là seam lưu trữ: mem dùng cho
// unit/handler-test, PG (`copy_store.go`) dùng khi DB_HOST có.
type MasterStore interface {
	SaveMaster(ctx context.Context, m *CopyMaster) error
	GetMaster(ctx context.Context, id string) (*CopyMaster, error)
	// ListDiscoverableMasters trả APPROVED + RETIRED (chết vẫn hiện, AC-4).
	ListDiscoverableMasters(ctx context.Context) ([]*CopyMaster, error)
	// ListOwnerMasters trả mọi master của owner (kể PENDING — 16-11).
	ListOwnerMasters(ctx context.Context, ownerSubNo string) ([]*CopyMaster, error)
}

type SubStore interface {
	SaveSub(ctx context.Context, s *CopySubscription) error
	GetSub(ctx context.Context, id string) (*CopySubscription, error)
	ListActiveSubs(ctx context.Context, masterID string) ([]*CopySubscription, error)
	// ListFollowerSubs trả subs của 1 follower (kể cả paused; detached KHÔNG —
	// tab Đóng không có nguồn hiển thị nên detach giấu hẳn, 16-08).
	ListFollowerSubs(ctx context.Context, followerSubNo string) ([]*CopySubscription, error)
	UpdateSub(ctx context.Context, s *CopySubscription) error
}

type BroadcastStore interface {
	AppendBroadcast(ctx context.Context, r BroadcastRecord) error
	ListByMasterIntent(ctx context.Context, intentID string) ([]BroadcastRecord, error)
	FindByFollowerOrder(ctx context.Context, clientOrderID string) (*BroadcastRecord, error)
}

// FillStore là seam ledger fills + realized + snapshots metric master (16-13).
type FillStore interface {
	AppendFill(ctx context.Context, f MasterFill) error
	// ListOpenFills trả fills còn open-lots (matched < lots) theo FIFO.
	ListOpenFills(ctx context.Context, masterID, symbol string) ([]*MasterFill, error)
	ListFillsSince(ctx context.Context, masterID string, since time.Time) ([]*MasterFill, error)
	GetFill(ctx context.Context, intentID string) (*MasterFill, error)
	MarkFillMatched(ctx context.Context, intentID string, matchedLots int64) error
	AppendRealized(ctx context.Context, r MasterRealized) error
	ListRealizedSince(ctx context.Context, masterID string, since time.Time) ([]*MasterRealized, error)
	UpsertSnap(ctx context.Context, s MasterEquitySnap) error
	ListSnaps(ctx context.Context, masterID string, limit int) ([]*MasterEquitySnap, error)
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
	fills     FillStore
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

func NewCopyService(masters MasterStore, subs SubStore, broadcast BroadcastStore, fills FillStore,
	placeUC *order.PlaceOrderUseCase, cancelUC *order.CancelOrderUseCase,
	orderRepo port.OrderRepository, guard *security.RBACGuard, alerter CopyAlerter,
	lotStep, minLots int64) *CopyService {
	if lotStep <= 0 {
		lotStep = 1
	}
	if minLots <= 0 {
		minLots = 1
	}
	return &CopyService{masters: masters, subs: subs, broadcast: broadcast, fills: fills,
		placeUC: placeUC, cancelUC: cancelUC, orderRepo: orderRepo,
		guard: guard, alerter: alerter, lotStep: lotStep, minLots: minLots}
}

// checkMasterProfile validate hồ sơ be-leader (16-11): nickname optional
// (rỗng → hiện master_id), intro ≤ 500 runes, visibility rỗng = PUBLIC.
func checkMasterProfile(nickname, intro string, visibility MasterVisibility) (MasterVisibility, error) {
	nickname = strings.TrimSpace(nickname)
	if n := utf8.RuneCountInString(nickname); nickname != "" && (n < 2 || n > 32) {
		return "", fmt.Errorf("%w: nickname 2-32 ký tự", ErrCopyInvalid)
	}
	if utf8.RuneCountInString(intro) > 500 {
		return "", fmt.Errorf("%w: intro tối đa 500 ký tự", ErrCopyInvalid)
	}
	if visibility == "" {
		visibility = MasterPublic
	}
	if visibility != MasterPublic && visibility != MasterPrivate {
		return "", fmt.Errorf("%w: visibility chỉ PUBLIC|PRIVATE", ErrCopyInvalid)
	}
	return visibility, nil
}

// SubmitMaster đăng ký master (maker), trạng thái PENDING — chưa discoverable.
func (s *CopyService) SubmitMaster(ctx context.Context, id, ownerSub, strategy, symbol, makerID string) (*CopyMaster, error) {
	return s.SubmitMasterProfile(ctx, id, ownerSub, strategy, symbol, "", "", "", makerID)
}

// SubmitMasterProfile như SubmitMaster + hồ sơ (nickname/intro/visibility).
func (s *CopyService) SubmitMasterProfile(ctx context.Context, id, ownerSub, strategy, symbol, nickname, intro string, visibility MasterVisibility, makerID string) (*CopyMaster, error) {
	if id == "" || ownerSub == "" || makerID == "" {
		return nil, fmt.Errorf("%w: id/sub/maker trống", ErrCopyInvalid)
	}
	visibility, err := checkMasterProfile(nickname, intro, visibility)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.masters.GetMaster(ctx, id); err == nil {
		return nil, fmt.Errorf("%w: %s", ErrMasterExists, id)
	}
	m := &CopyMaster{ID: id, OwnerSubNo: ownerSub, StrategyID: strategy,
		Symbol: symbol, Status: MasterPending, Nickname: strings.TrimSpace(nickname),
		Intro: intro, Visibility: visibility, MakerID: makerID, VersionID: 1}
	if err := s.masters.SaveMaster(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}

// UpdateMasterProfile sửa hồ sơ của chính maker (không phải duyệt tiền nên
// chỉ check maker, không SoD; giữ VersionID++ theo nếp optimistic).
func (s *CopyService) UpdateMasterProfile(ctx context.Context, id, makerID, nickname, intro string, visibility MasterVisibility) (*CopyMaster, error) {
	visibility, err := checkMasterProfile(nickname, intro, visibility)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	m, err := s.masters.GetMaster(ctx, id)
	if err != nil {
		return nil, err
	}
	if m.MakerID != makerID {
		return nil, fmt.Errorf("%w: chỉ maker sửa hồ sơ", ErrCopyForbidden)
	}
	m.Nickname, m.Intro, m.Visibility = strings.TrimSpace(nickname), intro, visibility
	m.VersionID++
	if err := s.masters.SaveMaster(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}

// ListOwnerMasters ủy quyền thẳng store (mọi status — 16-11).
func (s *CopyService) ListOwnerMasters(ctx context.Context, ownerSubNo string) ([]*CopyMaster, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.masters.ListOwnerMasters(ctx, ownerSubNo)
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
	// 16-13: ghi fill master + khớp FIFO (lỗi metric không chặn legs đã đặt).
	if err := s.recordMasterFill(ctx, ev); err != nil {
		return rep, err
	}
	return rep, nil
}

// recordMasterFill ghi fill master rồi khớp FIFO với opens cùng symbol.
// Quy ước dấu: BUY mở long (+), SELL đóng long (−); open âm = short, match
// ngược. Points 1 lot đóng = (giá đóng − giá mở) × dấu-hướng-open.
func (s *CopyService) recordMasterFill(ctx context.Context, ev MasterFillEvent) error {
	now := time.Now().UTC()
	if err := s.fills.AppendFill(ctx, MasterFill{IntentID: ev.MasterIntentID,
		MasterID: ev.MasterID, Symbol: ev.ContractCode, Side: ev.Side,
		QtyLots: ev.MasterLots, Price: ev.MasterPrice, CreatedAt: now}); err != nil {
		return err
	}
	self, err := s.fills.GetFill(ctx, ev.MasterIntentID)
	if err != nil {
		return err
	}
	if self.MatchedLots >= self.QtyLots {
		return nil
	}
	opens, err := s.fills.ListOpenFills(ctx, ev.MasterID, ev.ContractCode)
	if err != nil {
		return err
	}
	remain := ev.MasterLots
	for _, o := range opens {
		if o.IntentID == ev.MasterIntentID || remain <= 0 {
			continue
		}
		if o.Side == ev.Side {
			continue
		}
		open := o.QtyLots - o.MatchedLots
		take := remain
		if open < take {
			take = open
		}
		// Hướng open: BUY-open thì lãi khi giá lên; SELL-open (short) ngược lại.
		dir := decimal.NewFromInt(1)
		if o.Side != entity.SideBuy {
			dir = decimal.NewFromInt(-1)
		}
		points := ev.MasterPrice.Sub(o.Price).Mul(decimal.NewFromInt(take)).Mul(dir)
		if err := s.fills.AppendRealized(ctx, MasterRealized{MasterID: ev.MasterID,
			Symbol: ev.ContractCode, CloseIntent: ev.MasterIntentID, OpenIntent: o.IntentID,
			Points: points, Lots: take, CreatedAt: now}); err != nil {
			return err
		}
		if err := s.fills.MarkFillMatched(ctx, o.IntentID, o.MatchedLots+take); err != nil {
			return err
		}
		remain -= take
		// Self-mark cộng dồn đơn điệu: retry chỉ cộng phần khớp mới (opens đã
		// khớp hiện remainder giảm nên không khớp lại; realized dedupe theo cặp).
		if err := s.fills.MarkFillMatched(ctx, ev.MasterIntentID, self.MatchedLots+(ev.MasterLots-remain)); err != nil {
			return err
		}
	}
	return s.snapMasterDay(ctx, ev.MasterID)
}

// snapMasterDay chốt cumulative-points hôm nay cho sparkline (16-13).
func (s *CopyService) snapMasterDay(ctx context.Context, masterID string) error {
	all, err := s.fills.ListRealizedSince(ctx, masterID, time.Time{})
	if err != nil {
		return err
	}
	total := decimal.Zero
	for _, r := range all {
		total = total.Add(r.Points)
	}
	return s.fills.UpsertSnap(ctx, MasterEquitySnap{MasterID: masterID,
		Day: time.Now().UTC().Format("2006-01-02"), CumPoints: total})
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

// FollowerTotals là thẻ số trang quản lý (16-08): đếm + SUM decimal (caller
// StringFixed, không float).
type FollowerTotals struct {
	Active      int
	Paused      int
	EquityTotal decimal.Decimal
	AmountTotal decimal.Decimal
}

// MasterMetrics là metric thật của master trong cửa sổ ngày (16-13).
// PNL đơn vị ĐIỂM (chưa multiplier — không phải tiền, xem 16-13-PLAN).
type MasterMetrics struct {
	RealizedPoints decimal.Decimal
	Legs           int64
	VolumeLots     int64
	ActiveDays     int
	WinRatePct     decimal.Decimal
	MddPoints      decimal.Decimal
	Followers      int
	AUM            decimal.Decimal
	Spark          []decimal.Decimal
}

// MasterMetrics tính metric master: fills/realized/snaps + subs.
func (s *CopyService) MasterMetrics(ctx context.Context, masterID string, days int) (MasterMetrics, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if days <= 0 {
		days = 30
	}
	var mm MasterMetrics
	since := time.Now().UTC().AddDate(0, 0, -days)
	fills, err := s.fills.ListFillsSince(ctx, masterID, since)
	if err != nil {
		return mm, err
	}
	realized, err := s.fills.ListRealizedSince(ctx, masterID, since)
	if err != nil {
		return mm, err
	}
	daySet := map[string]bool{}
	for _, f := range fills {
		mm.Legs++
		mm.VolumeLots += f.QtyLots
		daySet[f.CreatedAt.UTC().Format("2006-01-02")] = true
	}
	wins := 0
	for _, r := range realized {
		mm.RealizedPoints = mm.RealizedPoints.Add(r.Points)
		if r.Points.IsPositive() {
			wins++
		}
		daySet[r.CreatedAt.UTC().Format("2006-01-02")] = true
	}
	mm.ActiveDays = len(daySet)
	if len(realized) > 0 {
		mm.WinRatePct = decimal.NewFromInt(int64(wins)).Mul(decimal.NewFromInt(100)).Div(decimal.NewFromInt(int64(len(realized))))
	}
	snaps, err := s.fills.ListSnaps(ctx, masterID, days)
	if err != nil {
		return mm, err
	}
	// Snaps mới-trước → đảo để duyệt xuôi; MDD = peak-to-trough lớn nhất.
	peak := decimal.Zero
	first := true
	for i := len(snaps) - 1; i >= 0; i-- {
		v := snaps[i].CumPoints
		mm.Spark = append(mm.Spark, v)
		if first || v.GreaterThan(peak) {
			peak = v
			first = false
		}
		if dd := peak.Sub(v); dd.GreaterThan(mm.MddPoints) {
			mm.MddPoints = dd
		}
	}
	subs, err := s.subs.ListActiveSubs(ctx, masterID)
	if err != nil {
		return mm, err
	}
	for _, sub := range subs {
		mm.Followers++
		mm.AUM = mm.AUM.Add(sub.Equity)
	}
	return mm, nil
}

// ListFollowerSubs trả subs chưa detach của follower + totals (detached giấu).
func (s *CopyService) ListFollowerSubs(ctx context.Context, followerSubNo string) ([]*CopySubscription, FollowerTotals, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	all, err := s.subs.ListFollowerSubs(ctx, followerSubNo)
	if err != nil {
		return nil, FollowerTotals{}, err
	}
	var out []*CopySubscription
	var t FollowerTotals
	for _, sub := range all {
		if sub.Detached {
			continue
		}
		out = append(out, sub)
		if sub.Paused {
			t.Paused++
		} else {
			t.Active++
		}
		t.EquityTotal = t.EquityTotal.Add(sub.Equity)
		t.AmountTotal = t.AmountTotal.Add(sub.Amount)
	}
	return out, t, nil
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
