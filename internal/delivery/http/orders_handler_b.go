package http

import (
	"net/http"
	"strings"
	"time"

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
	TimeInForce  string `json:"time_in_force"`
	ExpireDate   string `json:"expire_date,omitempty"`
	Status       string `json:"status"`
	MakerID      string `json:"maker_id"`
	VersionID    int32  `json:"version_id"`
	CreatedAt    string `json:"created_at"`
}

func toBrokerOrderResponse(o *entity.BrokerOrder) *brokerOrderResponse {
	out := &brokerOrderResponse{
		OrderID: o.OrderID, SubAccountNo: o.SubAccountNo,
		CustomerID: o.CustomerID, Side: string(o.Side),
		OrderType: string(o.OrderType), ContractCode: o.ContractCode,
		Quantity: o.Quantity,
		Price:    o.Price.StringFixed(4), StopPrice: o.StopPrice.StringFixed(4),
		TimeInForce: string(o.TimeInForce),
		Status:      string(o.Status), MakerID: o.MakerID,
		VersionID: o.VersionID, CreatedAt: o.CreatedAt.UTC().Format("2006-01-02T15:04:05Z07:00"),
	}
	// Rỗng cho lệnh không phải GTD — `omitempty` loại khoá khỏi JSON.
	if o.ExpireDate != nil {
		out.ExpireDate = o.ExpireDate.UTC().Format(time.RFC3339)
	}
	return out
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
	// ExpireDate nhận/gửi dạng RFC3339 (07-15). Chỉ dùng khi time_in_force=GTD.
	// Định dạng FIX tag 59 (YYYYMMDD-HH:MM:SS) là việc của tầng FIX, không phải
	// của API — giữ ranh giới này để đổi quy ước sàn không kéo theo client.
	ExpireDate string `json:"expire_date,omitempty"`
	MakerID    string `json:"maker_id"`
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
	case entity.TIFDay, entity.TIFGTC, entity.TIFGTD, entity.TIFIOC, entity.TIFFOK:
	default:
		orderBadRequest(w, "time_in_force chi nhan DAY/GTC/GTD/IOC/FOK")
		return
	}
	// 07-15: GTD không có ngày hết hạn thì vô nghĩa. Chặn Ở ĐÂY, trước khi gọi
	// CreateOrder, để lỗi về từ code với thông điệp rõ — không để PostgreSQL
	// từ chối bằng lỗi CHECK (SQLSTATE 23514) rơi xuống HTTP 422 mơ hồ.
	var expireDate *time.Time
	if v := strings.TrimSpace(req.ExpireDate); v != "" {
		parsed, perr := time.Parse(time.RFC3339, v)
		if perr != nil {
			orderBadRequest(w, "expire_date khong hop le (can RFC3339, vd 2026-12-31T15:04:05Z07:00): "+perr.Error())
			return
		}
		expireDate = &parsed
	}
	if tif == entity.TIFGTD && expireDate == nil {
		orderBadRequest(w, "time_in_force=GTD bat buoc co expire_date")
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
		TimeInForce: tif, ExpireDate: expireDate,
		Status: entity.OrderStatusPending, MakerID: makerID,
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
