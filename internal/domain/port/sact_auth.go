package port

import (
	"context"
	"time"

	"github.com/shopspring/decimal"
)

// ---------------------------------------------------------------------------
// 07-35 — Port xác thực SACT live (Login as SACT).
//
// Hợp đồng decode từ station `sact.service.ts` (`authenticate`/`refreshToken`/
// `getUserInfo`) + `api-trafer-to-sact.md` §1.2.
// Live-only: KHÔNG có đường demo (`/demotoken`, prefix DEMO/CA bị từ chối).
// ---------------------------------------------------------------------------

// SACTTokens là kết quả OAuth password grant `/sso/oauth/token`.
type SACTTokens struct {
	AccessToken  string
	RefreshToken string
	// ExpiresAt đã cộng `expires_in` (SACT trả 86400) — adaptor tính, không để
	// caller tự cộng (cộng sai là token "sống" quá hạn hoặc chết sớm).
	ExpiresAt time.Time
	IsDemo    bool
}

// SACTUserInfo là `userinfo` từ `GET /trade/user/info` (field cần thiết).
type SACTUserInfo struct {
	Username  string
	Fullname  string
	CustodyCD string
	Role      string
}

// SACTAuthError là lỗi nghiệp vụ SACT trả HTTP 200 + `{s:"error", ec, em}`
// (không phải lỗi HTTP — caller phải giữ nguyên `em` cho client).
type SACTAuthError struct {
	EC int
	EM string
}

func (e *SACTAuthError) Error() string { return e.EM }

// SACTAuthPort là driven port gọi SACT Gateway (xác thực + refresh + số dư).
type SACTAuthPort interface {
	// Login xác thực password grant, trả token + userinfo. Sai credential SACT
	// ⇒ `*SACTAuthError` (để handler giữ message gốc cho client).
	// Password chỉ sống trong call này — adaptor KHÔNG được log/persist nó.
	Login(ctx context.Context, username, password string) (*SACTTokens, *SACTUserInfo, error)
	// Refresh đổi refresh_token lấy cặp token mới (lazy-refresh khi dùng).
	Refresh(ctx context.Context, refreshToken, username string) (*SACTTokens, error)
	// TradeAccountID trả id tiểu khoản SACT (ưu tiên NANO, fallback phần tử đầu,
	// cuối cùng là username — đúng thứ tự station bước 2).
	TradeAccountID(ctx context.Context, token, username string) string
	// AssetBalance trả sức mua VND (`nav`, fallback `tv_cash_mxv`/`vecolamt_mxv`,
	// rồi `availableTrade.pp` — đúng thứ tự station bước 3). `ok=false` khi SACT
	// không trả được (caller giữ snapshot cũ, KHÔNG ghi đè Zero — Zero thật và
	// Zero vì rớt mạng phải phân biệt được).
	AssetBalance(ctx context.Context, token, username, accountID string) (decimal.Decimal, bool)
}
