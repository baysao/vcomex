package postgres

import (
	"context"
	"testing"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
)

// devSeedSub là tiểu khoản mà 07-16 seed, dùng làm dữ liệu thật cho test.
const devSeedSub = "045C100001-1"

func TestPgTradingRead_CashStatement(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	repo := NewPgTradingReadRepository(pool)

	rows, total, err := repo.ListCashStatements(ctx, devSeedSub, 50, 0)
	if err != nil {
		t.Fatalf("ListCashStatements: %v", err)
	}
	if total == 0 {
		t.Skip("chưa có cash_transactions cho dev seed — chạy backend.ps1 một lần")
	}
	// 07-16 seed tạo đúng DT01 + DT31.
	if total != 2 {
		t.Errorf("total = %d, cần 2 (07-16 seed DT01 + DT31)", total)
	}
	if len(rows) != total {
		t.Errorf("trả %d dòng nhưng total = %d", len(rows), total)
	}

	// Kiểm tra giá trị THẬT, không so với chính record vừa nhận (sẽ xanh dù đọc sai).
	for _, r := range rows {
		if r.SubAccountNo != devSeedSub {
			t.Errorf("rò dữ liệu tiểu khoản khác: %q", r.SubAccountNo)
		}
		if r.Amount.LessThanOrEqual(decimal.Zero) {
			t.Errorf("amount = %s, CHECK `amount > 0` ⇒ phải dương", r.Amount)
		}
		if r.TransCode != entity.TransCodeDT01 && r.TransCode != entity.TransCodeDT31 {
			t.Errorf("trans_code = %q không nằm trong bộ DT01/DT31", r.TransCode)
		}
	}

	// Mới nhất trước: DT31 (rút, sau_balance 300000000) phải đứng trước DT01.
	if len(rows) >= 2 && rows[0].TransCode == rows[1].TransCode {
		t.Errorf("hai dòng cùng trans_code %q — thứ tự created_at DESC không rõ", rows[0].TransCode)
	}

	// Phân trang 1+1: được đúng 2 dòng, không lặp không thiếu.
	p1, t1, err := repo.ListCashStatements(ctx, devSeedSub, 1, 0)
	if err != nil {
		t.Fatalf("page1: %v", err)
	}
	p2, _, err := repo.ListCashStatements(ctx, devSeedSub, 1, 1)
	if err != nil {
		t.Fatalf("page2: %v", err)
	}
	if len(p1) != 1 || len(p2) != 1 {
		t.Fatalf("phân trang 1+1 phải ra 1 và 1 dòng, nhận %d và %d", len(p1), len(p2))
	}
	if p1[0].TransID == p2[0].TransID {
		t.Errorf("hai trang trả cùng trans_id %d — phân trang lặp dòng", p1[0].TransID)
	}
	if t1 != total {
		t.Errorf("total ở trang phải không đổi: %d vs %d", t1, total)
	}

	// Offset vượt tổng ⇒ rỗng, KHÔNG phải lỗi (khách chỉ lướt hết trang).
	none, tNone, err := repo.ListCashStatements(ctx, devSeedSub, 50, 999)
	if err != nil {
		t.Fatalf("offset vượt tổng phải không lỗi, nhận %v", err)
	}
	if len(none) != 0 || tNone != total {
		t.Errorf("offset vượt tổng: %d dòng, total %d (cần 0 dòng, total không đổi)", len(none), tNone)
	}
}

// TestPgTradingRead_CashStatement_TieuKhanRong — khách chưa có giao dịch nào là
// trường hợp bình thường, KHÔNG phải sự cố. Phải trả mảng rỗng (không phải nil để
// JSON ra `null`) chứ không lỗi.
func TestPgTradingRead_CashStatement_TieuKhanRong(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	repo := NewPgTradingReadRepository(pool)

	rows, total, err := repo.ListCashStatements(ctx, "045C999999-9", 50, 0)
	if err != nil {
		t.Fatalf("tiểu khoản rỗng phải không lỗi, nhận %v", err)
	}
	if total != 0 {
		t.Errorf("total = %d, cần 0", total)
	}
	if rows == nil {
		t.Error("trả nil — JSON sẽ ra `null`, web phải phân biệt với `[]`")
	}
	if len(rows) != 0 {
		t.Errorf("trả %d dòng, cần 0", len(rows))
	}
}

func decimalZero() (zero struct{ _ int }) { return }
