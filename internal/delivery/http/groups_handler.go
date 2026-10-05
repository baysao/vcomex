package http

// ==============================================================================
// 09-15 — REST Backoffice cho nhóm quyền chức năng (functional-groups)
//
// Frontend `permissions/functional-groups/page.tsx` (listing 5 cột, modal
// thêm/sửa/xóa, dual-list gán NSD, cây phân quyền) vẫn mock; handler này là
// backend thật để 09-16 nối vào. Mọi response qua `envelope.go` (§1.3).
//
// Tái dùng helper `loan_handler.go` (cùng package) và phân loại lỗi
// `writeUserDomainError` của `user_handler.go` (message đã phủ đủ
// "not found/invalid/cannot/SoD" cho cả hai miền).
// ==============================================================================

import (
	"net/http"
	"sort"
	"strings"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/usecase/permission"
)

// Mã lỗi nghiệp vụ theo convention `ERR_<MIỀN>_NNN` (giống user_handler).
const (
	// ErrCodeGroupValidation — đầu vào sai (thiếu code/name, enum sai). → 400
	ErrCodeGroupValidation = "ERR_GROUP_001"
	// ErrCodeGroupNotFound — không tìm thấy group/user. → 404
	ErrCodeGroupNotFound = "ERR_GROUP_002"
	// ErrCodeGroupBusinessRule — SoD, sai trạng thái, nhóm chưa ACTIVE. → 422
	ErrCodeGroupBusinessRule = "ERR_GROUP_003"
)

// GroupsHandler phục vụ các endpoint Backoffice của nhóm quyền chức năng.
type GroupsHandler struct {
	svc *permission.PermissionService
}

// NewGroupsHandler khởi tạo handler với PermissionService của phase 9.
func NewGroupsHandler(svc *permission.PermissionService) *GroupsHandler {
	return &GroupsHandler{svc: svc}
}

// Register gắn toàn bộ route groups vào mux.
//
// Prefix `/permission-groups` khác `/users` nên KHÔNG tranh wildcard `{id}`
// (không như `products` vs `{id}` ở loan). `ListGroups` dời từ user_handler
// sang đây để một-chủ (response shape giữ nguyên — xem test dời).
func (h *GroupsHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/backoffice/permission-groups", h.CreateGroup)
	mux.HandleFunc("GET /api/v1/backoffice/permission-groups", h.ListGroups)
	mux.HandleFunc("GET /api/v1/backoffice/permission-groups/{groupId}", h.GetGroup)
	mux.HandleFunc("PUT /api/v1/backoffice/permission-groups/{groupId}", h.UpdateGroup)
	mux.HandleFunc("DELETE /api/v1/backoffice/permission-groups/{groupId}", h.DeleteGroup)
	mux.HandleFunc("POST /api/v1/backoffice/permission-groups/{groupId}/approve", h.ApproveGroup)
	mux.HandleFunc("POST /api/v1/backoffice/permission-groups/{groupId}/reject", h.RejectGroup)
	mux.HandleFunc("GET /api/v1/backoffice/permission-groups/{groupId}/permissions", h.GetGroupPermissions)
	mux.HandleFunc("PUT /api/v1/backoffice/permission-groups/{groupId}/permissions", h.SetGroupPermissions)
	mux.HandleFunc("GET /api/v1/backoffice/permission-groups/{groupId}/users", h.GetGroupUsers)
	mux.HandleFunc("POST /api/v1/backoffice/permission-groups/{groupId}/users", h.AssignGroupUsers)

	// Careby (09-21) — prefix riêng `/careby-groups` vì bảng và vòng đời khác
	// hẳn `functional_groups` (careby_groups không có approved_at/rejected_at,
	// nên không có approve/reject maker-checker như nhóm chức năng).
	mux.HandleFunc("POST /api/v1/backoffice/careby-groups", h.CreateCarebyGroup)
	mux.HandleFunc("GET /api/v1/backoffice/careby-groups", h.ListCarebyGroups)
	mux.HandleFunc("GET /api/v1/backoffice/careby-groups/{groupId}", h.GetCarebyGroup)
	mux.HandleFunc("PUT /api/v1/backoffice/careby-groups/{groupId}", h.UpdateCarebyGroup)
	mux.HandleFunc("DELETE /api/v1/backoffice/careby-groups/{groupId}", h.DeleteCarebyGroup)
	mux.HandleFunc("GET /api/v1/backoffice/careby-groups/{groupId}/users", h.GetCarebyGroupUsers)
	mux.HandleFunc("POST /api/v1/backoffice/careby-groups/{groupId}/users", h.AssignCarebyGroupUsers)

	// Ma trận quyền (09-21): đọc theo user hoặc theo nhóm mà không phải đi qua
	// `/users/{id}`. Route cũ `GET /users/{id}/matrix` giữ nguyên cho client cũ.
	mux.HandleFunc("GET /api/v1/backoffice/permissions/matrix", h.GetPermissionMatrix)
}

