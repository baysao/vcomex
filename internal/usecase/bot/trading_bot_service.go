package bot

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/usecase/order"
)

// ErrTradingBotWrongStatus cho chuyển trạng thái sai thứ tự (handler map sang 409).
var ErrTradingBotWrongStatus = errors.New("trading bot: wrong status for action")

// ErrTradingBotForbidden cho truy cập bot của chủ khác (handler map sang 403).
var ErrTradingBotForbidden = errors.New("trading bot: not owner")

// TradingBotService quản vòng đời bot paper (16-21 AC-1): DRAFT→RUNNING→PAUSED→STOPPED.
// Grid dùng GridEngine có sẵn qua OMS Paper=true; 4 loại còn lại RUNNING không engine,
// fills ghi thủ công simulated=true (engine PnL riêng để plan sau).
type TradingBotService struct {
	mu        sync.Mutex
	repo      port.TradingBotRepository
	placeUC   *order.PlaceOrderUseCase
	orderRepo port.OrderRepository
	kill      *KillSwitch
	engines   map[string]*GridEngine
	seq       atomic.Int64
}

func NewTradingBotService(repo port.TradingBotRepository, placeUC *order.PlaceOrderUseCase, orderRepo port.OrderRepository, kill *KillSwitch) *TradingBotService {
	return &TradingBotService{
		repo: repo, placeUC: placeUC, orderRepo: orderRepo, kill: kill,
		engines: make(map[string]*GridEngine),
	}
}

func (s *TradingBotService) loadOwned(ctx context.Context, owner, id string) (*entity.TradingBot, error) {
	b, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if b.OwnerSubNo != strings.TrimSpace(owner) {
		return nil, ErrTradingBotForbidden
	}
	return b, nil
}

// Create tạo instance DRAFT (validate entity ngay, fail-fast).
func (s *TradingBotService) Create(ctx context.Context, owner string, typ entity.BotType, symbol, direction string, leverageX int, params []byte, capital decimal.Decimal) (*entity.TradingBot, error) {
	id := fmt.Sprintf("TB-%d", time.Now().UnixNano()+s.seq.Add(1))
	b, err := entity.NewTradingBot(id, owner, typ, symbol, direction, leverageX, params, capital)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Save(ctx, b); err != nil {
		return nil, err
	}
	return b, nil
}

// gridConfigFromParams map params UI sang GridConfig. Fee/slip/target/minNotional
// UI không có ⇒ 0 (không bịa số venue); Validate lúc Create đã chặn range/capital xấu.
func gridConfigFromParams(symbol string, gp *entity.GridParams, capital decimal.Decimal) GridConfig {
	return GridConfig{
		Symbol: symbol, Lower: gp.Lower.Decimal, Upper: gp.Upper.Decimal, N: gp.N,
		Capital: capital, FeeBps: decimal.Zero, SlippageBps: decimal.Zero,
		TargetBps: decimal.Zero, MinNotional: decimal.Zero,
	}
}

// Start chuyển DRAFT→RUNNING. Grid rải ladder paper; loại khác chỉ đổi trạng thái.
func (s *TradingBotService) Start(ctx context.Context, owner, id string, entryPrice decimal.Decimal) (*entity.TradingBot, error) {
	b, err := s.loadOwned(ctx, owner, id)
	if err != nil {
		return nil, err
	}
	if b.Status != entity.BotStatusDraft {
		return nil, fmt.Errorf("%w: start cần DRAFT (đang %s)", ErrTradingBotWrongStatus, b.Status)
	}
	if err := s.kill.CheckAllowed(); err != nil {
		return nil, err
	}
	if b.Type == entity.BotTypeFuturesGrid {
		raw, err := entity.ParseBotParams(b.Type, b.ParamsJSON)
		if err != nil {
			return nil, err
		}
		cfg := gridConfigFromParams(b.Symbol, raw.(*entity.GridParams), b.Capital)
		eng, err := NewGridEngine(b.ID, cfg, b.OwnerSubNo, s.placeUC, true, s.kill)
		if err != nil {
			return nil, err
		}
		if err := eng.PlaceLadder(ctx, entryPrice); err != nil {
			return nil, err
		}
		s.mu.Lock()
		s.engines[b.ID] = eng
		s.mu.Unlock()
	}
	if err := s.repo.UpdateStatus(ctx, id, b.Version, entity.BotStatusRunning); err != nil {
		return nil, err
	}
	return s.repo.FindByID(ctx, id)
}

