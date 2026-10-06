package entity

import (
	"fmt"
	"time"

	"github.com/shopspring/decimal"
)

// OrderSide quy định chiều giao dịch (Mua / Bán)
type OrderSide string

const (
	SideBuy  OrderSide = "BUY"
	SideSell OrderSide = "SELL"
)

// OrderType định danh loại lệnh theo chuẩn Sở MXV
type OrderType string

const (
	OrderTypeLO           OrderType = "LO"            // Lệnh giới hạn (Limit Order)
	OrderTypeMKT          OrderType = "MKT"           // Lệnh thị trường (Market Order)
	OrderTypeSTP          OrderType = "STP"           // Lệnh dừng (Stop Order)
	OrderTypeSTL          OrderType = "STL"           // Lệnh dừng giới hạn (Stop Limit)
	OrderTypeOCO          OrderType = "OCO"           // Lệnh One-Cancels-the-Other
	OrderTypeTrailingStop OrderType = "TRAILING_STOP" // Lệnh dừng trượt
)

// OrderOcoLeg định danh chân lệnh trong cặp OCO (One-Cancels-the-Other — Phase 12) :
// TakeProfit (TP) là chân chốt lời (Limit đã gửi sàn), StopLoss (SL) là chân cắt lỗ
// (Stop giữ in-memory, chưa gửi). Gắn lệnh vào cặp qua Order.SetOco.
type OrderOcoLeg string

const (
	OcoLegNone       OrderOcoLeg = ""
	OcoLegTakeProfit OrderOcoLeg = "TP"
	OcoLegStopLoss   OrderOcoLeg = "SL"
)

// OrderStatus biểu diễn vòng đời trạng thái lệnh tài chính
type OrderStatus string

const (
	OrderStatusPendingSend   OrderStatus = "PENDING_SEND"   // Lệnh tiếp nhận, đã qua Pre-trade Risk, chuẩn bị gửi FIX
	OrderStatusSent          OrderStatus = "SENT"           // Đã định tuyến FIX 35=D tới Sở MXV
	OrderStatusPartialFilled OrderStatus = "PARTIAL_FILLED" // Khớp một phần (FIX 35=8 OrdStatus=1)
	OrderStatusFilled        OrderStatus = "FILLED"         // Khớp toàn phần (FIX 35=8 OrdStatus=2)
	OrderStatusCanceled      OrderStatus = "CANCELED"       // Lệnh đã hủy (FIX 35=8 OrdStatus=4)
	OrderStatusRejected      OrderStatus = "REJECTED"       // Bị từ chối bởi Risk hoặc MXV (OrdStatus=8)
)

