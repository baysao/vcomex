package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/persistence"
)

// PgMarketDataRepository đọc giá từ PostgreSQL: `contract_quotes` cho giá giao
// dịch, `contracts` cho giá tham chiếu (07-12).
//
// VÌ SAO ĐỌC 2 BẢNG: không có bảng nào chứa đủ nhóm giá. `contract_quotes`
// (07-11) chỉ có last/bid/ask/volume; ngưỡng trần/sàn/tham chiếu nằm ở `contracts`.
// Guide HDSD §3.2.1 yêu cầu màn đặt lệnh hiện cả hai nhóm cùng lúc ⇒ một lần đọc
// phải JOIN.
//
// CỐ Ý KHÔNG ĐỌC `contracts.ref_price`: quyết định D1 (2026-10-05) chọn
// `reference_price` làm cột chuẩn; `ref_price` là legacy của bộ `000002`.
// Cột `last_trading_date`/`last_trading_day` cũng **không** được đọc ở đây —
// câu hỏi Q1 trong 07-BACKEND-DISCUSS.md §3 vẫn chưa có câu trả lời.
type PgMarketDataRepository struct {
	pool *pgxpool.Pool
}

// NewPgMarketDataRepository tạo adapter đọc giá từ PostgreSQL.
func NewPgMarketDataRepository(pool *pgxpool.Pool) *PgMarketDataRepository {
	return &PgMarketDataRepository{pool: pool}
}

const quoteColumns = `q.contract_code, q.last_price, q.bid_price, q.ask_price, q.volume, q.updated_at,` +
	` c.ceiling_price, c.floor_price, c.reference_price, c.settlement_price`

const quoteJoin = `FROM contract_quotes q
	JOIN contracts c ON c.contract_code = q.contract_code`

// Quote trả giá của một hợp đồng; mã chưa có dòng giá ⇒ persistence.ErrQuoteNotFound.
func (r *PgMarketDataRepository) Quote(ctx context.Context, contractCode string) (port.Quote, error) {
	var q port.Quote
	err := r.pool.QueryRow(ctx,
		`SELECT `+quoteColumns+` `+quoteJoin+` WHERE q.contract_code = $1`, contractCode).
		Scan(&q.ContractCode, &q.LastPrice, &q.BidPrice, &q.AskPrice, &q.Volume, &q.UpdatedAt,
			&q.CeilingPrice, &q.FloorPrice, &q.ReferencePrice, &q.SettlementPrice)
	if errors.Is(err, pgx.ErrNoRows) {
		return port.Quote{}, persistence.ErrQuoteNotFound
	}
	if err != nil {
		return port.Quote{}, err
	}
	return q, nil
}

// ListQuotes trả giá mọi hợp đồng đang có dòng giá, sắp theo mã.
func (r *PgMarketDataRepository) ListQuotes(ctx context.Context) ([]port.Quote, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+quoteColumns+` `+quoteJoin+` ORDER BY q.contract_code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]port.Quote, 0)
	for rows.Next() {
		var q port.Quote
		if err := rows.Scan(&q.ContractCode, &q.LastPrice, &q.BidPrice, &q.AskPrice, &q.Volume, &q.UpdatedAt,
			&q.CeilingPrice, &q.FloorPrice, &q.ReferencePrice, &q.SettlementPrice); err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	return out, rows.Err()
}

// Đảm bảo adapter thỏa interface ở thời gian biên dịch, không phải lúc chạy.
var _ port.MarketQuotePort = (*PgMarketDataRepository)(nil)

// Adapter này cũng thỏa `port.MarketDataPort` (margin_port.go) để
// `margin_engine` dùng được khi có wiring thật — trước 07-12 port đó **chỉ**
// có mock trong test implement, nên margin engine chưa từng đọc giá thật.
// Hai method dưới đây lấy từ cùng một nguồn, không có logic riêng.
var _ port.MarketDataPort = (*PgMarketDataRepository)(nil)

// GetLatestPrice trả giá khớp lệnh gần nhất (Mark-to-Market cho margin engine).
func (r *PgMarketDataRepository) GetLatestPrice(ctx context.Context, contractCode string) (decimal.Decimal, error) {
	q, err := r.Quote(ctx, contractCode)
	if err != nil {
		return decimal.Zero, err
	}
	return q.LastPrice, nil
}

// GetPriceRange trả (floor, ceiling) cho kiểm tra lệnh nằm trong khoảng trần sàn.
func (r *PgMarketDataRepository) GetPriceRange(ctx context.Context, contractCode string) (decimal.Decimal, decimal.Decimal, error) {
	q, err := r.Quote(ctx, contractCode)
	if err != nil {
		return decimal.Zero, decimal.Zero, err
	}
	return q.FloorPrice, q.CeilingPrice, nil
}
