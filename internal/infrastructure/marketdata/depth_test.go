package marketdata

// Test 07-27 cho depth đa-level: decode frame mẫu SI5COF27 THẬT (research
// §5 — pos thưa 2/4/6 vắng), duplicate pos lấy cuối, pos ngoài 1..20 bị bỏ,
// merge "pos mới đè" + gate frame cũ, mock deterministic. Không mạng live.

import (
	"context"
	"testing"
	"time"

	"fcom-trading-platform/internal/infrastructure/persistence"
)

// buildCFrame đóng gói payload JSON của event `c` thành frame Sails `42[...]`.
func buildCFrame(payload string) string {
	return `42["c", "` + escapeJSONString(payload) + `"]`
}

// escapeJSONString escape payload để nhúng vào JSON-string (wire double-parse).
func escapeJSONString(s string) string {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case '"', '\\':
			out = append(out, '\\', c)
		default:
			out = append(out, c)
		}
	}
	return string(out)
}

// Frame mẫu từ research/sact-depth-tape.md §5 (capture live 2026-10-08):
// bids pos 1/3/5/7/8/9/10 (thiếu 2/4/6), asks pos 1/2/4/11 — giá distinct.
const si5cof27DepthPayload = `{"code":"SI5COF27","entries":[` +
	`{"entryType":"1","entryPosition":"1","entryPx":59.34,"entrySize":25},` +
	`{"entryType":"1","entryPosition":"3","entryPx":59.315,"entrySize":34},` +
	`{"entryType":"1","entryPosition":"5","entryPx":59.275,"entrySize":35},` +
	`{"entryType":"1","entryPosition":"7","entryPx":59.205,"entrySize":22},` +
	`{"entryType":"1","entryPosition":"8","entryPx":59.16,"entrySize":29},` +
	`{"entryType":"1","entryPosition":"9","entryPx":59.1,"entrySize":30},` +
	`{"entryType":"1","entryPosition":"10","entryPx":59.055,"entrySize":30},` +
	`{"entryType":"0","entryPosition":"1","entryPx":59.41,"entrySize":24},` +
	`{"entryType":"0","entryPosition":"2","entryPx":59.45,"entrySize":18},` +
	`{"entryType":"0","entryPosition":"4","entryPx":59.52,"entrySize":27},` +
	`{"entryType":"0","entryPosition":"11","entryPx":59.695,"entrySize":33},` +
	`{"entryType":"2","entryPosition":"1","entryPx":59.35,"entrySize":5}` +
	`]}`

func TestWSDepthDecode_RealFrameSparsePos(t *testing.T) {
	event, tick, ok := parseWSPacket(buildCFrame(si5cof27DepthPayload))
	if !ok || event != "c" {
		t.Fatalf("parse: ok=%v event=%q", ok, event)
	}
	// AC-1: giữ mọi pos giá dương, kể cả thưa (bids thiếu 2/4/6).
	wantBids := map[int]string{1: "59.34", 3: "59.315", 5: "59.275", 7: "59.205", 8: "59.16", 9: "59.1", 10: "59.055"}
	wantAsks := map[int]string{1: "59.41", 2: "59.45", 4: "59.52", 11: "59.695"}
	if len(tick.depthBids) != len(wantBids) {
		t.Fatalf("bids=%d, muon %d (%v)", len(tick.depthBids), len(wantBids), tick.depthBids)
	}
	for pos, price := range wantBids {
		lvl, has := tick.depthBids[pos]
		if !has {
			t.Errorf("thieu bid pos %d", pos)
			continue
		}
		if lvl.Price.String() != price {
			t.Errorf("bid[%d]=%s, muon %s", pos, lvl.Price, price)
		}
	}
	for pos, price := range wantAsks {
		lvl, has := tick.depthAsks[pos]
		if !has {
			t.Errorf("thieu ask pos %d", pos)
			continue
		}
		if lvl.Price.String() != price {
			t.Errorf("ask[%d]=%s, muon %s", pos, lvl.Price, price)
		}
	}
	// Path quote L1 KHÔNG đổi: best-bid/ask vẫn lấy pos 1, matched là type 2.
	if tick.bid.String() != "59.34" || tick.ask.String() != "59.41" || tick.price.String() != "59.35" {
		t.Errorf("L1 sai: bid=%s ask=%s last=%s", tick.bid, tick.ask, tick.price)
	}
	// Decimal end-to-end: size 25 đúng chuỗi (không qua float).
	if tick.depthBids[1].Size.String() != "25" {
		t.Errorf("size=%s, muon 25", tick.depthBids[1].Size)
	}
}

