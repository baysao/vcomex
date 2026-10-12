package copy

import (
	"time"

	"github.com/shopspring/decimal"
)

// MasterStatus vòng đời master copy (paper-only, 16-05 AC-4): chỉ APPROVED
// mới discoverable (lên leaderboard / nhận follower mới).
type MasterStatus string

const (
	MasterPending  MasterStatus = "PENDING"
	MasterApproved MasterStatus = "APPROVED"
	MasterPaused   MasterStatus = "PAUSED"
	MasterRetired  MasterStatus = "RETIRED" // strategy chết vẫn hiện leaderboard
)

// SubMode cách tính qty follower.
type SubMode string

const (
	SubModeRatio SubMode = "RATIO" // theo tỉ lệ equity follower/master
	SubModeFixed SubMode = "FIXED" // số tiền cố định / giá
)

// CopyMaster là hồ sơ master: maker đăng ký, checker duyệt (không tự duyệt).
type CopyMaster struct {
	ID         string
	OwnerSubNo string
	StrategyID string
	Symbol     string
	Status     MasterStatus
	MakerID    string
	CheckerID  string
	RiskScore  decimal.Decimal
	VersionID  int64
	CreatedAt  time.Time
}

// CopySubscription là 1 follower bám 1 master, mang guard + HWM state.
type CopySubscription struct {
	ID               string
	MasterID         string
	FollowerSubNo    string
	Mode             SubMode
	Amount           decimal.Decimal // RATIO: tỉ lệ (0.02); FIXED: số tiền
	Equity           decimal.Decimal // equity follower snapshot (caller cập nhật)
	MaxSlippageBps   decimal.Decimal
	CslPct           decimal.Decimal // 0 = tắt CSL
	HWM              decimal.Decimal // high-water mark cho settle
	ConsecutiveSkips int
	Paused           bool
	Detached         bool // CSL detach: chặn mở mới
	VersionID        int64
	CreatedAt        time.Time
}

// BroadcastRecord ánh xạ 1 leg master → leg follower (trace + cancel lan).
type BroadcastRecord struct {
	ID                  int64
	MasterIntentID      string
	MasterID            string
	FollowerSubNo       string
	FollowerClientOrder string // UNIQUE = idempotency key
	Side                string
	Quantity            int64
	MasterPrice         decimal.Decimal
	CreatedAt           time.Time
}