// --- DTO --------------------------------------------------------------------

type createGroupRequest struct {
	GroupCode   string `json:"group_code"`
	GroupName   string `json:"group_name"`
	Description string `json:"description"`
}

type updateGroupRequest struct {
	GroupName   string `json:"group_name"`
	Description string `json:"description"`
}

// createCarebyGroupRequest và updateCarebyGroupRequest dùng chung shape với
// nhóm chức năng vì form của hai màn hình giống nhau.
type createCarebyGroupRequest struct {
	GroupCode   string `json:"group_code"`
	GroupName   string `json:"group_name"`
	Description string `json:"description"`
}

type updateCarebyGroupRequest struct {
	GroupName   string `json:"group_name"`
	Description string `json:"description"`
}

// --- Handlers -----------------------------------------------------------------

func (h *GroupsHandler) CreateGroup(w http.ResponseWriter, r *http.Request) {
	var req createGroupRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.GroupCode) == "" || strings.TrimSpace(req.GroupName) == "" {
		WriteError(w, http.StatusBadRequest, ErrCodeGroupValidation, "group_code và group_name là bắt buộc")
		return
	}
	actor := actorFrom(r)
	g, err := h.svc.CreateFunctionalGroup(r.Context(), permission.CreateFunctionalGroupRequest{
		GroupCode:   strings.TrimSpace(req.GroupCode),
		GroupName:   strings.TrimSpace(req.GroupName),
		Description: req.Description,
		MakerID:     actor.UserID,
	})
	if err != nil {
		writeGroupDomainError(w, err)
		return
	}
	WriteCreated(w, g)
}

func (h *GroupsHandler) ListGroups(w http.ResponseWriter, r *http.Request) {
	// Dời từ UserHandler.ListGroups (09-14) — shape giữ nguyên: mảng sắp xếp
	// theo code, không phân trang (danh mục nhỏ, client cache).
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	groups, err := h.svc.ListFunctionalGroups(r.Context())
	if err != nil {
		writeUserInternalError(w, r, err)
		return
	}
	if status != "" {
		kept := groups[:0:0]
		for _, g := range groups {
			if g.Status == status {
				kept = append(kept, g)
			}
		}
		groups = kept
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].GroupCode < groups[j].GroupCode })
	WriteSuccess(w, groups)
}

func (h *GroupsHandler) GetGroup(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("groupId"))
	if id == "" {
		badRequest(w, "thiếu groupId trên đường dẫn")
		return
	}
	g, err := h.svc.GetFunctionalGroup(r.Context(), id)
	if err != nil {
		writeGroupDomainError(w, err)
		return
	}
	WriteSuccess(w, g)
}

func (h *GroupsHandler) UpdateGroup(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("groupId"))
	if id == "" {
		badRequest(w, "thiếu groupId trên đường dẫn")
		return
	}
	var req updateGroupRequest
	if !decodeBody(w, r, &req) {
		return
	}
	g, err := h.svc.UpdateFunctionalGroup(r.Context(), id, req.GroupName, req.Description)
	if err != nil {
		writeGroupDomainError(w, err)
		return
	}
	WriteSuccess(w, g)
}

