package http

// ==============================================================================
// 09-13 — REST Backoffice cho quản trị người dùng (permissions/users)
//
// Frontend `permissions/users/page.tsx` đã có CRUD modal + gán nhóm chip
// multi-select trên mock `INITIAL_USERS`; handler này là backend thật cho
// trang đó. Mọi response đi qua `envelope.go` (§1.3: code/message/data/
// meta/timestamp/trace_id) — KHÔNG tự chế envelope.
//
// Tái dùng helper của `loan_handler.go` (cùng package): `decodeBody`,
// `badRequest`, `notFound`, `actorFrom`, `parsePaging`, `defaultPageSize`.
// Phân trang là khái niệm VẬN CHUYỂN: service trả danh sách đã sắp xếp ổn
// định, handler cắt trang (pattern B của 14-06).
// ==============================================================================

import (
	"log"
	"net/http"
	"sort"
	"strings"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/usecase/permission"
)

// Mã lỗi nghiệp vụ theo convention `ERR_<MIỀN>_NNN` (giống loan_handler).
const (
	// ErrCodeUserValidation — đầu vào sai (thiếu field, role/status/email sai). → 400
	ErrCodeUserValidation = "ERR_USER_001"
	// ErrCodeUserNotFound — không tìm thấy user/group. → 404
	ErrCodeUserNotFound = "ERR_USER_002"
	// ErrCodeUserBusinessRule — vi phạm guard (tự khóa/tự xóa, xóa ADMIN cuối,
	// gán nhóm không ACTIVE). → 422
	ErrCodeUserBusinessRule = "ERR_USER_003"
)

// UserHandler phục vụ các endpoint Backoffice của quản trị người dùng.
type UserHandler struct {
	svc *permission.PermissionService
}

// NewUserHandler khởi tạo handler với PermissionService của phase 9.
func NewUserHandler(svc *permission.PermissionService) *UserHandler {
	return &UserHandler{svc: svc}
}

// Register gắn toàn bộ route users vào mux.
//
// Dùng pattern method+path của Go 1.22. Không có segment LITERAL cùng cấp với
// `{id}` ở đây (matrix/groups nằm DƯỚI `{id}` nên không tranh wildcard),
// nhưng vẫn đăng ký theo thứ tự cụ thể-trước để đọc ra ý đồ.
func (h *UserHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/backoffice/users", h.CreateUser)
	mux.HandleFunc("GET /api/v1/backoffice/users", h.ListUsers)
	mux.HandleFunc("GET /api/v1/backoffice/users/{id}", h.GetUser)
	mux.HandleFunc("PUT /api/v1/backoffice/users/{id}", h.UpdateUser)
	mux.HandleFunc("DELETE /api/v1/backoffice/users/{id}", h.DeleteUser)
	mux.HandleFunc("POST /api/v1/backoffice/users/{id}/groups", h.AssignGroups)
	mux.HandleFunc("DELETE /api/v1/backoffice/users/{id}/groups/{groupId}", h.RemoveGroup)
	mux.HandleFunc("GET /api/v1/backoffice/users/{id}/matrix", h.GetMatrix)
}

// --- DTO --------------------------------------------------------------------

// createUserRequest khớp field UserForm của frontend (gộp từ INITIAL_USERS).
type createUserRequest struct {
	Username    string `json:"username"`
	FullName    string `json:"full_name"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	Role        string `json:"role"`
	Status      string `json:"status"`
	StaffCode   string `json:"staff_code"`
	AccountCode string `json:"account_code"`
	Department  string `json:"department"`
	CCCD        string `json:"cccd"`
}

type updateUserRequest struct {
	FullName    string `json:"full_name"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	Role        string `json:"role"`
	Status      string `json:"status"`
	StaffCode   string `json:"staff_code"`
	AccountCode string `json:"account_code"`
	Department  string `json:"department"`
	CCCD        string `json:"cccd"`
}

type assignGroupsRequest struct {
	GroupIDs []string `json:"group_ids"`
}

// userResponse bọc entity kèm danh sách nhóm đang gán (chip multi-select của
// frontend đọc đúng 2 khối này).
type userResponse struct {
	User   *entity.BackofficeUser    `json:"user"`
	Groups []*entity.FunctionalGroup `json:"groups"`
}

