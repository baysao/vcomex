package http

import (
	"net/http"
	"strings"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	appsec "fcom-trading-platform/internal/security"
)

// --- DTO (tien ra luon string 4 chu so) ---

type brokerOrderResponse struct {
	OrderID      string `json:"order_id"`
	SubAccountNo string `json:"sub_account_no"`
	CustomerID   string `json:"customer_id"`
	Side         string `json:"side"`
	OrderType    string `json:"order_type"`
	ContractCode string `json:"contract_code"`
	Quantity     int32  `json:"quantity"`
	Price        string `json:"price"`
	StopPrice    string `json:"stop_price"`
	Status       string `json:"status"`
	MakerID      string `json:"maker_id"`
	VersionID    int32  `json:"version_id"`
	CreatedAt    string `json:"created_at"`
}

func toBrokerOrderResponse(o *entity.BrokerOrder) *brokerOrderResponse {
	return &brokerOrderResponse{
		OrderID: o.OrderID, SubAccountNo: o.SubAccountNo,
		CustomerID: o.CustomerID, Side: string(o.Side),
		OrderType: string(o.OrderType), ContractCode: o.ContractCode,
		Quantity: o.Quantity,
		Price:    o.Price.StringFixed(4), StopPrice: o.StopPrice.StringFixed(4),
		Status: string(o.Status), MakerID: o.MakerID,
		VersionID: o.VersionID, CreatedAt: o.CreatedAt.UTC().Format("2006-01-02T15:04:05Z07:00"),
	}
}

func orderBadRequest(w http.ResponseWriter, msg string) {
	WriteError(w, http.StatusBadRequest, ErrCodeOrderValidation, msg)
}

func orderNotFound(w http.ResponseWriter, msg string) {
	WriteError(w, http.StatusNotFound, ErrCodeOrderNotFound, msg)
}

func orderBusinessRule(w http.ResponseWriter, msg string) {
	WriteError(w, http.StatusUnprocessableEntity, ErrCodeOrderBusinessRule, msg)
}

func pathOrderID(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := strings.TrimSpace(r.PathValue("orderId"))
	if err := appsec.ValidateID(id); err != nil {
		orderBadRequest(w, "order_id khong hop le: "+err.Error())
		return "", false
	}
	return id, true
}

type createBrokerOrderRequest struct {
	SubAccountNo string `json:"sub_account_no"`
	CustomerID   string `json:"customer_id"`
	Side         string `json:"side"`
	OrderType    string `json:"order_type"`
	ContractCode string `json:"contract_code"`
	Quantity     int32  `json:"quantity"`
	Price        string `json:"price"`
	StopPrice    string `json:"stop_price"`
	TimeInForce  string `json:"time_in_force"`
	MakerID      string `json:"maker_id"`
}

// CreateOrder nhan lenh broker moi (mac dinh PENDING).
func (h *OrdersHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var req createBrokerOrderRequest
	if !decodeBody(w, r, &req) {
		return
	}
	subNo := strings.TrimSpace(req.SubAccountNo)
	if err := appsec.ValidateID(subNo); err != nil {
		orderBadRequest(w, "sub_account_no khong hop le: "+err.Error())
		return
	}
	side := entity.OrderSide(strings.TrimSpace(req.Side))
	if side != entity.SideBuy && side != entity.SideSell {
		orderBadRequest(w, "side chi nhan BUY/SELL")
		return
	}
	ot := entity.OrderType(strings.TrimSpace(req.OrderType))
	switch ot {
	case entity.OrderTypeLO, entity.OrderTypeMKT, entity.OrderTypeSTP, entity.OrderTypeSTL:
	default:
		orderBadRequest(w, "order_type chi nhan LO/MKT/STP/STL")
		return
	}
	contract := strings.TrimSpace(req.ContractCode)
	if err := appsec.ValidateID(contract); err != nil {
		orderBadRequest(w, "contract_code khong hop le: "+err.Error())
		return
	}
	if req.Quantity <= 0 {
		orderBadRequest(w, "quantity phai > 0")
		return
	}
	var price, stopPrice decimal.Decimal
	var err error
	if v := strings.TrimSpace(req.Price); v != "" {
		if price, err = appsec.ValidateAmount(v); err != nil {
			orderBadRequest(w, "price "+err.Error())
			return
		}
	}
	if v := strings.TrimSpace(req.StopPrice); v != "" {
		if stopPrice, err = appsec.ValidateAmount(v); err != nil {
			orderBadRequest(w, "stop_price "+err.Error())
			return
		}
	}
	tif := entity.TimeInForce(strings.TrimSpace(req.TimeInForce))
	if tif == "" {
		tif = entity.TIFDay
	}
	switch tif {
	case entity.TIFDay, entity.TIFGTC, entity.TIFIOC, entity.TIFFOK:
	default:
		orderBadRequest(w, "time_in_force chi nhan DAY/GTC/IOC/FOK")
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
	o := &entity.BrokerOrder{
		SubAccountNo: subNo, CustomerID: strings.TrimSpace(req.CustomerID),
		Side: side, OrderType: ot, ContractCode: contract,
		Quantity: req.Quantity, Price: price, StopPrice: stopPrice,
		TimeInForce: tif, Status: entity.OrderStatusPending, MakerID: makerID,
	}
	if err := o.Validate(price, stopPrice); err != nil {
		_ = price
		if e2 := o.Validate(decimal.Zero, decimal.Zero); e2 != nil {
			orderBadRequest(w, "lenh khong hop le: "+e2.Error())
			return
		}
	}
	if err := h.repo.CreateOrder(r.Context(), o); err != nil {
		orderBusinessRule(w, "khong tao duoc lenh: "+err.Error())
		return
	}
	WriteSuccess(w, toBrokerOrderResponse(o))
}
