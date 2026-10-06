package postgres

import (
	"context"
	"testing"
)

// TestKhongCoLenhMoCoi_trongDBDev chặn dữ liệu mồ côi trong DB dev — 07-19 AC-1.
//
// `broker_orders.sub_account_no` KHÔNG có foreign key tới `sub_accounts` (nợ đã ghi ở
// `07-16 §3.6`), nên test ghi vào bằng mã tiểu khoản bịa vẫn được, và dòng đó nằm lại
// vĩnh viễn trong DB dùng chung. Đã đo được 5 lệnh + 1 khớp như vậy, tạo ngày 2026-10-04.
//
// Vì sao phải chặn: `07-19` chọn **option-a** — suy vị thế từ chuỗi `order_matches`. Nếu
// còn dòng mồ côi, phép tính sẽ ra một vị thế ma cho một tiểu khoản không tồn tại, và
// lỗi đó hiện ra ở màn NAV chứ không phải ở test.
//
// Test này kiểm **dữ liệu**, không kiểm code: sau khi dọn thì phải là 0, và chạy lại bộ
// test vẫn phải là 0 (tức không test nào tái tạo rác). Cần PostgreSQL thật nên skip khi
// `DB_HOST` unset — cùng quy ước `requirePostgres`.
func TestKhongCoLenhMoCoi_trongDBDev(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()

	const orphanOrders = `SELECT count(*) FROM broker_orders b
		WHERE b.sub_account_no IS NULL
		   OR NOT EXISTS (SELECT 1 FROM sub_accounts s WHERE s.sub_account_no = b.sub_account_no)`
	const orphanMatches = `SELECT count(*) FROM order_matches m
		WHERE m.sub_account_no IS NULL
		   OR NOT EXISTS (SELECT 1 FROM sub_accounts s WHERE s.sub_account_no = m.sub_account_no)`

	var nOrders, nMatches int
	if err := pool.QueryRow(ctx, orphanOrders).Scan(&nOrders); err != nil {
		t.Fatalf("đếm lệnh mồ côi: %v", err)
	}
	if err := pool.QueryRow(ctx, orphanMatches).Scan(&nMatches); err != nil {
		t.Fatalf("đếm khớp mồ côi: %v", err)
	}

	if nOrders > 0 {
		// Liệt kê để người đọc biết ngay cần dọn mã nào, không phải tự đi tìm.
		rows, err := pool.Query(ctx,
			`SELECT order_id, sub_account_no FROM broker_orders b
			 WHERE b.sub_account_no IS NULL
			    OR NOT EXISTS (SELECT 1 FROM sub_accounts s WHERE s.sub_account_no = b.sub_account_no)
			 ORDER BY order_id LIMIT 20`)
		if err != nil {
			t.Fatalf("liệt kê lệnh mồ côi: %v", err)
		}
		defer rows.Close()
		var list []string
		for rows.Next() {
			var id, sub string
			if err := rows.Scan(&id, &sub); err != nil {
				t.Fatalf("quét dòng lệnh mồ côi: %v", err)
			}
			list = append(list, id+"/"+sub)
		}
		t.Errorf("broker_orders có %d dòng thuộc tiểu khoản không tồn tại: %v. "+
			"DB không có FK nên rác nằm lại lâu và sẽ làm sai số vị thế. "+
			"Dọn đúng phạm vi: chỉ xoá dòng KHÔNG khớp sub_accounts.", nOrders, list)
	}
	if nMatches > 0 {
		t.Errorf("order_matches có %d dòng thuộc tiểu khoản không tồn tại. "+
			"Xem cùng lý do ở trên.", nMatches)
	}
}