// --- Handlers -----------------------------------------------------------------

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.Username) == "" || strings.TrimSpace(req.FullName) == "" || strings.TrimSpace(req.Email) == "" {
		WriteError(w, http.StatusBadRequest, ErrCodeUserValidation, "username, full_name và email là bắt buộc")
		return
	}
	actor := actorFrom(r)
	u, err := h.svc.CreateUser(r.Context(), permission.CreateUserRequest{
		Username:    strings.TrimSpace(req.Username),
		FullName:    strings.TrimSpace(req.FullName),
		Email:       strings.TrimSpace(req.Email),
		Phone:       strings.TrimSpace(req.Phone),
		Role:        strings.TrimSpace(req.Role),
		Status:      strings.TrimSpace(req.Status),
		StaffCode:   strings.TrimSpace(req.StaffCode),
		AccountCode: strings.TrimSpace(req.AccountCode),
		Department:  strings.TrimSpace(req.Department),
		CCCD:        strings.TrimSpace(req.CCCD),
		CreatorID:   actor.UserID,
	})
	if err != nil {
		writeUserDomainError(w, err)
		return
	}
	WriteCreated(w, &userResponse{User: u, Groups: []*entity.FunctionalGroup{}})
}

func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	page, limit, ok := parsePaging(w, r)
	if !ok {
		return
	}
	// Lọc TRƯỚC khi cắt trang (giống status-filter của ListFacilities).
	role := strings.TrimSpace(r.URL.Query().Get("role"))
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	q := strings.TrimSpace(r.URL.Query().Get("q"))

	users, err := h.svc.ListUsers(r.Context())
	if err != nil {
		writeUserInternalError(w, r, err)
		return
	}
	filtered := users[:0:0]
	for _, u := range users {
		if role != "" && u.Role != role {
			continue
		}
		if status != "" && u.Status != status {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(u.Username+" "+u.FullName+" "+u.Email), strings.ToLower(q)) {
			continue
		}
		filtered = append(filtered, u)
	}
	// Thứ tự ổn định để phân trang không nhảy dòng giữa các lần gọi.
	sort.Slice(filtered, func(i, j int) bool { return filtered[i].Username < filtered[j].Username })

	total := len(filtered)
	start := (page - 1) * limit
	if start > total {
		start = total
	}
	end := start + limit
	if end > total {
		end = total
	}
	WritePaged(w, filtered[start:end], NewMeta(page, limit, total))
}

func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		badRequest(w, "thiếu id user trên đường dẫn")
		return
	}
	resp, err := h.loadUserResponse(r, id)
	if err != nil {
		writeUserDomainError(w, err)
		return
	}
	WriteSuccess(w, resp)
}

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		badRequest(w, "thiếu id user trên đường dẫn")
		return
	}
	var req updateUserRequest
	if !decodeBody(w, r, &req) {
		return
	}
	actor := actorFrom(r)
	u, err := h.svc.UpdateUser(r.Context(), permission.UpdateUserRequest{
		ID:          id,
		FullName:    strings.TrimSpace(req.FullName),
		Email:       strings.TrimSpace(req.Email),
		Phone:       strings.TrimSpace(req.Phone),
		Role:        strings.TrimSpace(req.Role),
		Status:      strings.TrimSpace(req.Status),
		StaffCode:   strings.TrimSpace(req.StaffCode),
		AccountCode: strings.TrimSpace(req.AccountCode),
		Department:  strings.TrimSpace(req.Department),
		CCCD:        strings.TrimSpace(req.CCCD),
		ActorID:     actor.UserID,
	})
	if err != nil {
		writeUserDomainError(w, err)
		return
	}
	groups, err := h.svc.GetUserFunctionalGroups(r.Context(), u.ID)
	if err != nil {
		writeUserInternalError(w, r, err)
		return
	}
	WriteSuccess(w, &userResponse{User: u, Groups: groups})
}

func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		badRequest(w, "thiếu id user trên đường dẫn")
		return
	}
	actor := actorFrom(r)
	if err := h.svc.DeleteUser(r.Context(), id, actor.UserID); err != nil {
		writeUserDomainError(w, err)
		return
	}
	WriteSuccess(w, map[string]string{"deleted_id": id})
}

