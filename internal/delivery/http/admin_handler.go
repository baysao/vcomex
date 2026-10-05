package http

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"fcom-trading-platform/internal/domain/entity"
	appsec "fcom-trading-platform/internal/security"
	"fcom-trading-platform/internal/usecase/system_admin"
)

// Mã lỗi nghiệp vụ theo convention `ERR_<MIEN>_NNN`.
const (
	// ErrCodeAdminValidation — đầu vào sai → 400
	ErrCodeAdminValidation = "ERR_ADMIN_001"
	// ErrCodeAdminNotFound — không tìm thấy → 404
	ErrCodeAdminNotFound = "ERR_ADMIN_002"
	// ErrCodeAdminForbidden — thiếu quyền (RBAC/SoD) → 403
	ErrCodeAdminForbidden = "ERR_ADMIN_003"
	// ErrCodeAdminConflict — trùng khoá / optimistic lock → 409
	ErrCodeAdminConflict = "ERR_ADMIN_004"
)

// AdminHandler phục vụ nhóm quản trị hệ thống (09-25 Task 4): chi nhánh,
// lịch giao dịch, template thông báo, phiên đăng nhập.
//
// Mọi response đi qua envelope §1.3. Quyền kiểm tra ở TẦNG SERVICE
// (`SystemAdminService` kiểm tra `reqUserRole` + SoD maker≠checker) — handler
// chỉ chuyển `security.Actor` xuống, không tự phân quyền lần hai.
type AdminHandler struct {
	svc *system_admin.SystemAdminService
}

// NewAdminHandler khởi tạo handler với SystemAdminService.
func NewAdminHandler(svc *system_admin.SystemAdminService) *AdminHandler {
	return &AdminHandler{svc: svc}
}

// Register gắn route quản trị hệ thống vào mux.
//
// THỨ TỰ ĐĂNG KÝ: segment LITERAL phải khai trước wildcard. Sai thứ tự làm
// route không bao giờ tới (đã dính ở 14-06). Go 1.22+ đã tự ưu tiên pattern
// cụ thể hơn, nhưng ta giữ thứ tự literal-trước-wildcard để nhất quán với
// phần còn lại của phân hệ và để đọc là đúng.
func (h *AdminHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/backoffice/admin/branches", h.ListBranches)
	mux.HandleFunc("POST /api/v1/backoffice/admin/branches", h.CreateBranch)
	// `{id}/approve` và `{id}/reject` khác nhau ở segment CUỐI (literal) nên Go
	// chấp nhận — chỉ cần khác segment cuối là đủ, không tranh vị trí.
	mux.HandleFunc("POST /api/v1/backoffice/admin/branches/{id}/approve", h.ApproveBranch)
	mux.HandleFunc("POST /api/v1/backoffice/admin/branches/{id}/reject", h.RejectBranch)

	mux.HandleFunc("GET /api/v1/backoffice/admin/calendar", h.ListCalendar)
	mux.HandleFunc("PUT /api/v1/backoffice/admin/calendar/{date}", h.SaveCalendarDate)

	mux.HandleFunc("GET /api/v1/backoffice/admin/templates", h.ListTemplates)
	mux.HandleFunc("POST /api/v1/backoffice/admin/templates", h.SaveTemplate)

	mux.HandleFunc("GET /api/v1/backoffice/admin/sessions", h.ListSessions)
	// Hình dạng path KHÁC NHAU về cấu trúc: `sessions/user/{userId}/kill` (3
	// segment) vs `sessions/{id}/kill` (2 segment). Go 1.22 **panic lúc đăng ký**
	// nếu hai mẫu tranh cùng một vị trí segment, kể cả khi một mẫu là literal —
	// nên thứ tự literal-trước-wildcard (bài học 14-06) KHÔNG áp dụng ở đây,
	// phải tách hình dạng. `sessions/kill-user/{userId}` đã từng thử và bị panic.
	mux.HandleFunc("POST /api/v1/backoffice/admin/sessions/user/{userId}/kill", h.KillUserSessions)
	mux.HandleFunc("POST /api/v1/backoffice/admin/sessions/{id}/kill", h.KillSession)
}