func (h *GroupsHandler) DeleteGroup(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("groupId"))
	if id == "" {
		badRequest(w, "thiếu groupId trên đường dẫn")
		return
	}
	if err := h.svc.DeleteFunctionalGroup(r.Context(), id); err != nil {
		writeGroupDomainError(w, err)
		return
	}
	WriteSuccess(w, map[string]string{"deleted_id": id})
}

func (h *GroupsHandler) ApproveGroup(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("groupId"))
	if id == "" {
		badRequest(w, "thiếu groupId trên đường dẫn")
		return
	}
	actor := actorFrom(r)
	if err := h.svc.ApproveFunctionalGroup(r.Context(), id, actor.UserID); err != nil {
		writeGroupDomainError(w, err)
		return
	}
	g, err := h.svc.GetFunctionalGroup(r.Context(), id)
	if err != nil {
		writeGroupDomainError(w, err)
		return
	}
	WriteSuccess(w, g)
}

func (h *GroupsHandler) RejectGroup(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("groupId"))
	if id == "" {
		badRequest(w, "thiếu groupId trên đường dẫn")
		return
	}
	actor := actorFrom(r)
	if err := h.svc.RejectFunctionalGroup(r.Context(), id, actor.UserID); err != nil {
		writeGroupDomainError(w, err)
		return
	}
	g, err := h.svc.GetFunctionalGroup(r.Context(), id)
	if err != nil {
		writeGroupDomainError(w, err)
		return
	}
	WriteSuccess(w, g)
}

type setPermissionsRequest struct {
	Permissions []permCell `json:"permissions"`
}

type permCell struct {
	FunctionCode string `json:"function_code"`
	Action       string `json:"action"`
	Allowed      bool   `json:"allowed"`
}

type assignGroupUsersRequest struct {
	UserIDs []string `json:"user_ids"`
}

func (h *GroupsHandler) GetGroupPermissions(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("groupId"))
	if id == "" {
		badRequest(w, "thiếu groupId trên đường dẫn")
		return
	}
	if _, err := h.svc.GetFunctionalGroup(r.Context(), id); err != nil {
		writeGroupDomainError(w, err)
		return
	}
	perms, err := h.svc.GetGroupPermissions(r.Context(), id)
	if err != nil {
		writeGroupDomainError(w, err)
		return
	}
	WriteSuccess(w, perms)
}

func (h *GroupsHandler) SetGroupPermissions(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("groupId"))
	if id == "" {
		badRequest(w, "thiếu groupId trên đường dẫn")
		return
	}
	var req setPermissionsRequest
	if !decodeBody(w, r, &req) {
		return
	}
	actor := actorFrom(r)
	cells := make([]entity.FunctionalPermission, 0, len(req.Permissions))
	for _, c := range req.Permissions {
		if !validFunctionCode(c.FunctionCode) || !validPermAction(c.Action) {
			WriteError(w, http.StatusBadRequest, ErrCodeGroupValidation,
				"function_code/action không hợp lệ: "+c.FunctionCode+"/"+c.Action)
			return
		}
		cells = append(cells, entity.FunctionalPermission{
			GroupID:      id,
			FunctionCode: c.FunctionCode,
			Action:       c.Action,
			Allowed:      c.Allowed,
		})
	}
	if err := h.svc.SetGroupPermissions(r.Context(), permission.SetGroupPermissionsRequest{
		GroupID:     id,
		Permissions: cells,
		AdminID:     actor.UserID,
	}); err != nil {
		writeGroupDomainError(w, err)
		return
	}
	WriteSuccess(w, map[string]int{"saved": len(cells)})
}

