package order_test

import (
	"testing"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/usecase/order"
)

// BenchmarkTrailingCalculator đo thông lượng tính trail thuần (1 tick 1 lệnh trailing):
// decimal-only, không I/O — mục tiêu hàng triệu lần/giây; kết quả nuôi vòng lặp (chống DCE).
func BenchmarkTrailingCalculator(b *testing.B) {
	calc := order.TrailingStopCalculator{}
	ltp := decimal.RequireFromString("48.0000")
	off := decimal.RequireFromString("1.0000")
	cur := decimal.RequireFromString("44.0000")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ns, err := calc.NextStop(entity.SideSell, ltp, cur, off)
		if err != nil {
			b.Fatal(err)
		}
		cur = ns
	}
	b.StopTimer()
	b.ReportMetric(float64(b.N)/b.Elapsed().Seconds(), "trail/s")
}
