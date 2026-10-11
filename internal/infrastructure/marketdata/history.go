package marketdata

// Nến lịch sử cho chart (07-24): nguồn `sact` proxy SACT `/charts/history`
// (UDF → candles), nguồn `mock` tổng hợp deterministic offline.
//
// Lệch có chủ ý so với PLAN (ghi ở SUMMARY): `Candle` + `HistoryProvider`
// đặt ở package marketdata (consumer-owned, như Source) thay vì package
// port — tránh sửa package domain cho một seam hạ tầng; không đụng
// `MarketQuotePort` hay bất kỳ shape 07-22/23 nào.

import (
	"context"
	"fmt"
	"hash/fnv"
	"math/rand"
	"sort"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

// Candle một nến OHLCV. Time là unix giây (UTCTimestamp của
// lightweight-charts); giá/volume là decimal (Rule #1).
type Candle struct {
	Time   int64
	Open   decimal.Decimal
	High   decimal.Decimal
	Low    decimal.Decimal
	Close  decimal.Decimal
	Volume decimal.Decimal
}

// HistoryProvider phục vụ nến lịch sử cho chart.
type HistoryProvider interface {
	History(ctx context.Context, symbol, resolution string, limit int) ([]Candle, error)
	// HistoryPage là cửa sổ kết thúc tại `to` (unix giây; <=0 ⇒ now).
	// SACT đã verify lờ `from` (probe 2026-10-09) nên không có param from —
	// client phân trang thuần bằng to-cursor (to = cây cũ nhất − 1).
	HistoryPage(ctx context.Context, symbol, resolution string, to int64, limit int) ([]Candle, error)
}

// ErrBadResolution: resolution ngoài bộ web đang dùng.
var ErrBadResolution = fmt.Errorf("marketdata: resolution không hỗ trợ")

// WebResolutions là bộ timeframe web TradingChart đang dùng — cũng là bộ duy
// nhất endpoint history phục vụ (đều có trong mapSACTResolution + SACT
// supported_resolutions: 3m→3, 30m→30, 45m→45, 2h→120, 3h→180, 4h→240,
// 1W→W, 1M→M).
var WebResolutions = []string{"1m", "3m", "5m", "15m", "30m", "45m", "1h", "2h", "3h", "4h", "1D", "1W", "1M"}

// resolutionSeconds độ dài nến tính bằng giây (dùng align grid cho mock).
var resolutionSeconds = map[string]int64{
	"1m": 60, "3m": 180, "5m": 300, "15m": 900, "30m": 1800, "45m": 2700,
	"1h": 3600, "2h": 7200, "3h": 10800, "4h": 14400,
	"1D": 86400, "1W": 604800, "1M": 2592000,
}

// ParseResolution chuẩn hóa resolution web → mã SACT (qua mapSACTResolution
// của 07-23, fix 07-26: truyền key nguyên để "1M" không rớt thành phút).
// Ngoài bộ thì ErrBadResolution kèm valid list.
func ParseResolution(web string) (string, error) {
	key := strings.TrimSpace(web)
	for _, valid := range WebResolutions {
		if key == valid {
			return mapSACTResolution(key), nil
		}
	}
	return "", fmt.Errorf("%w (muốn một trong: %s)", ErrBadResolution, strings.Join(WebResolutions, "|"))
}

// NormalizeLimit: <=0 → 200 (mặc định SACT hay dùng); >400 → 400 (cap SACT).
func NormalizeLimit(limit int) int {
	if limit <= 0 {
		return 200
	}
	if limit > 400 {
		return 400
	}
	return limit
}

// sortDedupeCandles sắp tăng dần theo Time + khử trùng (giữ nến sau cùng).
func sortDedupeCandles(in []Candle) []Candle {
	if len(in) == 0 {
		return in
	}
	sort.Slice(in, func(i, j int) bool { return in[i].Time < in[j].Time })
	out := in[:1]
	for _, c := range in[1:] {
		if c.Time == out[len(out)-1].Time {
			out[len(out)-1] = c
			continue
		}
		out = append(out, c)
	}
	return out
}

// mockHistory tổng hợp nến deterministic từ giá seed của mã: seed fnv64 của
// "code|resolution" nên cùng input cho cùng output qua mọi restart; nến cuối
// neo ở grid hiện tại; volume dương tự sinh. Thuần decimal — không float
// trong money path (Rule #1): rng chỉ cho số nguyên hướng/biên độ.
func mockHistory(code string, base decimal.Decimal, resolution string, limit int, now time.Time) []Candle {
	interval := resolutionSeconds[resolution]
	h := fnv.New64a()
	h.Write([]byte(code + "|" + resolution))
	rng := rand.New(rand.NewSource(int64(h.Sum64())))
	if !base.IsPositive() {
		base = mustDec("1.0000")
	}
	tick := base.Mul(mustDec("0.002"))
	aligned := now.Unix() - (now.Unix() % interval)
	out := make([]Candle, 0, limit)
	close := base
	for i := limit - 1; i >= 0; i-- {
		open := close
		// Walk -4..+4 tick (hơi lệch lên, như generateCandles ở web).
		close = open.Add(tick.Mul(decimal.NewFromInt(rng.Int63n(9) - 4)))
		if !close.IsPositive() {
			close = tick
		}
		high := decimal.Max(open, close).Add(tick.Mul(decimal.NewFromInt(rng.Int63n(3))))
		low := decimal.Min(open, close).Sub(tick.Mul(decimal.NewFromInt(rng.Int63n(3))))
		if !low.IsPositive() {
			low = tick
		}
		out = append(out, Candle{
			Time:   aligned - int64(i)*interval,
			Open:   open,
			High:   high,
			Low:    low,
			Close:  close,
			Volume: decimal.NewFromInt(50 + rng.Int63n(500)),
		})
	}
	return out
}
