package marketdata

// MockSource: nguồn giá offline cho dev (MARKET_DATA_SOURCE=mock).
//
// 12 mã từ station `sfvn-symbols.data.ts` (4 bạc SI + 4 bạch kim PL + 4 đồng
// CP) với giá gốc theo biên độ thật từng kim loại; volume TỰ SINH (đếm
// monotic theo lần đọc) — không lấy từ "upstream" nào vì mock không có
// upstream. `SetQuote` là núm script cho test (pattern Phase 11
// FakeProvider.SetOutcome).

import (
	"context"
	"fmt"
	"hash/fnv"
	"math/rand"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/persistence"
)

// mockSeed: mã → giá gốc (decimal string, KHÔNG float — Rule #1).
// Danh mục + giá khớp priceboard SACT live ngày 2026-10-08 (tradingDate
// 20261008): 4 SI + 4 PL + 4 CP. Lưu ý live KHÔNG có CP2COV26/PL1NYV26
// (station catalog cũ) mà có CP2COG27/PL1NYV27 — dùng sai mã là 404/502.
var mockSeed = map[string]string{
	// Bạc Nano ACM (~60 USD/oz).
	"SI5COF27": "60.3400", "SI5COH27": "60.7450", "SI5COK27": "61.2400", "SI5COZ26": "60.0200",
	// Bạch kim Nano ACM (~1640-1710 USD/oz).
	"PL1NYF27": "1640.9000", "PL1NYJ27": "1661.5000", "PL1NYN27": "1681.3000", "PL1NYV27": "1707.9000",
	// Đồng Nano ACM (~6.6 USD/lb).
	"CP2COF27": "6.6750", "CP2COG27": "6.7205", "CP2COX26": "6.6045", "CP2COZ26": "6.6355",
}

func mustDec(s string) decimal.Decimal {
	d, err := decimal.NewFromString(s)
	if err != nil {
		panic("mock seed gia hong: " + s)
	}
	return d
}

// MockSource thỏa cả Source (poll/scripted push) lẫn port.MarketQuotePort
// (để Refresher + MarketHandler dùng lại không đổi — đúng Phase 11: port
// đứng yên, producer thay nhau).
// MockSource giữ giá trong RAM, volume tự đếm theo lần đọc.
//
// MockSource thỏa cả Source (poll/scripted push) lẫn port.MarketQuotePort
// (để Refresher + MarketHandler dùng lại không đổi — đúng Phase 11: port
// đứng yên, producer thay nhau).
type MockSource struct {
	mu     sync.RWMutex
	quotes map[string]port.Quote
	reads  atomic.Int64
	subs   []chan port.Quote
	closed atomic.Bool
}

var (
	_ Source               = (*MockSource)(nil)
	_ Subscriber           = (*MockSource)(nil)
	_ port.MarketQuotePort = (*MockSource)(nil)
	_ HistoryProvider      = (*MockSource)(nil)
	_ DepthProvider        = (*MockSource)(nil)
)

// Depth sổ đa-level deterministic cho dev/tests (07-27): 10 mức/bên quanh
// lastPrice của mã (đủ cho default clamp 10, ≤ trần wire 20), size lấy PRNG
// seed fnv64("code|depth") — cùng input cho cùng output qua mọi restart
// (offline, không mạng). Mã lạ → sentinel như Quote/History (handler ra 404,
// KHÔNG bịa sổ cho mã không tồn tại).
func (m *MockSource) Depth(_ context.Context, symbol string, levels int) (DepthBook, error) {
	m.mu.RLock()
	q, ok := m.quotes[symbol]
	m.mu.RUnlock()
	if !ok {
		return DepthBook{}, persistence.ErrQuoteNotFound
	}
	levels = NormalizeLevels(levels)
	h := fnv.New64a()
	h.Write([]byte(symbol + "|depth"))
	rng := rand.New(rand.NewSource(int64(h.Sum64())))
	tick := tickOf(symbol)
	const n = 10
	bids := make([]DepthLevel, 0, n)
	asks := make([]DepthLevel, 0, n)
	for i := 1; i <= n; i++ {
		bids = append(bids, DepthLevel{
			Price: q.LastPrice.Sub(tick.Mul(decimal.NewFromInt(int64(i)))),
			Size:  decimal.NewFromInt(rng.Int63n(50) + 1),
		})
		asks = append(asks, DepthLevel{
			Price: q.LastPrice.Add(tick.Mul(decimal.NewFromInt(int64(i)))),
			Size:  decimal.NewFromInt(rng.Int63n(50) + 1),
		})
	}
	bids, asks = sortDepthBook(bids, asks, levels)
	return DepthBook{Symbol: symbol, Bids: bids, Asks: asks, At: q.UpdatedAt}, nil
}

// History tổng hợp nến deterministic từ giá seed của mã (offline, không
// mạng). Mã lạ → sentinel (cùng hợp đồng miss như Quote).
func (m *MockSource) History(_ context.Context, symbol, resolution string, limit int) ([]Candle, error) {
	return m.HistoryPage(context.Background(), symbol, resolution, 0, limit)
}

