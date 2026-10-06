package postgres

import (
	"testing"

	"github.com/shopspring/decimal"
)

// Unit test cho phép toán dồn vị thế — nhánh dễ sai nhất của projection.
//
// Vì sao không test nhánh này trên PG thật: `order_matches.order_id` có FK tới
// `broker_orders`, nên muốn tạo chuỗi khớp đảo chiều trong DB thật thì phải dựng cả
// lệnh. Cách đó tốn công và lại đụng dữ liệu dev (vi phạm luật 07-20). Ở đây dùng
// hàm thuần `decimal` nên kết quả đúng tuyệt đối và assert được bằng số tính tay.
//
// Mọi giá trị kỳ vọng dưới đây được tính tay, không lấy từ output của code.
//
// Kịch bản chuẩn của cả nhóm: MUA 3 @1040.5 rồi BÁN 2 @1038 ⇒ còn long 1 @1040.5
// (đóng 2 lô, giá vốn lô còn lại không đổi).

func dec(s string) decimal.Decimal { return decimal.RequireFromString(s) }

type pair struct{ long, short sideState }

func (p *pair) apply(side string, qty int64, price decimal.Decimal) {
	applyMatch(&p.long, &p.short, side, qty, price)
}

func TestApplyMatch(t *testing.T) {
	t.Run("mở long mới", func(t *testing.T) {
		var p pair
		p.apply("BUY", 3, dec("1040.5000"))
		if p.long.qty != 3 {
			t.Fatalf("long.qty = %d, want 3", p.long.qty)
		}
		if p.short.qty != 0 {
			t.Fatalf("short.qty = %d, want 0", p.short.qty)
		}
		// Lô đầu tiên: bình quân = chính giá đó.
		if !p.long.cost.Equal(dec("1040.5000")) {
			t.Fatalf("long.cost = %s, want 1040.5000", p.long.cost)
		}
	})

	t.Run("mua thêm cùng phía thì bình quân gia quyền", func(t *testing.T) {
		var p pair
		p.apply("BUY", 3, dec("1040.5000"))
		p.apply("BUY", 1, dec("1042.0000"))
		if p.long.qty != 4 {
			t.Fatalf("long.qty = %d, want 4", p.long.qty)
		}
		// (1040.5*3 + 1042*1)/4 = (3121.5 + 1042)/4 = 4163.5/4 = 1040.875
		if !p.long.cost.Equal(dec("1040.8750")) {
			t.Fatalf("long.cost = %s, want 1040.8750", p.long.cost)
		}
	})

	t.Run("đóng một phần thì giá vốn GIỮ NGUYÊN", func(t *testing.T) {
		var p pair
		p.apply("BUY", 3, dec("1040.5000"))
		p.apply("SELL", 2, dec("1038.0000"))
		if p.long.qty != 1 {
			t.Fatalf("long.qty = %d, want 1", p.long.qty)
		}
		// Giá đóng (1038) KHÔNG được trộn vào giá vốn của lô còn lại.
		if !p.long.cost.Equal(dec("1040.5000")) {
			t.Fatalf("long.cost = %s, want giữ nguyên 1040.5000", p.long.cost)
		}
		if p.short.qty != 0 {
			t.Fatalf("short.qty = %d, want 0 (bán mới bằng 2 lô thôi)", p.short.qty)
		}
	})

	t.Run("đóng hết rồi đảo chiều", func(t *testing.T) {
		var p pair
		p.apply("BUY", 3, dec("1040.5000"))
		// Bán 5: đóng 3 lô long, dư 2 ⇒ mở short 2.
		p.apply("SELL", 5, dec("1050.0000"))
		if p.long.qty != 0 {
			t.Fatalf("long.qty = %d, want 0", p.long.qty)
		}
		if p.short.qty != 2 {
			t.Fatalf("short.qty = %d, want 2 (bán 5, đóng 3, còn 2)", p.short.qty)
		}
		// Lô mới sau khi đóng trọn: giá vốn = 1050, KHÔNG phải bình quân với lô
		// đã đóng.
		if !p.short.cost.Equal(dec("1050.0000")) {
			t.Fatalf("short.cost = %s, want 1050.0000", p.short.cost)
		}
		// Giá vốn phía long đã đóng trọn phải về 0 để lô sau không bị trộn nhầm.
		if !p.long.cost.Equal(decimal.Zero) {
			t.Fatalf("long.cost = %s, want 0 sau khi đóng hết", p.long.cost)
		}
	})

	t.Run("mua lại để đóng short", func(t *testing.T) {
		var p pair
		p.apply("BUY", 1, dec("1000.0000"))
		p.apply("SELL", 3, dec("1010.0000")) // long 1 đóng, short 2 mở
		p.apply("BUY", 2, dec("1020.0000"))  // đóng short 2 ⇒ hết vị thế
		if p.long.qty != 0 || p.short.qty != 0 {
			t.Fatalf("mong đóng trọn, nhận long=%d short=%d", p.long.qty, p.short.qty)
		}
		if !p.short.cost.Equal(decimal.Zero) {
			t.Fatalf("short.cost = %s, want 0", p.short.cost)
		}
	})

	t.Run("side lạ thì không đụng gì", func(t *testing.T) {
		// `order_matches.side` không có CHECK. Bản này chỉ chứng minh `applyMatch`
		// không tự đoán chiều — phần lọc giá trị lạ nằm ở `RebuildFromMatches`.
		var p pair
		p.apply("BUY", 2, dec("500.0000"))
		p.apply("XX", 9, dec("1.0000"))
		if p.long.qty != 2 {
			t.Fatalf("long.qty = %d, want 2 (side lạ phải bị bỏ qua)", p.long.qty)
		}
		if p.short.qty != 0 {
			t.Fatalf("short.qty = %d, want 0", p.short.qty)
		}
	})
}

func TestWeightedAvg(t *testing.T) {
	t.Run("phía cũ rỗng thì ra đúng giá mới", func(t *testing.T) {
		got := weightedAvg(decimal.Zero, 0, dec("1040.5000"), 2)
		if !got.Equal(dec("1040.5000")) {
			t.Fatalf("got %s, want 1040.5000", got)
		}
	})

	t.Run("làm tròn 4 chữ số thập phân", func(t *testing.T) {
		// (10*3 + 11*1)/4 = 41/4 = 10.25
		got := weightedAvg(dec("10"), 3, dec("11"), 1)
		if !got.Equal(dec("10.2500")) {
			t.Fatalf("got %s, want 10.2500", got)
		}
	})

	t.Run("tổng qty bằng 0 thì về 0, không chia 0", func(t *testing.T) {
		got := weightedAvg(dec("100"), 3, dec("50"), -3)
		if !got.Equal(decimal.Zero) {
			t.Fatalf("got %s, want 0", got)
		}
	})
}
