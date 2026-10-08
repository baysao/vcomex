package marketdata

// Nguồn giá đổi được bằng config (07-22: adaptor pg|fix|mock|sact).
//
// VÌ SAO INTERFACE NẰM Ở ĐÂY (consumer-owned, pattern Phase 11
// BankProvider): `Refresher` và WS gateway chỉ cần hai khả năng — đọc ảnh
// chụp theo chu kỳ (`Source`) và, nếu nguồn có đẩy, đăng ký luồng đẩy
// (`Subscriber`). Producer (pg/mock/sact/fix) trả struct cụ thể, KHÔNG để
// lộ kiểu riêng của nguồn qua interface. `port.MarketQuotePort` giữ nguyên
// hình dạng — adapter pg bọc lại repo sẵn có.
//
// ponytail: KHÔNG registry toàn cục kiểu database/sql (init + blank import
// mất dấu compile-time). Chọn nguồn bằng `switch` tường minh trong
// `NewSource`, sai giá trị thì lỗi fail-closed.

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/persistence"
)

// ErrUnavailable: nguồn còn sống nhưng lần đọc này hỏng (hết stale thì trả
// lỗi này thay vì bịa giá).
var ErrUnavailable = fmt.Errorf("marketdata: source unavailable")

// ErrNotImplemented: nguồn đã có tên trong switch nhưng chưa implement
// (sact cho tới 07-23, fix chưa có kế hoạch).
var ErrNotImplemented = fmt.Errorf("marketdata: source not implemented")

// Source đọc ảnh chụp giá theo chu kỳ (poll authority).
type Source interface {
	// Snapshot trả giá các mã yêu cầu; symbols rỗng nghĩa là tất cả.
	// Lỗi thì caller phục vụ cache cũ (stale), KHÔNG xoá.
	Snapshot(ctx context.Context, symbols []string) ([]port.Quote, error)
	// Close giải phóng tài nguyên nguồn (HTTP client, WS, goroutine).
	Close() error
}

// Subscriber là khả năng TÙY CHỌN của nguồn có đẩy (mock scripted, sact WS).
// Refresher/gateway type-assert để dùng; nguồn không đẩy thì không cần
// implement — đừng ép pg/mock/fix implement từ ngày đầu.
type Subscriber interface {
	Subscribe(ctx context.Context) (<-chan port.Quote, error)
}

// OverlayRunner là khả năng TÙY CHỌN thứ hai: nguồn có push tự chạy vòng
// overlay nền cập nhật cache của chính nó (sact WS). main.go type-assert để
// khởi động; nguồn poll-thuần (pg/mock) không cần implement.
type OverlayRunner interface {
	RunOverlay(ctx context.Context)
}

// MockConfig cấu hình nguồn mock offline (07-22).
type MockConfig struct {
	// BasePrices ghi đè giá gốc từng mã (test). Rỗng thì dùng giá seed mặc định.
	BasePrices map[string]string
}

// Config chọn nguồn + khối cấu hình từng nguồn. SACT do 07-23 điền đầy.
type Config struct {
	Source string
	Mock   MockConfig
	SACT   SACTConfig
}

// Các giá trị hợp lệ của MARKET_DATA_SOURCE.
const (
	SourcePG   = "pg"
	SourceFIX  = "fix"
	SourceMock = "mock"
	SourceSACT = "sact"
)

// LoadMarketConfig đọc + validate config chọn nguồn.
//
// Quy ước (giữ tương thích ngược): key VẮNG MẶT hoàn toàn thì mặc định "pg"
// (đúng hành vi hôm nay: có DB là đọc PG). Key CÓ MẶT nhưng rỗng hoặc lạ thì
// lỗi fail-fast liệt kê giá trị hợp lệ — không bao giờ im lặng rơi về mock
// hay synthetic.
func LoadMarketConfig(lookup func(string) (string, bool)) (Config, error) {
	raw, ok := lookup("MARKET_DATA_SOURCE")
	if !ok {
		return Config{Source: SourcePG}, nil
	}
	kind := strings.ToLower(strings.TrimSpace(raw))
	var cfg Config
	switch kind {
	case SourcePG, SourceFIX, SourceMock:
		cfg.Source = kind
		return cfg, nil
	case SourceSACT:
		cfg.Source = kind
		return cfg, loadSACTConfig(lookup, &cfg)
	default:
		return Config{}, fmt.Errorf("MARKET_DATA_SOURCE %q không hợp lệ (muốn một trong: pg|fix|mock|sact)", raw)
	}
}

