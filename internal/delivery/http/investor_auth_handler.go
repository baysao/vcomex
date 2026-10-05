package http

// ==============================================================================
// 07-14 — REST đăng nhập nhà đầu tư (khách hàng).
//
// Endpoint duy nhất: POST /api/v1/trading/auth/login {username, password}
// → verify bcrypt + status ACTIVE qua bảng `users` → cấp token phiên bằng cùng
// `security.TokenIssuer` với Phase 09.
//
// KHÁC BIỆT với AuthHandler (09-18, Backoffice) — đọc kỹ trước khi gộp:
//   - Bảng khác: `users` (khách hàng) vs `backoffice_users` (nhân sự nội bộ).
//   - Role trong token khác: investor là "INVESTOR", không phải ADMIN/CHECKER/MAKER.
//     Hai quần thể có thể kiểm tra `role` để phân biệt, vì middleware hiện chỉ
//     kiểm token hợp lệ chứ không kiểm role (xem cảnh báo ở Register bên dưới).
//   - `failed_login_count` của investor tăng/reset ở ĐÂY (bảng `users`), không
//     động tới bảng nào của nhân sự.
// Mọi response đi qua envelope.go (§1.3).
// ==============================================================================

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/security"
	"fcom-trading-platform/internal/usecase/permission"
)

// InvestorRoleClaim là `role` trong token của khách hàng.
//
// Cố ý KHÔNG bắt đầu bằng `ROLE_`: `entity.UserRole*` ("ADMIN"… ) là từ vựng của
// token, `security.Role*` ("ROLE_ADMIN"…) là từ vựng của RBACGuard — đã từng
// lẫn nhau gây 403 toàn bộ UI ở 09-25 §3.2. "INVESTOR" không trùng cả hai,
// nên không bị nhầm thành vai nội bộ nào khi middleware kiểm tra.
const InvestorRoleClaim = "INVESTOR"

// Mã lỗi nghiệp vụ: tiền tố ERR_INVESTOR_* — KHÔNG tái dùng ERR_AUTH_* của
// Backoffice để client phân biệt hai cổng đăng nhập.
const (
	// ErrCodeInvestorValidation — thiếu/sai định dạng đầu vào. → 400
	ErrCodeInvestorValidation = "ERR_INVESTOR_001"
	// ErrCodeInvestorInvalidCredentials — sai username hoặc password (message
	// chung, không phân biệt hai trường hợp — chống enumeration). → 401
	ErrCodeInvestorInvalidCredentials = "ERR_INVESTOR_002"
	// ErrCodeInvestorForbidden — đúng password nhưng tài khoản không ACTIVE. → 403
	ErrCodeInvestorForbidden = "ERR_INVESTOR_003"
)

// defaultInvestorLoginTTL là thời hạn token đăng nhập khách hàng (phiên giao dịch).
const defaultInvestorLoginTTL = 8 * time.Hour

// InvestorUserStore là 3 thao tác tối thiểu cần cho đăng nhập (tránh import vòng:
// định nghĩa tại nơi dùng, theo đúng cách RevocationStore của AuthHandler).
type InvestorUserStore interface {
	GetByUsername(ctx context.Context, username string) (*entity.User, error)
	TouchFailedLogin(ctx context.Context, userID int64) (int, error)
	ResetFailedLogin(ctx context.Context, userID int64) error
}

// InvestorAuthHandler phục vụ endpoint đăng nhập nhà đầu tư.
type InvestorAuthHandler struct {
	store  InvestorUserStore
	hasher permission.BcryptPasswordHasher
	issuer *security.TokenIssuer
	ttl    time.Duration
}

// NewInvestorAuthHandler khởi tạo handler với store user + hasher + issuer.
func NewInvestorAuthHandler(store InvestorUserStore, hasher permission.BcryptPasswordHasher, issuer *security.TokenIssuer, ttl time.Duration) *InvestorAuthHandler {
	if ttl <= 0 {
		ttl = defaultInvestorLoginTTL
	}
	return &InvestorAuthHandler{store: store, hasher: hasher, issuer: issuer, ttl: ttl}
}