// HistoryPage neo cửa sổ deterministic tại `to` (<=0 ⇒ now): cùng
// (code, resolution, limit, to) cho cùng output qua mọi restart.
func (m *MockSource) HistoryPage(_ context.Context, symbol, resolution string, to int64, limit int) ([]Candle, error) {
	if _, err := ParseResolution(resolution); err != nil {
		return nil, err
	}
	m.mu.RLock()
	q, ok := m.quotes[symbol]
	m.mu.RUnlock()
	if !ok {
		return nil, persistence.ErrQuoteNotFound
	}
	now := time.Now()
	if to > 0 {
		now = time.Unix(to, 0)
	}
	return mockHistory(symbol, q.LastPrice, strings.TrimSpace(resolution), NormalizeLimit(limit), now), nil
}

// Quote một mã: miss thì sentinel (KHÔNG bịa giá 0) — cùng hợp đồng với PG.
func (m *MockSource) Quote(_ context.Context, contractCode string) (port.Quote, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	q, ok := m.quotes[contractCode]
	if !ok {
		return port.Quote{}, persistence.ErrQuoteNotFound
	}
	return q, nil
}

// ListQuotes tất cả, sắp theo mã (như PG ORDER BY).
func (m *MockSource) ListQuotes(ctx context.Context) ([]port.Quote, error) {
	return m.Snapshot(ctx, nil)
}

// NewMockSource dựng mock từ seed 12 mã; cfg.BasePrices ghi đè giá gốc
// từng mã (test). Giá sai định dạng thì panic lúc dựng — lỗi lập trình,
// không phải lỗi vận hành.
func NewMockSource(cfg MockConfig) *MockSource {
	m := &MockSource{quotes: make(map[string]port.Quote, len(mockSeed))}
	now := time.Now()
	for code, base := range mockSeed {
		if override, ok := cfg.BasePrices[code]; ok {
			base = override
		}
		last := mustDec(base)
		tick := tickOf(code)
		m.quotes[code] = port.Quote{
			ContractCode:    code,
			LastPrice:       last,
			BidPrice:        last.Sub(tick),
			AskPrice:        last.Add(tick),
			Volume:          decimal.Zero,
			CeilingPrice:    last.Mul(mustDec("1.5")),
			FloorPrice:      last.Mul(mustDec("0.5")),
			ReferencePrice:  last,
			SettlementPrice: last,
			UpdatedAt:       now,
		}
	}
	return m
}

// tickOf: bước giá theo biên độ (bạc/bạch kim 0.01, đồng 0.001).
func tickOf(code string) decimal.Decimal {
	if len(code) >= 2 && code[:2] == "CP" {
		return mustDec("0.0010")
	}
	return mustDec("0.0100")
}

// SetQuote ghi đè toàn bộ Quote một mã (núm script cho test) + đẩy cho
// subscriber đang nghe (non-blocking, subscriber chậm thì bỏ tick cũ).
func (m *MockSource) SetQuote(q port.Quote) {
	m.mu.Lock()
	q.UpdatedAt = time.Now()
	m.quotes[q.ContractCode] = q
	subs := append([]chan port.Quote(nil), m.subs...)
	m.mu.Unlock()
	for _, ch := range subs {
		select {
		case ch <- q:
		default:
		}
	}
}

// Snapshot trả giá các mã (rỗng = tất cả, sắp theo mã như ListQuotes PG).
// Volume tự sinh: mỗi lần đọc cộng thêm — mô phỏng khớp lệnh mà không cần
// upstream.
func (m *MockSource) Snapshot(_ context.Context, symbols []string) ([]port.Quote, error) {
	n := m.reads.Add(1)
	vol := decimal.NewFromInt(n * 100)
	m.mu.RLock()
	defer m.mu.RUnlock()
	want := symbols
	if len(want) == 0 {
		want = make([]string, 0, len(m.quotes))
		for code := range m.quotes {
			want = append(want, code)
		}
		sort.Strings(want)
	}
	out := make([]port.Quote, 0, len(want))
	for _, code := range want {
		q, ok := m.quotes[code]
		if !ok {
			continue
		}
		q.Volume = q.Volume.Add(vol)
		q.UpdatedAt = time.Now()
		out = append(out, q)
	}
	return out, nil
}

// Subscribe trả kênh nhận tick mỗi khi SetQuote (scripted, cho test).
func (m *MockSource) Subscribe(_ context.Context) (<-chan port.Quote, error) {
	if m.closed.Load() {
		return nil, fmt.Errorf("%w: mock da dong", ErrUnavailable)
	}
	ch := make(chan port.Quote, 16)
	m.mu.Lock()
	m.subs = append(m.subs, ch)
	m.mu.Unlock()
	return ch, nil
}

func (m *MockSource) Close() error {
	if m.closed.Swap(true) {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, ch := range m.subs {
		close(ch)
	}
	m.subs = nil
	return nil
}
