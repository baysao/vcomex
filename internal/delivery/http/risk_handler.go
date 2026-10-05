package http

import (
	"errors"
	"net/http"
	"strings"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/usecase/risk"
	"github.com/shopspring/decimal"
)

// Mã lỗi nghiệp vụ theo convention `ERR_<MIEN>_NNN`.
const (
	// ErrCodeRiskValidation — đầu vào sai → 400
	ErrCodeRiskValidation = "ERR_RISK_001"
	// ErrCodeRiskNotFound — không tìm thấy → 404
	ErrCodeRiskNotFound = "ERR_RISK_002"
	// ErrCodeRiskForbidden — thiếu quyền → 403
	ErrCodeRiskForbidden = "ERR_RISK_003"
	// ErrCodeRiskConflict — trạng thái xung đột (đã xử lý) → 409
	ErrCodeRiskConflict = "ERR_RISK_004"
)

// RiskHandler phục vụ nhóm ký quy (09-26 Task 2): trạng thái AF của tiểu khoản,
// vi phạm ký quỹ, lệnh chờ hủy và vị thế buộc đóng.
//
// Mọi response đi qua envelope §1.3. Quyền kiểm tra ở TẦNG SERVICE
// (`risk.RiskService` → `canManageRisk`) — handler chỉ chuyển vai trò xuống.
type RiskHandler struct {
	svc *risk.RiskService
}

// NewRiskHandler khởi tạo handler với RiskService.
func NewRiskHandler(svc *risk.RiskService) *RiskHandler {
	return &RiskHandler{svc: svc}
}

// Register gắn route ký quy vào mux.
//
// Hình dạng path cố ý **khác nhau về số segment** giữa hai nhóm để Go 1.22 không
// tranh chỗ với wildcard: `margin-violations/{id}` (1 wildcard) và
// `violations/{id}/pending-cancels` (2 wildcard, khác vị trí). Bài học panic lúc
// đăng ký ở 09-25 §3.6 vẫn áp dụng.
func (h *RiskHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/backoffice/risk/account-status", h.ListAccountRiskStatus)
	mux.HandleFunc("GET /api/v1/backoffice/risk/account-status/{subAccountId}", h.GetAccountRiskStatus)

	mux.HandleFunc("GET /api/v1/backoffice/risk/margin-violations", h.ListMarginViolations)
	mux.HandleFunc("POST /api/v1/backoffice/risk/margin-violations", h.CreateMarginViolation)
	mux.HandleFunc("GET /api/v1/backoffice/risk/margin-violations/{id}", h.GetMarginViolation)

	mux.HandleFunc("GET /api/v1/backoffice/risk/violations/{id}/pending-cancels", h.ListPendingCancels)
	mux.HandleFunc("PUT /api/v1/backoffice/risk/violations/{id}/pending-cancels/{cancelId}/status", h.UpdateCancelStatus)

	mux.HandleFunc("GET /api/v1/backoffice/risk/violations/{id}/force-closures", h.ListForceClosures)
	mux.HandleFunc("PUT /api/v1/backoffice/risk/violations/{id}/force-closures/{closureId}/status", h.UpdateClosureStatus)

	// Hành động nghiệp vụ (không phải sửa trạng thái hạng mục):
	// `RiskService` đã có sẵn 2 method này từ trước nhưng **chưa** có route nào
	// gọi tới — UI từng tự cập nhật state trong bộ nhớ để "giả" kết quả.
	// Đây là 2 endpoint mà các nút "Hủy lệnh chờ" / "Ép đóng vị thế" cần.
	//
	// Cùng vị trí segment với các route `.../{id}/pending-cancels` (GET/PUT) nhưng
	// khác **phương thức + literal cuối** nên Go 1.22 không tranh chỗ.
	mux.HandleFunc("POST /api/v1/backoffice/risk/violations/{id}/cancel-orders", h.CancelPendingOrders)
	mux.HandleFunc("POST /api/v1/backoffice/risk/violations/{id}/force-close", h.ForceClosePositions)
}

// ── Hành động nghiệp vụ ───────────────────────────────────────────────────────

type cancelOrdersRequest struct {
	OrderIDs []string `json:"order_ids"`
}

