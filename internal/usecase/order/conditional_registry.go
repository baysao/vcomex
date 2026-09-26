package order

import (
	"fmt"
	"sync"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
)

// ConditionalState là trạng thái vòng đời của lệnh điều kiện trong TriggerEngine (in-memory,
// KHÔNG phải order_status_enum DB — DB enum không đổi, theo chủ trương ROADMAP "quản lý trạng thái lệnh bộ nhớ").
type ConditionalState string

const (
	// ConditionalArmed lệnh điều kiện đã nạp, chờ tick đánh giá kích hoạt.
	ConditionalArmed ConditionalState = "ARMED"
	// ConditionalTriggered lệnh đã chạm điều kiện và được tiêu thụ (đã gửi/hoặc reject tại activation).
	ConditionalTriggered ConditionalState = "TRIGGERED"
	// ConditionalCanceled lệnh bị hủy trước khi kích hoạt (ví dụ chân còn lại của OCO — 12-02).
	ConditionalCanceled ConditionalState = "CANCELED"
	// ConditionalCanceledByOCO lệnh bị hủy do chân còn lại của cặp OCO đã tiêu thụ contingency
	// (fill HOẶC kích hoạt) — engine state in-memory, KHÔNG phải order_status_enum DB.
	ConditionalCanceledByOCO ConditionalState = "CANCELED_BY_OCO"
)

// ConditionalRegistry quản lý lệnh điều kiện in-memory: singleton-writer per order, thread-safe.
// Registry chỉ theo dõi vòng đời điều kiện; trạng thái tài chính của lệnh vẫn do Order entity đảm nhiệm.
type ConditionalRegistry struct {
	mu     sync.RWMutex
	orders map[int64]*entity.Order // orderID -> lệnh đang được engine theo dõi
	state  map[int64]ConditionalState
}

// NewConditionalRegistry khởi tạo registry rỗng.
func NewConditionalRegistry() *ConditionalRegistry {
	return &ConditionalRegistry{
		orders: make(map[int64]*entity.Order),
		state:  make(map[int64]ConditionalState),
	}
}

// Arm đăng ký một lệnh điều kiện vào trạng thái ARMED. Lỗi nếu orderID đã tồn tại (tránh trùng lập).
func (r *ConditionalRegistry) Arm(order *entity.Order) error {
	if order == nil || order.OrderID == 0 {
		return fmt.Errorf("conditional order requires valid order id")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.orders[order.OrderID]; exists {
		return fmt.Errorf("conditional order %d already registered", order.OrderID)
	}
	r.orders[order.OrderID] = order
	r.state[order.OrderID] = ConditionalArmed
	return nil
}

// ArmedByContract trả về bản sao các lệnh ARMED của hợp đồng (snapshot — mutate không ảnh hưởng registry).
func (r *ConditionalRegistry) ArmedByContract(contractCode string) []*entity.Order {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*entity.Order, 0)
	for id, st := range r.state {
		if st != ConditionalArmed {
			continue
		}
		ord := r.orders[id]
		if ord == nil || ord.ContractCode != contractCode {
			continue
		}
		copy := *ord
		out = append(out, &copy)
	}
	return out
}

// MarkTriggered tiêu thụ lệnh ARMED → TRIGGERED. Trả về lệnh gốc đang được registry theo dõi và true
// khi chuyển đổi thành công; false nếu lệnh không còn ARMED (đã trigger/cancel) — cơ chế exactly-once.
func (r *ConditionalRegistry) MarkTriggered(orderID int64) (*entity.Order, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.state[orderID] != ConditionalArmed {
		return nil, false
	}
	r.state[orderID] = ConditionalTriggered
	return r.orders[orderID], true
}

// MarkCanceled hủy lệnh ARMED → CANCELED. Trả false nếu lệnh không còn ARMED.
func (r *ConditionalRegistry) MarkCanceled(orderID int64) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.state[orderID] != ConditionalArmed {
		return false
	}
	r.state[orderID] = ConditionalCanceled
	return true
}

// MarkCanceledByOCO hủy lệnh ARMED (hoặc đang kích hoạt TRIGGERED khi chân còn lại tiêu thụ
// trước khi lệnh kịp gửi đi) → CANCELED_BY_OCO. Trả false nếu lệnh đã ở trạng thái terminal
// (CANCELED/CANCELED_BY_OCO) — cơ chế exactly-once.
func (r *ConditionalRegistry) MarkCanceledByOCO(orderID int64) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch r.state[orderID] {
	case ConditionalArmed, ConditionalTriggered:
		r.state[orderID] = ConditionalCanceledByOCO
		return true
	}
	return false
}

// UpdateTrailingStop cập nhật CurrentStopPx của lệnh trailing đang ARMED (12-03). Trail là
// engine state in-memory — KHÔNG gửi 35=G, không đụng DB (CurrentStopPx db:"-"). Trả false nếu
// lệnh không còn ARMED (đã kích hoạt/hủy) — mutex registry là single-writer per order.
func (r *ConditionalRegistry) UpdateTrailingStop(orderID int64, newStop decimal.Decimal) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.state[orderID] != ConditionalArmed {
		return false
	}
	ord := r.orders[orderID]
	if ord == nil {
		return false
	}
	ord.CurrentStopPx = &newStop
	return true
}

// State trả về trạng thái điều kiện hiện tại của lệnh.
func (r *ConditionalRegistry) State(orderID int64) (ConditionalState, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	st, ok := r.state[orderID]
	return st, ok
}

// Len tổng số lệnh điều kiện đang được registry theo dõi.
func (r *ConditionalRegistry) Len() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.orders)
}
