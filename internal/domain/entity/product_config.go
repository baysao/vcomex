package entity

import (
	"errors"
	"time"

	"github.com/shopspring/decimal"
)

// Const definitions for HDSD 2.2 Product Configuration
const (
	TransCodeAdd    = "9999" // Thêm mới
	TransCodeEdit   = "9998" // Chỉnh sửa
	TransCodeDelete = "9997" // Chấm dứt / Xóa
	TransCodeDC01   = "DC01" // 09-68: yêu cầu mở TKGD lên MXV (HDSD §2.3.2)

	NatureSystem     = "SYSTEM"
	NatureCompliance = "COMPLIANCE"
	NatureNormal     = "NORMAL"
	NatureCustomer   = "CUSTOMER"

	FeeTypeTradingFee   = "TRADING_FEE"
	FeeTypeCashInterest = "CASH_INTEREST"
	FeeTypeIMInterest   = "IM_INTEREST"

	AccountCategoryMargin  = "MARGIN_M"
	AccountCategoryTrading = "TRADING_T"

	SubtypeStandard = "STANDARD"
	SubtypeLME      = "LME"
	SubtypeSpread   = "SPREAD"
	SubtypeNano     = "NANO"
)

// CommodityConfig đại diện cho cấu hình Hàng hóa (HDSD 2.2.8)
// CommodityConfig đọc bộ cột **`09_09`** của bảng `commodities`
// (`exchange`, `min_tick_step`, `margin_original_currency`, `margin_vnd`,
// `commodity_fee`, `price_limit_*`, `maker_id`/`checker_id`/`version_id`).
//
// ⇒ Bảng mang **HAI bộ tên cột**: bộ `09_09` ở đây, và bộ `000002`
// (`exchange_code`, `min_price_step`, `initial_margin_orig`, …) đọc bởi
// `Commodity` trong `entity/contract.go`, dùng cho core order engine.
// Nguồn tạo thật của bảng là `migrations/000002_commodities_and_cash.up.sql`;
// `09_09` dùng `CREATE TABLE IF NOT EXISTS` nên bị bỏ qua âm thầm, và
// `migrations/09_27_product_config_additive_columns.up.sql` đã **thêm cột** cho
// bộ `09_09` mà không đổi tên cột nào (quyết định option-a).
//
// Đổi tên bất kỳ cột nào ở đây sẽ phá miền order engine.
type CommodityConfig struct {
	ID                     string          `db:"id" json:"id"`
	CommodityCode          string          `db:"commodity_code" json:"commodity_code"`
	CommodityName          string          `db:"commodity_name" json:"commodity_name"`
	CommodityGroup         string          `db:"commodity_group" json:"commodity_group"`
	Exchange               string          `db:"exchange" json:"exchange"`
	CountryCode            string          `db:"country_code" json:"country_code"`
	MinTickStep            decimal.Decimal `db:"min_tick_step" json:"min_tick_step"`
	ContractSize           string          `db:"contract_size" json:"contract_size"`
	ContractUnit           string          `db:"contract_unit" json:"contract_unit"`
	Lot                    int             `db:"lot" json:"lot"`
	MinQty                 int             `db:"min_qty" json:"min_qty"`
	PriceQuoteDesc         string          `db:"price_quote_desc" json:"price_quote_desc"`
	PriceQuoteUnit         decimal.Decimal `db:"price_quote_unit" json:"price_quote_unit"`
	ExpirationMonths       string          `db:"expiration_months" json:"expiration_months"`
	MarginOriginalCurrency decimal.Decimal `db:"margin_original_currency" json:"margin_original_currency"`
	MarginVND              decimal.Decimal `db:"margin_vnd" json:"margin_vnd"`
	CurrencyCode           string          `db:"currency_code" json:"currency_code"`
	CommodityFee           decimal.Decimal `db:"commodity_fee" json:"commodity_fee"`
	Status                 string          `db:"status" json:"status"`
	PriceLimitType         string          `db:"price_limit_type" json:"price_limit_type"`
	PriceLimitValue        decimal.Decimal `db:"price_limit_value" json:"price_limit_value"`
	TradingHours           string          `db:"trading_hours" json:"trading_hours"`
	Notes                  string          `db:"notes" json:"notes"`
	MakerID                string          `db:"maker_id" json:"maker_id"`
	CheckerID              string          `db:"checker_id" json:"checker_id"`
	VersionID              int64           `db:"version_id" json:"version_id"`
}

