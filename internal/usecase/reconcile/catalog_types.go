package reconcile

import "github.com/shopspring/decimal"

// 13 danh mục đối chiếu dữ liệu cuối ngày chuẩn MXV (PRD 4.5.2)
const (
	CatalogCashHistory        = 1  // Lịch sử giao dịch tiền TKGD
	CatalogMarginManagement   = 2  // Danh sách quản lý ký quỹ
	CatalogAccountStatus      = 3  // Danh sách quản lý trạng thái TKGD
	CatalogContractMgmt       = 4  // Quản lý hợp đồng
	CatalogSettlementRate     = 5  // Tỷ giá thanh toán
	CatalogOrderList          = 6  // Danh sách lệnh
	CatalogTradingAccounts    = 7  // Danh sách TKGD
	CatalogSettlementPrice    = 8  // Lịch sử giá thanh toán
	CatalogCloseoutStatus     = 9  // Danh sách trạng thái tất toán
	CatalogExchangeRate       = 10 // Tỷ giá quy đổi
	CatalogCommodityMgmt      = 11 // Quản lý hàng hóa
	CatalogTradeList          = 12 // Danh sách giao dịch (khớp lệnh)
	CatalogOpenPositions      = 13 // Danh sách trạng thái mở (vị thế)

	TotalMXVCatalogs = 13
)

// CatalogName ánh xạ ID danh mục sang tên hiển thị tiếng Việt
var CatalogName = map[int]string{
	CatalogCashHistory:      "Lịch sử giao dịch tiền TKGD",
	CatalogMarginManagement: "Danh sách quản lý ký quỹ",
	CatalogAccountStatus:    "Danh sách quản lý trạng thái TKGD",
	CatalogContractMgmt:     "Quản lý hợp đồng",
	CatalogSettlementRate:   "Tỷ giá thanh toán",
	CatalogOrderList:        "Danh sách lệnh",
	CatalogTradingAccounts:  "Danh sách TKGD",
	CatalogSettlementPrice:  "Lịch sử giá thanh toán",
	CatalogCloseoutStatus:   "Danh sách trạng thái tất toán",
	CatalogExchangeRate:     "Tỷ giá quy đổi",
	CatalogCommodityMgmt:    "Quản lý hàng hóa",
	CatalogTradeList:        "Danh sách giao dịch (khớp lệnh)",
	CatalogOpenPositions:    "Danh sách trạng thái mở (vị thế)",
}

// --- Snapshot Data Structures ---

// FComEODSnapshot dữ liệu cuối ngày từ hệ thống FCom nội bộ
type FComEODSnapshot struct {
	TradeDate string
	Cash      []CashRecord
	Positions []PositionRecord
	Orders    []OrderRecord
}

// MXVEODSnapshot dữ liệu cuối ngày từ Sở MXV
type MXVEODSnapshot struct {
	TradeDate string
	Cash      []CashRecord
	Positions []PositionRecord
	Orders    []OrderRecord
}

// CashRecord bản ghi số dư tiền ký quỹ theo tiểu khoản
type CashRecord struct {
	SubAccountNo          string          `json:"sub_account_no"`
	CashMXV               decimal.Decimal `json:"cash_mxv"`
	InitialMarginRequired decimal.Decimal `json:"initial_margin_required"`
	UsableMargin          decimal.Decimal `json:"usable_margin"`
	AFPercent             decimal.Decimal `json:"af_percent"`
}

// PositionRecord bản ghi vị thế mở theo mã hợp đồng
type PositionRecord struct {
	SubAccountNo string          `json:"sub_account_no"`
	ContractCode string          `json:"contract_code"`
	LongVolume   int64           `json:"long_volume"`
	ShortVolume  int64           `json:"short_volume"`
	AvgCostPrice decimal.Decimal `json:"avg_cost_price"`
}

// OrderRecord bản ghi khớp lệnh
type OrderRecord struct {
	SubAccountNo string          `json:"sub_account_no"`
	ContractCode string          `json:"contract_code"`
	FilledQty    int64           `json:"filled_qty"`
	FilledPrice  decimal.Decimal `json:"filled_price"`
}
