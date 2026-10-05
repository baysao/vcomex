package http

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	appsec "fcom-trading-platform/internal/security"
)

type createClosureRequest struct {
	SubAccountNo  string `json:"sub_account_no"`
	ContractCode  string `json:"contract_code"`
	LongQty       int32  `json:"long_qty"`
	ShortQty      int32  `json:"short_qty"`
	CloseLongQty  int32  `json:"close_long_qty"`
	CloseShortQty int32  `json:"close_short_qty"`
	ActionType    string `json:"action_type"`
	MakerID       string `json:"maker_id"`
}

// CreatePositionClosure ghi yeu cau tat toan/dao chieu vi the.
func (h *OrdersHandler) CreatePositionClosure(w http.ResponseWriter, r *http.Request) {
	var req createClosureRequest
	if !decodeBody(w, r, &req) {
		return
	}
	subNo := strings.TrimSpace(req.SubAccountNo)
	if err := appsec.ValidateID(subNo); err != nil {
		orderBadRequest(w, "sub_account_no khong hop le: "+err.Error())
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
	action := strings.TrimSpace(req.ActionType)
	if action != "CLOSE" && action != "REVERSE" {
		orderBadRequest(w, "action_type chi nhan CLOSE/REVERSE")
		return
	}
	c := &entity.PositionClosure{
		SubAccountNo: subNo, ContractCode: strings.TrimSpace(req.ContractCode),
		LongQty: req.LongQty, ShortQty: req.ShortQty,
		CloseLongQty: req.CloseLongQty, CloseShortQty: req.CloseShortQty,
		ActionType: action, Status: "COMPLETED", MakerID: makerID,
	}
	if err := h.repo.CreatePositionClosure(r.Context(), c); err != nil {
		orderBusinessRule(w, "khong ghi duoc tat toan: "+err.Error())
		return
	}
	WriteSuccess(w, c)
}

type recordMatchRequest struct {
	MatchID      string `json:"match_id"`
	OrderID      string `json:"order_id"`
	SubAccountNo string `json:"sub_account_no"`
	ContractCode string `json:"contract_code"`
	Side         string `json:"side"`
	Quantity     int32  `json:"quantity"`
	Price        string `json:"price"`
	Fee          string `json:"fee"`
}

// orderMatchResponse — UAT-004: entity `OrderMatch` marshal `price`/`fee` bằng
// `String()` nên bỏ số 0 thừa ("649.5"). DTO này ép đúng 4 chữ số thập phân,
// đồng thời định dạng thời gian nhất quán với `brokerOrderResponse`.
type orderMatchResponse struct {
	MatchID      string `json:"match_id"`
	OrderID      string `json:"order_id"`
	SubAccountNo string `json:"sub_account_no"`
	ContractCode string `json:"contract_code"`
	Side         string `json:"side"`
	Quantity     int32  `json:"quantity"`
	Price        string `json:"price"`
	Fee          string `json:"fee"`
	MatchedAt    string `json:"matched_at"`
}

func toMatchResponse(m *entity.OrderMatch) *orderMatchResponse {
	return &orderMatchResponse{
		MatchID: m.MatchID, OrderID: m.OrderID,
		SubAccountNo: m.SubAccountNo, ContractCode: m.ContractCode,
		Side: string(m.Side), Quantity: m.Quantity,
		Price: money4(m.Price), Fee: money4(m.Fee),
		MatchedAt: m.MatchedAt.UTC().Format("2006-01-02T15:04:05Z07:00"),
	}
}

// RecordMatch ghi dong khop lenh.
func (h *OrdersHandler) RecordMatch(w http.ResponseWriter, r *http.Request) {
	var req recordMatchRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if err := appsec.ValidateID(strings.TrimSpace(req.MatchID)); err != nil {
		orderBadRequest(w, "match_id khong hop le: "+err.Error())
		return
	}
	if err := appsec.ValidateID(strings.TrimSpace(req.OrderID)); err != nil {
		orderBadRequest(w, "order_id khong hop le: "+err.Error())
		return
	}
	side := entity.OrderSide(strings.TrimSpace(req.Side))
	if side != entity.SideBuy && side != entity.SideSell {
		orderBadRequest(w, "side chi nhan BUY/SELL")
		return
	}
	price, err := appsec.ValidateAmount(req.Price)
	if err != nil {
		orderBadRequest(w, "price "+err.Error())
		return
	}
	var fee = decimal.Zero
	if strings.TrimSpace(req.Fee) != "" {
		if fee, err = appsec.ValidateAmount(req.Fee); err != nil {
			orderBadRequest(w, "fee "+err.Error())
			return
		}
	}
	m := &entity.OrderMatch{
		MatchID:      strings.TrimSpace(req.MatchID),
		OrderID:      strings.TrimSpace(req.OrderID),
		SubAccountNo: strings.TrimSpace(req.SubAccountNo),
		ContractCode: strings.TrimSpace(req.ContractCode),
		Side:         side, Quantity: req.Quantity, Price: price, Fee: fee,
	}
	if err := h.repo.RecordMatch(r.Context(), m); err != nil {
		orderBusinessRule(w, "khong ghi duoc khop: "+err.Error())
		return
	}
	WriteSuccess(w, toMatchResponse(m))
}

// ListMatches liet ke khop theo tieu khoan.
func (h *OrdersHandler) ListMatches(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	subNo := strings.TrimSpace(q.Get("sub_account_no"))
	limit := 50
	if v := strings.TrimSpace(q.Get("limit")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 || n > 1000 {
			orderBadRequest(w, "limit phai la so 0..1000")
			return
		}
		limit = n
	}
	list, err := h.repo.ListMatches(r.Context(), subNo, limit)
	if err != nil {
		orderBusinessRule(w, "khong liet ke duoc khop: "+err.Error())
		return
	}
	items := make([]*orderMatchResponse, 0, len(list))
	for _, m := range list {
		items = append(items, toMatchResponse(m))
	}
	WriteSuccess(w, items)
}
