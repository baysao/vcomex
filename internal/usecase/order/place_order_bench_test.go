package order_test

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/usecase/order"
)

// BenchmarkPlaceOrder do luong TPS + latency (p50/p95/p99) cua PlaceOrderUseCase
// theo duong CORE (PRD §9.1: < 5ms P99 — risk check + route FIX).
// Chi so nay KHAC end-to-end HTTP/WS (ROADMAP exit < 50ms) — xem docs/perf-load-report-101.md.
func BenchmarkPlaceOrder(b *testing.B) {
	subRepo := inmemory.NewInMemorySubAccountRepository()
	contractRepo := inmemory.NewInMemoryContractRepository()
	orderRepo := inmemory.NewInMemoryOrderRepository()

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
	if err := subRepo.Save(context.Background(), sub); err != nil {
		b.Fatalf("seed sub: %v", err)
	}

	contract := &entity.Contract{
		ContractCode:    "ZLEK26",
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
	if err := contractRepo.Save(context.Background(), contract); err != nil {
		b.Fatalf("seed contract: %v", err)
	}

	uc := order.NewPlaceOrderUseCase(
		subRepo,
		contractRepo,
		orderRepo,
		&MockRiskValidator{},
		&MockFIXGateway{},
		&MockEventPublisher{},
	)

	var (
		idCounter atomic.Int64
		mu        sync.Mutex
		latencies []time.Duration
		failed    atomic.Bool
		failMsg   atomic.Value
	)

	nextInput := func() order.PlaceOrderInput {
		n := idCounter.Add(1)
		return order.PlaceOrderInput{
			OrderID:       n,
			ClientOrderID: fmt.Sprintf("BENCH-%d", n),
			SubAccountNo:  "045C000123-1",
			ContractCode:  "ZLEK26",
			Side:          entity.SideBuy,
			OrderType:     entity.OrderTypeLO,
			Price:         decimal.RequireFromString("62.5000"),
			Quantity:      2,
		}
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			start := time.Now()
			_, err := uc.Execute(context.Background(), nextInput())
			if err != nil {
				if failed.CompareAndSwap(false, true) {
					failMsg.Store(err.Error())
				}
				continue
			}
			mu.Lock()
			latencies = append(latencies, time.Since(start))
			mu.Unlock()
		}
	})
	b.StopTimer()

	if failed.Load() {
		b.Fatalf("bench order failed: %v", failMsg.Load())
	}

	elapsed := b.Elapsed()
	b.ReportMetric(float64(b.N)/elapsed.Seconds(), "orders/s")
	if len(latencies) > 0 {
		p50, p95, p99 := percentilesDur(latencies)
		b.ReportMetric(float64(p50.Nanoseconds())/1e6, "p50-ms")
		b.ReportMetric(float64(p95.Nanoseconds())/1e6, "p95-ms")
		b.ReportMetric(float64(p99.Nanoseconds())/1e6, "p99-ms")
	}
}

func percentilesDur(ds []time.Duration) (p50, p95, p99 time.Duration) {
	sorted := append([]time.Duration(nil), ds...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	idx := func(f float64) int {
		i := int(f*float64(len(sorted))) - 1
		if i < 0 {
			i = 0
		}
		if i >= len(sorted) {
			i = len(sorted) - 1
		}
		return i
	}
	return sorted[idx(0.50)], sorted[idx(0.95)], sorted[idx(0.99)]
}