func (h *GroupsHandler) GetGroupUsers(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("groupId"))
	if id == "" {
		badRequest(w, "thiếu groupId trên đường dẫn")
		return
	}
	if _, err := h.svc.GetFunctionalGroup(r.Context(), id); err != nil {
		writeGroupDomainError(w, err)
		return
	}
	ids, err := h.svc.GetGroupUserIDs(r.Context(), id)
	if err != nil {
		writeGroupDomainError(w, err)
		return
	}
	WriteSuccess(w, ids)
}

func (h *GroupsHandler) AssignGroupUsers(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("groupId"))
	if id == "" {
		badRequest(w, "thiếu groupId trên đường dẫn")
		return
	}
	var req assignGroupUsersRequest
	if !decodeBody(w, r, &req) {
		return
	}
	actor := actorFrom(r)
	if err := h.svc.AssignUsersToGroup(r.Context(), id, req.UserIDs, actor.UserID); err != nil {
		writeGroupDomainError(w, err)
		return
	}
	ids, err := h.svc.GetGroupUserIDs(r.Context(), id)
	if err != nil {
		writeGroupDomainError(w, err)
		return
	}
	WriteSuccess(w, ids)
}

// --- Careby groups (09-21) ------------------------------------------------------

func (h *GroupsHandler) CreateCarebyGroup(w http.ResponseWriter, r *http.Request) {
	var req createCarebyGroupRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.GroupCode) == "" || strings.TrimSpace(req.GroupName) == "" {
		WriteError(w, http.StatusBadRequest, ErrCodeGroupValidation, "group_code và group_name là bắt buộc")
		return
	}
	g, err := h.svc.CreateCarebyGroup(r.Context(), permission.CreateCarebyGroupRequest{
		GroupCode:   strings.TrimSpace(req.GroupCode),
		GroupName:   strings.TrimSpace(req.GroupName),
		Description: req.Description,
		MakerID:     actorFrom(r).UserID,
	})
	if err != nil {
		writeGroupDomainError(w, err)
		return
	}
	WriteCreated(w, g)
}

func (h *GroupsHandler) ListCarebyGroups(w http.ResponseWriter, r *http.Request) {
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	groups, err := h.svc.ListCarebyGroups(r.Context())
	if err != nil {
		writeUserInternalError(w, r, err)
		return
	}
	if status != "" {
		kept := groups[:0:0]
		for _, g := range groups {
			if g.Status == status {
				kept = append(kept, g)
			}
		}
		groups = kept
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].GroupCode < groups[j].GroupCode })
	WriteSuccess(w, groups)
}

func (h *GroupsHandler) GetCarebyGroup(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("groupId"))
	if id == "" {
		badRequest(w, "thiếu groupId trên đường dẫn")
		return
	}
	g, err := h.svc.GetCarebyGroup(r.Context(), id)
	if err != nil {
		writeGroupDomainError(w, err)
		return
	}
	WriteSuccess(w, g)
}

func (h *GroupsHandler) UpdateCarebyGroup(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("groupId"))
	if id == "" {
		badRequest(w, "thiếu groupId trên đường dẫn")
		return
	}
	var req updateCarebyGroupRequest
	if !decodeBody(w, r, &req) {
		return
	}
	g, err := h.svc.UpdateCarebyGroup(r.Context(), id, req.GroupName, req.Description)
	if err != nil {
		writeGroupDomainError(w, err)
		return
	}
	WriteSuccess(w, g)
}

func (h *GroupsHandler) DeleteCarebyGroup(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("groupId"))
	if id == "" {
		badRequest(w, "thiếu groupId trên đường dẫn")
		return
	}
	if err := h.svc.DeleteCarebyGroup(r.Context(), id); err != nil {
		writeGroupDomainError(w, err)
		return
	}
	WriteSuccess(w, nil)
}

// GetCarebyGroupUsers trả về user nào đang thuộc nhóm careby.
func (h *GroupsHandler) GetCarebyGroupUsers(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("groupId"))
	if id == "" {
		badRequest(w, "thiếu groupId trên đường dẫn")
		return
	}
	if _, err := h.svc.GetCarebyGroup(r.Context(), id); err != nil {
		writeGroupDomainError(w, err)
		return
	}
	ids, err := h.svc.GetCarebyGroupUserIDs(r.Context(), id)
	if err != nil {
		writeGroupDomainError(w, err)
		return
	}
	WriteSuccess(w, ids)
}

