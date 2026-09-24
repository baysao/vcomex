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

// PriceTick chứa thông tin một bước giá cập nhật của mã hợp đồng
type PriceTick struct {
	ContractCode string          `json:"contract_code"`
	Price        decimal.Decimal `json:"price"`
	Timestamp    int64           `json:"timestamp"`
}

// MarketDataStreamPort định nghĩa Driven Port cho cơ chế Pub/Sub luồng giá thời gian thực
type MarketDataStreamPort interface {
	SubscribeTicks(ctx context.Context) (<-chan PriceTick, error)
	PublishTick(ctx context.Context, tick PriceTick) error
}

// AlertNotifierPort định nghĩa Driven Port phát cảnh báo đa kênh (SMS, Push, Email, Backoffice)
type AlertNotifierPort interface {
	SendRiskAlert(ctx context.Context, alert *entity.RiskAlertEvent) error
}

// PositionQueryPort định nghĩa Driven Port tra cứu danh sách tài khoản theo vị thế nắm giữ
type PositionQueryPort interface {
	ListAccountsWithPositionsInContract(ctx context.Context, contractCode string) ([]string, error)
}