// Order đại diện cho thực thể Lệnh giao dịch phái sinh
type Order struct {
	OrderID       int64            `db:"order_id" json:"order_id"`
	ClientOrderID string           `db:"client_order_id" json:"client_order_id"`
	MXVOrderID    *string          `db:"mxv_order_id" json:"mxv_order_id,omitempty"`
	SubAccountNo  string           `db:"sub_account_no" json:"sub_account_no"`
	ContractCode  string           `db:"contract_code" json:"contract_code"`
	Side          OrderSide        `db:"side" json:"side"`
	OrderType     OrderType        `db:"order_type" json:"order_type"`
	Price         decimal.Decimal  `db:"price" json:"price"`
	StopPrice     *decimal.Decimal `db:"stop_price" json:"stop_price,omitempty"`
	// TimeInForce + ExpireDate (07-15). Trước đó aggregate này **không có** chỗ
	// mang TIF, nên `quickfix_gateway.go` buộc phải hardcode `timeInForce := "0"` —
	// mọi lệnh kể cả IOC/FOK đều đi ra sàn nhãn Day. Đây là chỗ đọc giá trị thật.
	//
	// Tag `db:"-"` CỐ Ý: lệnh core FIX đi qua RAM repo (`PgOrderRepository.Save`
	// uy thac `r.hot`), vì **không có bảng `orders`** — chỉ có `broker_orders`, và
	// `BrokerOrder` mới là thứ được ghi xuống PG. Gắn `db:` thật vào đây sẽ tạo
	// kỳ vọng ánh xạ cột không tồn tại.
	TimeInForce       TimeInForce     `db:"-" json:"time_in_force,omitempty"`
	ExpireDate        *time.Time      `db:"-" json:"expire_date,omitempty"`
	Quantity          int64           `db:"quantity" json:"quantity"`
	FilledQuantity    int64           `db:"filled_quantity" json:"filled_quantity"`
	RemainingQuantity int64           `db:"remaining_quantity" json:"remaining_quantity"`
	AverageFillPrice  decimal.Decimal `db:"avg_fill_price" json:"avg_fill_price"`
	Status            OrderStatus     `db:"status" json:"status"`
	RejectReason      *string         `db:"reject_reason" json:"reject_reason,omitempty"`
	TriggeredAt       *time.Time      `db:"triggered_at" json:"triggered_at,omitempty"`
	// OcoGroupID là mã nhóm của cặp OCO (12-02). Engine state in-memory — schema v2 chưa có cột
	// (CONTEXT.md: trạng thái lệnh điều kiện quản lý bộ nhớ theo ROADMAP), tag db:"-" để không
	// ánh xạ sang SQL repo.
	OcoGroupID *string     `db:"-" json:"oco_group_id,omitempty"`
	OcoLeg     OrderOcoLeg `db:"-" json:"oco_leg,omitempty"`
	// TrailOffset là biên độ trượt cấu hình của lệnh Trailing Stop (12-03). Engine state
	// in-memory — schema v2 chưa có cột, tag db:"-" (theo chủ trương ROADMAP, cùng nhóm
	// OcoGroupID/OcoLeg).
	TrailOffset *decimal.Decimal `db:"-" json:"trail_offset,omitempty"`
	// CurrentStopPx là giá dừng ĐANG TRƯỢT (theo tick, một chiều). Khác StopPrice (giá dừng
	// khởi tạo refPrice ∓ offset — giữ nguyên làm vết kiểm toán). Registry giữ bản sống;
	// repo copy giữ giá trị lúc nạp (không có cột DB, restart khởi tạo lại từ refPrice).
	CurrentStopPx *decimal.Decimal `db:"-" json:"current_stop_px,omitempty"`
	// TriggerPriceSource nguồn giá đánh giá kích hoạt (mặc định "LTP" — tick thị trường).
	TriggerPriceSource string    `db:"-" json:"trigger_price_source,omitempty"`
	CreatedAt          time.Time `db:"created_at" json:"created_at"`
	UpdatedAt          time.Time `db:"updated_at" json:"updated_at"`
}

// NewOrder khởi tạo lệnh mới ở trạng thái PENDING_SEND với xác thực invariant ban đầu
// SetTimeInForce gán TimeInForce + ExpireDate cho lệnh (07-17 — đóng nợ 07-15).
//
// VÌ SAO LÀ SETTER chứ không phải tham số của `NewOrder`: `NewOrder` đã có 4 caller
// không-test (`oco_manager.go`, `trailing_stop.go`, `place_order.go`) và hợp đồng
// "TIF rỗng = DAY" là hành vi cũ đang chạy. Thêm tham số sẽ phải sửa cả 4 chỗ mà
// không thêm giá trị gì; setter khớp đúng khuôn `SetConditional`/`SetOco`/
// `SetTrailing` đã có sẵn trên aggregate này.
//
// HỢP ĐỒNG (khớp `BrokerOrder.Validate` ở `broker_order.go:99-104`):
//   - tif rỗng ⇒ coi là DAY, và `expire` phải nil (thừa ngày hết hạn trên lệnh Day
//     là dữ liệu vô nghĩa, giữ lại chỉ để sau này có người dựa vào).
//   - tif ngoài tập 5 giá trị ⇒ lỗi tường minh, KHÔNG âm thầm rơi về Day — âm thầm
//     là cách một lệnh FOK đi ra sàn thành Day mà không ai thấy.
//   - GTD mà thiếu `expire`, hoặc `expire` đã qua ⇒ lỗi.
func (o *Order) SetTimeInForce(tif TimeInForce, expire *time.Time) error {
	normalized := tif
	if normalized == "" {
		normalized = TIFDay
	}
	switch normalized {
	case TIFDay, TIFGTC, TIFIOC, TIFFOK:
		if expire != nil {
			return fmt.Errorf("%w: time_in_force=%s không được kèm expire_date", ErrOrderExpireDateRequired, normalized)
		}
	case TIFGTD:
		if expire == nil {
			return ErrOrderExpireDateRequired
		}
		if !expire.After(time.Now()) {
			return ErrOrderExpireDateInPast
		}
	default:
		return fmt.Errorf("%w: time_in_force=%q không hợp lệ (DAY/GTC/GTD/IOC/FOK)", ErrInvalidOrderStateTransition, tif)
	}

	o.TimeInForce = normalized
	o.ExpireDate = expire
	return nil
}

