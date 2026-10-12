package port

import (
	"context"
	"errors"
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

// SACTOrderPort là driven port gọi SACT Gateway để đặt/hủy lệnh.
type SACTOrderPort interface {
	// PlaceOrder đặt lệnh qua SACT Gateway (4 bước: precheck → 2FA init → calc → place).
	// Trả về orderId và status từ SACT.
	PlaceOrder(ctx context.Context, accessToken, accountId string, req PlaceOrderRequest) (*PlaceOrderResponse, error)

	// CancelOrder hủy lệnh qua SACT Gateway.
	CancelOrder(ctx context.Context, accessToken, accountId, username, orderId, side, instrument string) error
}

// PlaceOrderRequest là request đặt lệnh theo SACT spec.
type PlaceOrderRequest struct {
	Username   string          // SACT username cho header `x-username` (không phải mã hàng)
	Instrument string          // Mã hợp đồng (ví dụ: CLE0632)
	Side       string          // BUY | SELL
	Type       string          // LIMIT | MARKET | STOP | STOPLIMIT
	Qty        int             // Số lượng
	LimitPrice decimal.Decimal // Bắt buộc cho LIMIT/STOPLIMIT
	StopPrice  decimal.Decimal // Bắt buộc cho STOP/STOPLIMIT
	TimeType   string          // T=Day, GTC, GTD, IOC, FOK
	ExpDate    string          // Bắt buộc cho GTD (YYYYMMDD)
	Code       string          // Client order ID (optional)
}

// PlaceOrderResponse là response từ SACT khi đặt lệnh thành công.
type PlaceOrderResponse struct {
	OrderId  string `json:"orderid"`
	Status   string `json:"status"`
	Side     string `json:"side"`
	Quantity int    `json:"quantity"`
	Price    string `json:"price"` // decimal string
}

// ErrSACTCredentialsNotFound — investor chưa login SACT (không có token persist).
// Handler map thành 401 "chưa login SACT", không phải 500.
var ErrSACTCredentialsNotFound = errors.New("sact credentials: not found")

// ErrSACTUnknownOutcome — gửi step-4 xong nhưng không rõ kết quả (timeout,
// reset, 5xx không body...). KHÔNG phải failed: cấm retry mù, chỉ resolve bằng
// query-before-retry (16-01 AC-3; venue query đầy đủ thuộc 16-03).
var ErrSACTUnknownOutcome = errors.New("sact: outcome unknown, do not blind-retry")

// SACTIdempotencyStore ghi nhận intent đặt lệnh TRƯỚC khi gửi step-4 (16-01
// AC-3). Cùng process: chặn double-submit khi timeout/retry. Cross-process:
// reconcile venue thuộc 16-03 (inquiry endpoints).
type SACTIdempotencyStore interface {
	// Reserve giữ code; trả false nếu code đã có (caller phải Lookup, không gửi lại).
	Reserve(ctx context.Context, code string) (bool, error)
	// Confirm chốt kết quả (thành công có orderID, reject có EC/EM).
	Confirm(ctx context.Context, code, orderID, status, price string, ec int, em string) error
	// Lookup đọc kết quả đã chốt; found=false ⇒ chưa có gì.
	Lookup(ctx context.Context, code string) (orderID, status, price string, ec int, em string, confirmed bool, found bool, err error)
}

// SACTCredentials là token SACT đã persist cho một investor (bảng `users`,
// 07-35 upsert lúc login-sact, 07-36 đọc lúc đặt lệnh).
type SACTCredentials struct {
	Username     string
	AccessToken  string
	RefreshToken string
	ExpiresAt    time.Time
	AccountID    string
}

// SACTOrderError là lỗi từ SACT Gateway (s="error", ec, em).
type SACTOrderError struct {
	EC int
	EM string
}

func (e *SACTOrderError) Error() string { return e.EM }
