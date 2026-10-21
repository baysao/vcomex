package postgres

import (
	"context"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/persistence"
)

// TestPgMarketDataRepository chạy trên PostgreSQL thật (dùng `requirePostgres`
// có sẵn của package này — SKIP khi `DB_HOST` unset).
//
// Dữ liệu fixture **ghi bằng SQL thẳng**, không qua chính adapter đang kiểm.
// Bài học 09-27: fixture tự sinh từ hàm đang kiểm thì không chứng minh được gì.
func TestPgMarketDataRepository(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	repo := NewPgMarketDataRepository(pool)

	// Cần 1 hợp đồng trước vì `contract_quotes` có FK tới `contracts`.
	//
	// `expiry_month`/`expiry_year` NOT NULL — bỏ trống là Postgres từ chối. Adapter
	// `SaveContract` điền sẵn 2 cột này nên lúc seed 07-11 không thấy; fixture viết
	// SQL tay thì phải tự điền (bẫy NOT NULL lặp lại, đã dính ở 09-27).
	//
	// `contracts.commodity_code` có FK tới `commodities` ⇒ phải có hàng hóa trước.
	// Dùng mã hàng hóa RIÊNG của test (`commodityCode`, KHÔNG phải `ZLE`/seed dev):
	// seed dev là dữ liệu dùng chung cho market watch + WebSocket, test không được
	// ghi đè hay xoá (bài học 07-20).
	//
	// Bảng `commodities` (bộ cột `000002`) có **7 cột NOT NULL không có default**
	// và không có trường trong entity: `exchange_code`, `contract_size`,
	// `contract_unit`, `price_quotation_unit` (ngoài ra `min_price_step`,
	// `initial_margin_orig` đã có CHECK > 0). Adapter `SaveCommodity` tự điền các
	// cột này bằng giá trị thay thế; fixture viết SQL tay thì phải tự điền — đây là
	// bẫy đã ghi ở 09-27 ("ba lần violates not-null constraint phải sửa tay").
	// Đã liệt kê **đầy đủ** bằng query information_schema thay vì vá từng lỗi một.
	//
	// **`id` là cột bắt buộc trong fixture** (09-27 thêm, backfill `id = code`):
	// để NULL thì chính test của 09-27 (`ListCommodities` quét `id` vào *string)
	// vỡ — đã dính khi chạy gate 2026-10-05. Và test này **dọn sạch** hàng hóa nó
	// tạo (`t.Cleanup`), vì hàng tồn đọng làm lệch `ListCommodities`/`Parity` của
	// 09-27 — cũng đã chứng minh bằng gate đỏ. (Dữ liệu tham chiếu cho dev do
	// `seedMarketReference` khi chạy server thật chịu trách nhiệm, không phải test.)
	const commodityCode = "ZTSTMDPG"
	_, err := pool.Exec(ctx,
		`INSERT INTO commodities (id, commodity_code, commodity_name, commodity_group, exchange_code,
		                         contract_size, contract_unit, price_quotation_unit,
		                         min_price_step, initial_margin_orig, status)
		 VALUES ($1,$1,'Dau dau tuong ky han','AGRICULTURE','UNKNOWN',
		         '5000','USD','USD', 0.00001, 12.0000,'ACTIVE')
		 ON CONFLICT (commodity_code) DO UPDATE SET
		   id = EXCLUDED.id, commodity_name = EXCLUDED.commodity_name, status = EXCLUDED.status`,
		commodityCode)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM commodities WHERE commodity_code = $1`, commodityCode)
	})

	const code = "UAT12"
	// Dọn fixture của CHÍNH test trước khi chạy: một lần chạy trước bị hủy giữa chừng
	// có thể để lại contract + dòng giá, khiến bước "chưa có dòng giá" dưới đây thấy
	// dòng cũ ⇒ đỏ vô lý. FK `contract_quotes`→`contracts` ON DELETE CASCADE (vá ở
	// migration 16_21) nên xoá contract là dọn luôn quote.
	_, err = pool.Exec(ctx, `DELETE FROM contracts WHERE contract_code = $1`, code)
	require.NoError(t, err)
	_, err = pool.Exec(ctx,
		`INSERT INTO contracts (contract_code, commodity_code, contract_name, last_trading_date,
		                        expiry_month, expiry_year,
		                        reference_price, ref_price, ceiling_price, floor_price, settlement_price, status)
		 VALUES ($1,$2,'UAT 12 fixture',CURRENT_DATE, 12, 2026,
		         2000.0000, 1.0000, 2500.0000, 1500.0000, 2000.0000,'ACTIVE')
		 ON CONFLICT (contract_code) DO UPDATE SET
		   reference_price = EXCLUDED.reference_price, ref_price = EXCLUDED.ref_price,
		   ceiling_price = EXCLUDED.ceiling_price, floor_price = EXCLUDED.floor_price,
		   settlement_price = EXCLUDED.settlement_price`,
		code, commodityCode)
	require.NoError(t, err)
	t.Cleanup(func() {
		// FK ON DELETE CASCADE nên xoá contract là xoá luôn dòng giá.
		_, _ = pool.Exec(ctx, `DELETE FROM contracts WHERE contract_code = $1`, code)
	})

	// Hợp đồng chưa có dòng giá: phải trả lỗi, KHÔNG trả giá 0.
	_, err = repo.Quote(ctx, code)
	require.ErrorIs(t, err, persistence.ErrQuoteNotFound,
		"chưa có dòng contract_quotes thì phải trả ErrQuoteNotFound chứ không phải giá 0")

	// Cố tình đặt `ref_price` KHÁC `reference_price` để chứng minh adapter đọc cột
	// chuẩn D1 (`reference_price`) chứ không đọc cột legacy.
	_, err = pool.Exec(ctx,
		`INSERT INTO contract_quotes (contract_code, last_price, bid_price, ask_price, volume)
		 VALUES ($1, 2010.0000, 2009.5000, 2010.5000, 12.0000)
		 ON CONFLICT (contract_code) DO UPDATE SET
		   last_price = EXCLUDED.last_price, bid_price = EXCLUDED.bid_price,
		   ask_price = EXCLUDED.ask_price, volume = EXCLUDED.volume`,
		code)
	require.NoError(t, err)

	q, err := repo.Quote(ctx, code)
	require.NoError(t, err)

	require.Equal(t, code, q.ContractCode)
	require.True(t, q.LastPrice.Equal(decimal.RequireFromString("2010.0000")), "last_price = %s", q.LastPrice)
	require.True(t, q.BidPrice.Equal(decimal.RequireFromString("2009.5000")), "bid_price = %s", q.BidPrice)
	require.True(t, q.AskPrice.Equal(decimal.RequireFromString("2010.5000")), "ask_price = %s", q.AskPrice)
	require.True(t, q.Volume.Equal(decimal.RequireFromString("12.0000")), "volume = %s", q.Volume)

	// Nhóm giá tham chiếu lấy từ `contracts` — và phải là cột chuẩn D1.
	require.True(t, q.ReferencePrice.Equal(decimal.RequireFromString("2000.0000")),
		"reference_price = %s, want 2000.0000 (cột chuẩn D1, KHÔNG phải ref_price=1.0000)", q.ReferencePrice)
	require.True(t, q.CeilingPrice.Equal(decimal.RequireFromString("2500.0000")), "ceiling = %s", q.CeilingPrice)
	require.True(t, q.FloorPrice.Equal(decimal.RequireFromString("1500.0000")), "floor = %s", q.FloorPrice)
	require.True(t, q.SettlementPrice.Equal(decimal.RequireFromString("2000.0000")), "settlement = %s", q.SettlementPrice)

	// Adapter còn phải thỏa port cũ của margin engine (GetLatestPrice/GetPriceRange).
	lp, err := repo.GetLatestPrice(ctx, code)
	require.NoError(t, err)
	require.True(t, lp.Equal(q.LastPrice), "GetLatestPrice phải trùng last_price")

	floor, ceiling, err := repo.GetPriceRange(ctx, code)
	require.NoError(t, err)
	require.True(t, floor.Equal(q.FloorPrice) && ceiling.Equal(q.CeilingPrice),
		"GetPriceRange phải trùng floor/ceiling của Quote")

	list, err := repo.ListQuotes(ctx)
	require.NoError(t, err)
	var found bool
	for _, item := range list {
		if item.ContractCode == code {
			found = true
			require.True(t, item.LastPrice.Equal(q.LastPrice), "ListQuotes phải khớp Quote")
		}
	}
	require.True(t, found, "ListQuotes phải thấy %s", code)

	// Mã không tồn tại trong `contracts` cũng phải là ErrQuoteNotFound, không phải lỗi SQL.
	_, err = repo.Quote(ctx, "KHONG-CO-THAT")
	require.ErrorIs(t, err, persistence.ErrQuoteNotFound)
}

// Compile-time: adapter phải thỏa cả hai port (port mới của 07-12 và port cũ của
// margin engine). Không cần assert ở test — biên dịch đã bắt — nhưng để lại để
// người đọc thấy rõ ý định khi thêm port thứ ba.
var (
	_ port.MarketQuotePort = (*PgMarketDataRepository)(nil)
	_ port.MarketDataPort  = (*PgMarketDataRepository)(nil)
)
