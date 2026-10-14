package spread

import (
	"context"
	"fmt"
	"sync"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/usecase/order"
)

// 15-02 — Spread order path (EPC-11). Dat cap long/short cung luc, atomicity
// kieu OCO 12-02: chan 1 gui truoc; chan 2 that bai thi huy chan 1 (rollback),
// khong de 1 chan treo. Paper-only o plan nay (PlaceOrderUseCase.Paper=true).

type SpreadGroupStatus string

const (
	SpreadGroupActive  SpreadGroupStatus = "ACTIVE"
	SpreadGroupDone    SpreadGroupStatus = "DONE"
	SpreadGroupAborted SpreadGroupStatus = "ABORTED" // chan 2 that bai, ca cap rollback
)

type SpreadGroup struct {
	GroupID      string
	PairID       string
	SubAccountNo string
	LegA         *entity.Order // long chan A
	LegB         *entity.Order // short chan B
	Status       SpreadGroupStatus
	mu           *sync.Mutex
}

// SpreadLegInput mo ta 1 chan: contract + side + price + qty.
type SpreadLegInput struct {
	ContractCode string
	Side         entity.OrderSide
	Price        decimal.Decimal
	Quantity     int64
}

type PlaceSpreadInput struct {
	PairID       string
	SubAccountNo string
	LegA         SpreadLegInput
	LegB         SpreadLegInput
	// Paper bat buoc o 15-02: true => PlaceOrderUseCase bo venue, van SENT.
	Paper bool
}

type PlaceSpreadOutput struct {
	Group *SpreadGroup
}

type SpreadManager struct {
	pairRepo  port.SpreadPairRepository
	placeUC   *order.PlaceOrderUseCase
	orderRepo port.OrderRepository
	mu        sync.RWMutex
	groups    map[string]*SpreadGroup
	legGroup  map[int64]string
	seq       int64
}

func NewSpreadManager(pairRepo port.SpreadPairRepository, placeUC *order.PlaceOrderUseCase, orderRepo port.OrderRepository) *SpreadManager {
	return &SpreadManager{
		pairRepo:  pairRepo,
		placeUC:   placeUC,
		orderRepo: orderRepo,
		groups:    make(map[string]*SpreadGroup),
		legGroup:  make(map[int64]string),
	}
}

func (m *SpreadManager) validate(in PlaceSpreadInput) error {
	if in.LegA.ContractCode == "" || in.LegB.ContractCode == "" {
		return fmt.Errorf("spread: thieu contract 1 chan")
	}
	if in.LegA.ContractCode == in.LegB.ContractCode {
		return fmt.Errorf("spread: 2 chan phai khac contract")
	}
	// Cap spread = long 1 chan + short chan con lai (nguoc side).
	if in.LegA.Side == in.LegB.Side {
		return fmt.Errorf("spread: 2 chan phai nguoc side (long + short)")
	}
	if in.LegA.Side != entity.SideBuy && in.LegA.Side != entity.SideSell {
		return fmt.Errorf("spread: leg A side khong hop le (%s)", in.LegA.Side)
	}
	if in.LegA.Price.Sign() <= 0 || in.LegB.Price.Sign() <= 0 {
		return fmt.Errorf("spread: gia phai > 0")
	}
	if in.LegA.Quantity <= 0 || in.LegB.Quantity <= 0 {
		return fmt.Errorf("spread: qty phai > 0")
	}
	return nil
}

// PlaceSpread dat cap atomic. Validate pair ACTIVE (repo 15-01) truoc khi gui
// chan nao; chan 1 SENT truoc, chan 2 that bai thi rollback chan 1.
func (m *SpreadManager) PlaceSpread(ctx context.Context, in PlaceSpreadInput) (*PlaceSpreadOutput, error) {
	if err := m.validate(in); err != nil {
		return nil, err
	}
	pair, err := m.pairRepo.GetByID(ctx, in.PairID)
	if err != nil {
		return nil, fmt.Errorf("spread: khong tim thay pair %s: %w", in.PairID, err)
	}
	if pair.Status != entity.SpreadPairActive {
		return nil, fmt.Errorf("spread: pair %s khong ACTIVE (status=%s)", in.PairID, pair.Status)
	}

	m.mu.Lock()
	m.seq++
	gid := fmt.Sprintf("SG-%s-%d", in.PairID, m.seq)
	group := &SpreadGroup{GroupID: gid, PairID: in.PairID, SubAccountNo: in.SubAccountNo, Status: SpreadGroupActive, mu: &sync.Mutex{}}
	m.groups[gid] = group
	m.mu.Unlock()

	// Chan A (long) truoc.
	legAOut, err := m.placeLeg(ctx, in, in.LegA)
	if err != nil {
		m.mu.Lock()
		delete(m.groups, gid)
		m.mu.Unlock()
		return nil, fmt.Errorf("spread: dat chan A that bai: %w", err)
	}
	group.LegA = legAOut
	m.mu.Lock()
	m.legGroup[legAOut.OrderID] = gid
	m.mu.Unlock()

	// Chan B (short) sau; that bai thi huy chan A.
	legBOut, err := m.placeLeg(ctx, in, in.LegB)
	if err != nil {
		// Rollback chan A: in-memory CANCELED (paper, khong co venue cancel).
		_ = legAOut.Cancel()
		_ = m.orderRepo.Save(ctx, legAOut)
		group.mu.Lock()
		group.Status = SpreadGroupAborted
		group.mu.Unlock()
		return nil, fmt.Errorf("spread: chan B that bai, da huy chan A: %w", err)
	}
	group.LegB = legBOut
	group.Status = SpreadGroupDone
	m.mu.Lock()
	m.legGroup[legBOut.OrderID] = gid
	m.mu.Unlock()

	return &PlaceSpreadOutput{Group: group}, nil
}

func (m *SpreadManager) placeLeg(ctx context.Context, in PlaceSpreadInput, leg SpreadLegInput) (*entity.Order, error) {
	m.mu.Lock()
	m.seq++
	orderID := 700000000 + m.seq
	m.mu.Unlock()
	out, err := m.placeUC.Execute(ctx, order.PlaceOrderInput{
		OrderID:       orderID,
		ClientOrderID: fmt.Sprintf("%s-%s", in.PairID, leg.ContractCode),
		SubAccountNo:  in.SubAccountNo,
		ContractCode:  leg.ContractCode,
		Side:          leg.Side,
		OrderType:     entity.OrderTypeLO,
		Price:         leg.Price,
		Quantity:      leg.Quantity,
		Paper:         in.Paper,
	})
	if err != nil {
		return nil, err
	}
	return out.Order, nil
}

func (m *SpreadManager) Group(_ context.Context, groupID string) (SpreadGroup, bool) {
	m.mu.RLock()
	g, ok := m.groups[groupID]
	m.mu.RUnlock()
	if !ok {
		return SpreadGroup{}, false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	copied := *g
	copied.mu = nil
	return copied, true
}
