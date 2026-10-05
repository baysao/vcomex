package http

import (
	"net/http"

	"fcom-trading-platform/internal/domain/port"
)

// Ma loi nghiep vu theo convention `ERR_<MIEN>_NNN`.
const (
	// ErrCodeOrderValidation — dau vao sai. → 400
	ErrCodeOrderValidation = "ERR_ORDER_001"
	// ErrCodeOrderNotFound — khong tim thay lenh. → 404
	ErrCodeOrderNotFound = "ERR_ORDER_002"
	// ErrCodeOrderBusinessRule — sai quy luat trang thai, xung dot version. → 422
	ErrCodeOrderBusinessRule = "ERR_ORDER_003"
)

// OrdersHandler phuc vu endpoint Backoffice lenh broker (09-24).
// Moi response qua envelope §1.3. Tien vao la decimal string (Rule #1),
// tien ra la string 4 chu so thap phan.
type OrdersHandler struct {
	repo port.OrderRepository
}

// NewOrdersHandler khoi tao handler voi OrderRepository (RAM hoac PG).
func NewOrdersHandler(repo port.OrderRepository) *OrdersHandler {
	return &OrdersHandler{repo: repo}
}

// Register gan route lenh broker vao mux. Khong cham duong nong FIX
// (`POST /orders` o main.go).
func (h *OrdersHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/backoffice/broker-orders", h.CreateOrder)
	mux.HandleFunc("GET /api/v1/backoffice/broker-orders", h.ListOrders)
	mux.HandleFunc("GET /api/v1/backoffice/broker-orders/{orderId}", h.GetOrder)
	mux.HandleFunc("PUT /api/v1/backoffice/broker-orders/{orderId}/status", h.UpdateOrderStatus)
	mux.HandleFunc("POST /api/v1/backoffice/broker-orders/{orderId}/modifications", h.CreateModification)
	mux.HandleFunc("POST /api/v1/backoffice/broker-orders/position-closures", h.CreatePositionClosure)
	mux.HandleFunc("POST /api/v1/backoffice/broker-orders/matches", h.RecordMatch)
	mux.HandleFunc("GET /api/v1/backoffice/broker-orders/matches/list", h.ListMatches)
}
