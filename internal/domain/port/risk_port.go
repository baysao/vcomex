package port

import (
	"context"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
)

// ContractRepository định nghĩa Driven Port tra cứu danh mục hàng hóa & hợp đồng MXV
type ContractRepository interface {
	FindByCode(ctx context.Context, contractCode string) (*entity.Contract, error)
	ListActive(ctx context.Context) ([]*entity.Contract, error)
	Save(ctx context.Context, contract *entity.Contract) error
}

// CommodityRepository định nghĩa Driven Port tra cứu danh mục mặt hàng hàng hóa MXV
type CommodityRepository interface {
	FindByCode(ctx context.Context, commodityCode string) (*entity.Commodity, error)
	Save(ctx context.Context, commodity *entity.Commodity) error
}

// MarketDataPort định nghĩa Driven Port truy xuất giá thị trường thời gian thực (L2 / Ticker)
type MarketDataPort interface {
	GetLatestPrice(ctx context.Context, contractCode string) (decimal.Decimal, error)
	GetPriceRange(ctx context.Context, contractCode string) (floorPrice, ceilingPrice decimal.Decimal, err error)
}