// AssignCarebyGroupUsers gán user vào nhóm rồi trả lại danh sách đã cập nhật,
// đúng hợp đồng của AssignGroupUsers để client không phải gọi thêm một vòng.
func (h *GroupsHandler) AssignCarebyGroupUsers(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("groupId"))
	if id == "" {
		badRequest(w, "thiếu groupId trên đường dẫn")
		return
	}
	var req assignGroupUsersRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if err := h.svc.AssignUsersToCarebyGroup(r.Context(), id, req.UserIDs, actorFrom(r).UserID); err != nil {
		writeGroupDomainError(w, err)
		return
	}
	ids, err := h.svc.GetCarebyGroupUserIDs(r.Context(), id)
	if err != nil {
		writeGroupDomainError(w, err)
		return
	}
	WriteSuccess(w, ids)
}

// GetPermissionMatrix phục vụ `GET /permissions/matrix?user_id=..` hoặc
// `?group_id=..`. Khi truyền cả hai thì user thắng, đúng thứ tự ưu tiên của
// repo (và của RAM trước đó) để hai backend cho cùng một ma trận.
func (h *GroupsHandler) GetPermissionMatrix(w http.ResponseWriter, r *http.Request) {
	userID := strings.TrimSpace(r.URL.Query().Get("user_id"))
	groupID := strings.TrimSpace(r.URL.Query().Get("group_id"))
	if userID == "" && groupID == "" {
		WriteError(w, http.StatusBadRequest, ErrCodeGroupValidation, "cần user_id hoặc group_id")
		return
	}
	matrix, err := h.svc.GetPermissionMatrix(r.Context(), groupID, userID)
	if err != nil {
		writeGroupDomainError(w, err)
		return
	}
	WriteSuccess(w, matrix)
}

// --- Helpers (riêng cho group) ------------------------------------------------// validFunctionCode kiểm tra function_code thuộc enum entity (7 chức năng).
func validFunctionCode(code string) bool {
	switch code {
	case entity.FuncCustomerMgmt, entity.FuncCashMgmt, entity.FuncOrderMgmt,
		entity.FuncRiskMgmt, entity.FuncAdmin, entity.FuncReconciliation,
		entity.FuncSystem:
		return true
	}
	return false
}

// validPermAction kiểm tra action thuộc enum entity (7 thao tác).
func validPermAction(action string) bool {
	switch action {
	case entity.PermActionView, entity.PermActionCreate, entity.PermActionEdit,
		entity.PermActionDelete, entity.PermActionApprove, entity.PermActionReject,
		entity.PermActionExport:
		return true
	}
	return false
}

// writeGroupDomainError phân loại lỗi service → mã HTTP. Dùng bộ mã ERR_GROUP_*
// (không tái dùng ERR_USER_* để client tra cứu đúng miền).
func writeGroupDomainError(w http.ResponseWriter, err error) {
	msg := err.Error()
	switch {
	case strings.Contains(msg, "not found"):
		WriteError(w, http.StatusNotFound, ErrCodeGroupNotFound, msg)
	case strings.Contains(msg, "invalid request"),
		strings.Contains(msg, "already exists"):
		WriteError(w, http.StatusBadRequest, ErrCodeGroupValidation, msg)
	case strings.Contains(msg, "cannot "),
		strings.Contains(msg, "SoD"),
		strings.Contains(msg, "checker_id"),
		strings.Contains(msg, "is not ACTIVE"):
		WriteError(w, http.StatusUnprocessableEntity, ErrCodeGroupBusinessRule, msg)
	default:
		WriteError(w, http.StatusInternalServerError, CodeInternalError, "lỗi nội bộ, vui lòng báo lại mã trace_id")
	}
}
