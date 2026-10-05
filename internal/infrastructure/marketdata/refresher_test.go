package marketdata

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/persistence"
)

var errTestBoom = errors.New("boom: PG lỗi")

// fakeRepo là port giá xác định dùng cho test — cùng mẫu mock trong các test
// margin/risk/order (repo chưa bao giờ có adapter thật trước 07-12).
type fakeRepo struct {
	mu     sync.Mutex
	quotes map[string]port.Quote
	err    error
}

func (f *fakeRepo) Quote(_ context.Context, code string) (port.Quote, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return port.Quote{}, f.err
	}
	q, ok := f.quotes[code]
	if !ok {
		return port.Quote{}, persistence.ErrQuoteNotFound
	}
	return q, nil
}

func (f *fakeRepo) ListQuotes(_ context.Context) ([]port.Quote, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return nil, f.err
	}
	out := make([]port.Quote, 0, len(f.quotes))
	for _, q := range f.quotes {
		out = append(out, q)
	}
	return out, nil
}

func TestRefresher_TickPerSymbolAndEmptyWhenMissing(t *testing.T) {
	repo := &fakeRepo{quotes: map[string]port.Quote{
		"A": {ContractCode: "A", LastPrice: decimal.RequireFromString("100.5000")},
		"B": {ContractCode: "B", LastPrice: decimal.RequireFromString("200.0000")},
	}}
	r := New(repo)

	// Chưa Refresh: mọi mã đều rỗng, không bịa giá.
	if got := r.Tick("A"); got.Prc != "" {
		t.Fatalf("chưa Refresh thì Prc phải rỗng, nhận %q", got.Prc)
	}

	if err := r.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh: %v", err)
	}

	a := r.Tick("A")
	if a.Sym != "A" || a.Prc != "100.5" {
		t.Fatalf("Tick(A) = %+v, want Sym=A Prc=100.5", a)
	}
	b := r.Tick("B")
	if b.Sym != "B" || b.Prc != "200" {
		t.Fatalf("Tick(B) = %+v, want Sym=B Prc=200", b)
	}

	// Mã không có giá: Prc rỗng, Sym vẫn là mã của chính connection đó
	// (gateway ghi đè Sym, refresher không bịa giá).
	c := r.Tick("C-KHONG-CO")
	if c.Sym != "C-KHONG-CO" || c.Prc != "" {
		t.Fatalf("Tick(mã thiếu) = %+v, want Prc rỗng", c)
	}
}

func TestRefresher_RefreshErrorKeepsOldCache(t *testing.T) {
	repo := &fakeRepo{quotes: map[string]port.Quote{
		"A": {ContractCode: "A", LastPrice: decimal.RequireFromString("100.5000")},
	}}
	r := New(repo)
	if err := r.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh lần 1: %v", err)
	}

	// DB lỗi: cache cũ phải còn, không bị trắng màn hình rồi tự quay lại.
	repo.err = errTestBoom
	if err := r.Refresh(context.Background()); err == nil {
		t.Fatal("Refresh lỗi PG phải trả lỗi")
	}
	if got := r.Tick("A"); got.Prc != "100.5" {
		t.Fatalf("sau Refresh lỗi thì giá cũ phải còn, nhận %+v", got)
	}
	if r.LastError() == nil {
		t.Fatal("LastError phải khác nil sau lần đọc lỗi")
	}
}