// CancelPendingOrders hủy toàn bộ lệnh chờ của một vi phạm Call Margin.
// `order_ids` rỗng ⇒ service lấy danh sách lệnh chờ đang PENDING của vi phạm.
func (h *RiskHandler) CancelPendingOrders(w http.ResponseWriter, r *http.Request) {
	actor := actorFrom(r)
	violationID := strings.TrimSpace(r.PathValue("id"))
	if violationID == "" {
		WriteError(w, http.StatusBadRequest, ErrCodeRiskValidation, "id là bắt buộc")
		return
	}
	var req cancelOrdersRequest
	// Body rỗng là hợp lệ (client không bắt buộc gửi) — `decodeBody` trả false
	// khi JSON hỏng; phân biệt bằng cách decode thủ công cho phép rỗng.
	if r.ContentLength > 0 && !decodeBody(w, r, &req) {
		return
	}
	if err := h.svc.CancelPendingOrdersForViolation(r.Context(), actor.Role, violationID, actor.UserID, req.OrderIDs); err != nil {
		writeRiskDomainError(w, err)
		return
	}
	WriteSuccess(w, map[string]any{
		"violation_id": violationID,
		"cancelled":    len(req.OrderIDs),
	})
}

type forceCloseRequest struct {
	Reason string `json:"reason"`
}

// ForceClosePositions đánh dấu các vị thế của vi phạm Force Close.
// `reason` bắt buộc vì nó được ghi vào vết kiểm toán `action_taken`.
func (h *RiskHandler) ForceClosePositions(w http.ResponseWriter, r *http.Request) {
	actor := actorFrom(r)
	violationID := strings.TrimSpace(r.PathValue("id"))
	if violationID == "" {
		WriteError(w, http.StatusBadRequest, ErrCodeRiskValidation, "id là bắt buộc")
		return
	}
	var req forceCloseRequest
	if !decodeBody(w, r, &req) {
		return
	}
	req.Reason = strings.TrimSpace(req.Reason)
	if req.Reason == "" {
		WriteError(w, http.StatusBadRequest, ErrCodeRiskValidation, "reason là bắt buộc (ghi vào vết kiểm toán)")
		return
	}
	// Service nhận danh sách vị thế; lấy từ PG cho khớp bảng hạng mục.
	positions, err := h.svc.ListForceClosuresForViolation(r.Context(), actor.Role, violationID)
	if err != nil {
		writeRiskDomainError(w, err)
		return
	}
	// Service nhận `[]entity.PositionForceClose` (giá trị), repo trả `[]*…` —
	// chuyển ở biên thay vì đổi chữ ký service (nơi khác cũng dùng).
	items := make([]entity.PositionForceClose, 0, len(positions))
	for _, p := range positions {
		if p != nil {
			items = append(items, *p)
		}
	}
	if err := h.svc.ForceClosePositionsForViolation(r.Context(), actor.Role, violationID, actor.UserID, items, req.Reason); err != nil {
		writeRiskDomainError(w, err)
		return
	}
	WriteSuccess(w, map[string]any{
		"violation_id": violationID,
		"positions":    len(items),
	})
}

// ── Account risk status ──────────────────────────────────────────────────────

func (h *RiskHandler) ListAccountRiskStatus(w http.ResponseWriter, r *http.Request) {
	actor := actorFrom(r)
	list, err := h.svc.ListAccountRiskStatus(r.Context(), actor.Role, strings.TrimSpace(r.URL.Query().Get("risk_level")))
	if err != nil {
		writeRiskDomainError(w, err)
		return
	}
	WriteSuccess(w, list)
}

func (h *RiskHandler) GetAccountRiskStatus(w http.ResponseWriter, r *http.Request) {
	actor := actorFrom(r)
	subAccountID := strings.TrimSpace(r.PathValue("subAccountId"))
	if subAccountID == "" {
		WriteError(w, http.StatusBadRequest, ErrCodeRiskValidation, "subAccountId là bắt buộc")
		return
	}
	got, err := h.svc.GetAccountRiskStatus(r.Context(), actor.Role, subAccountID)
	if err != nil {
		writeRiskDomainError(w, err)
		return
	}
	WriteSuccess(w, got)
}

// ── Margin violations ────────────────────────────────────────────────────────

type createViolationRequest struct {
	SubAccountID       string `json:"sub_account_id"`
	ViolationType      string `json:"violation_type"`
	AFRatioAtViolation string `json:"af_ratio_at_violation"`
}

