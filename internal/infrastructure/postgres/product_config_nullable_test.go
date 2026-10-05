package postgres

import (
	"context"
	"errors"
	"strings"
	"testing"

	"fcom-trading-platform/internal/infrastructure/persistence"
)

// TestPgProductConfig_CommodityToleratesNullOptionalColumns chứng minh adapter
// đọc được hàng có **NULL ở mọi cột nullable**.
//
// Bối cảnh: bài học lặp lại 3 lần trong phase này — cột NULLable trong schema +
// `string` ở entity ⇒ **mọi dòng có NULL ở cột đó không đọc được**
// (09-25 §3.5, 09-26 §3.4, và chính 09-27 khi dòng đầu tiên tạo từ HTTP chỉ có
// vài trường, phần còn lại NULL).
//
// Vì sao test cũ không bắt được: `TestPgProductConfig_ParityWithRAM` truyền **đầy
// đủ** mọi trường nên không hàng nào có NULL. Hàng tạo từ form UI thì ngược lại —
// form không bắt nhập `notes`, `expiration_months`, `country_code`… ⇒ NULL ⇒ 500.
// Đây là lý do test này tồn tại: nó dựng đúng hình dạng dữ liệu do người dùng thật
// tạo ra.
func TestPgProductConfig_CommodityToleratesNullOptionalColumns(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	const code = "PC27NULL"

	if _, err := pool.Exec(ctx, `DELETE FROM contracts WHERE commodity_code = $1`, code); err != nil {
		t.Fatalf("dọn contracts: %v", err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM commodities WHERE commodity_code = $1`, code); err != nil {
		t.Fatalf("dọn commodities: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM contracts WHERE commodity_code = $1`, code)
		_, _ = pool.Exec(ctx, `DELETE FROM commodities WHERE commodity_code = $1`, code)
	})

	// Ghi **thẳng bằng SQL** để các cột nullable thật sự là NULL, thay vì dựa
	// vào việc `SaveCommodity` có truyền `nullString` hay không — nếu không thì
	// test chỉ chứng minh hành vi của chính hàm mà nó đi kiểm.
	if _, err := pool.Exec(ctx, `
INSERT INTO commodities (
	id, commodity_code, commodity_name, commodity_group, exchange,
	country_code, min_tick_step, contract_size, contract_unit, lot, min_qty,
	price_quote_desc, price_quote_unit, expiration_months, margin_original_currency,
	margin_vnd, currency_code, commodity_fee, status, price_limit_type,
	price_limit_value, trading_hours, notes, maker_id, checker_id, version_id,
	min_price_step, initial_margin_orig, exchange_code, currency, price_quotation_unit)
VALUES ($1,$1,'Rong cot','METALS','SGT',
	NULL,0.01,'1000','Gram',1,1,
	NULL,1.0000,NULL,1800.0000,
	1800.0000,'USD',1.0000,'ACTIVE',NULL,
	NULL,NULL,NULL,'m1',NULL,7,
	0.01,1800.0000,'SGT','USD','Gram')`, code); err != nil {
		t.Fatalf("seed hàng NULL: %v", err)
	}

	// Xác nhận PostgreSQL thật sự lưu NULL (không phải chuỗi rỗng).
	var nulls int
	if err := pool.QueryRow(ctx, `
SELECT count(*) FROM commodities
WHERE commodity_code = $1
  AND price_quote_desc IS NULL AND expiration_months IS NULL AND notes IS NULL
  AND price_limit_type IS NULL AND price_limit_value IS NULL
  AND country_code IS NULL AND checker_id IS NULL
  AND trading_hours IS NULL`, code).Scan(&nulls); err != nil {
		t.Fatalf("kiểm NULL: %v", err)
	}
	if nulls != 1 {
		t.Fatalf("fixture không có NULL như mong đợi (%d)", nulls)
	}

	repo := NewPgProductConfigRepository(pool)

	got, err := repo.GetCommodity(ctx, code)
	if err != nil {
		t.Fatalf("GetCommodity phải đọc được hàng NULL, got %v", err)
	}
	// NULL ⇒ zero value, không phải lỗi.
	if got.PriceQuoteDesc != "" || got.ExpirationMonths != "" || got.Notes != "" ||
		got.TradingHours != "" ||
		got.PriceLimitType != "" || got.CountryCode != "" || got.CheckerID != "" {
		t.Errorf("NULL phải rút về chuỗi rỗng: %+v", got)
	}
	if !got.PriceLimitValue.IsZero() {
		t.Errorf("price_limit_value NULL phải là 0, got %s", got.PriceLimitValue)
	}
	// Trường CÓ giá trị vẫn phải đúng — đừng hy sinh dữ liệu để tránh lỗi NULL.
	if got.Exchange != "SGT" || got.MakerID != "m1" || got.CommodityFee.String() != "1" {
		t.Errorf("đọc sai trường có giá trị: %+v", got)
	}
	// `version_id = 7` ⇒ version lệch phải bị chặn (không ghi đè âm thầm).
	got.CommodityFee = dec25("5.0000")
	got.VersionID = 1
	if err := repo.SaveCommodity(ctx, got); !errors.Is(err, persistence.ErrOptimisticLocking) {
		t.Errorf("version 1 trên hàng version 7 phải bị chặn, got %v", err)
	}

	// Cùng hàng đó phải đọc được qua `List` — đường mà màn hình dùng.
	list, err := repo.ListCommodities(ctx)
	if err != nil {
		t.Fatalf("ListCommodities phải bỏ qua hàng NULL, got %v", err)
	}
	found := false
	for _, c := range list {
		if c.CommodityCode == code {
			found = true
			if c.Notes != "" || c.PriceQuoteDesc != "" {
				t.Errorf("List trả giá trị sai cho cột NULL: %+v", c)
			}
		}
	}
	if !found {
		t.Errorf("ListCommodities không trả hàng NULL (%d dòng)", len(list))
	}

	// Không tồn tại ⇒ sentinel, không phải lỗi SQL lọt lên.
	if _, err := repo.GetCommodity(ctx, code+"-KHONG-CO"); err == nil ||
		!strings.Contains(err.Error(), "không tìm thấy") {
		t.Errorf("id không tồn tại = %v, cần ErrProductConfigNotFound", err)
	}
}
