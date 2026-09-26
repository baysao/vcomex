// Package pricefeed cung cấp nguồn giá thị trường in-memory cho Core Order Engine.
// InMemoryPriceFeed là implementation sandbox/test của port.PriceFeedPort; nguồn tick thật
// (FIX 35=X Market Data) sẽ là config swap — không code change (pattern Phase 11 FakeProvider/SandboxProvider).
package pricefeed

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/port"
)

// ErrPriceNotFound phát sinh khi hợp đồng chưa có giá thị trường nào được ghi nhận.
var ErrPriceNotFound = errors.New("price not found for contract")

// InMemoryPriceFeed là nguồn giá LTP lưu trong bộ nhớ, thread-safe.
type InMemoryPriceFeed struct {
	mu        sync.RWMutex
	prices    map[string]decimal.Decimal
	tickCount atomic.Int64
}

var _ port.PriceFeedPort = (*InMemoryPriceFeed)(nil)

// NewInMemoryPriceFeed khởi tạo feed rỗng.
func NewInMemoryPriceFeed() *InMemoryPriceFeed {
	return &InMemoryPriceFeed{
		prices: make(map[string]decimal.Decimal),
	}
}

// SetPrice ghi nhận LTP mới cho hợp đồng (tăng tickCount — dùng cho test xác nhận feed hoạt động).
func (f *InMemoryPriceFeed) SetPrice(_ context.Context, contractCode string, ltp decimal.Decimal) error {
	if contractCode == "" {
		return errors.New("contract code is required")
	}
	if !ltp.IsPositive() {
		return errors.New("ltp must be positive")
	}
	f.mu.Lock()
	f.prices[contractCode] = ltp
	f.mu.Unlock()
	f.tickCount.Add(1)
	return nil
}

// LastPrice trả về LTP gần nhất của hợp đồng.
func (f *InMemoryPriceFeed) LastPrice(_ context.Context, contractCode string) (decimal.Decimal, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	ltp, ok := f.prices[contractCode]
	if !ok {
		return decimal.Zero, ErrPriceNotFound
	}
	return ltp, nil
}

// TickCount số lần SetPrice được gọi (helper test).
func (f *InMemoryPriceFeed) TickCount() int64 {
	return f.tickCount.Load()
}