// ── Branches ─────────────────────────────────────────────────────────────────

type createBranchRequest struct {
	BranchCode string `json:"branch_code"`
	BranchName string `json:"branch_name"`
	Address    string `json:"address"`
	Phone      string `json:"phone"`
	Email      string `json:"email"`
}

func adminBadRequest(w http.ResponseWriter, msg string) {
	WriteError(w, http.StatusBadRequest, ErrCodeAdminValidation, msg)
}

func (h *AdminHandler) CreateBranch(w http.ResponseWriter, r *http.Request) {
	var req createBranchRequest
	if !decodeBody(w, r, &req) {
		return
	}
	// Validate ở BIÊN (trust boundary) trước khi chạm tầng service/domain.
	if err := appsec.ValidateID(req.BranchCode); err != nil {
		adminBadRequest(w, "branch_code không hợp lệ: "+err.Error())
		return
	}
	if strings.TrimSpace(req.BranchName) == "" {
		adminBadRequest(w, "branch_name là bắt buộc")
		return
	}
	// `phone`/`email` là trường hiển thị, không có CHECK ràng buộc ở tầng schema
	// và `appsec` chỉ có `ValidateID`/`ValidateAmount` — không tự chế validator
	// mới ở đây (YAGNI). Nếu sau này cần chặn thì thêm ở đúng một nơi.

	actor := actorFrom(r)
	branch := &entity.Branch{
		BranchCode: strings.TrimSpace(req.BranchCode),
		BranchName: strings.TrimSpace(req.BranchName),
		Address:    strings.TrimSpace(req.Address),
		Phone:      strings.TrimSpace(req.Phone),
		Email:      strings.TrimSpace(req.Email),
		// Người tạo KHÔNG được tự duyệt: trạng thái đầu luôn là chờ duyệt.
		Status:  entity.BranchStatusPending,
		MakerID: actor.UserID,
	}
	if err := h.svc.CreateBranch(r.Context(), actor.Role, branch); err != nil {
		writeAdminDomainError(w, err)
		return
	}
	WriteCreated(w, branch)
}

func (h *AdminHandler) ListBranches(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.ListBranches(r.Context())
	if err != nil {
		writeAdminDomainError(w, err)
		return
	}
	WriteSuccess(w, list)
}

type approveBranchRequest struct {
	CheckerID string `json:"checker_id"`
}

func (h *AdminHandler) ApproveBranch(w http.ResponseWriter, r *http.Request) {
	var req approveBranchRequest
	if !decodeBody(w, r, &req) {
		return
	}
	actor := actorFrom(r)
	if err := h.svc.ApproveBranch(r.Context(), actor.Role, r.PathValue("id"), actor.UserID); err != nil {
		writeAdminDomainError(w, err)
		return
	}
	WriteSuccess(w, map[string]string{"status": string(entity.BranchStatusActive)})
}

func (h *AdminHandler) RejectBranch(w http.ResponseWriter, r *http.Request) {
	actor := actorFrom(r)
	if err := h.svc.RejectBranch(r.Context(), actor.Role, r.PathValue("id"), actor.UserID); err != nil {
		writeAdminDomainError(w, err)
		return
	}
	WriteSuccess(w, map[string]string{"status": string(entity.BranchStatusRejected)})
}

// ── Trading calendar ─────────────────────────────────────────────────────────

func (h *AdminHandler) ListCalendar(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	list, err := h.svc.ListCalendarDates(r.Context(), q.Get("start_date"), q.Get("end_date"))
	if err != nil {
		writeAdminDomainError(w, err)
		return
	}
	WriteSuccess(w, list)
}

