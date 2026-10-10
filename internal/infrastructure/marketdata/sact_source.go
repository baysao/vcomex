package marketdata

// SACTSource: nguồn giá SACT thật (07-23) — REST poll làm authority,
// WS push làm overlay (Task 2).
//
// Hợp đồng decode từ station `sact.service.ts` + `sact-ws-feed.service.ts`
// (xem research/sact-provider-spec.md): entryType 2=khớp, 1=bid1, 0=ask1,
// 5/6=high/low, 8=volume; BỎ QUA 3 (open) và 7 (open interest). Poll không
// kiểm entryPosition (đúng station); WS chỉ nhận pos 1/null (Task 2).
//
// KHÔNG copy từ station: secret cứng fallback, warn-and-swallow vô biên,
// reconnect 3s cứng, Yahoo calibration. Mọi con số tiền là decimal từ lúc
// parse (json.Number, KHÔNG float) — Rule #1.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/persistence"
)

// SACTConfig khối cấu hình nguồn sact (07-23 điền vào Config).
type SACTConfig struct {
	RestURL string
	WSURL   string
	// Timeout cho mỗi vòng REST; phải >0 và < PollEvery (fail-fast nếu sai).
	Timeout time.Duration
	// PollEvery chu kỳ poll authority. 0 nghĩa là 5 giây (chuẩn station).
	PollEvery time.Duration
}

// SACTDefaults cho timeout/poll khi env không đặt.
const (
	defaultSACTTimeout   = 3 * time.Second
	defaultSACTPollEvery = 5 * time.Second
	maxStaleRounds       = 3 // stale-serve tối đa 3 vòng poll
)

// sactResolution ánh xạ timeframe → resolution SACT (đủ 13 giá trị doc +
// alias). Định nghĩa + test ở plan này; GỌI history là plan riêng.
var sactResolution = map[string]string{
	"1m": "1", "3m": "3", "5m": "5", "15m": "15", "30m": "30", "45m": "45",
	"60m": "60", "1h": "60", "120m": "120", "2h": "120", "180m": "180",
	"3h": "180", "240m": "240", "4h": "240", "1d": "D", "d": "D",
	"1w": "W", "w": "W", "m": "M",
	// Khung chữ hoa web ("1D"/"1W"/"1M") tra exact trước — vì lookup dưới
	// lowercase nên "1M" sẽ rớt thành "1m" (1 phút) nếu thiếu key này.
	// Bug thật (07-26): tháng biến thành phút.
	"1D": "D", "1W": "W", "1M": "M",
}

func mapSACTResolution(tf string) string {
	tf = strings.TrimSpace(tf)
	if r, ok := sactResolution[tf]; ok {
		return r
	}
	if r, ok := sactResolution[strings.ToLower(tf)]; ok {
		return r
	}
	return "15"
}

// flexStr nhận JSON string hoặc number (doc ghi string nhưng wire có thể số).
type flexStr string

func (f *flexStr) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err == nil {
		*f = flexStr(s)
		return nil
	}
	var n json.Number
	if err := json.Unmarshal(b, &n); err != nil {
		return fmt.Errorf("flexStr: %s", string(b))
	}
	*f = flexStr(n.String())
	return nil
}

func decOf(n json.Number) decimal.Decimal {
	d, err := decimal.NewFromString(n.String())
	if err != nil {
		return decimal.Zero
	}
	return d
}

// sactEntry một phần tử entries[] — giá bằng json.Number để không qua float.
type sactEntry struct {
	Type flexStr     `json:"entryType"`
	Pos  flexStr     `json:"entryPosition"`
	Px   json.Number `json:"entryPx"`
	Size json.Number `json:"entrySize"`
}

