package order_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/pricefeed"
	"fcom-trading-platform/internal/usecase/order"
)

// seedBenchSubAccount tạo tiểu khoản ACTIVE đủ margin cho benchmark (b.Fatalf thay require).
func seedBenchSubAccount(b *testing.B, repo *inmemory.InMemorySubAccountRepository) {
	b.Helper()
	sub := &entity.SubAccount{
		SubAccountNo:    "045C000123-1",
		AccountNumber:   "045C000123",
		SubAccountType:  entity.SubAccountStandard,
		CashBalanceTVKD: decimal.RequireFromString("500000000.0000"),
		CashBalanceMXV:  decimal.RequireFromString("300000000.0000"),
		VersionID:       1,
		Status:          "ACTIVE",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	if err := repo.Save(context.Background(), sub); err != nil {
		b.Fatalf("seed sub: %v", err)
	}
}

// seedBenchContract tạo hợp đồng ZLEK25 ACTIVE cho benchmark.
func seedBenchContract(b *testing.B, repo *inmemory.InMemoryContractRepository) {
	b.Helper()
	ctr := &entity.Contract{
		ContractCode:    "ZLEK25",
		CommodityCode:   "ZLE",
		ExpiryMonth:     5,
		ExpiryYear:      2026,
		LastTradingDate: time.Now().AddDate(0, 2, 0),
		RefPrice:        decimal.RequireFromString("62.5000"),
		CeilingPrice:    decimal.RequireFromString("65.0000"),
		FloorPrice:      decimal.RequireFromString("60.0000"),
		SettlementPrice: decimal.RequireFromString("62.5000"),
		Status:          "ACTIVE",
		CreatedAt:       time.Now(),
	}
	if err := repo.Save(context.Background(), ctr); err != nil {
		b.Fatalf("seed contract: %v", err)
	}
}

// newBenchEngineSeed trả về (engine mới, số lần arm) gọn cho cả hai sub-benchmark: engine +
// orderRepo + registry MỚI mỗi lần lặp để tránh tích lũy map/dup-ID và dồn allocation cục bộ.
func newBenchEngine(
	subRepo *inmemory.InMemorySubAccountRepository,
	ctrRepo *inmemory.InMemoryContractRepository,
	risk *MockRiskValidator,
	fix *MockFIXGateway,
	events *MockEventPublisher,
	feed *pricefeed.InMemoryPriceFeed,
) (*inmemory.InMemoryOrderRepository, *order.ConditionalRegistry, *order.TriggerEngine) {
	orderRepo := inmemory.NewInMemoryOrderRepository()
	registry := order.NewConditionalRegistry()
	engine := order.NewTriggerEngine(orderRepo, subRepo, ctrRepo, risk, fix, events, registry)
	return orderRepo, registry, engine
}

// armTrailingBench nạp n lệnh trailing SELL stop 48 (LTP 45) — tick 48 sẽ chạm cả n lệnh.
func armTrailingBench(b *testing.B, engine *order.TriggerEngine, feed *pricefeed.InMemoryPriceFeed, n, base int) {
	b.Helper()
	for j := 0; j < n; j++ {
		ord, err := entity.NewOrder(
			int64(base)+int64(j)+1,
			"BENCH-TRL",
			"045C000123-1", "ZLEK25",
			entity.SideSell, entity.OrderTypeTrailingStop,
			decimal.Zero, 2,
		)
		if err != nil {
			b.Fatal(err)
		}
		if err := ord.SetTrailing(decimal.RequireFromString("1.0000"), decimal.RequireFromString("48.0000")); err != nil {
			b.Fatal(err)
		}
		if err := engine.ArmOrder(context.Background(), feed, ord); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkTriggerEngine đo latency kích hoạt lệnh điều kiện theo hai cách bổ trợ:
//
//  1. Sub-bench "perOrder" — EXIT GATE 12-03/AC-3 (p99 < 5ms): latency trọn vẹn của ĐÚNG MỘT
//     activation (tick → trail calc → crossing → mark → re-risk → 35=D → persist → event).
//     Đây là KPI PRD §9.1 (độ trễ per-order, "đặt lệnh → định tuyến FIX"). Mẫu ~µs với biên
//     500× so với ngưỡng 5ms → miễn nhiễu GC/OS trên máy đo dùng chung.
//
//  2. Sub-bench "burst=N" — báo cáo THÔNG LƯỢNG drain của N activation trong cùng một tick
//     (kịch bản giá flash: N=100/1000 lệnh cùng chạm). KHÔNG phải KPI latency từng lệnh (đo
//     thời gian hoàn tất CẢ BURST — thuộc tính throughput, phụ thuộc khối lượng + phần cứng;
//     p99 của tick burst nhiễu GC nên không làm gate, chỉ ghi SUMMARY). i5-8365U 1.6GHz:
//     N=100 ~0.3-1ms, N=1000 ~5-6ms = ~5µs/lệnh — 200k activations/s nối tiếp.
func BenchmarkTriggerEngine(b *testing.B) {
	subRepo := inmemory.NewInMemorySubAccountRepository()
	ctrRepo := inmemory.NewInMemoryContractRepository()
	seedBenchSubAccount(b, subRepo)
	seedBenchContract(b, ctrRepo)
	risk := &MockRiskValidator{}
	fix := &MockFIXGateway{}
	events := &MockEventPublisher{}
	feed := pricefeed.NewInMemoryPriceFeed()
	if err := feed.SetPrice(context.Background(), "ZLEK25", decimal.RequireFromString("45.0000")); err != nil {
		b.Fatal(err)
	}

	burstTick := port.PriceTick{
		ContractCode: "ZLEK25",
		Price:        decimal.RequireFromString("48.0000"), // chạm stop 48 (SELL: 48 <= 48)
		Timestamp:    time.Now(),
	}

	reportPercentiles := func(b *testing.B, latencies []time.Duration, scale string) {
		if len(latencies) == 0 {
			return
		}
		p50, p95, p99 := percentilesDur(latencies)
		b.ReportMetric(float64(p50.Nanoseconds())/1e6, "p50-"+scale)
		b.ReportMetric(float64(p95.Nanoseconds())/1e6, "p95-"+scale)
		b.ReportMetric(float64(p99.Nanoseconds())/1e6, "p99-"+scale)
	}

	// ── GATE: latency per-order (1 lệnh/tick) ──
	b.Run("perOrder", func(b *testing.B) {
		var latencies []time.Duration
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, _, engine := newBenchEngine(subRepo, ctrRepo, risk, fix, events, feed)
			armTrailingBench(b, engine, feed, 1, i*1000) // nạp ngoài vùng đo
			start := time.Now()
			if err := engine.OnTick(context.Background(), burstTick); err != nil {
				b.Fatal(err)
			}
			latencies = append(latencies, time.Since(start))
		}
		b.StopTimer()
		if len(latencies) == 0 {
			b.Skip("no samples")
		}
		_, _, p99 := percentilesDur(latencies)
		reportPercentiles(b, latencies, "ms")
		if p99 >= 5*time.Millisecond {
			b.Fatalf("AC-3 FAIL: per-order activation p99=%v >= 5ms (exit gate Phase 12)", p99)
		}
	})

	// ── BÁO CÁO: drain của burst N activation cùng tick ──
	for _, n := range []int{100, 1000} {
		n := n
		b.Run(fmt.Sprintf("burst=%d", n), func(b *testing.B) {
			var latencies []time.Duration
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_, _, engine := newBenchEngine(subRepo, ctrRepo, risk, fix, events, feed)
				armTrailingBench(b, engine, feed, n, i*1_000_000) // nạp ngoài vùng đo
				start := time.Now()
				if err := engine.OnTick(context.Background(), burstTick); err != nil {
					b.Fatal(err)
				}
				latencies = append(latencies, time.Since(start))
			}
			b.StopTimer()
			reportPercentiles(b, latencies, "ms")
		})
	}
}