func (h *UserHandler) AssignGroups(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		badRequest(w, "thiếu id user trên đường dẫn")
		return
	}
	var req assignGroupsRequest
	if !decodeBody(w, r, &req) {
		return
	}
	actor := actorFrom(r)
	if err := h.svc.AssignUserGroups(r.Context(), id, req.GroupIDs, actor.UserID); err != nil {
		writeUserDomainError(w, err)
		return
	}
	resp, err := h.loadUserResponse(r, id)
	if err != nil {
		writeUserDomainError(w, err)
		return
	}
	WriteSuccess(w, resp)
}

func (h *UserHandler) RemoveGroup(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	groupID := strings.TrimSpace(r.PathValue("groupId"))
	if id == "" || groupID == "" {
		badRequest(w, "thiếu id user hoặc groupId trên đường dẫn")
		return
	}
	groups, err := h.svc.GetUserFunctionalGroups(r.Context(), id)
	if err != nil {
		writeUserDomainError(w, err)
		return
	}
	keep := make([]string, 0, len(groups))
	found := false
	for _, g := range groups {
		if g.ID == groupID {
			found = true
			continue
		}
		keep = append(keep, g.ID)
	}
	if !found {
		WriteError(w, http.StatusNotFound, ErrCodeUserNotFound, "user không gán nhóm "+groupID)
		return
	}
	actor := actorFrom(r)
	if err := h.svc.AssignUserGroups(r.Context(), id, keep, actor.UserID); err != nil {
		writeUserDomainError(w, err)
		return
	}
	resp, err := h.loadUserResponse(r, id)
	if err != nil {
		writeUserDomainError(w, err)
		return
	}
	WriteSuccess(w, resp)
}

func (h *UserHandler) GetMatrix(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		badRequest(w, "thiếu id user trên đường dẫn")
		return
	}
	if _, err := h.svc.GetUser(r.Context(), id); err != nil {
		writeUserDomainError(w, err)
		return
	}
	matrix, err := h.svc.GetPermissionMatrix(r.Context(), "", id)
	if err != nil {
		writeUserDomainError(w, err)
		return
	}
	WriteSuccess(w, matrix)
}

// --- Helpers (riêng cho user) -------------------------------------------------

func (h *UserHandler) loadUserResponse(r *http.Request, id string) (*userResponse, error) {
	u, err := h.svc.GetUser(r.Context(), id)
	if err != nil {
		return nil, err
	}
	groups, err := h.svc.GetUserFunctionalGroups(r.Context(), id)
	if err != nil {
		return nil, err
	}
	return &userResponse{User: u, Groups: groups}, nil
}

// writeUserDomainError phân loại lỗi service → mã HTTP, KHÔNG để lộ chi tiết
// nội bộ. Chuỗi match theo message của service (không có sentinel errors).
func writeUserDomainError(w http.ResponseWriter, err error) {
	msg := err.Error()
	switch {
	case strings.Contains(msg, "not found"):
		WriteError(w, http.StatusNotFound, ErrCodeUserNotFound, msg)
	case strings.Contains(msg, "invalid request"),
		strings.Contains(msg, "invalid role"),
		strings.Contains(msg, "invalid status"),
		strings.Contains(msg, "invalid email"),
		strings.Contains(msg, "already exists"):
		WriteError(w, http.StatusBadRequest, ErrCodeUserValidation, msg)
	case strings.Contains(msg, "cannot "),
		strings.Contains(msg, "SoD"),
		strings.Contains(msg, "is not ACTIVE"):
		WriteError(w, http.StatusUnprocessableEntity, ErrCodeUserBusinessRule, msg)
	default:
		WriteError(w, http.StatusInternalServerError, CodeInternalError, "lỗi nội bộ, vui lòng báo lại mã trace_id")
	}
}

func writeUserInternalError(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("[user-api] internal error trace_id=%s user=%q: %v",
		TraceIDFrom(r), r.PathValue("id"), err)
	WriteError(w, http.StatusInternalServerError, CodeInternalError,
		"lỗi nội bộ, vui lòng báo lại mã trace_id")
}
