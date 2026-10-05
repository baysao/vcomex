package http

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"fcom-trading-platform/internal/domain/entity"
	appsec "fcom-trading-platform/internal/security"
)

type createAfterHoursRequest struct {
	OriginalOrderID string `json:"original_order_id"`
	SubAccountNo    string `json:"sub_account_no"`
	ContractCode    string `json:"contract_code"`
	Side            string `json:"side"`
	Quantity        int64  `json:"quantity"`
	Price           string `json:"price"`
	OrderType       string `json:"order_type"`
}

// afterHoursResponse — UAT-004: ép `price` về đúng 4 chữ số thập phân.
type afterHoursResponse struct {
	ID              int64  `json:"id"`
	OriginalOrderID string `json:"original_order_id"`
	SubAccountNo    string `json:"sub_account_no"`
	ContractCode    string `json:"contract_code"`
	Side            string `json:"side"`
	Quantity        int64  `json:"quantity"`
	Price           string `json:"price"`
	OrderType       string `json:"order_type"`
	Status          string `json:"status"`
	QueuedAt        string `json:"queued_at"`
	ProcessedAt     string `json:"processed_at,omitempty"`
}

func toAfterHoursResponse(o *entity.AfterHoursOrder) *afterHoursResponse {
	resp := &afterHoursResponse{
		ID: o.ID, OriginalOrderID: o.OriginalOrderID,
		SubAccountNo: o.SubAccountNo, ContractCode: o.ContractCode,
		Side: string(o.Side), Quantity: o.Quantity,
		Price: money4(o.Price), OrderType: string(o.OrderType),
		Status:   o.Status,
		QueuedAt: o.QueuedAt.UTC().Format("2006-01-02T15:04:05Z07:00"),
	}
	if o.ProcessedAt != nil {
		resp.ProcessedAt = o.ProcessedAt.UTC().Format("2006-01-02T15:04:05Z07:00")
	}
	return resp
}

func toAfterHoursResponses(list []*entity.AfterHoursOrder) []*afterHoursResponse {
	items := make([]*afterHoursResponse, 0, len(list))
	for _, o := range list {
		items = append(items, toAfterHoursResponse(o))
	}
	return items
}

// CreateAfterHoursOrder xep lenh ngoai gio vao hang doi.
func (h *OperationsHandler) CreateAfterHoursOrder(w http.ResponseWriter, r *http.Request) {
	var req createAfterHoursRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if err := appsec.ValidateID(strings.TrimSpace(req.OriginalOrderID)); err != nil {
		opsBadRequest(w, "original_order_id khong hop le: "+err.Error())
		return
	}
	if err := appsec.ValidateID(strings.TrimSpace(req.SubAccountNo)); err != nil {
		opsBadRequest(w, "sub_account_no khong hop le: "+err.Error())
		return
	}
	side := entity.OrderSide(strings.TrimSpace(req.Side))
	if side != entity.SideBuy && side != entity.SideSell {
		opsBadRequest(w, "side chi nhan BUY/SELL")
		return
	}
	if req.Quantity <= 0 {
		opsBadRequest(w, "quantity phai > 0")
		return
	}
	price, err := appsec.ValidateAmount(req.Price)
	if err != nil {
		opsBadRequest(w, "price "+err.Error())
		return
	}
	ot := entity.OrderType(strings.TrimSpace(req.OrderType))
	switch ot {
	case entity.OrderTypeLO, entity.OrderTypeMKT, entity.OrderTypeSTP, entity.OrderTypeSTL:
	default:
		opsBadRequest(w, "order_type chi nhan LO/MKT/STP/STL")
		return
	}
	o := &entity.AfterHoursOrder{
		OriginalOrderID: strings.TrimSpace(req.OriginalOrderID),
		SubAccountNo:    strings.TrimSpace(req.SubAccountNo),
		ContractCode:    strings.TrimSpace(req.ContractCode),
		Side:            side, Quantity: req.Quantity, Price: price,
		OrderType: ot, Status: "QUEUED",
	}
	if err := h.repo.CreateAfterHoursOrder(r.Context(), o); err != nil {
		opsBusinessRule(w, "khong xep duoc lenh: "+err.Error())
		return
	}
	WriteSuccess(w, toAfterHoursResponse(o))
}

