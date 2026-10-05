package http

import (
	"net/http"
	"strings"

	"fcom-trading-platform/internal/domain/entity"
	appsec "fcom-trading-platform/internal/security"
)

type createMXVQueryRequest struct {
	QueryType  string `json:"query_type"`
	RequestBy  string `json:"requested_by"`
	Status     string `json:"status"`
	RespTimeMs int    `json:"response_time_ms"`
	Records    int    `json:"records_received"`
}

// CreateMXVQueryLog ghi log truy van MXV (13-catalog).
func (h *OperationsHandler) CreateMXVQueryLog(w http.ResponseWriter, r *http.Request) {
	var req createMXVQueryRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.QueryType) == "" {
		opsBadRequest(w, "query_type la bat buoc")
		return
	}
	if err := appsec.ValidateID(strings.TrimSpace(req.RequestBy)); err != nil {
		opsBadRequest(w, "requested_by khong hop le (bat buoc): "+err.Error())
		return
	}
	l := &entity.MXVQueryLog{
		QueryType:      string(validMXVCatalog(strings.TrimSpace(req.QueryType))),
		RequestedBy:    strings.TrimSpace(req.RequestBy),
		Status:         strings.TrimSpace(req.Status),
		ResponseTimeMs: req.RespTimeMs, RecordsReceived: req.Records,
	}
	if l.Status == "" {
		l.Status = "COMPLETED"
	}
	if err := h.repo.CreateMXVQueryLog(r.Context(), l); err != nil {
		opsBusinessRule(w, "khong ghi duoc log: "+err.Error())
		return
	}
	WriteSuccess(w, l)
}

// validMXVCatalog chap nhan 13 ma catalog MXV hoac giu nguyen chuoi tu do
// (log van hanh khong phai enum nghiep vu).
func validMXVCatalog(raw string) entity.MXVCatalog {
	c := entity.MXVCatalog(raw)
	switch c {
	case entity.MXVCatalogAccountList, entity.MXVCatalogCommodities,
		entity.MXVCatalogContracts, entity.MXVCatalogMarginBaskets,
		entity.MXVCatalogTradingSessions, entity.MXVCatalogExchangeRates,
		entity.MXVCatalogOrderBook, entity.MXVCatalogTradeExecutions,
		entity.MXVCatalogOpenPositions, entity.MXVCatalogCashBalances,
		entity.MXVCatalogMarginRequirements, entity.MXVCatalogFeeSchedules,
		entity.MXVCatalogDailySettlement:
		return c
	default:
		return entity.MXVCatalog(raw)
	}
}
