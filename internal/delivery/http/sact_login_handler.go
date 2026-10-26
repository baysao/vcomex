// ==============================================================================
// 07-35 — REST "Login as SACT" cho nhà đầu tư.
//
// Endpoint: POST /api/v1/trading/auth/login-sact {username, password}
// → verify credential SACT live qua `port.SACTAuthPort.Login` → upsert dòng
// `users` theo username SACT → cấp token phiên INVESTOR bằng cùng
// `security.TokenIssuer` với 07-14.
//
// KHÁC BIỆT với InvestorAuthHandler (07-14):
//   - KHÔNG bcrypt, KHÔNG `failed_login_count` (mật khẩu SACT do SACT giữ;
//     sai ⇒ SACT từ chối, ta không đếm).
//   - Live-only: username DEMO*/CA* ⇒ 400 (adaptor cũng chặn — defence in depth).
//   - User SACT chưa từng login ⇒ tự tạo (upsert); đã có (kể cả tài khoản FCom
//     trùng username) ⇒ giữ `password_hash` cũ để login FCom vẫn sống.
// Mọi response đi qua envelope.go (§1.3).
// ==============================================================================

package http

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/security"
)

// SACTUserStore là 2 thao tác cần cho login-sact (định nghĩa tại nơi dùng,
// theo đúng cách InvestorUserStore của InvestorAuthHandler).
type SACTUserStore interface {
	GetByUsername(ctx context.Context, username string) (*entity.User, error)
	UpsertSACTUser(ctx context.Context, username, email, phone string) (*entity.User, error)
	UpsertSACTUserWithCredentials(ctx context.Context, username, email, phone, sactAccessToken, sactRefreshToken string, sactTokenExpiry time.Time, sactAccountID string) (*entity.User, error)
}

// SACTLoginHandler phục vụ endpoint login-sact.
type SACTLoginHandler struct {
	auth   port.SACTAuthPort
	store  SACTUserStore
	issuer *security.TokenIssuer
	ttl    time.Duration
}

// NewSACTLoginHandler khởi tạo handler login-sact.
func NewSACTLoginHandler(auth port.SACTAuthPort, store SACTUserStore, issuer *security.TokenIssuer, ttl time.Duration) *SACTLoginHandler {
	if ttl <= 0 {
		ttl = defaultInvestorLoginTTL
	}
	return &SACTLoginHandler{auth: auth, store: store, issuer: issuer, ttl: ttl}
}

// Register gắn route vào mux. Route PUBLIC như login FCom (đăng nhập phải mở).
func (h *SACTLoginHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/trading/auth/login-sact", h.Login)
}

// --- DTO --------------------------------------------------------------------

type sactLoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type sactLoginResponse struct {
	User      *entity.User `json:"user"`
	Token     string       `json:"token"`
	ExpiresAt time.Time    `json:"expires_at"`
}

// --- Handler ------------------------------------------------------------------

func (h *SACTLoginHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req sactLoginRequest
	if !decodeBody(w, r, &req) {
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	if req.Username == "" || req.Password == "" {
		WriteError(w, http.StatusBadRequest, ErrCodeInvestorValidation, "username và password là bắt buộc")
		return
	}

	// Password SACT chỉ sống trong call này — truyền thẳng cho adaptor rồi quên.
	// KHÔNG persist (bảng `users` không có cột password SACT), KHÔNG log,
	// KHÔNG đưa vào response hay error string.
	tokens, userInfo, err := h.auth.Login(r.Context(), req.Username, req.Password)
	if err != nil {
		var se *port.SACTAuthError
		if errors.As(err, &se) {
			// Lỗi nghiệp vụ SACT (sai credential / DEMO / message gốc `em`):
			// chống enumeration — sai user hay sai pass ra cùng 401 chung,
			// nhưng GIỮ message gốc SACT trong body để client hiển thị.
			// (adaptor đã chặn DEMO*/CA* bằng SACTAuthError ⇒ cũng 401 ở đây?
			// KHÔNG — demo là sai định dạng đầu vào, phải 400. Phân biệt bằng
			// message vì adaptor không có mã phân loại.)
			if strings.Contains(se.EM, "DEMO/CA") || strings.Contains(se.EM, "live") {
				WriteError(w, http.StatusBadRequest, ErrCodeInvestorValidation, se.EM)
				return
			}
			WriteError(w, http.StatusUnauthorized, ErrCodeInvestorInvalidCredentials, "sai tên đăng nhập hoặc mật khẩu SACT: "+se.EM)
			return
		}
		// Lỗi hạ tầng (net/timeout/body lạ) — không phải lỗi quyền.
		WriteError(w, http.StatusBadGateway, CodeInternalError, "không kết nối được SACT Gateway")
		return
	}
	// Token SACT không trả cho web (phiên FCom là token INVESTOR được cấp dưới
	// đây). Giữ lại để luồng lệnh thật sau này tái dùng mà không login lại —
	// hiện tại chưa persist (ngoài phạm vi plan này).
	// Persist SACT credentials cho luồng lệnh thật sau này (07-36).
	user, err := h.store.UpsertSACTUserWithCredentials(r.Context(), req.Username, "", "",
		tokens.AccessToken, tokens.RefreshToken, tokens.ExpiresAt, userInfo.CustodyCD)
	if err != nil {
		log.Printf("sact login: upsert failed user=%s err=%v", req.Username, err)
		WriteError(w, http.StatusInternalServerError, CodeInternalError,
			"lỗi nội bộ, vui lòng báo lại mã trace_id")
		return
	}
	if user.Status != entity.StatusActive {
		WriteError(w, http.StatusForbidden, ErrCodeInvestorForbidden,
			"tài khoản không ở trạng thái hoạt động ("+user.Status+")")
		return
	}

	token, expiresAt, err := h.issuer.Issue(strconv.FormatInt(user.UserID, 10), InvestorRoleClaim, h.ttl)
	if err != nil {
		log.Printf("sact login: issuer failed user=%d err=%v", user.UserID, err)
		WriteError(w, http.StatusInternalServerError, CodeInternalError,
			"lỗi nội bộ, vui lòng báo lại mã trace_id")
		return
	}
	WriteSuccess(w, &sactLoginResponse{User: user, Token: token, ExpiresAt: expiresAt})
}