func TestWSDepthDecode_DupPosLastWins_AndBadRowsDropped(t *testing.T) {
	payload := `{"code":"X","entries":[` +
		`{"entryType":"1","entryPosition":"2","entryPx":10.5,"entrySize":1},` +
		`{"entryType":"1","entryPosition":"2","entryPx":10.75,"entrySize":2},` + // trùng pos → lấy cuối
		`{"entryType":"1","entryPosition":"21","entryPx":11,"entrySize":3},` + // pos >20 → bỏ
		`{"entryType":"1","entryPosition":"0","entryPx":11,"entrySize":3},` + // pos <1 → bỏ
		`{"entryType":"1","entryPosition":"x","entryPx":11,"entrySize":3},` + // không phải số → bỏ
		`{"entryType":"0","entryPosition":"3","entryPx":0,"entrySize":3},` + // giá không dương → bỏ
		`{"entryType":"1","entryPx":10.2,"entrySize":4}` + // pos rỗng = L1 = pos 1
		`]}`
	_, tick, ok := parseWSPacket(buildCFrame(payload))
	if !ok {
		t.Fatal("parse that bai")
	}
	if len(tick.depthBids) != 2 {
		t.Fatalf("bids=%d, muon 2 (pos2 dup + pos1 null): %v", len(tick.depthBids), tick.depthBids)
	}
	if tick.depthBids[2].Price.String() != "10.75" {
		t.Errorf("dup pos: muon entry cuối 10.75, duoc %s", tick.depthBids[2].Price)
	}
	if lvl, has := tick.depthBids[1]; !has || lvl.Price.String() != "10.2" {
		t.Errorf("pos rỗng phải thành pos 1: %v", lvl)
	}
	if len(tick.depthAsks) != 0 {
		t.Errorf("ask giá 0 phải bị bỏ: %v", tick.depthAsks)
	}
}

// newDepthTestSource dựng SACTSource có cache quote (qua Snapshot httptest)
// để applyTick không bị gate "mã lạ".
func newDepthTestSource(t *testing.T) *SACTSource {
	t.Helper()
	srv := sactTestServer(t, sactQuoteFull, 200)
	t.Cleanup(srv.Close)
	src, err := NewSACTSource(sactCfg(srv))
	if err != nil {
		t.Fatalf("NewSACTSource=%v", err)
	}
	t.Cleanup(func() { _ = src.Close() })
	if _, err := src.Snapshot(context.Background(), nil); err != nil {
		t.Fatalf("Snapshot seed: %v", err)
	}
	return src
}

func depthTickOf(t *testing.T, payload string) sactWSTick {
	t.Helper()
	_, tick, ok := parseWSPacket(buildCFrame(payload))
	if !ok {
		t.Fatal("parse that bai")
	}
	return tick
}

func TestWSDepth_MergeLastPosWins_AndGateFrameOlder(t *testing.T) {
	src := newDepthTestSource(t)
	base := time.Now()

	// Frame 1: full 2 bên.
	if !src.applyTick(depthTickOf(t, si5cof27DepthPayload), base) {
		t.Fatal("frame 1 bi gate")
	}
	// Frame 2 (mới hơn): chỉ có bid pos 1 + ask pos 1 → merge, giữ pos sâu.
	payload2 := `{"code":"SI5COF27","entries":[` +
		`{"entryType":"1","entryPosition":"1","entryPx":59.4,"entrySize":11},` +
		`{"entryType":"0","entryPosition":"1","entryPx":59.5,"entrySize":12}` +
		`]}`
	if !src.applyTick(depthTickOf(t, payload2), base.Add(time.Second)) {
		t.Fatal("frame 2 bi gate")
	}
	book, err := src.Depth(context.Background(), "SI5COF27", 20)
	if err != nil {
		t.Fatalf("Depth: %v", err)
	}
	if len(book.Bids) != 7 {
		t.Errorf("merge phải giữ 7 bid (frame moi chi de pos 1), duoc %d", len(book.Bids))
	}
	if book.Bids[0].Price.String() != "59.4" {
		t.Errorf("pos 1 moi=%s, muon 59.4", book.Bids[0].Price)
	}
	// Sắp xếp: bids desc, asks asc.
	for i := 1; i < len(book.Bids); i++ {
		if book.Bids[i-1].Price.LessThan(book.Bids[i].Price) {
			t.Errorf("bids khong giam dan: %v", book.Bids)
			break
		}
	}
	for i := 1; i < len(book.Asks); i++ {
		if book.Asks[i-1].Price.GreaterThan(book.Asks[i].Price) {
			t.Errorf("asks khong tang dan: %v", book.Asks)
			break
		}
	}

	// Frame 3: CŨ hơn depth cache → depth KHÔNG bị ghi ngược (gate).
	oldPayload := `{"code":"SI5COF27","entries":[{"entryType":"1","entryPosition":"1","entryPx":1.11,"entrySize":1}]}`
	src.applyTick(depthTickOf(t, oldPayload), base) // có thể false ngay từ gate quote — cả 2 đều đúng
	after, err := src.Depth(context.Background(), "SI5COF27", 20)
	if err != nil {
		t.Fatalf("Depth sau frame cu: %v", err)
	}
	if after.Bids[0].Price.String() != "59.4" {
		t.Errorf("gate hong: pos 1 bi ghi nguoc thanh %s", after.Bids[0].Price)
	}
}