// sactQuote một phần tử mảng /datafeed/quote.
type sactQuote struct {
	Code                    string      `json:"code"`
	CodeName                string      `json:"codeName"`
	Floor                   string      `json:"floor"`
	CeilingPrice            json.Number `json:"ceilingPrice"`
	FloorPrice              json.Number `json:"floorPrice"`
	PreviousClosePrice      json.Number `json:"previousClosePrice"`
	PreviousSettlementPrice json.Number `json:"previousSettlementPrice"`
	SettlementPrice         json.Number `json:"settlementPrice"`
	Entries                 []sactEntry `json:"entries"`
}

// SACTSource thỏa Source + Subscriber + port.MarketQuotePort (như pg/mock
// ở 07-22) để Refresher + MarketHandler reuse không đổi.
type SACTSource struct {
	restURL   string
	wsURL     string
	client    *http.Client
	pollEvery time.Duration
	timeout   time.Duration
	now       func() time.Time

	mu     sync.RWMutex
	cache  map[string]port.Quote
	depth  map[string]depthCache
	lastOK time.Time
	fails  int

	subs   []chan port.Quote
	closed bool
}

// udfHistory là shape TradingView UDF của GET /charts/history.
type udfHistory struct {
	S string        `json:"s"`
	T []json.Number `json:"t"`
	O []json.Number `json:"o"`
	H []json.Number `json:"h"`
	L []json.Number `json:"l"`
	C []json.Number `json:"c"`
	V []json.Number `json:"v"`
}

// History lấy nến qua SACT /charts/history (proxy, không lưu). Resolution
// phải thuộc bộ web (ParseResolution fail-closed); UDF khác "ok" hoặc rỗng
// thì lỗi để handler ra 502 — KHÔNG trả rỗng giả.
func (s *SACTSource) History(ctx context.Context, symbol, resolution string, limit int) ([]Candle, error) {
	return s.HistoryPage(ctx, symbol, resolution, 0, limit)
}

// HistoryPage là History neo cửa sổ tại `to` (<=0 ⇒ now). SACT lờ `from`
// (live probe 2026-10-09: response byte-identical) nên không gửi from.
func (s *SACTSource) HistoryPage(ctx context.Context, symbol, resolution string, to int64, limit int) ([]Candle, error) {
	sactRes, err := ParseResolution(resolution)
	if err != nil {
		return nil, err
	}
	symbol = strings.TrimSpace(symbol)
	if symbol == "" {
		return nil, fmt.Errorf("sact history: thiếu symbol")
	}
	limit = NormalizeLimit(limit)
	if to <= 0 {
		to = time.Now().Unix()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.restURL+"/charts/history", nil)
	if err != nil {
		return nil, fmt.Errorf("sact history: %w", err)
	}
	q := req.URL.Query()
	q.Set("symbol", symbol)
	q.Set("resolution", sactRes)
	q.Set("limit", fmt.Sprintf("%d", limit))
	// SACT bắt buộc `to` (mốc kết thúc, unix giây) — thiếu thì 400
	// "Required parameter 'to' is not present" (đúng station: to=now).
	q.Set("to", fmt.Sprintf("%d", to))
	req.URL.RawQuery = q.Encode()
	req.Header.Set("x-devicetype", "WEB")
	req.Header.Set("x-lang", "vi")
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("sact history: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if err != nil {
		return nil, fmt.Errorf("sact history đọc body: %w", err)
	}
	var udf udfHistory
	if err := json.Unmarshal(body, &udf); err != nil {
		return nil, fmt.Errorf("sact history decode (http=%d, symbol=%s): %w", resp.StatusCode, symbol, err)
	}
	// SACT trả s="no_data" khi hết lịch sử — đây là exhaustion hợp lệ, không phải lỗi.
	if udf.S == "no_data" || (udf.S == "ok" && len(udf.T) == 0) {
		return []Candle{}, nil
	}
	if udf.S != "ok" || len(udf.T) == 0 {
		return nil, fmt.Errorf("sact history: upstream trả s=%q http=%d (symbol=%s) body=%.200s", udf.S, resp.StatusCode, symbol, strings.TrimSpace(string(body)))
	}
	n := len(udf.T)
	for _, arr := range [][]json.Number{udf.O, udf.H, udf.L, udf.C, udf.V} {
		if len(arr) < n {
			n = len(arr)
		}
	}
	out := make([]Candle, 0, n)
	for i := 0; i < n; i++ {
		t, err := udf.T[i].Int64()
		if err != nil || t <= 0 {
			continue
		}
		out = append(out, Candle{
			Time:   t,
			Open:   decOf(udf.O[i]),
			High:   decOf(udf.H[i]),
			Low:    decOf(udf.L[i]),
			Close:  decOf(udf.C[i]),
			Volume: decOf(udf.V[i]),
		})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("sact history: không có nến hợp lệ (symbol=%s)", symbol)
	}
	return sortDedupeCandles(out), nil
}

