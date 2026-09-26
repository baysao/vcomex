package port

import (
	"context"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
)

// ExchangeRatePort định nghĩa Driven Port tra cứu tỷ giá hối đoái quy đổi đa tiền tệ (USD/VND)
type ExchangeRatePort interface {
	GetRate(ctx context.Context, fromCurrency, toCurrency string) (decimal.Decimal, error)
}

// PositionRepository định nghĩa Driven Port quản lý vị thế mở của tài khoản
type PositionRepository interface {
	ListOpenPositions(ctx context.Context, subAccountNo string) ([]*entity.Position, error)
	FindByContract(ctx context.Context, subAccountNo, contractCode string) (*entity.Position, error)
	Save(ctx context.Context, position *entity.Position) error
}

// MarketDataPort định nghĩa Driven Port tra cứu giá thị trường phục vụ tính Mark-to-Market
type MarketDataPort interface {
	GetLatestPrice(ctx context.Context, contractCode string) (decimal.Decimal, error)
	GetPriceRange(ctx context.Context, contractCode string) (decimal.Decimal, decimal.Decimal, error)
}
