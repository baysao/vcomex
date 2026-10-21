package entity

import (
	"time"

	"github.com/shopspring/decimal"
)

// SystemParameter đại diện cho cấu hình tham số hệ thống (HDSD 2.2.5)
//
// 09-34: gỡ trạng thái maker-checker ⇒ không còn field `Status`. Tạo/sửa ghi
// thẳng giá trị đang hiệu lực, xoá là xoá vật lý (không qua bước duyệt).
type SystemParameter struct {
	ParamKey    string    `db:"param_key" json:"param_key"`
	ParamValue  string    `db:"param_value" json:"param_value"`
	Description string    `db:"description" json:"description"`
	DataType    string    `db:"data_type" json:"data_type"` // STRING, NUMBER, PERCENT, BOOLEAN, ENUM
	Category    string    `db:"category" json:"category"`   // SYSTEM, ACCOUNT_DEFAULT, TAX, INTEREST
	MakerID     string    `db:"maker_id" json:"maker_id"`
	CheckerID   string    `db:"checker_id" json:"checker_id"`
	UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`
	VersionID   int64     `db:"version_id" json:"version_id"`
}

// CurrencyExchangeRate đại diện cho tỷ giá quy đổi nguyên tệ (HDSD 2.2.6)
type CurrencyExchangeRate struct {
	CurrencyCode  string          `db:"currency_code" json:"currency_code"` // USD, JPY, MYR, CNY
	ExchangeRate  decimal.Decimal `db:"exchange_rate" json:"exchange_rate"`
	BuyRate       decimal.Decimal `db:"buy_rate" json:"buy_rate"`
	SellRate      decimal.Decimal `db:"sell_rate" json:"sell_rate"`
	EffectiveDate time.Time       `db:"effective_date" json:"effective_date"`
	Status        string          `db:"status" json:"status"` // ACTIVE, INACTIVE
	MakerID       string          `db:"maker_id" json:"maker_id"`
	CheckerID     string          `db:"checker_id" json:"checker_id"`
	UpdatedAt     time.Time       `db:"updated_at" json:"updated_at"`
	VersionID     int64           `db:"version_id" json:"version_id"`
}

// TradingMember đại diện cho Thành viên Kinh doanh - Môi giới (HDSD 2.2.7)
type TradingMember struct {
	ID          string     `db:"id" json:"id"`
	MemberCode  string     `db:"member_code" json:"member_code"`
	MemberType  string     `db:"member_type" json:"member_type"` // TRADING_MEMBER, BROKERAGE_MEMBER
	CompanyName string     `db:"company_name" json:"company_name"`
	Address     string     `db:"address" json:"address"`
	Phone       string     `db:"phone" json:"phone"`
	Website     string     `db:"website" json:"website"`
	Status      string     `db:"status" json:"status"` // ACTIVE, PAUSED, STOPPED, TERMINATED
	MakerID     string     `db:"maker_id" json:"maker_id"`
	CheckerID   string     `db:"checker_id" json:"checker_id"`
	ApprovedAt  *time.Time `db:"approved_at" json:"approved_at,omitempty"`
	CreatedAt   time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at" json:"updated_at"`
	VersionID   int64      `db:"version_id" json:"version_id"`
}

// ApprovalTransaction đại diện cho luồng duyệt GD 9999 / 9998 / 9997 (HDSD 2.2.1-2.2.4)
type ApprovalTransaction struct {
	ID           string     `db:"id" json:"id"`
	TransCode    string     `db:"trans_code" json:"trans_code"` // 9999 (Add), 9998 (Edit), 9997 (Delete)
	EntityType   string     `db:"entity_type" json:"entity_type"`
	EntityID     string     `db:"entity_id" json:"entity_id"`
	OldData      string     `db:"old_data" json:"old_data,omitempty"`
	NewData      string     `db:"new_data" json:"new_data"`
	Status       string     `db:"status" json:"status"` // PENDING, APPROVED, REJECTED
	MakerID      string     `db:"maker_id" json:"maker_id"`
	CheckerID    string     `db:"checker_id" json:"checker_id,omitempty"`
	RejectReason string     `db:"reject_reason" json:"reject_reason,omitempty"`
	CreatedAt    time.Time  `db:"created_at" json:"created_at"`
	ApprovedAt   *time.Time `db:"approved_at" json:"approved_at,omitempty"`
}