var (
	_ Source               = (*SACTSource)(nil)
	_ Subscriber           = (*SACTSource)(nil)
	_ port.MarketQuotePort = (*SACTSource)(nil)
	_ HistoryProvider      = (*SACTSource)(nil)
)

// NewSACTSource dựng nguồn sact. URL phải parse được; timeout>0 và
// timeout<pollEvery — sai thì lỗi rõ tên key, không bao giờ default lặng lẽ.
func NewSACTSource(cfg SACTConfig) (*SACTSource, error) {
	if _, err := url.ParseRequestURI(cfg.RestURL); err != nil {
		return nil, fmt.Errorf("SACT_REST_URL không hợp lệ: %w", err)
	}
	if _, err := url.ParseRequestURI(cfg.WSURL); err != nil {
		return nil, fmt.Errorf("SACT_WS_URL không hợp lệ: %w", err)
	}
	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = defaultSACTTimeout
	}
	pollEvery := cfg.PollEvery
	if pollEvery == 0 {
		pollEvery = defaultSACTPollEvery
	}
	if timeout <= 0 || timeout >= pollEvery {
		return nil, fmt.Errorf("SACT_TIMEOUT (%v) phải >0 và < chu kỳ poll (%v)", timeout, pollEvery)
	}
	return &SACTSource{
		restURL:   strings.TrimRight(cfg.RestURL, "/"),
		wsURL:     cfg.WSURL,
		client:    &http.Client{Timeout: timeout},
		pollEvery: pollEvery,
		timeout:   timeout,
		now:       time.Now,
		cache:     make(map[string]port.Quote),
		depth:     make(map[string]depthCache),
	}, nil
}

