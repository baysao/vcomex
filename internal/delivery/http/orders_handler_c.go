package http

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	appsec "fcom-trading-platform/internal/security"
)

// GetOrder doc mot lenh.
func (h *OrdersHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	id, ok := pathOrderID(w, r)
	if !ok {
		return
	}
	o, err := h.repo.GetOrder(r.Context(), id)
	if err != nil {
		orderNotFound(w, "khong tim thay lenh")
		return
	}
	WriteSuccess(w, toBrokerOrderResponse(o))
}

// ListOrders loc sub/contract/status/side + limit/offset + tra tong.
func (h *OrdersHandler) ListOrders(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := port.OrderFilter{
		SubAccountNo: strings.TrimSpace(q.Get("sub_account_no")),
		ContractCode: strings.TrimSpace(q.Get("contract_code")),
		Status:       entity.OrderStatus(strings.TrimSpace(q.Get("status"))),
		Side:         entity.OrderSide(strings.TrimSpace(q.Get("side"))),
	}
	if v := strings.TrimSpace(q.Get("limit")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 || n > 1000 {
			orderBadRequest(w, "limit phai la so 0..1000")
			return
		}
		filter.Limit = n
	} else {
		filter.Limit = defaultPageSize
	}
	if v := strings.TrimSpace(q.Get("offset")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			orderBadRequest(w, "offset phai la so >= 0")
			return
		}
		filter.Offset = n
	}
	list, total, err := h.repo.ListOrders(r.Context(), filter)
	if err != nil {
		orderBusinessRule(w, "khong liet ke duoc lenh: "+err.Error())
		return
	}
	items := make([]*brokerOrderResponse, 0, len(list))
	for _, o := range list {
		items = append(items, toBrokerOrderResponse(o))
	}
	page := 1
	if filter.Limit > 0 {
		page = filter.Offset/filter.Limit + 1
	}
	WritePaged(w, items, NewMeta(page, filter.Limit, total))
}

type updateOrderStatusRequest struct {
	Status    string `json:"status"`
	CheckerID string `json:"checker_id"`
	Reason    string `json:"reject_reason"`
}

// UpdateOrderStatus duyet/tu choi/huy lenh (ghi checker nhu RAM).
func (h *OrdersHandler) UpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := pathOrderID(w, r)
	if !ok {
		return
	}
	var req updateOrderStatusRequest
	if !decodeBody(w, r, &req) {
		return
	}
	status := entity.OrderStatus(strings.TrimSpace(req.Status))
	switch status {
	case entity.OrderStatusApproved, entity.OrderStatusRejected,
		entity.OrderStatusCanceled, entity.OrderStatusExpired,
		entity.OrderStatusSent:
	default:
		orderBadRequest(w, "status chi nhan APPROVED/REJECTED/CANCELED/EXPIRED/SENT")
		return
	}
	checkerID := strings.TrimSpace(req.CheckerID)
	if checkerID == "" {
		checkerID = actorFrom(r).UserID
	}
	if err := appsec.ValidateID(checkerID); err != nil {
		orderBadRequest(w, "checker_id khong hop le (bat buoc): "+err.Error())
		return
	}

	// SoD (UAT-002): maker khong duoc tu phe duyet / tu choi / huy lenh cua chinh
	// minh. UI (`OrderList.tsx`) da disable nut nhung do la lop phong thu thu hai —
	// API phai tu choi. Doc lenh TRUOC khi ghi de tra loi ma khong de lai side-effect.
	current, err := h.repo.GetOrder(r.Context(), id)
	if err != nil {
		orderNotFound(w, "khong tim thay lenh")
		return
	}
	if current.MakerID == checkerID {
		orderBusinessRule(w, "khong the tu phe duyet lenh cua chinh minh (SoD)")
		return
	}

	if err := h.repo.UpdateOrderStatus(r.Context(), id, status, checkerID,
		appsec.SanitizeText(req.Reason, appsec.MaxFreeTextLen)); err != nil {
		msg := err.Error()
		if strings.Contains(msg, "not found") {
			orderNotFound(w, "khong tim thay lenh")
			return
		}
		orderBusinessRule(w, msg)
		return
	}
	o, err := h.repo.GetOrder(r.Context(), id)
	if err != nil {
		orderNotFound(w, "khong tim thay lenh")
		return
	}
	WriteSuccess(w, toBrokerOrderResponse(o))
}

type createModificationRequest struct {
	Action            string `json:"action"`
	OriginalQuantity  int32  `json:"original_quantity"`
	NewQuantity       int32  `json:"new_quantity"`
	OriginalPrice     string `json:"original_price"`
	NewPrice          string `json:"new_price"`
	OriginalStopPrice string `json:"original_stop_price"`
	NewStopPrice      string `json:"new_stop_price"`
	MakerID           string `json:"maker_id"`
}

// CreateModification ghi yeu cau huy/sua lenh.
func (h *OrdersHandler) CreateModification(w http.ResponseWriter, r *http.Request) {
	id, ok := pathOrderID(w, r)
	if !ok {
		return
	}
	if _, err := h.repo.GetOrder(r.Context(), id); err != nil {
		orderNotFound(w, "khong tim thay lenh")
		return
	}
	var req createModificationRequest
	if !decodeBody(w, r, &req) {
		return
	}
	action := strings.TrimSpace(req.Action)
	if action != "CANCEL" && action != "MODIFY" {
		orderBadRequest(w, "action chi nhan CANCEL/MODIFY")
		return
	}
	makerID := strings.TrimSpace(req.MakerID)
	if makerID == "" {
		makerID = actorFrom(r).UserID
	}
	if err := appsec.ValidateID(makerID); err != nil {
		orderBadRequest(w, "maker_id khong hop le (bat buoc): "+err.Error())
		return
	}
	dec := func(raw, name string) (decimal.Decimal, bool) {
		if strings.TrimSpace(raw) == "" {
			return decimal.Zero, true
		}
		v, err := appsec.ValidateAmount(raw)
		if err != nil {
			orderBadRequest(w, name+" "+err.Error())
			return decimal.Zero, false
		}
		return v, true
	}
	op, ok2 := dec(req.OriginalPrice, "original_price")
	if !ok2 {
		return
	}
	np, ok2 := dec(req.NewPrice, "new_price")
	if !ok2 {
		return
	}
	osp, ok2 := dec(req.OriginalStopPrice, "original_stop_price")
	if !ok2 {
		return
	}
	nsp, ok2 := dec(req.NewStopPrice, "new_stop_price")
	if !ok2 {
		return
	}
	mod := &entity.OrderModification{
		OrderID: id, Action: action,
		OriginalQuantity: req.OriginalQuantity, NewQuantity: req.NewQuantity,
		OriginalPrice: op, NewPrice: np,
		OriginalStopPrice: osp, NewStopPrice: nsp,
		Status: "PENDING", MakerID: makerID,
	}
	if err := h.repo.CreateModification(r.Context(), mod); err != nil {
		orderBusinessRule(w, "khong ghi duoc yeu cau: "+err.Error())
		return
	}
	WriteSuccess(w, mod)
}
