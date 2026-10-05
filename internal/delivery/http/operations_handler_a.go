package http

import (
	"net/http"
	"strings"

	"fcom-trading-platform/internal/domain/port"
	appsec "fcom-trading-platform/internal/security"
)

// Ma loi nghiep vu theo convention `ERR_<MIEN>_NNN`.
const (
	// ErrCodeOpsValidation — dau vao sai. → 400
	ErrCodeOpsValidation = "ERR_OPS_001"
	// ErrCodeOpsNotFound — khong tim thay log/yeu cau. → 404
	ErrCodeOpsNotFound = "ERR_OPS_002"
	// ErrCodeOpsBusinessRule — sai quy luat trang thai. → 422
	ErrCodeOpsBusinessRule = "ERR_OPS_003"
)

// OperationsHandler phuc vu endpoint Backoffice van hanh/EOD (09-24).
type OperationsHandler struct {
	repo port.OperationsRepository
}

// NewOperationsHandler khoi tao handler voi OperationsRepository.
func NewOperationsHandler(repo port.OperationsRepository) *OperationsHandler {
	return &OperationsHandler{repo: repo}
}

// Register gan route van hanh vao mux.
func (h *OperationsHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/backoffice/operations/system-status", h.GetSystemStatus)
	mux.HandleFunc("PUT /api/v1/backoffice/operations/system-status", h.UpdateSystemStatus)
	mux.HandleFunc("GET /api/v1/backoffice/operations/after-hours", h.ListAfterHoursOrders)
	mux.HandleFunc("POST /api/v1/backoffice/operations/after-hours", h.CreateAfterHoursOrder)
	mux.HandleFunc("GET /api/v1/backoffice/operations/eod/batches", h.ListEODBatchLogs)
	mux.HandleFunc("POST /api/v1/backoffice/operations/eod/batches", h.CreateEODBatchLog)
	mux.HandleFunc("PUT /api/v1/backoffice/operations/eod/batches/{batchId}", h.UpdateEODBatchLog)
	mux.HandleFunc("POST /api/v1/backoffice/operations/mxv/queries", h.CreateMXVQueryLog)
	mux.HandleFunc("GET /api/v1/backoffice/operations/mxv/requests", h.ListMXVRequests)
	mux.HandleFunc("POST /api/v1/backoffice/operations/mxv/requests", h.CreateMXVRequest)
	mux.HandleFunc("GET /api/v1/backoffice/operations/reconciliation", h.ListReconciliationResults)
	mux.HandleFunc("POST /api/v1/backoffice/operations/reconciliation", h.SaveReconciliationResult)
}

func opsBadRequest(w http.ResponseWriter, msg string) {
	WriteError(w, http.StatusBadRequest, ErrCodeOpsValidation, msg)
}

func opsBusinessRule(w http.ResponseWriter, msg string) {
	WriteError(w, http.StatusUnprocessableEntity, ErrCodeOpsBusinessRule, msg)
}

// GetSystemStatus doc trang thai he thong hien tai.
func (h *OperationsHandler) GetSystemStatus(w http.ResponseWriter, r *http.Request) {
	s, err := h.repo.GetSystemStatus(r.Context())
	if err != nil {
		opsBusinessRule(w, "khong doc duoc trang thai: "+err.Error())
		return
	}
	WriteSuccess(w, s)
}

type updateSystemStatusRequest struct {
	Action  string `json:"action"`
	AdminID string `json:"admin_id"`
}

// UpdateSystemStatus dong/mo he thong (CLOSE/OPEN) qua entity guard.
func (h *OperationsHandler) UpdateSystemStatus(w http.ResponseWriter, r *http.Request) {
	var req updateSystemStatusRequest
	if !decodeBody(w, r, &req) {
		return
	}
	action := strings.TrimSpace(req.Action)
	if action != "CLOSE" && action != "OPEN" {
		opsBadRequest(w, "action chi nhan CLOSE/OPEN")
		return
	}
	adminID := strings.TrimSpace(req.AdminID)
	if err := appsec.ValidateID(adminID); err != nil {
		opsBadRequest(w, "admin_id khong hop le (bat buoc): "+err.Error())
		return
	}
	s, err := h.repo.GetSystemStatus(r.Context())
	if err != nil {
		opsBusinessRule(w, "khong doc duoc trang thai: "+err.Error())
		return
	}
	if action == "CLOSE" {
		if err := s.CloseSystem(adminID); err != nil {
			opsBusinessRule(w, err.Error())
			return
		}
	} else {
		if err := s.OpenSystem(adminID); err != nil {
			opsBusinessRule(w, err.Error())
			return
		}
	}
	if err := h.repo.UpdateSystemStatus(r.Context(), s); err != nil {
		opsBusinessRule(w, "khong ghi duoc trang thai: "+err.Error())
		return
	}
	WriteSuccess(w, s)
}