// decodeQuote ánh xạ một sactQuote → port.Quote theo bảng entryType.
// Ưu tiên giá: 2 → 4 → 1 → 0 (mỗi bậc chỉ khi chưa có, không kiểm pos —
// đúng station); rồi previousClose || settlement; volume từ type 8
// (entryPx || entrySize). Trả ok=false khi không ra được giá dương nào.
func decodeQuote(sq sactQuote, prev port.Quote, at time.Time) (port.Quote, bool) {
	var price decimal.Decimal
	// Ưu tiên theo TYPE (2 → 4 → 1 → 0), KHÔNG theo thứ tự arrival.
	// Lệch có chủ ý so với station (station duyệt theo arrival, type sau
	// cùng loại không ghi đè): type-priority cho kết quả đơn định khi
	// upstream gửi nhiều type giá cùng lúc; case có type 2 thì hai bên
	// giống hệt nhau.
	for _, want := range []string{"2", "4", "1", "0"} {
		for _, e := range sq.Entries {
			if string(e.Type) == want {
				if px := decOf(e.Px); px.IsPositive() {
					price = px
					break
				}
			}
		}
		if !price.IsZero() {
			break
		}
		// BỎ QUA có chủ ý: "3" (open), "7" (open interest) — đúng station.
	}
	if price.IsZero() {
		price = decOf(sq.PreviousClosePrice)
	}
	if price.IsZero() {
		price = decOf(sq.SettlementPrice)
	}
	if price.IsZero() {
		price = prev.LastPrice
	}
	if !price.IsPositive() {
		return port.Quote{}, false
	}
	q := port.Quote{
		ContractCode:    sq.Code,
		LastPrice:       price,
		BidPrice:        price,
		AskPrice:        price,
		Volume:          prev.Volume,
		CeilingPrice:    decOf(sq.CeilingPrice),
		FloorPrice:      decOf(sq.FloorPrice),
		ReferencePrice:  decOf(sq.PreviousClosePrice),
		SettlementPrice: decOf(sq.SettlementPrice),
		UpdatedAt:       at,
	}
	if q.ReferencePrice.IsZero() {
		q.ReferencePrice = q.SettlementPrice
	}
	if q.ReferencePrice.IsZero() {
		q.ReferencePrice = price
	}
	for _, e := range sq.Entries {
		px := decOf(e.Px)
		switch string(e.Type) {
		case "1":
			if e.Pos == "1" || e.Pos == "" {
				if px.IsPositive() {
					q.BidPrice = px
				}
			}
		case "0":
			if e.Pos == "1" || e.Pos == "" {
				if px.IsPositive() {
					q.AskPrice = px
				}
			}
		case "5":
			if px.IsPositive() {
				q.CeilingPrice = px
			}
		case "6":
			if px.IsPositive() {
				q.FloorPrice = px
			}
		case "8":
			if px.IsPositive() {
				q.Volume = px
			} else if sz := decOf(e.Size); sz.IsPositive() {
				q.Volume = sz
			}
		}
	}
	if q.CeilingPrice.IsZero() {
		if prev.CeilingPrice.IsPositive() {
			q.CeilingPrice = prev.CeilingPrice
		} else {
			q.CeilingPrice = price.Mul(mustDec("1.02"))
		}
	}
	if q.FloorPrice.IsZero() {
		if prev.FloorPrice.IsPositive() {
			q.FloorPrice = prev.FloorPrice
		} else {
			q.FloorPrice = price.Mul(mustDec("0.98"))
		}
	}
	return q, true
}

// pollOnce: một vòng GET /datafeed/quote → swap toàn bộ cache (1:1 với SACT,
// mã biến mất khỏi SACT thì rời cache — đúng station). Lỗi → stale có biên.
func (s *SACTSource) pollOnce(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.restURL+"/datafeed/quote", nil)
	if err != nil {
		return fmt.Errorf("sact snapshot: %w", err)
	}
	req.Header.Set("x-devicetype", "WEB")
	req.Header.Set("x-lang", "vi")
	resp, err := s.client.Do(req)
	if err != nil {
		return s.staleOrErr(fmt.Errorf("sact snapshot: %w", err))
	}
	defer resp.Body.Close()
	var list []sactQuote
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
		return s.staleOrErr(fmt.Errorf("sact snapshot decode: %w", err))
	}
	at := s.now()
	next := make(map[string]port.Quote, len(list))
	s.mu.RLock()
	prev := s.cache
	s.mu.RUnlock()
	for _, sq := range list {
		if sq.Code == "" {
			continue
		}
		if q, ok := decodeQuote(sq, prev[sq.Code], at); ok {
			next[sq.Code] = q
		}
	}
	s.mu.Lock()
	s.cache = next
	s.lastOK = at
	s.fails = 0
	s.mu.Unlock()
	return nil
}

// staleOrErr: trong biên 3 vòng poll thì giữ cache cũ (stale, nil lỗi để
// Refresher phục vụ tiếp); quá biên thì ErrUnavailable — KHÔNG bịa giá.
func (s *SACTSource) staleOrErr(cause error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fails++
	if !s.lastOK.IsZero() && s.fails <= maxStaleRounds {
		return nil
	}
	return fmt.Errorf("%w: %v", ErrUnavailable, cause)
}