type saveCalendarRequest struct {
	CalendarDate string               `json:"calendar_date"`
	IsHoliday    bool                 `json:"is_holiday"`
	HolidayName  string               `json:"holiday_name"`
	MarketHours  []entity.MarketHours `json:"market_hours"`
	MakerID      string               `json:"maker_id"`
	CheckerID    *string              `json:"checker_id,omitempty"`
}

func (h *AdminHandler) SaveCalendarDate(w http.ResponseWriter, r *http.Request) {
	var req saveCalendarRequest
	if !decodeBody(w, r, &req) {
		return
	}
	// Đường dẫn là nguồn sự thật cho `calendar_date`: body không được ghi đè
	// (tránh lệch giữa URL và dữ liệu).
	date := r.PathValue("date")
	if err := validateISODate(date); err != nil {
		adminBadRequest(w, "calendar_date phải đúng định dạng YYYY-MM-DD")
		return
	}
	actor := actorFrom(r)
	cal := &entity.TradingCalendar{
		CalendarDate: date,
		IsHoliday:    req.IsHoliday,
		HolidayName:  strings.TrimSpace(req.HolidayName),
		MarketHours:  req.MarketHours,
		MakerID:      actor.UserID,
	}
	if err := h.svc.SaveCalendarDate(r.Context(), actor.Role, cal); err != nil {
		writeAdminDomainError(w, err)
		return
	}
	WriteSuccess(w, cal)
}

// ── Message templates ────────────────────────────────────────────────────────

type saveTemplateRequest struct {
	TemplateCode string                    `json:"template_code"`
	TemplateName string                    `json:"template_name"`
	Channel      entity.TemplateChannel    `json:"channel"`
	Subject      string                    `json:"subject"`
	Content      string                    `json:"content"`
	Variables    []entity.TemplateVariable `json:"variables"`
	Status       string                    `json:"status"`
	MakerID      string                    `json:"maker_id"`
}

func (h *AdminHandler) SaveTemplate(w http.ResponseWriter, r *http.Request) {
	var req saveTemplateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	code := strings.TrimSpace(req.TemplateCode)
	if err := appsec.ValidateID(code); err != nil {
		adminBadRequest(w, "template_code không hợp lệ: "+err.Error())
		return
	}
	if strings.TrimSpace(req.Content) == "" {
		adminBadRequest(w, "content là bắt buộc")
		return
	}
	switch req.Channel {
	case entity.TemplateChannelSMS, entity.TemplateChannelEmail:
	default:
		adminBadRequest(w, "channel phải là SMS hoặc EMAIL")
		return
	}
	actor := actorFrom(r)
	tmpl := &entity.MessageTemplate{
		TemplateCode: code,
		TemplateName: strings.TrimSpace(req.TemplateName),
		Channel:      req.Channel,
		Subject:      strings.TrimSpace(req.Subject),
		Content:      req.Content,
		Variables:    req.Variables,
		Status:       defaultString(req.Status, "ACTIVE"),
		MakerID:      actor.UserID,
	}
	if err := h.svc.SaveTemplate(r.Context(), actor.Role, tmpl); err != nil {
		writeAdminDomainError(w, err)
		return
	}
	WriteCreated(w, tmpl)
}

func (h *AdminHandler) ListTemplates(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.ListTemplates(r.Context())
	if err != nil {
		writeAdminDomainError(w, err)
		return
	}
	WriteSuccess(w, list)
}

// ── System sessions ──────────────────────────────────────────────────────────

func (h *AdminHandler) ListSessions(w http.ResponseWriter, r *http.Request) {
	actor := actorFrom(r)
	list, err := h.svc.ListSessions(r.Context(), actor.Role, r.URL.Query().Get("status"))
	if err != nil {
		writeAdminDomainError(w, err)
		return
	}
	WriteSuccess(w, list)
}

func (h *AdminHandler) KillSession(w http.ResponseWriter, r *http.Request) {
	actor := actorFrom(r)
	if err := h.svc.KillSession(r.Context(), actor.Role, r.PathValue("id"), actor.UserID); err != nil {
		writeAdminDomainError(w, err)
		return
	}
	WriteSuccess(w, map[string]string{"status": string(entity.SessionStatusKilled)})
}

