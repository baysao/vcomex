package copy_test

import (
	"errors"
	"testing"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/usecase/copy"
)

func d(s string) decimal.Decimal { return decimal.RequireFromString(s) }

// TestSizing_RatioMode khóa AC-1 vế ratio: tỉ lệ equity 1000/50000 = 0.02 —
// master 50 lot ⇒ follower 1 lot (cùng hệ số với 0.5 → 0.01 trong AC; platform
// Quantity là int64 lot nên phần lẻ round-down, dưới min thì skip).
func TestSizing_RatioMode(t *testing.T) {
	lots, err := copy.SizeRatio(50, d("50000"), d("1000"), 1, 1)
	if err != nil {
		t.Fatalf("SizeRatio: %v", err)
	}
	if lots != 1 {
		t.Fatalf("50 lot × 0.02 phải 1 lot, nhận %d", lots)
	}
	if _, err := copy.SizeRatio(50, d("50000"), d("10"), 1, 1); !errors.Is(err, copy.ErrBelowMinQty) {
		t.Fatalf("0.01 lot dưới min phải skip, nhận %v", err)
	}
	if _, err := copy.SizeRatio(0, d("50000"), d("1000"), 1, 1); !errors.Is(err, copy.ErrSizingInvalid) {
		t.Fatalf("master 0 lot phải invalid, nhận %v", err)
	}
}

// TestSizing_FixedMode khóa AC-1 vế fixed: $3000 @60 ⇒ 50 lot; $50 @60 ⇒
// dưới 1 lot ⇒ skip (không làm tròn lên mua 1 lot bằng tiền người khác).
func TestSizing_FixedMode(t *testing.T) {
	lots, err := copy.SizeFixed(d("3000"), d("60"), 1, 1)
	if err != nil {
		t.Fatalf("SizeFixed: %v", err)
	}
	if lots != 50 {
		t.Fatalf("$3000 @60 phải 50 lot, nhận %d", lots)
	}
	if _, err := copy.SizeFixed(d("50"), d("60"), 1, 1); !errors.Is(err, copy.ErrBelowMinQty) {
		t.Fatalf("$50 @60 dưới min phải skip, nhận %v", err)
	}
}

// TestSlippageBps khóa dấu 2 chiều: BUY fill cao = xấu (+), SELL fill thấp = xấu (+).
func TestSlippageBps(t *testing.T) {
	up, err := copy.SlippageBps(d("60"), d("60.03"), entity.SideBuy)
	if err != nil {
		t.Fatalf("SlippageBps: %v", err)
	}
	if !up.Equal(d("5")) {
		t.Fatalf("BUY 60→60.03 phải +5bps, nhận %s", up)
	}
	dn, err := copy.SlippageBps(d("60"), d("59.97"), entity.SideSell)
	if err != nil {
		t.Fatalf("SlippageBps: %v", err)
	}
	if !dn.Equal(d("5")) {
		t.Fatalf("SELL 60→59.97 phải +5bps, nhận %s", dn)
	}
	good, _ := copy.SlippageBps(d("60"), d("59.97"), entity.SideBuy)
	if !good.Equal(d("-5")) {
		t.Fatalf("BUY có lợi phải âm, nhận %s", good)
	}
}