// loadSACTConfig đọc khối SACT_* khi source=sact. URL sai, timeout<=0 hoặc
// timeout>=poll thì lỗi rõ tên key — không default lặng lẽ, không secret cứng.
func loadSACTConfig(lookup func(string) (string, bool), cfg *Config) error {
	get := func(k string) string {
		v, _ := lookup(k)
		return strings.TrimSpace(v)
	}
	cfg.SACT.RestURL = get("SACT_REST_URL")
	cfg.SACT.WSURL = get("SACT_WS_URL")
	if _, err := url.ParseRequestURI(cfg.SACT.RestURL); err != nil {
		return fmt.Errorf("SACT_REST_URL không hợp lệ: %w", err)
	}
	if _, err := url.ParseRequestURI(cfg.SACT.WSURL); err != nil {
		return fmt.Errorf("SACT_WS_URL không hợp lệ: %w", err)
	}
	timeout := defaultSACTTimeout
	if raw := get("SACT_TIMEOUT"); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil {
			return fmt.Errorf("SACT_TIMEOUT không hợp lệ: %w", err)
		}
		timeout = d
	}
	pollEvery := defaultSACTPollEvery
	if raw := get("SACT_POLL_EVERY"); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil {
			return fmt.Errorf("SACT_POLL_EVERY không hợp lệ: %w", err)
		}
		pollEvery = d
	}
	if timeout <= 0 || timeout >= pollEvery {
		return fmt.Errorf("SACT_TIMEOUT (%v) phải >0 và < chu kỳ poll (%v)", timeout, pollEvery)
	}
	cfg.SACT.Timeout = timeout
	cfg.SACT.PollEvery = pollEvery
	return nil
}

// pgSource bọc port.MarketQuotePort sẵn có (PostgreSQL) thành Source.
// Không logic mới: đúng adapter PG hôm nay Refresher đang dùng. Thỏa cả
// port.MarketQuotePort (ủy thác thẳng) để Refresher + MarketHandler dùng lại.
type pgSource struct {
	repo port.MarketQuotePort
}

var _ port.MarketQuotePort = pgSource{}

func (s pgSource) Quote(ctx context.Context, contractCode string) (port.Quote, error) {
	return s.repo.Quote(ctx, contractCode)
}

func (s pgSource) ListQuotes(ctx context.Context) ([]port.Quote, error) {
	return s.repo.ListQuotes(ctx)
}

func (s pgSource) Snapshot(ctx context.Context, symbols []string) ([]port.Quote, error) {
	if len(symbols) == 0 {
		list, err := s.repo.ListQuotes(ctx)
		if err != nil {
			return nil, fmt.Errorf("pg snapshot: %w", err)
		}
		return list, nil
	}
	out := make([]port.Quote, 0, len(symbols))
	for _, code := range symbols {
		q, err := s.repo.Quote(ctx, code)
		if err != nil {
			// Mã chưa có dòng giá thì bỏ qua (Refresher coi như miss),
			// trừ khi repo hỏng hẳn — phân biệt bằng sentinel của PG.
			if err == persistence.ErrQuoteNotFound {
				continue
			}
			return nil, fmt.Errorf("pg snapshot: %w", err)
		}
		out = append(out, q)
	}
	return out, nil
}

func (s pgSource) Close() error { return nil }

// NewSource chọn implementation theo kind. pgRepo là repo PG sẵn có
// (nil khi không có DB — chọn "pg" lúc đó sẽ lỗi rõ ràng ở lần Snapshot
// đầu thay vì panic nil).
//
// sact/fix trả ErrNotImplemented kèm plan sẽ implement (07-23 cho sact) —
// KHÔNG bao giờ im lặng trả mock hay synthetic.
func NewSource(kind string, cfg Config, pgRepo port.MarketQuotePort) (Source, error) {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case SourcePG:
		return pgSource{repo: pgRepo}, nil
	case SourceMock:
		return NewMockSource(cfg.Mock), nil
	case SourceSACT:
		// Không `return NewSACTSource(...)` trực tiếp: typed-nil
		// (*SACTSource)(nil) bọc vào interface Source sẽ thành non-nil.
		s, err := NewSACTSource(cfg.SACT)
		if err != nil {
			return nil, err
		}
		return s, nil
	case SourceFIX:
		return nil, fmt.Errorf("%w: fix (chưa có kế hoạch)", ErrNotImplemented)
	default:
		return nil, fmt.Errorf("nguồn giá %q không hợp lệ (muốn một trong: pg|fix|mock|sact)", kind)
	}
}