// CalculateVNDMargin tự động tính ký quỹ quy đổi VND từ nguyên tệ và tỷ giá FX Rate
func (c *CommodityConfig) CalculateVNDMargin(fxRate decimal.Decimal) decimal.Decimal {
	c.MarginVND = c.MarginOriginalCurrency.Mul(fxRate)
	return c.MarginVND
}

// ContractConfig đại diện cho hợp đồng giao dịch phái sinh cụ thể (HDSD 2.2.8)
//
// Đọc bộ cột **`09_09`** (`last_trading_day`, `first_notice_day`,
// `reference_price`, `maker_id`/`checker_id`/`version_id`); bộ `000002`
// (`last_trading_date`, `first_notice_date`, `ref_price`) đọc bởi `Contract`
// trong `entity/contract.go` cho core order engine. Xem `CommodityConfig`.
type ContractConfig struct {
	ID              string          `db:"id" json:"id"`
	CommodityCode   string          `db:"commodity_code" json:"commodity_code"`
	ContractCode    string          `db:"contract_code" json:"contract_code"` // e.g. SILF25
	ContractName    string          `db:"contract_name" json:"contract_name"`
	LastTradingDay  *time.Time      `db:"last_trading_day" json:"last_trading_day,omitempty"`
	FirstNoticeDay  *time.Time      `db:"first_notice_day" json:"first_notice_day,omitempty"`
	ExpiryMonth     int             `db:"expiry_month" json:"expiry_month"`
	ExpiryYear      int             `db:"expiry_year" json:"expiry_year"`
	FloorPrice      decimal.Decimal `db:"floor_price" json:"floor_price"`
	CeilingPrice    decimal.Decimal `db:"ceiling_price" json:"ceiling_price"`
	ReferencePrice  decimal.Decimal `db:"reference_price" json:"reference_price"`
	SettlementPrice decimal.Decimal `db:"settlement_price" json:"settlement_price"`
	Status          string          `db:"status" json:"status"` // PENDING_TRADING, TRADING, EXPIRED
	MakerID         string          `db:"maker_id" json:"maker_id"`
	CheckerID       string          `db:"checker_id" json:"checker_id"`
	VersionID       int64           `db:"version_id" json:"version_id"`
}

// MarginRatioBasket đại diện cho Rổ hệ số ký quỹ (HDSD 2.2.9)
type MarginRatioBasket struct {
	ID          string `db:"id" json:"id"`
	BasketCode  string `db:"basket_code" json:"basket_code"`
	BasketName  string `db:"basket_name" json:"basket_name"`
	Description string `db:"description" json:"description"` // 09-41: dien giai ten ro chung khoan
	Nature      string `db:"nature" json:"nature"`           // SYSTEM, COMPLIANCE, NORMAL
	// EffectiveDate/ExpiryDate/MakerID/CheckerId la cot NULLABLE trong DB =>
	// con tro de scan NULL an toan (09-41: bang nay 0 dong nen duong doc chua
	// duoc kiem chung - xem LRN-2026-0016).
	EffectiveDate  *time.Time              `db:"effective_date" json:"effective_date,omitempty"`
	ExpiryDate     *time.Time              `db:"expiry_date" json:"expiry_date,omitempty"`
	Status         string                  `db:"status" json:"status"`
	ApprovalStatus string                  `db:"approval_status" json:"approval_status"`
	Items          []MarginRatioBasketItem `json:"items,omitempty"`
	MakerID        string                  `db:"maker_id" json:"maker_id"`
	CheckerID      string                  `db:"checker_id" json:"checker_id"`
	VersionID      int64                   `db:"version_id" json:"version_id"`
}