func TestWSDepth_NoData_404_AndLevelsClamp(t *testing.T) {
	src := newDepthTestSource(t) // seed quote qua REST — KHÔNG có frame depth nào
	if _, err := src.Depth(context.Background(), "SI5COF27", 10); err != ErrNoDepthData {
		t.Errorf("chua co WS data, Depth err=%v, muon ErrNoDepthData", err)
	}
	if _, err := src.Depth(context.Background(), "  ", 10); err == nil {
		t.Error("thieu symbol phai tra loi")
	}
	// Clamp: 0→10, 99→20 (dùng mock cho có data).
	m := NewMockSource(MockConfig{})
	book, err := m.Depth(context.Background(), "SI5COF27", 0)
	if err != nil {
		t.Fatalf("mock Depth: %v", err)
	}
	if len(book.Bids) != 10 || len(book.Asks) != 10 {
		t.Errorf("levels=0 → clamp 10: bids=%d asks=%d", len(book.Bids), len(book.Asks))
	}
	book, err = m.Depth(context.Background(), "SI5COF27", 99)
	if err != nil {
		t.Fatalf("mock Depth: %v", err)
	}
	if len(book.Bids) > 20 || len(book.Asks) > 20 {
		t.Errorf("levels=99 → cap 20: bids=%d asks=%d", len(book.Bids), len(book.Asks))
	}
}

func TestMockDepth_DeterministicAndMiss(t *testing.T) {
	a, b := NewMockSource(MockConfig{}), NewMockSource(MockConfig{})
	bookA, err := a.Depth(context.Background(), "SI5COF27", 6)
	if err != nil {
		t.Fatalf("Depth: %v", err)
	}
	bookB, err := b.Depth(context.Background(), "SI5COF27", 6)
	if err != nil {
		t.Fatalf("Depth: %v", err)
	}
	if len(bookA.Bids) != 6 || len(bookA.Asks) != 6 {
		t.Fatalf("levels=6: bids=%d asks=%d", len(bookA.Bids), len(bookA.Asks))
	}
	for i := range bookA.Bids {
		if bookA.Bids[i].Price.String() != bookB.Bids[i].Price.String() ||
			bookA.Bids[i].Size.String() != bookB.Bids[i].Size.String() {
			t.Fatalf("khong deterministic o muc %d: %v vs %v", i, bookA.Bids[i], bookB.Bids[i])
		}
	}
	// Sổ quanh lastPrice: bid < last < ask.
	last := mustDec("60.3400")
	if !bookA.Bids[0].Price.LessThan(last) || !bookA.Asks[0].Price.GreaterThan(last) {
		t.Errorf("so khong quanh last: bid0=%s ask0=%s last=%s", bookA.Bids[0].Price, bookA.Asks[0].Price, last)
	}
	if _, err := a.Depth(context.Background(), "NOT-A-CODE", 6); err != persistence.ErrQuoteNotFound {
		t.Errorf("mã lạ err=%v, muon ErrQuoteNotFound", err)
	}
	// Đọc lại 2 lần cùng 1 source vẫn như nhau (không phụ thuộc lượt đọc).
	again, _ := a.Depth(context.Background(), "SI5COF27", 6)
	if again.Bids[0].Price.String() != bookA.Bids[0].Price.String() {
		t.Errorf("đọc lại đổi sổ: %s vs %s", again.Bids[0].Price, bookA.Bids[0].Price)
	}
}