// KillUserSessions kết thúc **mọi** phiên ACTIVE của một người dùng.
//
// LƯU Ý contract (09-25 AC-5): `port.SystemAdminRepository.KillUserSessions` chỉ
// trả `error`, KHÔNG trả số phiên bị kết thúc. Response vì vậy **không** có
// trường đếm — nếu màn hình sau này cần hiển thị "đã kết thúc N phiên" thì đó
// là một quyết định **đổi contract port** riêng (ghi backlog), không gộp vào đây.
func (h *AdminHandler) KillUserSessions(w http.ResponseWriter, r *http.Request) {
	actor := actorFrom(r)
	target := strings.TrimSpace(r.PathValue("userId"))
	if err := appsec.ValidateID(target); err != nil {
		adminBadRequest(w, "userId không hợp lệ: "+err.Error())
		return
	}
	if err := h.svc.KillAllUserSessions(r.Context(), actor.Role, target, actor.UserID); err != nil {
		writeAdminDomainError(w, err)
		return
	}
	WriteSuccess(w, map[string]string{"status": "KILLED"})
}

// ── helpers ──────────────────────────────────────────────────────────────────

// writeAdminDomainError dịch lỗi tầng service sang HTTP.
//
// So khớp theo **chuỗi**, không `errors.Is`: mỗi adapter sở hữu sentinel
// "not found" riêng (`inmemory.ErrBranchNotFound` vs `postgres.errBranchNotFound`)
// nên `errors.Is` không bắt được xuyên adapter. Đây cũng là convention đang
// dùng ở `writeGroupDomainError` — giữ một cách so khớp cho cả phân hệ.
//
// 403 tách riêng khỏi 400/404/409 để `TC_BO_RBAC_01` (chặn quyền trái phép)
// bắt được; default là 500 + trace_id thay vì 400 để không dánh nhãn "input sai"
// cho lỗi hệ thống.
func writeAdminDomainError(w http.ResponseWriter, err error) {
	msg := err.Error()
	switch {
	case errors.Is(err, system_admin.ErrUnauthorized):
		WriteError(w, http.StatusForbidden, ErrCodeAdminForbidden, msg)
	case errors.Is(err, system_admin.ErrMakerCheckerSame):
		// SoD maker≠checker là vi phạm quyền, không phải lỗi dữ liệu ⇒ 403.
		// Không gộp vào 422 vì UI cần phân biệt "bạn không đủ quyền" với
		// "trạng thái không cho phép".
		WriteError(w, http.StatusForbidden, ErrCodeAdminForbidden, msg)
	case strings.Contains(msg, "not found"):
		WriteError(w, http.StatusNotFound, ErrCodeAdminNotFound, msg)
	case errors.Is(err, system_admin.ErrBranchAlreadyExists):
		WriteError(w, http.StatusConflict, ErrCodeAdminConflict, msg)
	default:
		WriteError(w, http.StatusInternalServerError, CodeInternalError,
			"lỗi nội bộ, vui lòng báo lại mã trace_id")
	}
}

func defaultString(v, def string) string {
	if strings.TrimSpace(v) == "" {
		return def
	}
	return v
}

// validateISODate chỉ nhận đúng `YYYY-MM-DD`.
//
// Cần ở BIÊN vì hành vi nếu thiếu sẽ LỆCH theo backend: adapter PG parse
// `calendar_date` và trả lỗi, còn RAM nhận bất kỳ chuỗi nào ⇒ cùng một request
// cho kết quả khác nhau tuỳ chạy PostgreSQL hay in-memory. Chặn ở đây giữ
// hành vi nhất quán và trả 400 rõ ràng.
func validateISODate(s string) error {
	_, err := time.Parse("2006-01-02", s)
	return err
}
