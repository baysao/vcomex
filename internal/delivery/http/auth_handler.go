package http

// ==============================================================================
// 09-18 — REST đăng nhập Backoffice (EPC-06).
//
// Endpoint duy nhất: POST /api/v1/backoffice/auth/login {username, password}
// → verify bcrypt + status ACTIVE qua PermissionService.Authenticate → cấp
// token phiên (xem internal/infrastructure/security/auth_token.go).
//
// Mọi response đi qua envelope.go (§1.3). Mã lỗi ERR_AUTH_* — KHÔNG tái dùng
// ERR_USER_* để client phân biệt đăng nhập với quản trị user. Sai credentials
// luôn ra 401 message chung (chống user enumeration), kể cả khi user không
// tồn tại.
// ==============================================================================

import (
	"log"
	"net/http"
	"strings"
	"time"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/security"
	"fcom-trading-platform/internal/usecase/permission"
)

// Mã lỗi nghiệp vụ theo convention ERR_<MIỀN>_NNN.
const (
	// ErrCodeAuthValidation — thiếu/sai định dạng đầu vào. → 400
	ErrCodeAuthValidation = "ERR_AUTH_001"
	// ErrCodeAuthInvalidCredentials — sai username hoặc password (message
	// chung, không phân biệt hai trường hợp). → 401
	ErrCodeAuthInvalidCredentials = "ERR_AUTH_002"
	// ErrCodeAuthForbidden — đúng password nhưng tài khoản không ACTIVE. → 403
	ErrCodeAuthForbidden = "ERR_AUTH_003"
)

// defaultLoginTTL là thời hạn token đăng nhập Backoffice (nội bộ, ca làm việc).
const defaultLoginTTL = 8 * time.Hour

// AuthHandler phục vụ endpoint đăng nhập Backoffice.
type AuthHandler struct {
	svc    *permission.PermissionService
	issuer *security.TokenIssuer
	ttl    time.Duration
}

// NewAuthHandler khởi tạo handler với service + token issuer đã cấu hình.
func NewAuthHandler(svc *permission.PermissionService, issuer *security.TokenIssuer, ttl time.Duration) *AuthHandler {
	if ttl <= 0 {
		ttl = defaultLoginTTL
	}
	return &AuthHandler{svc: svc, issuer: issuer, ttl: ttl}
}

// Register gắn route auth vào mux. Route này PUBLIC — middleware xác thực
// trong main.go phải loại trừ prefix /api/v1/backoffice/auth/.
func (h *AuthHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/backoffice/auth/login", h.Login)
}

// --- DTO --------------------------------------------------------------------

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type loginResponse struct {
	User      *entity.BackofficeUser `json:"user"`
	Token     string                 `json:"token"`
	ExpiresAt time.Time              `json:"expires_at"`
}

// --- Handler ------------------------------------------------------------------

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.Username) == "" || req.Password == "" {
		WriteError(w, http.StatusBadRequest, ErrCodeAuthValidation, "username và password là bắt buộc")
		return
	}
	user, err := h.svc.Authenticate(r.Context(), strings.TrimSpace(req.Username), req.Password)
	if err != nil {
		writeAuthDomainError(w, err)
		return
	}
	token, expiresAt, err := h.issuer.Issue(user.ID, user.Role, h.ttl)
	if err != nil {
		log.Printf("[auth-api] issue token: %v", err)
		WriteError(w, http.StatusInternalServerError, CodeInternalError,
			"lỗi nội bộ, vui lòng báo lại mã trace_id")
		return
	}
	WriteSuccess(w, &loginResponse{User: user, Token: token, ExpiresAt: expiresAt})
}

// writeAuthDomainError phân loại lỗi service → mã HTTP. Message sai credentials
// giữ nguyên văn chung chung để chống enumeration.
func writeAuthDomainError(w http.ResponseWriter, err error) {
	msg := err.Error()
	switch {
	case strings.Contains(msg, "invalid request"):
		WriteError(w, http.StatusBadRequest, ErrCodeAuthValidation, msg)
	case strings.Contains(msg, "invalid username or password"):
		WriteError(w, http.StatusUnauthorized, ErrCodeAuthInvalidCredentials, msg)
	case strings.Contains(msg, "not ACTIVE"):
		WriteError(w, http.StatusForbidden, ErrCodeAuthForbidden, msg)
	default:
		WriteError(w, http.StatusInternalServerError, CodeInternalError,
			"lỗi nội bộ, vui lòng báo lại mã trace_id")
	}
}