func NewOrder(
	orderID int64,
	clientOrderID string,
	subAccountNo string,
	contractCode string,
	side OrderSide,
	orderType OrderType,
	price decimal.Decimal,
	quantity int64,
) (*Order, error) {
	if clientOrderID == "" || subAccountNo == "" || contractCode == "" {
		return nil, fmt.Errorf("%w: missing required order identifiers", ErrInvalidAmount)
	}
	if side != SideBuy && side != SideSell {
		return nil, fmt.Errorf("%w: invalid side %s", ErrInvalidOrderStateTransition, side)
	}
	if quantity <= 0 {
		return nil, fmt.Errorf("%w: requested quantity=%d", ErrInvalidOrderQuantity, quantity)
	}
	if orderType == OrderTypeLO && !price.IsPositive() {
		return nil, fmt.Errorf("%w: limit order requires positive price, got %s", ErrInvalidOrderPrice, price)
	}

	now := time.Now()
	return &Order{
		OrderID:           orderID,
		ClientOrderID:     clientOrderID,
		SubAccountNo:      subAccountNo,
		ContractCode:      contractCode,
		Side:              side,
		OrderType:         orderType,
		Price:             price,
		Quantity:          quantity,
		FilledQuantity:    0,
		RemainingQuantity: quantity,
		AverageFillPrice:  decimal.Zero,
		Status:            OrderStatusPendingSend,
		CreatedAt:         now,
		UpdatedAt:         now,
	}, nil
}

// SetConditional gán giá dừng (stop_price) cho lệnh điều kiện STP/STL với validate invariant tĩnh
// theo ma trận kích hoạt (fcom-database-schema-v2.md §4):
//   - STP/STL: stop_price phải > 0
//   - STL: Mua → price >= stop_price; Bán → price <= stop_price
//
// Quan hệ động với Giá thị trường hiện tại (STP Mua: stop > Giá TT; STP Bán: stop < Giá TT)
// do TriggerEngine.ArmOrder kiểm tra tại thời điểm nạp lệnh.
func (o *Order) SetConditional(stopPrice decimal.Decimal) error {
	switch o.OrderType {
	case OrderTypeSTP, OrderTypeSTL:
	default:
		return fmt.Errorf("%w: order type %s does not support a stop price", ErrInvalidOrderStateTransition, o.OrderType)
	}
	if !stopPrice.IsPositive() {
		return fmt.Errorf("%w: stop price must be positive, got %s", ErrInvalidStopPrice, stopPrice)
	}
	if o.OrderType == OrderTypeSTL {
		if o.Side == SideBuy && o.Price.LessThan(stopPrice) {
			return fmt.Errorf("%w: buy STL price %s must be >= stop %s", ErrInvalidStopPrice, o.Price, stopPrice)
		}
		if o.Side == SideSell && o.Price.GreaterThan(stopPrice) {
			return fmt.Errorf("%w: sell STL price %s must be <= stop %s", ErrInvalidStopPrice, o.Price, stopPrice)
		}
	}
	o.StopPrice = &stopPrice
	return nil
}

// SetOco gắn lệnh vào cặp OCO (nhóm + chân TP/SL). Field optional — NewOrder giữ nguyên;
// OcoManager gọi khi lắp cặp (Phase 12). groupID không được rỗng, leg phải là TP hoặc SL.
func (o *Order) SetOco(groupID string, leg OrderOcoLeg) error {
	if groupID == "" {
		return fmt.Errorf("%w: oco group id required", ErrInvalidOrderStateTransition)
	}
	if leg != OcoLegTakeProfit && leg != OcoLegStopLoss {
		return fmt.Errorf("%w: invalid oco leg %q", ErrInvalidOrderStateTransition, leg)
	}
	o.OcoGroupID = &groupID
	o.OcoLeg = leg
	return nil
}

