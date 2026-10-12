package copy

import (
	"fmt"
	"sort"

	"github.com/shopspring/decimal"
)

// HWM settle (16-05 AC-4): lead hưởng pct trên lãi net CHƯA share, chỉ khi
// net > HWM. Mặc định 10% (1000 bps), cap 30% — sai biên fail-closed.
const (
	DefaultShareBps = "1000"
	MaxShareBps     = "3000"
)

// SettleWeek tính payout + HWM mới cho 1 kỳ. Trả payout 0 (không lỗi) khi
// không lãi — "chỉ-khi-lãi" là đường hạnh phúc, không phải ngoại lệ.
func SettleWeek(netProfit, hwm decimal.Decimal, shareBps decimal.Decimal) (payout, newHWM decimal.Decimal, err error) {
	maxBps := decimal.RequireFromString(MaxShareBps)
	if shareBps.LessThanOrEqual(decimal.Zero) || shareBps.GreaterThan(maxBps) {
		return decimal.Zero, hwm, fmt.Errorf("share %s bps ngoài (0, 3000]", shareBps)
	}
	if netProfit.LessThanOrEqual(hwm) {
		return decimal.Zero, hwm, nil
	}
	payout = netProfit.Sub(hwm).Mul(shareBps).Div(decimal.NewFromInt(10000))
	return payout, netProfit, nil
}

// BoardEntry là 1 dòng leaderboard. Strategy chết (Alive=false) vẫn hiện —
// giấu strategy chết là nói dối (cùng họ "hiển thị sai sự thật" 07-18).
type BoardEntry struct {
	MasterID   string
	ReturnPct  decimal.Decimal
	MDDPct     decimal.Decimal
	Trades     int
	Alive      bool
	Martingale bool
	Score      decimal.Decimal // risk-adjusted: tính bởi ScoreBoard
}

// ScoreBoard xếp theo return/MDD (CAGR÷MDD rút gọn), chết vẫn giữ hạng thật.
func ScoreBoard(in []BoardEntry) []BoardEntry {
	out := make([]BoardEntry, len(in))
	copy(out, in)
	for i := range out {
		if out[i].MDDPct.LessThanOrEqual(decimal.Zero) {
			out[i].Score = out[i].ReturnPct
		} else {
			out[i].Score = out[i].ReturnPct.Div(out[i].MDDPct)
		}
	}
	sort.SliceStable(out, func(a, b int) bool {
		return out[a].Score.GreaterThan(out[b].Score)
	})
	return out
}

// MartingaleSignals là 3 dấu hiệu nghiên cứu Part 4: gồng lệnh thua
// (tăng size khi đang lỗ), giữ lệnh lỗ dài, đòn bẩy phình dần.
type MartingaleSignals struct {
	AveragingLosers bool
	HoldingLosers   bool
	LeverageCreep   bool
}

// DetectMartingale gắn cờ khi BẤT KỲ dấu hiệu nào dương — cờ để người xem
// tự quyết, không auto-loại (loại thầm là kiểm duyệt số liệu).
func DetectMartingale(s MartingaleSignals) bool {
	return s.AveragingLosers || s.HoldingLosers || s.LeverageCreep
}