// Snapshot poll authority: mỗi lần gọi là một vòng đọc SACT (Refresher gọi
// theo chu kỳ). symbols rỗng = tất cả, sắp theo mã.
func (s *SACTSource) Snapshot(ctx context.Context, symbols []string) ([]port.Quote, error) {
	if err := s.pollOnce(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	want := symbols
	if len(want) == 0 {
		want = make([]string, 0, len(s.cache))
		for code := range s.cache {
			want = append(want, code)
		}
		sort.Strings(want)
	}
	out := make([]port.Quote, 0, len(want))
	for _, code := range want {
		if q, ok := s.cache[code]; ok {
			out = append(out, q)
		}
	}
	return out, nil
}

// Quote một mã: miss thì sentinel (KHÔNG bịa giá 0).
func (s *SACTSource) Quote(_ context.Context, contractCode string) (port.Quote, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	q, ok := s.cache[contractCode]
	if !ok {
		return port.Quote{}, persistence.ErrQuoteNotFound
	}
	return q, nil
}

// ListQuotes tất cả, sắp theo mã.
func (s *SACTSource) ListQuotes(ctx context.Context) ([]port.Quote, error) {
	return s.Snapshot(ctx, nil)
}

// Subscribe đăng ký nhận tick overlay (Task 2 đẩy vào đây).
func (s *SACTSource) Subscribe(_ context.Context) (<-chan port.Quote, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, fmt.Errorf("%w: sact da dong", ErrUnavailable)
	}
	ch := make(chan port.Quote, 64)
	s.subs = append(s.subs, ch)
	return ch, nil
}

// publish đẩy tick overlay cho subscriber (non-blocking) — Task 2 gọi.
func (s *SACTSource) publish(q port.Quote) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, ch := range s.subs {
		select {
		case ch <- q:
		default:
		}
	}
}

func (s *SACTSource) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	for _, ch := range s.subs {
		close(ch)
	}
	s.subs = nil
	return nil
}

// ---------------------------------------------------------------------------
// WS overlay (Sails/socket.io qua Engine.IO v4) — đúng station
// `sact-ws-feed.service.ts`. WS chỉ PATCH key đã biết (poll là authority);
// tick cũ hơn cache thì bỏ (gating bằng UpdatedAt vì port.Quote không có Seq).
// ---------------------------------------------------------------------------

// Sails handshake constants (khớp doc api_documentation.md §6 + station).
const (
	sailsQuery     = "__sails_io_sdk_version=1.2.1&__sails_io_sdk_platform=browser&__sails_io_sdk_language=javascript&EIO=4&transport=websocket"
	sailsSubscribe = `422["get",{"url":"/client/send","method":"get","headers":{},"data":{"op":"subscribe","args":["c-MXV:ALL"]}}]`
)

func (s *SACTSource) wsDialURL() string {
	return strings.TrimRight(s.wsURL, "/") + "/market/socket.io/?" + sailsQuery
}

// wsBackoff: 1s → 2s → 4s … trần 30s + jitter ≤250ms, reset khi đăng ký lại
// thành công. KHÔNG phải 3s cứng như station (gap đã biết, sửa ở đây).
type wsBackoff struct {
	attempt int
	rnd     *rand.Rand
}

func (b *wsBackoff) next() time.Duration {
	if b.rnd == nil {
		b.rnd = rand.New(rand.NewSource(time.Now().UnixNano()))
	}
	d := time.Second << b.attempt
	if d > 30*time.Second || d <= 0 {
		d = 30 * time.Second
	} else {
		b.attempt++
	}
	return d + time.Duration(b.rnd.Int63n(250))*time.Millisecond
}

func (b *wsBackoff) reset() { b.attempt = 0 }

