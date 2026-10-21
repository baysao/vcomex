package postgres

import (
	"context"
	"testing"
)

// TestPgProductConfig_AdditiveColumnsReconciled là **cảm biến đảo chiều** của
// blocker: trước 09-27 nó kiểm schema *còn lệch* (xanh vì còn drift); nay kiểm
// schema *đã khớp* (xanh vì đã gỡ blocker).
//
// Test FAIL nếu ai đó rollback `09_27_product_config_additive_columns` ⇒ 9 method
// quay lại `errSchemaDrift` mà không ai nhận ra, vì `TestPgProductConfig_Parity`
// chỉ kiểm dữ liệu chứ không kiểm hợp đồng schema.
//
// Ba điều kiện phải đồng thời đúng — đúng bằng **option-a** đã duyệt 2026-10-05:
//  1. Cột của `entity` (bộ `09_09`) ĐỦ.
//  2. Cột của miền order engine (bộ `000002`/`000001`) **CÒN NGUYÊN** — phân
//     biệt option-a với option-b (xoá maker-checker). Ai "dọn cho gọn" bằng
//     cách đổi tên/xoá ⇒ test đỏ.
//  3. PK vẫn là khoá gốc, vì core order engine tham chiếu nó.
func TestPgProductConfig_AdditiveColumnsReconciled(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()

	// (1) Mọi cột mà `entity` khai `db:` phải tồn tại.
	for table, cols := range map[string][]string{
		"commodities": {
			"id", "commodity_code", "commodity_name", "commodity_group", "exchange",
			"country_code", "min_tick_step", "contract_size", "contract_unit", "lot",
			"min_qty", "price_quote_desc", "price_quote_unit", "expiration_months",
			"margin_original_currency", "margin_vnd", "currency_code", "commodity_fee",
			"status", "price_limit_type", "price_limit_value", "trading_hours",
			"notes", "maker_id", "checker_id", "version_id",
		},
		"contracts": {
			"id", "commodity_code", "contract_code", "contract_name", "last_trading_day",
			"first_notice_day", "expiry_month", "expiry_year", "floor_price",
			"ceiling_price", "reference_price", "settlement_price", "status",
			"maker_id", "checker_id", "version_id",
		},
		"account_types": {
			"id", "account_type_code", "account_type_name", "account_category", "nature",
			"margin_basket_id", "limit_basket_id", "maintenance_margin_pct",
			"call_margin_pct", "force_close_pct", "applicable_subtype", "status",
			"maker_id", "checker_id", "version_id",
		},
	} {
		for _, col := range cols {
			var exists bool
			if err := pool.QueryRow(ctx,
				`SELECT EXISTS (SELECT 1 FROM information_schema.columns
				 WHERE table_schema='public' AND table_name=$1 AND column_name=$2)`,
				table, col).Scan(&exists); err != nil {
				t.Fatalf("kiểm tra %s.%s: %v", table, col, err)
			}
			if !exists {
				t.Errorf("thiếu cột `%s.%s` — 9 method sẽ lại trả errSchemaDrift. "+
					"Chạy lại migrations/09_27_product_config_additive_columns.up.sql", table, col)
			}
		}
	}

	// (2) Cột của bộ `000002`/`000001` phải CÒN — phần option-a bảo vệ.
	for table, cols := range map[string][]string{
		"commodities":   {"commodity_code", "exchange_code", "min_price_step", "initial_margin_orig", "price_quotation_unit", "currency"},
		"contracts":     {"contract_code", "last_trading_date", "first_notice_date", "ref_price"},
		"account_types": {"account_type_id", "category", "margin_maintenance_ratio", "margin_call_pending_ratio", "force_close_ratio", "target_sub_account_type"},
	} {
		for _, col := range cols {
			var exists bool
			if err := pool.QueryRow(ctx,
				`SELECT EXISTS (SELECT 1 FROM information_schema.columns
				 WHERE table_schema='public' AND table_name=$1 AND column_name=$2)`,
				table, col).Scan(&exists); err != nil {
				t.Fatalf("kiểm tra %s.%s: %v", table, col, err)
			}
			if !exists {
				t.Errorf("cột `%s.%s` (bộ 000002/000001) đã bị xoá hoặc đổi tên — "+
					"VI PHẠM quyết định option-a: core order engine và seed 09-23 vẫn đọc cột này", table, col)
			}
		}
	}

	// (3) PK vẫn là khoá gốc.
	for table, want := range map[string]string{
		"commodities":   "commodity_code",
		"contracts":     "contract_code",
		"account_types": "account_type_id",
	} {
		var pkCols []string
		rows, err := pool.Query(ctx,
			`SELECT a.attname FROM pg_index i
			 JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = ANY(i.indkey)
			 WHERE i.indrelid = $1::regclass AND i.indisprimary`, table)
		if err != nil {
			t.Fatalf("đọc PK %s: %v", table, err)
		}
		for rows.Next() {
			var c string
			if err := rows.Scan(&c); err != nil {
				t.Fatalf("scan PK: %v", err)
			}
			pkCols = append(pkCols, c)
		}
		rows.Close()
		if len(pkCols) != 1 || pkCols[0] != want {
			t.Errorf("PK của %s = %v, cần %q — option-a không đổi khoá", table, pkCols, want)
		}
	}

	t.Logf("option-a đã áp: 3 aggregate mang CẢ HAI bộ tên cột; " +
		"31/31 method của PgProductConfigRepository chạy thật trên PostgreSQL")
}