func (h *RiskHandler) ListMarginViolations(w http.ResponseWriter, r *http.Request) {
	actor := actorFrom(r)
	q := r.URL.Query()
	list, err := h.svc.ListMarginViolations(r.Context(), actor.Role,
		entity.ViolationType(strings.TrimSpace(q.Get("violation_type"))),
		strings.TrimSpace(q.Get("status")))
	if err != nil {
		writeRiskDomainError(w, err)
		return
	}
	WriteSuccess(w, list)
}

func (h *RiskHandler) GetMarginViolation(w http.ResponseWriter, r *http.Request) {
	actor := actorFrom(r)
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		WriteError(w, http.StatusBadRequest, ErrCodeRiskValidation, "id là bắt buộc")
		return
	}
	got, err := h.svc.GetMarginViolationForRead(r.Context(), actor.Role, id)
	if err != nil {
		writeRiskDomainError(w, err)
		return
	}
	WriteSuccess(w, got)
}

// createViolationRequest.AFRatioAtViolation là **chuỗi decimal** (Rule #1:
// tuyệt đối không float). `RiskService.CreateMarginViolation` gán `Status` và
// `DetectedAt` ở tầng service nên handler không tự set.
func (h *RiskHandler) CreateMarginViolation(w http.ResponseWriter, r *http.Request) {
	var req createViolationRequest
	if !decodeBody(w, r, &req) {
		return
	}
	req.SubAccountID = strings.TrimSpace(req.SubAccountID)
	if req.SubAccountID == "" {
		WriteError(w, http.StatusBadRequest, ErrCodeRiskValidation, "sub_account_id là bắt buộc")
		return
	}
	vType := entity.ViolationType(strings.TrimSpace(req.ViolationType))
	switch vType {
	case entity.ViolationMXVCallMargin, entity.ViolationTVKDCallMargin,
		entity.ViolationMXVForceClose, entity.ViolationTVKDForceClose:
	default:
		// Chặn ở BIÊN thay vì để CHECK của Postgres từ chối: lỗi 400 rõ ràng
		// thắng lỗi 500 do ràng buộc DB.
		WriteError(w, http.StatusBadRequest, ErrCodeRiskValidation,
			"violation_type phải là một trong MXV_CALL_MARGIN, TVKD_CALL_MARGIN, MXV_FORCE_CLOSE, TVKD_FORCE_CLOSE")
		return
	}

	// `af_ratio_at_violation` là chuỗi decimal. Rỗng ⇒ 0 hợp lệ (chưa tính),
	// còn có giá trị thì parse; `decimal.NewFromString` từ chối float/NaN.
	ratio := decimal.Zero
	if raw := strings.TrimSpace(req.AFRatioAtViolation); raw != "" {
		d, err := decimal.NewFromString(raw)
		if err != nil {
			WriteError(w, http.StatusBadRequest, ErrCodeRiskValidation,
				"af_ratio_at_violation phải là chuỗi số thập phân, không phải float: "+err.Error())
			return
		}
		ratio = d
	}

	v := &entity.MarginViolation{
		SubAccountID:       req.SubAccountID,
		ViolationType:      vType,
		AFRatioAtViolation: ratio,
	}
	// `CreateMarginViolation` cố ý **không** nhận `userRole`: nó cũng được
	// `EvaluateAndTriggerViolations` gọi nội bộ (đường cảnh báo tự động), nơi
	// không có "người dùng". Phân quyền cho endpoint này đặt ở Bearer middleware
	// + `canManageRisk` của các method quản lý.
	if err := h.svc.CreateMarginViolation(r.Context(), v); err != nil {
		writeRiskDomainError(w, err)
		return
	}
	WriteCreated(w, v)
}

// ── Pending cancels / force closures ──────────────────────────────────────────

func (h *RiskHandler) ListPendingCancels(w http.ResponseWriter, r *http.Request) {
	actor := actorFrom(r)
	violationID := strings.TrimSpace(r.PathValue("id"))
	if violationID == "" {
		WriteError(w, http.StatusBadRequest, ErrCodeRiskValidation, "id là bắt buộc")
		return
	}
	list, err := h.svc.ListPendingCancelsForViolation(r.Context(), actor.Role, violationID)
	if err != nil {
		writeRiskDomainError(w, err)
		return
	}
	WriteSuccess(w, list)
}

