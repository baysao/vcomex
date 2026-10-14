package entity

import (
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

// Phase 15 - Spread Trading (EPC-11): correlation registry.
// rho = he so tuong quan 0-1 (decimal, khong float — Rule 1).
// Cap legs luon phan biet; UNIQUE cap o schema chan mirror.

type SpreadPairStatus string

const (
	SpreadPairDraft           SpreadPairStatus = "DRAFT"
	SpreadPairPendingApproval SpreadPairStatus = "PENDING_APPROVAL"
	SpreadPairActive          SpreadPairStatus = "ACTIVE"
	SpreadPairSuspended       SpreadPairStatus = "SUSPENDED"
)

type SpreadOffsetMethod string

const (
	SpreadOffsetMaxLeg      SpreadOffsetMethod = "MAX_LEG"
	SpreadOffsetSumDiscount SpreadOffsetMethod = "SUM_DISCOUNT"
)

type SpreadPair struct {
	PairID           string             `db:"pair_id" json:"pair_id"`
	LegAContract     string             `db:"leg_a_contract" json:"leg_a_contract"`
	LegBContract     string             `db:"leg_b_contract" json:"leg_b_contract"`
	CorrelationRatio decimal.Decimal    `db:"correlation_ratio" json:"correlation_ratio"`
	OffsetMethod     SpreadOffsetMethod `db:"offset_method" json:"offset_method"`
	Status           SpreadPairStatus   `db:"status" json:"status"`
	MakerID          string             `db:"maker_id" json:"maker_id"`
	CheckerID        string             `db:"checker_id" json:"checker_id"`
	VersionID        int64              `db:"version_id" json:"version_id"`
	CreatedAt        time.Time          `db:"created_at" json:"created_at"`
	UpdatedAt        time.Time          `db:"updated_at" json:"updated_at"`
}

func (p *SpreadPair) Validate() error {
	if strings.TrimSpace(p.PairID) == "" {
		return fmt.Errorf("spread pair: pair_id is required")
	}
	a, b := strings.TrimSpace(p.LegAContract), strings.TrimSpace(p.LegBContract)
	if a == "" || b == "" {
		return fmt.Errorf("spread pair %s: leg contracts are required", p.PairID)
	}
	if a == b {
		return fmt.Errorf("spread pair %s: legs must differ", p.PairID)
	}
	if p.CorrelationRatio.IsNegative() || p.CorrelationRatio.GreaterThan(decimal.NewFromInt(1)) {
		return fmt.Errorf("spread pair %s: %w (got %s)", p.PairID, ErrInvalidCorrelationRatio, p.CorrelationRatio)
	}
	if p.OffsetMethod != SpreadOffsetMaxLeg && p.OffsetMethod != SpreadOffsetSumDiscount {
		return fmt.Errorf("spread pair %s: offset_method invalid (got %q)", p.PairID, p.OffsetMethod)
	}
	switch p.Status {
	case SpreadPairDraft, SpreadPairPendingApproval, SpreadPairActive, SpreadPairSuspended:
	default:
		return fmt.Errorf("spread pair %s: status invalid (got %q)", p.PairID, p.Status)
	}
	// checker chỉ được gán khi duyệt (ACTIVE). DRAFT/PENDING_APPROVAL hợp lệ khi
	// còn trống — maker mới lập đơn, checker chưa phân công.
	if p.Status == SpreadPairActive {
		if strings.TrimSpace(p.MakerID) == "" || strings.TrimSpace(p.CheckerID) == "" {
			return fmt.Errorf("spread pair %s: maker and checker are required at %s", p.PairID, p.Status)
		}
		return nil
	}
	if strings.TrimSpace(p.MakerID) == "" {
		return fmt.Errorf("spread pair %s: maker is required", p.PairID)
	}
	return nil
}

var spreadPairTransitions = map[SpreadPairStatus][]SpreadPairStatus{
	SpreadPairDraft:           {SpreadPairPendingApproval},
	SpreadPairPendingApproval: {SpreadPairActive, SpreadPairDraft},
	SpreadPairActive:          {SpreadPairSuspended},
	SpreadPairSuspended:       {SpreadPairActive},
}

func (s SpreadPairStatus) CanTransitionTo(next SpreadPairStatus) bool {
	for _, v := range spreadPairTransitions[s] {
		if v == next {
			return true
		}
	}
	return false
}

type SpreadPairApproval struct {
	ApprovalID int64     `db:"approval_id" json:"approval_id"`
	PairID     string    `db:"pair_id" json:"pair_id"`
	Action     string    `db:"action" json:"action"`
	MakerID    string    `db:"maker_id" json:"maker_id"`
	CheckerID  string    `db:"checker_id" json:"checker_id"`
	DecidedAt  time.Time `db:"decided_at" json:"decided_at"`
	Note       string    `db:"note" json:"note"`
}

func (a *SpreadPairApproval) Validate() error {
	if strings.TrimSpace(a.PairID) == "" {
		return fmt.Errorf("spread approval: pair_id is required")
	}
	switch a.Action {
	case "CREATE", "UPDATE", "SUSPEND":
	default:
		return fmt.Errorf("spread approval: action invalid (got %q)", a.Action)
	}
	if strings.TrimSpace(a.MakerID) == "" || strings.TrimSpace(a.CheckerID) == "" {
		return fmt.Errorf("spread approval: maker and checker are required")
	}
	return nil
}