type MarginRatioBasketItem struct {
	ID                       string          `db:"id" json:"id"`
	BasketID                 string          `db:"basket_id" json:"basket_id"`
	ContractCode             string          `db:"contract_code" json:"contract_code"`
	IndividualMarginRatioPct decimal.Decimal `db:"individual_margin_ratio_pct" json:"individual_margin_ratio_pct"`
	CorporateMarginRatioPct  decimal.Decimal `db:"corporate_margin_ratio_pct" json:"corporate_margin_ratio_pct"`
}

// PositionLimitBasket đại diện cho Rổ hạn mức vị thế (HDSD 2.2.10)
type PositionLimitBasket struct {
	ID          string `db:"id" json:"id"`
	BasketCode  string `db:"basket_code" json:"basket_code"`
	BasketName  string `db:"basket_name" json:"basket_name"`
	Description string `db:"description" json:"description"` // 09-42: dien giai ten ro chung khoan
	Nature      string `db:"nature" json:"nature"`           // SYSTEM, COMPLIANCE, NORMAL
	// EffectiveDate/ExpiryDate/MakerID/CheckerID la cot NULLABLE trong DB =>
	// con tro de scan NULL an toan (09-42: bang nay 0 dong nen duong doc chua
	// duoc kiem chung - xem LRN-2026-0016).
	EffectiveDate  *time.Time                `db:"effective_date" json:"effective_date,omitempty"`
	ExpiryDate     *time.Time                `db:"expiry_date" json:"expiry_date,omitempty"`
	Status         string                    `db:"status" json:"status"`
	ApprovalStatus string                    `db:"approval_status" json:"approval_status"`
	Items          []PositionLimitBasketItem `json:"items,omitempty"`
	MakerID        string                    `db:"maker_id" json:"maker_id"`
	CheckerID      string                    `db:"checker_id" json:"checker_id"`
	VersionID      int64                     `db:"version_id" json:"version_id"`
}

type PositionLimitBasketItem struct {
	ID              string `db:"id" json:"id"`
	BasketID        string `db:"basket_id" json:"basket_id"`
	RefType         string `db:"ref_type" json:"ref_type"` // COMMODITY, CONTRACT
	RefCode         string `db:"ref_code" json:"ref_code"`
	IndividualLimit int    `db:"individual_limit" json:"individual_limit"`
	CorporateLimit  int    `db:"corporate_limit" json:"corporate_limit"`
}

// FeeScheduleConfig đại diện cho Biểu phí giao dịch & Lãi tiền gửi (HDSD 2.2.11)
type FeeScheduleConfig struct {
	ID       string          `db:"id" json:"id"`
	FeeCode  string          `db:"fee_code" json:"fee_code"`
	FeeName  string          `db:"fee_name" json:"fee_name"`
	FeeType  string          `db:"fee_type" json:"fee_type"` // TRADING_FEE, CASH_INTEREST, IM_INTEREST
	Nature   string          `db:"nature" json:"nature"`     // SYSTEM, NORMAL, CUSTOMER
	Scope    string          `db:"scope" json:"scope"`       // ALL, COMMODITY, CONTRACT
	MinFee   decimal.Decimal `db:"min_fee" json:"min_fee"`
	MaxFee   decimal.Decimal `db:"max_fee" json:"max_fee"`
	CalcType string          `db:"calc_type" json:"calc_type"` // FIXED, PROGRESSIVE, TIERED
	// CalcMode - "cach tinh" (FIXED_VALUE | PERCENT | PRESCRIBED) - cot moi 09_36.
	CalcMode  string          `db:"calc_mode" json:"calc_mode"`
	CalcBasis string          `db:"calc_basis" json:"calc_basis"` // TRANSACTION_VALUE, TRANSACTION_QTY
	FeeValue  decimal.Decimal `db:"fee_value" json:"fee_value"`
	Status    string          `db:"status" json:"status"`
	// EffectiveDate/ExpiryDate/MakerID/CheckerID la cot NULLABLE trong DB =>
	// con tro de scan NULL an toan (09-44: bang nay 0 dong nen duong doc chua
	// duoc kiem chung - xem LRN-2026-0016).
	EffectiveDate *time.Time        `db:"effective_date" json:"effective_date,omitempty"`
	ExpiryDate    *time.Time        `db:"expiry_date" json:"expiry_date,omitempty"`
	Channel       string            `db:"channel" json:"channel"`       // ALL, ONLINE, FLOOR...
	OrderSide     string            `db:"order_side" json:"order_side"` // ALL, BUY, SELL
	Details       []FeeScheduleItem `json:"details,omitempty"`
	MakerID       string            `db:"maker_id" json:"maker_id"`
	CheckerID     string            `db:"checker_id" json:"checker_id"`
	VersionID     int64             `db:"version_id" json:"version_id"`
}