type updateStatusRequest struct {
	Status string `json:"status"`
}

func (h *RiskHandler) UpdateCancelStatus(w http.ResponseWriter, r *http.Request) {
	actor := actorFrom(r)
	cancelID := strings.TrimSpace(r.PathValue("cancelId"))
	var req updateStatusRequest
	if !decodeBody(w, r, &req) {
		return
	}
	status := strings.TrimSpace(req.Status)
	// Trạng thái hợp lệ khai báo ở CHECK của `pending_orders_for_cancel`.
	switch status {
	case "PENDING", "CANCELLED", "FAILED":
	default:
		WriteError(w, http.StatusBadRequest, ErrCodeRiskValidation,
			"status phải là một trong PENDING, CANCELLED, FAILED")
		return
	}
	if cancelID == "" {
		WriteError(w, http.StatusBadRequest, ErrCodeRiskValidation, "cancelId là bắt buộc")
		return
	}
	if err := h.svc.UpdatePendingCancelStatus(r.Context(), actor.Role, cancelID, status); err != nil {
		writeRiskDomainError(w, err)
		return
	}
	WriteSuccess(w, map[string]string{"id": cancelID, "status": status})
}

func (h *RiskHandler) ListForceClosures(w http.ResponseWriter, r *http.Request) {
	actor := actorFrom(r)
	violationID := strings.TrimSpace(r.PathValue("id"))
	if violationID == "" {
		WriteError(w, http.StatusBadRequest, ErrCodeRiskValidation, "id là bắt buộc")
		return
	}
	list, err := h.svc.ListForceClosuresForViolation(r.Context(), actor.Role, violationID)
	if err != nil {
		writeRiskDomainError(w, err)
		return
	}
	WriteSuccess(w, list)
}

func (h *RiskHandler) UpdateClosureStatus(w http.ResponseWriter, r *http.Request) {
	actor := actorFrom(r)
	closureID := strings.TrimSpace(r.PathValue("closureId"))
	var req updateStatusRequest
	if !decodeBody(w, r, &req) {
		return
	}
	status := strings.TrimSpace(req.Status)
	switch status {
	case "PENDING", "CLOSED", "FAILED":
	default:
		WriteError(w, http.StatusBadRequest, ErrCodeRiskValidation,
			"status phải là một trong PENDING, CLOSED, FAILED")
		return
	}
	if closureID == "" {
		WriteError(w, http.StatusBadRequest, ErrCodeRiskValidation, "closureId là bắt buộc")
		return
	}
	if err := h.svc.UpdateForceClosureStatus(r.Context(), actor.Role, closureID, status); err != nil {
		writeRiskDomainError(w, err)
		return
	}
	WriteSuccess(w, map[string]string{"id": closureID, "status": status})
}

// ── Ánh xạ lỗi ────────────────────────────────────────────────────────────────

// writeRiskDomainError dịch lỗi tầng service sang HTTP.
//
// So khớp theo **CHỮ THÔNG ĐIỆN**, không `errors.Is`: mỗi repo adapter tự có
// sentinel "not found" riêng (`inmemory` và `postgres` là hai package khác nhau),
// nên không có danh tính lỗi chung để so. Xem ghi chú cùng loại ở `admin_handler.go`.
func writeRiskDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, risk.ErrUnauthorized):
		WriteError(w, http.StatusForbidden, ErrCodeRiskForbidden, err.Error())
	case errors.Is(err, risk.ErrViolationNotFound),
		strings.Contains(err.Error(), "account risk status not found"),
		strings.Contains(err.Error(), "pending order cancel not found"),
		strings.Contains(err.Error(), "position force close item not found"):
		WriteError(w, http.StatusNotFound, ErrCodeRiskNotFound, err.Error())
	case errors.Is(err, risk.ErrViolationResolved):
		WriteError(w, http.StatusConflict, ErrCodeRiskConflict, err.Error())
	case strings.Contains(err.Error(), "margin violation not found"):
		WriteError(w, http.StatusNotFound, ErrCodeRiskNotFound, err.Error())
	default:
		WriteError(w, http.StatusInternalServerError, "ERR_RISK_005", err.Error())
	}
}