// SetTrailing gán cấu hình trailing cho lệnh OrderTypeTrailingStop (12-03): biên độ offset và
// giá dừng khởi tạo currentStop (= refPrice ∓ offset — do TrailingStopManager tính). Đồng thời
// gán StopPrice = currentStop (vết khởi tạo) và TriggerPriceSource = "LTP".
func (o *Order) SetTrailing(offset, currentStop decimal.Decimal) error {
	if o.OrderType != OrderTypeTrailingStop {
		return fmt.Errorf("%w: order type %s does not support trailing stop", ErrInvalidOrderStateTransition, o.OrderType)
	}
	if !offset.IsPositive() {
		return fmt.Errorf("%w: trail offset must be positive, got %s", ErrInvalidStopPrice, offset)
	}
	if !currentStop.IsPositive() {
		return fmt.Errorf("%w: trailing stop price must be positive, got %s", ErrInvalidStopPrice, currentStop)
	}
	o.TrailOffset = &offset
	o.CurrentStopPx = &currentStop
	o.StopPrice = &currentStop
	o.TriggerPriceSource = "LTP"
	return nil
}

// MarkSent chuyển trạng thái sang SENT khi điện FIX 35=D đã gửi thành công sang Sở MXV
func (o *Order) MarkSent(mxvOrderID string) error {
	if o.Status != OrderStatusPendingSend {
		return fmt.Errorf("%w: cannot transition from %s to SENT", ErrInvalidOrderStateTransition, o.Status)
	}
	o.Status = OrderStatusSent
	if mxvOrderID != "" {
		o.MXVOrderID = &mxvOrderID
	}
	o.UpdatedAt = time.Now()
	return nil
}

// ApplyFill cập nhật khối lượng khớp lệnh từ Execution Report (FIX 35=8)
func (o *Order) ApplyFill(fillQty int64, fillPrice decimal.Decimal) error {
	if o.IsFinal() {
		return fmt.Errorf("%w: order %d is already in final state %s", ErrInvalidOrderStateTransition, o.OrderID, o.Status)
	}
	if fillQty <= 0 || fillQty > o.RemainingQuantity {
		return fmt.Errorf("%w: fillQty=%d exceeds remaining=%d", ErrInvalidOrderQuantity, fillQty, o.RemainingQuantity)
	}
	if !fillPrice.IsPositive() {
		return fmt.Errorf("%w: fillPrice=%s must be positive", ErrInvalidOrderPrice, fillPrice)
	}

	// Tính giá khớp bình quân gia quyền: (prevFilled*prevAvg + fillQty*fillPrice) / newFilled
	prevVal := o.AverageFillPrice.Mul(decimal.NewFromInt(o.FilledQuantity))
	currentVal := fillPrice.Mul(decimal.NewFromInt(fillQty))
	newFilledQty := o.FilledQuantity + fillQty
	o.AverageFillPrice = prevVal.Add(currentVal).Div(decimal.NewFromInt(newFilledQty))

	o.FilledQuantity = newFilledQty
	o.RemainingQuantity = o.Quantity - o.FilledQuantity
	o.UpdatedAt = time.Now()

	if o.RemainingQuantity == 0 {
		o.Status = OrderStatusFilled
	} else {
		o.Status = OrderStatusPartialFilled
	}
	return nil
}

// Cancel chuyển trạng thái lệnh sang CANCELED khi nhận xác nhận hủy lệnh
func (o *Order) Cancel() error {
	if o.IsFinal() {
		return fmt.Errorf("%w: order %d already in final state %s", ErrInvalidOrderStateTransition, o.OrderID, o.Status)
	}
	o.Status = OrderStatusCanceled
	o.UpdatedAt = time.Now()
	return nil
}

// Reject chuyển trạng thái lệnh sang REJECTED (khi bị Sở MXV hoặc Risk từ chối)
func (o *Order) Reject(reason string) error {
	if o.IsFinal() {
		return fmt.Errorf("%w: order %d already in final state %s", ErrInvalidOrderStateTransition, o.OrderID, o.Status)
	}
	o.Status = OrderStatusRejected
	o.RejectReason = &reason
	o.UpdatedAt = time.Now()
	return nil
}

// IsFinal kiểm tra xem lệnh đã đạt trạng thái kết thúc (không thể khớp hay hủy thêm)
func (o *Order) IsFinal() bool {
	return o.Status == OrderStatusFilled || o.Status == OrderStatusCanceled || o.Status == OrderStatusRejected
}