type FeeScheduleItem struct {
	ID            string          `db:"id" json:"id"`
	FeeScheduleID string          `db:"fee_schedule_id" json:"fee_schedule_id"`
	RefType       string          `db:"ref_type" json:"ref_type"`
	RefCode       string          `db:"ref_code" json:"ref_code"`
	FeeValue      decimal.Decimal `db:"fee_value" json:"fee_value"`
}

// AccountTypeConfig đại diện cho Khai báo Loại hình Tài khoản (HDSD 2.2.12)
// AccountTypeConfig đọc bộ cột **`09_09`** của bảng `account_types`
// (`account_type_code`, `account_category`, `maintenance_margin_pct`,
// `call_margin_pct`, `force_close_pct`, `applicable_subtype`); bộ `000001`
// (`account_type_id`, `category`, `margin_maintenance_ratio`, …) đọc bởi
// `AccountType` trong `entity/account.go` và bởi seed 09-23.
//
// 3 ngưỡng ký quỹ ở đây là `decimal.Decimal` — Rule #1. Cùng ý nghĩa với 3
// trường `float64`→`decimal.Decimal` bên `AccountType` (09-27 sửa cả hai).
// Xem `CommodityConfig` về cơ chế hai bộ cột.
type AccountTypeConfig struct {
	ID                   string          `db:"id" json:"id"`
	AccountTypeCode      string          `db:"account_type_code" json:"account_type_code"`
	AccountTypeName      string          `db:"account_type_name" json:"account_type_name"`
	AccountCategory      string          `db:"account_category" json:"account_category"` // MARGIN_M, TRADING_T
	Nature               string          `db:"nature" json:"nature"`                     // COMPLIANCE_C, SYSTEM_S, NORMAL_N
	MarginBasketID       string          `db:"margin_basket_id" json:"margin_basket_id"`
	LimitBasketID        string          `db:"limit_basket_id" json:"limit_basket_id"`
	MaintenanceMarginPct decimal.Decimal `db:"maintenance_margin_pct" json:"maintenance_margin_pct"`
	CallMarginPct        decimal.Decimal `db:"call_margin_pct" json:"call_margin_pct"`
	ForceClosePct        decimal.Decimal `db:"force_close_pct" json:"force_close_pct"`
	ApplicableSubtype    string          `db:"applicable_subtype" json:"applicable_subtype"` // STANDARD, LME, SPREAD, NANO
	Status               string          `db:"status" json:"status"`
	MakerID              string          `db:"maker_id" json:"maker_id"`
	CheckerID            string          `db:"checker_id" json:"checker_id"`
	VersionID            int64           `db:"version_id" json:"version_id"`
}

func (a *AccountTypeConfig) Validate() error {
	if a.AccountTypeCode == "" {
		return errors.New("mã loại hình tài khoản không được để trống")
	}
	if a.AccountTypeName == "" {
		return errors.New("tên loại hình tài khoản không được để trống")
	}
	if a.MaintenanceMarginPct.LessThan(a.CallMarginPct) {
		return errors.New("tỷ lệ ký quỹ duy trì phải lớn hơn hoặc bằng tỷ lệ cảnh báo Call Margin")
	}
	if a.CallMarginPct.LessThan(a.ForceClosePct) {
		return errors.New("tỷ lệ cảnh báo Call Margin phải lớn hơn tỷ lệ Tất toán bắt buộc Force Close")
	}
	return nil
}