// depthPosOf: entryPosition → pos depth hợp lệ 1..20. Rỗng/null (station gửi
// null cho L1) coi là pos 1; ngoài dải hoặc không phải số → ok=false (bỏ).
func depthPosOf(p flexStr) (int, bool) {
	s := strings.TrimSpace(string(p))
	if s == "" {
		return 1, true
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 || n > 20 {
		return 0, false
	}
	return n, true
}

// sactWSTick tick đã decode từ một frame WS.
type sactWSTick struct {
	code   string
	price  decimal.Decimal
	bid    decimal.Decimal
	ask    decimal.Decimal
	high   decimal.Decimal
	low    decimal.Decimal
	volume decimal.Decimal
	// Depth đa-level (07-27): giữ pos 1..20 type 0/1 giá dương. Key là pos để
	// merge "pos mới đè" trong frame (trùng pos → lấy cuối) và khi gộp vào cache.
	// Path quote L1 bên dưới KHÔNG đổi (vẫn best-bid/best-ask) — depth kênh riêng.
	depthBids map[int]DepthLevel
	depthAsks map[int]DepthLevel
}

// depthCache sổ depth của một mã trong RAM (ephemeral như Refresher — không
// bảng mới): levels theo pos + `at` để gate frame cũ hơn cache (như overlay).
type depthCache struct {
	bids map[int]DepthLevel
	asks map[int]DepthLevel
	at   time.Time
}

// parseWSPacket decode một frame "42[...]". Trả ok=false cho frame không
// phải dữ liệu (hoặc dữ liệu hỏng) — caller bỏ qua, không crash.
func parseWSPacket(line string) (event string, tick sactWSTick, ok bool) {
	if !strings.HasPrefix(line, "42") {
		return "", sactWSTick{}, false
	}
	var raw []json.RawMessage
	if err := json.Unmarshal([]byte(line[2:]), &raw); err != nil || len(raw) != 2 {
		return "", sactWSTick{}, false
	}
	if err := json.Unmarshal(raw[0], &event); err != nil {
		return "", sactWSTick{}, false
	}
	switch event {
	case "c":
		// Payload là CHUỖI JSON (không phải object) — đúng station.
		var payload string
		if err := json.Unmarshal(raw[1], &payload); err != nil {
			return "", sactWSTick{}, false
		}
		var pkt struct {
			Code    string      `json:"code"`
			Entries []sactEntry `json:"entries"`
		}
		if err := json.Unmarshal([]byte(payload), &pkt); err != nil || pkt.Code == "" {
			return "", sactWSTick{}, false
		}
		var matched, bid, ask decimal.Decimal
		for _, e := range pkt.Entries {
			px := decOf(e.Px)
			switch string(e.Type) {
			case "2":
				matched = px
			case "1":
				// Path L1 giữ nguyên: chỉ pos 1 vào best-bid.
				if e.Pos == "1" || e.Pos == "" {
					if bid.IsZero() {
						bid = px
					}
				}
				// 07-27: giữ depth pos 1..20 (gộp cả pos rỗng — station
				// gửi null cho L1) type 1 giá dương. Trùng pos trong frame:
				// ghi đè map → lấy entry cuối.
				if pos, ok := depthPosOf(e.Pos); ok && px.IsPositive() {
					if tick.depthBids == nil {
						tick.depthBids = make(map[int]DepthLevel, 20)
					}
					tick.depthBids[pos] = DepthLevel{Price: px, Size: decOf(e.Size)}
				}
			case "0":
				if e.Pos == "1" || e.Pos == "" {
					if ask.IsZero() {
						ask = px
					}
				}
				if pos, ok := depthPosOf(e.Pos); ok && px.IsPositive() {
					if tick.depthAsks == nil {
						tick.depthAsks = make(map[int]DepthLevel, 20)
					}
					tick.depthAsks[pos] = DepthLevel{Price: px, Size: decOf(e.Size)}
				}
			case "5":
				if px.IsPositive() {
					tick.high = px
				}
			case "6":
				if px.IsPositive() {
					tick.low = px
				}
			case "8":
				if px.IsPositive() {
					tick.volume = px
				} else if sz := decOf(e.Size); sz.IsPositive() {
					tick.volume = sz
				}
			}
		}
		// Chuỗi ưu tiên WS: matched → mid → bid1 → ask1 (đúng station).
		tick.code = pkt.Code
		tick.bid = bid
		tick.ask = ask
		tick.price = matched
		if tick.price.IsZero() && bid.IsPositive() && ask.IsPositive() {
			tick.price = bid.Add(ask).DivRound(decimal.NewFromInt(2), 4)
		}
		if tick.price.IsZero() {
			tick.price = bid
		}
		if tick.price.IsZero() {
			tick.price = ask
		}
		if !tick.price.IsPositive() {
			return "", sactWSTick{}, false
		}
		return event, tick, true
	case "marketData":
		// Shape dự phòng {symbol|code, price|lastPrice} (ví dụ trong doc).
		var m map[string]json.RawMessage
		if err := json.Unmarshal(raw[1], &m); err != nil {
			return "", sactWSTick{}, false
		}
		strOf := func(keys ...string) string {
			for _, k := range keys {
				if v, ok := m[k]; ok {
					var s string
					if err := json.Unmarshal(v, &s); err == nil {
						return s
					}
					var n json.Number
					if err := json.Unmarshal(v, &n); err == nil {
						return n.String()
					}
				}
			}
			return ""
		}
		tick.code = strOf("symbol", "code")
		tick.price = decOf(json.Number(strOf("price", "lastPrice")))
		if tick.code == "" || !tick.price.IsPositive() {
			return "", sactWSTick{}, false
		}
		return event, tick, true
	default:
		return "", sactWSTick{}, false
	}
}

// applyTick trộn tick WS vào cache: mã lạ thì bỏ (đếm), tick cũ hơn cache
// thì bỏ (gating), còn lại high=max/low=min + publish cho subscriber.
func (s *SACTSource) applyTick(t sactWSTick, at time.Time) (applied bool) {
	s.mu.Lock()
	prev, ok := s.cache[t.code]
	if !ok {
		s.mu.Unlock()
		return false
	}
	if at.Before(prev.UpdatedAt) {
		s.mu.Unlock()
		return false
	}
	next := prev
	next.LastPrice = t.price
	if t.bid.IsPositive() {
		next.BidPrice = t.bid
	}
	if t.ask.IsPositive() {
		next.AskPrice = t.ask
	}
	if t.high.IsPositive() && (next.CeilingPrice.IsZero() || t.high.GreaterThan(next.CeilingPrice)) {
		next.CeilingPrice = t.high
	}
	if t.low.IsPositive() && (next.FloorPrice.IsZero() || t.low.LessThan(next.FloorPrice)) {
		next.FloorPrice = t.low
	}
	if t.volume.IsPositive() {
		next.Volume = t.volume
	}
	next.UpdatedAt = at
	s.cache[t.code] = next
	// 07-27: depth cache riêng theo pos. GATE như overlay — frame cũ hơn cache
	// bị bỏ (không ghi ngược dữ liệu cũ). Merge "pos mới đè": frame gửi full
	// book thì thay hết, frame gửi thiếu pos thì giữ pos chưa cập nhật.
	if len(t.depthBids) > 0 || len(t.depthAsks) > 0 {
		dc, ok := s.depth[t.code]
		if !ok {
			dc = depthCache{bids: make(map[int]DepthLevel, 20), asks: make(map[int]DepthLevel, 20)}
		}
		if !at.Before(dc.at) {
			if dc.bids == nil {
				dc.bids = make(map[int]DepthLevel, 20)
			}
			if dc.asks == nil {
				dc.asks = make(map[int]DepthLevel, 20)
			}
			for pos, lvl := range t.depthBids {
				dc.bids[pos] = lvl
			}
			for pos, lvl := range t.depthAsks {
				dc.asks[pos] = lvl
			}
			dc.at = at
			s.depth[t.code] = dc
		}
	}
	s.mu.Unlock()
	s.publish(next)
	return true
}

// Depth đọc sổ từ depth cache (WS-driven). Chưa có data → ErrNoDepthData
// (handler ra 404) — KHÔNG bịa levels, KHÔNG suy từ quote L1.
func (s *SACTSource) Depth(_ context.Context, symbol string, levels int) (DepthBook, error) {
	symbol = strings.TrimSpace(symbol)
	if symbol == "" {
		return DepthBook{}, fmt.Errorf("sact depth: thiếu symbol")
	}
	levels = NormalizeLevels(levels)
	s.mu.RLock()
	dc, ok := s.depth[symbol]
	if !ok || (len(dc.bids) == 0 && len(dc.asks) == 0) {
		s.mu.RUnlock()
		return DepthBook{}, ErrNoDepthData
	}
	bids := make([]DepthLevel, 0, len(dc.bids))
	for _, l := range dc.bids {
		bids = append(bids, l)
	}
	asks := make([]DepthLevel, 0, len(dc.asks))
	for _, l := range dc.asks {
		asks = append(asks, l)
	}
	at := dc.at
	s.mu.RUnlock()
	bids, asks = sortDepthBook(bids, asks, levels)
	return DepthBook{Symbol: symbol, Bids: bids, Asks: asks, At: at}, nil
}

// handleLine xử lý một frame text Sails; tách riêng để test không cần mạng.
func (s *SACTSource) handleLine(send func(string) error, line string, at time.Time) error {
	switch {
	case strings.HasPrefix(line, "0"):
		return send("40") // hello → xin namespace
	case strings.HasPrefix(line, "40"):
		return send(sailsSubscribe) // ack → đăng ký c-MXV:ALL
	case line == "2":
		return send("3") // ping → pong ngay
	default:
		if event, tick, ok := parseWSPacket(line); ok && (event == "c" || event == "marketData") {
			s.applyTick(tick, at)
		}
		return nil
	}
}

// RunOverlay vòng WS nền: dial → handshake → đọc tới lỗi/ctx → backoff →
// dial lại. Poll vẫn là authority; WS chết thì cache cũ + poll tiếp tục.
func (s *SACTSource) RunOverlay(ctx context.Context) {
	bo := &wsBackoff{}
	for {
		if err := s.runOnce(ctx); err != nil && ctx.Err() == nil {
			select {
			case <-ctx.Done():
				return
			case <-time.After(bo.next()):
			}
			continue
		}
		return
	}
}

func (s *SACTSource) runOnce(ctx context.Context) error {
	dialer := websocket.Dialer{HandshakeTimeout: s.timeout}
	conn, _, err := dialer.DialContext(ctx, s.wsDialURL(), http.Header{
		"X-Devicetype": {"WEB"},
		"X-Lang":       {"vi"},
	})
	if err != nil {
		return err
	}
	defer conn.Close()
	// ctx huy thì đóng conn để ReadMessage đang block trả lỗi ngay —
	// không thì phải đợi tới read deadline.
	ctxGone := make(chan struct{})
	defer close(ctxGone)
	go func() {
		select {
		case <-ctx.Done():
			conn.Close()
		case <-ctxGone:
		}
	}()
	send := func(line string) error {
		_ = conn.SetWriteDeadline(time.Now().Add(s.timeout))
		return conn.WriteMessage(websocket.TextMessage, []byte(line))
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}
		_ = conn.SetReadDeadline(time.Now().Add(90 * time.Second))
		_, msg, err := conn.ReadMessage()
		if err != nil {
			return err
		}
		if err := s.handleLine(send, string(msg), s.now()); err != nil {
			return err
		}
	}
}
