package entity

import (
	"time"

	"github.com/shopspring/decimal"
)

// Commodity đại diện cho danh mục mặt hàng phái sinh liên thông qua MXV
//
// Đọc bộ cột **`000002`** (`exchange_code`, `min_price_step`,
// `initial_margin_orig`, `price_quotation_unit`, `currency`) — đây là shape
// thật do `migrations/000002_commodities_and_cash.up.sql` tạo, và là bộ mà
// core order engine dùng.
//
// ⇒ Cùng bảng `commodities` còn mang bộ cột `09_09` cho phân hệ tham số
// Backoffice, đọc bởi `CommodityConfig` trong `entity/product_config.go`.
// `migrations/09_27_product_config_additive_columns.up.sql` **thêm** bộ thứ hai
// mà không đổi tên cột nào của bộ này (quyết định option-a) — nên đổi tên bất
// kỳ cột nào ở đây sẽ phá adapter tham số và ngược lại.
type Commodity struct {
	CommodityCode      string          `db:"commodity_code" json:"commodity_code"` // ZLE, CLE, ZSE...
	CommodityName      string          `db:"commodity_name" json:"commodity_name"`
	CommodityGroup     string          `db:"commodity_group" json:"commodity_group"` // AGRICULTURE, METALS, ENERGY, INDUSTRIAL
	ExchangeCode       string          `db:"exchange_code" json:"exchange_code"`     // CBOT, NYMEX, LME...
	ContractSize       string          `db:"contract_size" json:"contract_size"`     // 5000 Bushels/Lot
	ContractUnit       string          `db:"contract_unit" json:"contract_unit"`
	PriceQuotationUnit string          `db:"price_quotation_unit" json:"price_quotation_unit"`
	MinPriceStep       decimal.Decimal `db:"min_price_step" json:"min_price_step"`
	InitialMarginOrig  decimal.Decimal `db:"initial_margin_orig" json:"initial_margin_orig"`
	Currency           string          `db:"currency" json:"currency"`
	TradingHours       string          `db:"trading_hours" json:"trading_hours,omitempty"`
	Status             string          `db:"status" json:"status"`
	CreatedAt          time.Time       `db:"created_at" json:"created_at"`
}

// Contract đại diện cho kỳ hạn hợp đồng cụ thể
//
// Đọc bộ cột **`000002`** (`last_trading_date`, `first_notice_date`,
// `ref_price`) cho core order engine. Bộ `09_09` (`last_trading_day`,
// `first_notice_day`, `reference_price`) do `ContractConfig` trong
// `entity/product_config.go` đọc cho phân hệ tham số. Xem `Commodity`.
type Contract struct {
	ContractCode    string          `db:"contract_code" json:"contract_code"` // ZLEK25, SILF26...
	CommodityCode   string          `db:"commodity_code" json:"commodity_code"`
	ContractName    string          `db:"contract_name" json:"contract_name"`
	FirstNoticeDate *time.Time      `db:"first_notice_date" json:"first_notice_date,omitempty"`
	LastTradingDate time.Time       `db:"last_trading_date" json:"last_trading_date"`
	ExpiryMonth     int             `db:"expiry_month" json:"expiry_month"`
	ExpiryYear      int             `db:"expiry_year" json:"expiry_year"`
	RefPrice        decimal.Decimal `db:"ref_price" json:"ref_price"`
	CeilingPrice    decimal.Decimal `db:"ceiling_price" json:"ceiling_price"`
	FloorPrice      decimal.Decimal `db:"floor_price" json:"floor_price"`
	SettlementPrice decimal.Decimal `db:"settlement_price" json:"settlement_price"`
	Status          string          `db:"status" json:"status"` // PENDING, ACTIVE, EXPIRED
	CreatedAt       time.Time       `db:"created_at" json:"created_at"`
}

// ExchangeRate đại diện cho tỷ giá quy đổi nguyên tệ sang VND
type ExchangeRate struct {
	CurrencyCode string          `db:"currency_code" json:"currency_code"` // USD, JPY...
	ExchangeRate decimal.Decimal `db:"exchange_rate" json:"exchange_rate"`
	BuyRate      decimal.Decimal `db:"buy_rate" json:"buy_rate"`
	SellRate     decimal.Decimal `db:"sell_rate" json:"sell_rate"`
	UpdatedAt    time.Time       `db:"updated_at" json:"updated_at"`
}

// MarginBasket đại diện cho rổ hệ số ký quỹ ưu đãi/tiêu chuẩn
type MarginBasket struct {
	BasketID   string          `db:"basket_id" json:"basket_id"`
	BasketName string          `db:"basket_name" json:"basket_name"`
	MarginRate decimal.Decimal `db:"margin_rate" json:"margin_rate"`
	Status     string          `db:"status" json:"status"`
	CreatedAt  time.Time       `db:"created_at" json:"created_at"`
}

// FeeScheme đại diện cho gói biểu phí áp dụng
type FeeScheme struct {
	FeeID       string          `db:"fee_id" json:"fee_id"`
	FeeName     string          `db:"fee_name" json:"fee_name"`
	ExchangeFee decimal.Decimal `db:"exchange_fee" json:"exchange_fee"`
	TVKDFee     decimal.Decimal `db:"tvkd_fee" json:"tvkd_fee"`
	Currency    string          `db:"currency" json:"currency"`
	Status      string          `db:"status" json:"status"`
	CreatedAt   time.Time       `db:"created_at" json:"created_at"`
}