// ListAfterHoursOrders liet ke lenh ngoai gio theo status.
func (h *OperationsHandler) ListAfterHoursOrders(w http.ResponseWriter, r *http.Request) {
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	list, err := h.repo.ListAfterHoursOrders(r.Context(), status)
	if err != nil {
		opsBusinessRule(w, "khong liet ke duoc: "+err.Error())
		return
	}
	WriteSuccess(w, toAfterHoursResponses(list))
}

type createEODBatchRequest struct {
	BatchDate string `json:"batch_date"`
	StepName  string `json:"step_name"`
}

// CreateEODBatchLog mo mot buoc EOD (STARTED).
func (h *OperationsHandler) CreateEODBatchLog(w http.ResponseWriter, r *http.Request) {
	var req createEODBatchRequest
	if !decodeBody(w, r, &req) {
		return
	}
	batchDate := strings.TrimSpace(req.BatchDate)
	bd, err := time.Parse("2006-01-02", batchDate)
	if err != nil {
		opsBadRequest(w, "batch_date phai dang YYYY-MM-DD")
		return
	}
	step := strings.TrimSpace(req.StepName)
	if step == "" {
		opsBadRequest(w, "step_name la bat buoc")
		return
	}
	l := &entity.EODBatchLog{BatchDate: bd, StepName: step, Status: "STARTED"}
	if err := h.repo.CreateEODBatchLog(r.Context(), l); err != nil {
		opsBusinessRule(w, "khong mo duoc batch: "+err.Error())
		return
	}
	WriteSuccess(w, l)
}

// ListEODBatchLogs liet ke log EOD theo ngay.
func (h *OperationsHandler) ListEODBatchLogs(w http.ResponseWriter, r *http.Request) {
	batchDate := strings.TrimSpace(r.URL.Query().Get("batch_date"))
	if batchDate != "" {
		if _, err := time.Parse("2006-01-02", batchDate); err != nil {
			opsBadRequest(w, "batch_date phai dang YYYY-MM-DD")
			return
		}
	}
	list, err := h.repo.ListEODBatchLogs(r.Context(), batchDate)
	if err != nil {
		opsBusinessRule(w, "khong liet ke duoc: "+err.Error())
		return
	}
	WriteSuccess(w, list)
}

type updateEODBatchRequest struct {
	Status           string `json:"status"`
	RecordsProcessed int    `json:"records_processed"`
	ErrorMessage     string `json:"error_message"`
}

// UpdateEODBatchLog dong mot buoc EOD (COMPLETED/FAILED).
func (h *OperationsHandler) UpdateEODBatchLog(w http.ResponseWriter, r *http.Request) {
	raw := strings.TrimSpace(r.PathValue("batchId"))
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		opsBadRequest(w, "batchId phai la so > 0")
		return
	}
	var req updateEODBatchRequest
	if !decodeBody(w, r, &req) {
		return
	}
	status := strings.TrimSpace(req.Status)
	if status != "COMPLETED" && status != "FAILED" {
		opsBadRequest(w, "status chi nhan COMPLETED/FAILED")
		return
	}
	now := time.Now()
	l := &entity.EODBatchLog{
		ID: id, Status: status, CompletedAt: &now,
		RecordsProcessed: req.RecordsProcessed,
		ErrorMessage:     appsec.SanitizeText(req.ErrorMessage, appsec.MaxFreeTextLen),
	}
	if err := h.repo.UpdateEODBatchLog(r.Context(), l); err != nil {
		opsBusinessRule(w, err.Error())
		return
	}
	WriteSuccess(w, l)
}