// Pause chuyển RUNNING→PAUSED (giữ legs).
func (s *TradingBotService) Pause(ctx context.Context, owner, id string) (*entity.TradingBot, error) {
	b, err := s.loadOwned(ctx, owner, id)
	if err != nil {
		return nil, err
	}
	if b.Status != entity.BotStatusRunning {
		return nil, fmt.Errorf("%w: pause cần RUNNING (đang %s)", ErrTradingBotWrongStatus, b.Status)
	}
	s.mu.Lock()
	if eng, ok := s.engines[id]; ok {
		eng.Pause()
	}
	s.mu.Unlock()
	if err := s.repo.UpdateStatus(ctx, id, b.Version, entity.BotStatusPaused); err != nil {
		return nil, err
	}
	return s.repo.FindByID(ctx, id)
}

// Resume chuyển PAUSED→RUNNING.
func (s *TradingBotService) Resume(ctx context.Context, owner, id string) (*entity.TradingBot, error) {
	b, err := s.loadOwned(ctx, owner, id)
	if err != nil {
		return nil, err
	}
	if b.Status != entity.BotStatusPaused {
		return nil, fmt.Errorf("%w: resume cần PAUSED (đang %s)", ErrTradingBotWrongStatus, b.Status)
	}
	if err := s.kill.CheckAllowed(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	if eng, ok := s.engines[id]; ok {
		eng.Resume()
	}
	s.mu.Unlock()
	if err := s.repo.UpdateStatus(ctx, id, b.Version, entity.BotStatusRunning); err != nil {
		return nil, err
	}
	return s.repo.FindByID(ctx, id)
}

// Stop chuyển RUNNING/PAUSED→STOPPED (kết thúc, không mở mới).
func (s *TradingBotService) Stop(ctx context.Context, owner, id string) (*entity.TradingBot, error) {
	b, err := s.loadOwned(ctx, owner, id)
	if err != nil {
		return nil, err
	}
	if b.Status != entity.BotStatusRunning && b.Status != entity.BotStatusPaused {
		return nil, fmt.Errorf("%w: stop cần RUNNING/PAUSED (đang %s)", ErrTradingBotWrongStatus, b.Status)
	}
	s.mu.Lock()
	if eng, ok := s.engines[id]; ok {
		eng.Pause()
	}
	s.mu.Unlock()
	if err := s.repo.UpdateStatus(ctx, id, b.Version, entity.BotStatusStopped); err != nil {
		return nil, err
	}
	return s.repo.FindByID(ctx, id)
}

// RecordFill ghi fill thủ công (loại không-engine), simulated=true, code idempotent.
func (s *TradingBotService) RecordFill(ctx context.Context, owner, id, side, code string, price, qty decimal.Decimal) error {
	b, err := s.loadOwned(ctx, owner, id)
	if err != nil {
		return err
	}
	if b.Status != entity.BotStatusRunning {
		return fmt.Errorf("%w: record fill cần RUNNING (đang %s)", ErrTradingBotWrongStatus, b.Status)
	}
	if side != "BUY" && side != "SELL" {
		return fmt.Errorf("%w: side phải BUY/SELL", entity.ErrTradingBotInvalid)
	}
	if price.LessThanOrEqual(decimal.Zero) || qty.LessThanOrEqual(decimal.Zero) {
		return fmt.Errorf("%w: price/qty phải > 0", entity.ErrTradingBotInvalid)
	}
	return s.repo.AppendFill(ctx, &port.TradingBotFill{
		InstanceID: id, Code: strings.TrimSpace(code), Side: side,
		Price: price, Qty: qty, Fee: decimal.Zero, Simulated: true,
	})
}

// Get/List/Fills kèm guard sở hữu.
func (s *TradingBotService) Get(ctx context.Context, owner, id string) (*entity.TradingBot, error) {
	return s.loadOwned(ctx, owner, id)
}

func (s *TradingBotService) List(ctx context.Context, owner string) ([]*entity.TradingBot, error) {
	return s.repo.ListByOwner(ctx, strings.TrimSpace(owner))
}

func (s *TradingBotService) Fills(ctx context.Context, owner, id string) ([]*port.TradingBotFill, error) {
	if _, err := s.loadOwned(ctx, owner, id); err != nil {
		return nil, err
	}
	return s.repo.ListFills(ctx, id)
}
