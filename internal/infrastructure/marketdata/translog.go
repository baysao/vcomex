package marketdata

// Translog tape khớp lệnh cho "Lịch sử khớp lệnh" (07-28): proxy SACT
// `GET /datafeed/translog` (guest, `code` required) — consumer-owned như
// History/Depth (KHÔNG đụng port shapes, KHÔNG bảng mới: proxy như History,
// ephemeral). Side Buy-up/Sell-down SUY RA từ dấu change, không phải flag
// aggressor (research sact-depth-tape §1). Volume là lots, KHÔNG phải VND —
// không quy đổi, không sum làm session volume.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"

	"github.com/shopspring/decimal"
)

// TradeTick một dòng khớp: thời gian unix + giá/change/size decimal + side
// suy ra ("up"/"down"/"flat"). Decimal end-to-end (Rule #1).
type TradeTick struct {
	Time   int64
	Price  decimal.Decimal
	Change decimal.Decimal
	Size   decimal.Decimal
	Side   string
}

// TranslogProvider phục vụ tape khớp lệnh public.
type TranslogProvider interface {
	Translog(ctx context.Context, code string, limit int) ([]TradeTick, error)
}

// ErrNoTranslogData: upstream rỗng/không có tick hợp lệ cho mã (mã lạ hoặc
// chưa có giao dịch). Caller ra 404 — KHÔNG bịa tick.
var ErrNoTranslogData = fmt.Errorf("marketdata: chưa có dữ liệu tape (mã lạ hoặc chưa khớp)")

// NormalizeTranslogLimit: <=0 → 30 (mặc định hiển thị); >50 → 50 (trần tape,
// đúng research §3 đề xuất cap 30–50 rows).
func NormalizeTranslogLimit(limit int) int {
	if limit <= 0 {
		return 30
	}
	if limit > 50 {
		return 50
	}
	return limit
}

// sactTranslogRow một phần tử mảng /datafeed/translog — số bằng json.Number
// để không qua float (research §1: tradingDate khác format giữa endpoints nên
// chỉ dùng unixTime; thiếu unixTime thì Time=0 và xếp cuối, KHÔNG bịa giờ).
type sactTranslogRow struct {
	UnixTime json.Number `json:"unixTime"`
	Px       json.Number `json:"entryPx"`
	Size     json.Number `json:"entrySize"`
	Change   json.Number `json:"entryChangeValue"`
}

// decodeTranslogRow ánh xạ một row upstream → TradeTick. Trả ok=false khi
// không có giá dương (bỏ row, không bịa).
func decodeTranslogRow(row sactTranslogRow) (TradeTick, bool) {
	px := decOf(row.Px)
	if !px.IsPositive() {
		return TradeTick{}, false
	}
	t, _ := row.UnixTime.Int64()
	if t < 0 {
		t = 0
	}
	// Upstream trả unixTime MILLIgiây (13 chữ số, đã thấy live) trong khi DTO
	// cam kết giây: >9999999999 (> năm 2286 nếu là giây) thì /1000. Không đoán
	// format tradingDate (research: khác nhau giữa endpoints).
	if t > 9999999999 {
		t /= 1000
	}
	chg := decOf(row.Change)
	tick := TradeTick{
		Time:   t,
		Price:  px,
		Change: chg,
		Size:   decOf(row.Size),
		Side:   "flat",
	}
	switch {
	case chg.IsPositive():
		tick.Side = "up"
	case chg.IsNegative():
		tick.Side = "down"
	}
	return tick, true
}

// Translog lấy tape qua SACT /datafeed/translog (proxy, không lưu). Upstream
// rỗng hoặc lỗi → error để handler ra 404/502 — KHÔNG trả rỗng giả.
func (s *SACTSource) Translog(ctx context.Context, code string, limit int) ([]TradeTick, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, fmt.Errorf("sact translog: thiếu code")
	}
	limit = NormalizeTranslogLimit(limit)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.restURL+"/datafeed/translog", nil)
	if err != nil {
		return nil, fmt.Errorf("sact translog: %w", err)
	}
	q := req.URL.Query()
	q.Set("code", code)
	req.URL.RawQuery = q.Encode()
	req.Header.Set("x-devicetype", "WEB")
	req.Header.Set("x-lang", "vi")
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("sact translog: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
	if err != nil {
		return nil, fmt.Errorf("sact translog đọc body: %w", err)
	}
	var rows []sactTranslogRow
	body, err = readTranslogBody(resp, code, body)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(body, &rows); err != nil {
		return nil, fmt.Errorf("sact translog decode (http=%d, code=%s): %w", resp.StatusCode, code, err)
	}
	out := make([]TradeTick, 0, len(rows))
	for _, row := range rows {
		if tick, ok := decodeTranslogRow(row); ok {
			out = append(out, tick)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%w: code=%s http=%d", ErrNoTranslogData, code, resp.StatusCode)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Time > out[j].Time })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// readTranslogBody chặn lỗi upstream TRƯỚC khi decode mảng: SACT trả lỗi dưới
// dạng HTTP>=400 + JSON object (`{s:"error",ec,em}` hoặc HTML) — decode thẳng
// vào `[]sactTranslogRow` ra đúng lỗi user paste ("cannot unmarshal object"),
// che mất nguyên nhân thật. Lỗi upstream → error giữ `em` để log/handler 502
// đọc được, không phải đoán từ "unmarshal".
func readTranslogBody(resp *http.Response, code string, body []byte) ([]byte, error) {
	if resp.StatusCode < 400 {
		return body, nil
	}
	var se struct {
		S  string `json:"s"`
		EC int    `json:"ec"`
		EM string `json:"em"`
	}
	if json.Unmarshal(body, &se) == nil && strings.TrimSpace(se.EM) != "" {
		return nil, fmt.Errorf("sact translog upstream (http=%d, code=%s): %s", resp.StatusCode, code, strings.TrimSpace(se.EM))
	}
	preview := strings.TrimSpace(string(body))
	if len(preview) > 120 {
		preview = preview[:120] + "…"
	}
	return nil, fmt.Errorf("sact translog upstream (http=%d, code=%s): %s", resp.StatusCode, code, preview)
}

var _ TranslogProvider = (*SACTSource)(nil)
