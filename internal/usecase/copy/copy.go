package copy

import (
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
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

// MasterVisibility quyết định discoverable (16-11): PRIVATE giấu khỏi
// /masters + /leaderboard; bám trực tiếp bằng id vẫn được (id là lời mời).
type MasterVisibility string

const (
	MasterPublic  MasterVisibility = "PUBLIC"
	MasterPrivate MasterVisibility = "PRIVATE"
)

// CopyMaster là hồ sơ master: maker đăng ký, checker duyệt (không tự duyệt).
type CopyMaster struct {
	ID         string
	OwnerSubNo string
	StrategyID string
	Symbol     string
	Status     MasterStatus
	Nickname   string
	Intro      string
	Visibility MasterVisibility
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

// MasterFill là 1 leg master đã fill (ghi ở FanOut — 16-13). matched_lots
// cho FIFO restart-safe (không state RAM như bài học 09-28).
type MasterFill struct {
	IntentID    string
	MasterID    string
	Symbol      string
	Side        entity.OrderSide
	QtyLots     int64
	Price       decimal.Decimal
	MatchedLots int64
	CreatedAt   time.Time
}

// MasterRealized là 1 lần khớp FIFO đóng vị thế master, đơn vị ĐIỂM
// (chưa trừ fee, chưa nhân contract_size — không phải tiền). Cặp
// (close,open) UNIQUE để publish-lại không double-count.
type MasterRealized struct {
	ID          int64
	MasterID    string
	Symbol      string
	CloseIntent string
	OpenIntent  string
	Points      decimal.Decimal
	Lots        int64
	CreatedAt   time.Time
}

// MasterEquitySnap là cumulative-points cuối ngày cho sparkline (16-13).
type MasterEquitySnap struct {
	MasterID  string
	Day       string
	CumPoints decimal.Decimal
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
