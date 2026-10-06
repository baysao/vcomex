package entity

import (
	"fmt"
	"time"

	"github.com/shopspring/decimal"
)

const (
	TypeLO  OrderType = OrderTypeLO
	TypeMKT OrderType = OrderTypeMKT
	TypeSTP OrderType = OrderTypeSTP
	TypeSTL OrderType = OrderTypeSTL

	TIFDay TimeInForce = "DAY"
	TIFGTC TimeInForce = "GTC"
	TIFGTD TimeInForce = "GTD" // 07-15: Good Till Date — bắt buộc có ExpireDate
	TIFIOC TimeInForce = "IOC"
	TIFFOK TimeInForce = "FOK"

	OrderStatusPending  OrderStatus = "PENDING"
	OrderStatusApproved OrderStatus = "APPROVED"
	OrderStatusExpired  OrderStatus = "EXPIRED"
)

type TimeInForce string

// BrokerOrder đại diện cho Lệnh Môi Giới nhập từ Backoffice (HDSD 2.5)
type BrokerOrder struct {
	OrderID      string          `json:"order_id"`
	SubAccountNo string          `json:"sub_account_no"`
	CustomerID   string          `json:"customer_id"`
	Side         OrderSide       `json:"side"`
	OrderType    OrderType       `json:"order_type"`
	ContractCode string          `json:"contract_code"`
	Quantity     int32           `json:"quantity"`
	Price        decimal.Decimal `json:"price"`
	StopPrice    decimal.Decimal `json:"stop_price"`
	TimeInForce  TimeInForce     `json:"time_in_force"`
	// ExpireDate là ngày hết hạn, CHỈ có nghĩa khi TimeInForce = GTD (07-15).
	// Con trỏ + `omitempty` vì cột `expire_date` NULL-able ở schema và phần lớn
	// lệnh không phải GTD. Không dùng `time.Time` trần: NULL sẽ vỡ `Scan` —
	// đúng bẫy 09-25/09-26 đã dính nhiều lần trong repo này.
	ExpireDate    *time.Time  `json:"expire_date,omitempty"`
	Status        OrderStatus `json:"status"`
	MakerID       string      `json:"maker_id"`
	CheckerID     *string     `json:"checker_id,omitempty"`
	ApprovedAt    *time.Time  `json:"approved_at,omitempty"`
	RejectedAt    *time.Time  `json:"rejected_at,omitempty"`
	RejectReason  string      `json:"reject_reason,omitempty"`
	OrderEngineID string      `json:"order_engine_id,omitempty"`
	VersionID     int32       `json:"version_id"`
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`
}

// Validate kiểm tra tính hợp lệ của lệnh môi giới trước khi lưu
func (o *BrokerOrder) Validate(floorPrice, ceilingPrice decimal.Decimal) error {
	if o.SubAccountNo == "" {
		return fmt.Errorf("sub_account_no is required")
	}
	if o.Quantity <= 0 {
		return ErrInvalidOrderQuantity
	}

	switch o.OrderType {
	case OrderTypeLO:
		if !o.Price.IsPositive() {
			return ErrInvalidOrderPrice
		}
		if floorPrice.IsPositive() && ceilingPrice.IsPositive() {
			if o.Price.LessThan(floorPrice) || o.Price.GreaterThan(ceilingPrice) {
				return ErrPriceOutOfBounds
			}
		}
	case OrderTypeSTP:
		if !o.StopPrice.IsPositive() {
			return fmt.Errorf("stop_price is required for STP order")
		}
	case OrderTypeSTL:
		if !o.Price.IsPositive() || !o.StopPrice.IsPositive() {
			return fmt.Errorf("both price and stop_price are required for STL order")
		}
		if floorPrice.IsPositive() && ceilingPrice.IsPositive() {
			if o.Price.LessThan(floorPrice) || o.Price.GreaterThan(ceilingPrice) {
				return ErrPriceOutOfBounds
			}
		}
	case OrderTypeMKT:
		// Market order does not require fixed price
	default:
		return fmt.Errorf("unsupported order_type %s", o.OrderType)
	}

	// 07-15: GTD không có ngày hết hạn thì vô nghĩa — FIX tag 59 (ExpireDate) sẽ
	// không có dữ liệu để điền, và lệnh sẽ sống vô hạn. Kiểm ở domain để lỗi về
	// sớm và có thông điệp rõ, thay vì để PG/FIX từ chối sau này.
	if o.TimeInForce == TIFGTD {
		if o.ExpireDate == nil {
			return ErrOrderExpireDateRequired
		}
		if !o.ExpireDate.After(time.Now()) {
			return ErrOrderExpireDateInPast
		}
	}

	return nil
}

// CanBeCancelled checks if order status allows cancellation
func (o *BrokerOrder) CanBeCancelled() bool {
	return o.Status == OrderStatusPending || o.Status == OrderStatusSent || o.Status == OrderStatusPartialFilled
}

// OrderModification đại diện cho yêu cầu Hủy / Sửa Lệnh
type OrderModification struct {
	ID                int64           `json:"id"`
	OrderID           string          `json:"order_id"`
	Action            string          `json:"action"` // CANCEL / MODIFY
	OriginalQuantity  int32           `json:"original_quantity"`
	NewQuantity       int32           `json:"new_quantity"`
	OriginalPrice     decimal.Decimal `json:"original_price"`
	NewPrice          decimal.Decimal `json:"new_price"`
	OriginalStopPrice decimal.Decimal `json:"original_stop_price"`
	NewStopPrice      decimal.Decimal `json:"new_stop_price"`
	Status            string          `json:"status"` // PENDING / APPROVED / REJECTED
	MakerID           string          `json:"maker_id"`
	CheckerID         *string         `json:"checker_id,omitempty"`
	CreatedAt         time.Time       `json:"created_at"`
}

// PositionClosure đại diện cho yêu cầu Tất Toán / Đảo Chiều Vị Thế
type PositionClosure struct {
	ID            int64     `json:"id"`
	SubAccountNo  string    `json:"sub_account_no"`
	ContractCode  string    `json:"contract_code"`
	LongQty       int32     `json:"long_qty"`
	ShortQty      int32     `json:"short_qty"`
	CloseLongQty  int32     `json:"close_long_qty"`
	CloseShortQty int32     `json:"close_short_qty"`
	ActionType    string    `json:"action_type"` // CLOSE / REVERSE
	Status        string    `json:"status"`
	MakerID       string    `json:"maker_id"`
	CreatedAt     time.Time `json:"created_at"`
}

// OrderMatch đại diện cho kết quả Khớp lệnh
type OrderMatch struct {
	MatchID      string          `json:"match_id"`
	OrderID      string          `json:"order_id"`
	SubAccountNo string          `json:"sub_account_no"`
	ContractCode string          `json:"contract_code"`
	Side         OrderSide       `json:"side"`
	Quantity     int32           `json:"quantity"`
	Price        decimal.Decimal `json:"price"`
	Fee          decimal.Decimal `json:"fee"`
	MatchedAt    time.Time       `json:"matched_at"`
}
