package http

import (
	"testing"

	"github.com/shopspring/decimal"
)

// TestMoney4 ghim hợp đồng 4 chữ số thập phân (UAT-004 / AC-6).
//
// Helper `money4` đã tồn tại từ 09-23 (khai ở cash_handler.go) cho module cash;
// UAT-004 cho thấy các route mới của 09-24 trả entity thô là tiền **mất** chữ
// số 0. Test ở đây ghim hành vi cho **mọi** module dùng chung helper này, gồm
// case đúng lỗi UAT-004: `decimal.String()` trả "649.5", `StringFixed(4)` phải
// trả "649.5000".
func TestMoney4(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"649.5", "649.5000"},                        // đúng lỗi UAT-004
		{"0", "0.0000"},                              // số 0 nguyên
		{"0.00004", "0.0000"},                        // làm tròn về 4 chữ số
		{"1500", "1500.0000"},                        // nguyên lớn
		{"-5000000", "-5000000.0000"},                // chênh lệch âm (đối chiếu)
		{"1234567890123.9876", "1234567890123.9876"}, // giữ trọn 4 chữ số, KHÔNG format kiểu VN (việc đó của fmtMoney ở client)
	}
	for _, c := range cases {
		if got := money4(decimal.RequireFromString(c.in)); got != c.want {
			t.Errorf("money4(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