// Register gắn route vào mux. Route này PUBLIC — middleware chỉ bảo vệ prefix
// `/api/v1/backoffice/*`, còn `/api/v1/trading/*` đi thẳng (đăng nhập phải mở).
//
// CẢNH BÁO ĐỂ LẠI CHO 07-15: `requireBackofficeAuth` hiện kiểm token HỢP LỆ chứ
// không kiểm `role` trong token. Token investor ("INVESTOR") hôm nay không gọi
// được gì thêm vì mọi route trading khác đều public-đọc, nhưng khi 07-15 mở
// route ghi thì phải kiểm role ở service (RBACGuard đã có) — không được tin
// middleware đã chặn.
func (h *InvestorAuthHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/trading/auth/login", h.Login)
}

// --- DTO --------------------------------------------------------------------

type investorLoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type investorLoginResponse struct {
	User      *entity.User `json:"user"`
	Token     string       `json:"token"`
	ExpiresAt time.Time    `json:"expires_at"`
}

// --- Handler ------------------------------------------------------------------

func (h *InvestorAuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req investorLoginRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.Username) == "" || req.Password == "" {
		WriteError(w, http.StatusBadRequest, ErrCodeInvestorValidation, "username và password là bắt buộc")
		return
	}

	user, err := h.store.GetByUsername(r.Context(), strings.TrimSpace(req.Username))
	if err != nil {
		// Cố ý che: không tồn tại và sai mật khẩu ra cùng một lỗi.
		WriteError(w, http.StatusUnauthorized, ErrCodeInvestorInvalidCredentials, "sai tên đăng nhập hoặc mật khẩu")
		return
	}

	ok, err := h.hasher.VerifyPassword(r.Context(), user.PasswordHash, req.Password)
	if err != nil {
		log.Printf("[investor-auth] verify error: %v", err)
		WriteError(w, http.StatusInternalServerError, CodeInternalError,
			"lỗi nội bộ, vui lòng báo lại mã trace_id")
		return
	}
	if !ok {
		if n, cntErr := h.store.TouchFailedLogin(r.Context(), user.UserID); cntErr != nil {
			log.Printf("[investor-auth] touch failed login: %v", cntErr)
		} else {
			log.Printf("[investor-auth] sai mật khẩu (lần %d)", n)
		}
		WriteError(w, http.StatusUnauthorized, ErrCodeInvestorInvalidCredentials, "sai tên đăng nhập hoặc mật khẩu")
		return
	}

	// Đúng mật khẩu nhưng tài khoản không ACTIVE ⇒ 403, không cấp token.
	if user.Status != entity.StatusActive {
		WriteError(w, http.StatusForbidden, ErrCodeInvestorForbidden,
			fmt.Sprintf("tài khoản không ở trạng thái hoạt động (%s)", user.Status))
		return
	}
	if err := h.store.ResetFailedLogin(r.Context(), user.UserID); err != nil {
		log.Printf("[investor-auth] reset failed login: %v", err)
	}

	token, expiresAt, err := h.issuer.Issue(strconv.FormatInt(user.UserID, 10), InvestorRoleClaim, h.ttl)
	if err != nil {
		log.Printf("[investor-auth] issue token: %v", err)
		WriteError(w, http.StatusInternalServerError, CodeInternalError,
			"lỗi nội bộ, vui lòng báo lại mã trace_id")
		return
	}
	// `entity.User.PasswordHash` và `TwoFactorSecret` đã gắn `json:"-"` nên không
	// bao giờ lọt ra response — kiểm tra bằng test (09-22 đã bắt kiểu rò này 1 lần
	// với `call_pin`).
	WriteSuccess(w, &investorLoginResponse{User: user, Token: token, ExpiresAt: expiresAt})
}
