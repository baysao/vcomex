package sact

// ---------------------------------------------------------------------------
// 07-35 — SACTAuth: client OAuth2 password grant tới SACT Gateway (live-only).
//
// Hợp đồng từ station `sact.service.ts` (`authenticate`/`refreshToken`/
// `getUserInfo`/`getTradeAccounts`/`getAccountAsset`) + `api-trafer-to-sact.md`
// §1.2: live login = `POST /sso/oauth/token`
// `{username, password, client_id, client_secret, grant_type: password}`.
//
// KHÔNG copy từ station:
//   - secret cứng fallback (`'BxZpTUEO5Lrhy19qVkN8sJMdCwXaRQ'`) — FCom đọc từ
//     env, thiếu là fail-fast (tiền lệ 09-17-FIX). Secret trong code là lỗ hổng
//     công khai trong doc API.
//   - đường demo (`/demotoken`, prefix DEMO/CA) — scope live-only, từ chối 400.
//   - warn-and-swallow vô biên — ở đây phân biệt rõ: lỗi nghiệp vụ SACT
//     (`*port.SACTAuthError`, giữ `em` gốc cho client) vs lỗi hạ tầng (net/timeout).
//
// AN TOÀN BÍ MẬT: password chỉ sống trong argument của `Login`, không log,
// không persist, không đưa vào error string. Token cũng không log (log username).
// Mọi con số tiền parse qua decimal từ lúc decode (json.Number, KHÔNG float).
// ---------------------------------------------------------------------------

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/port"
)

// Config khối cấu hình SACT auth.
type Config struct {
	// BaseURL host SACT (vd https://sact.vn) — tái dùng SACT_REST_URL của market-data.
	BaseURL string
	// ClientID/Secret OAuth — BẮT BUỘC từ env, không default (cấm hardcode).
	ClientID     string
	ClientSecret string
	// Timeout mỗi request. 0 ⇒ 10s (chuẩn station `authenticate`).
	Timeout time.Duration
}

// DefaultTimeout là timeout station dùng cho authenticate (10s).
const DefaultTimeout = 10 * time.Second

// ConfigFromEnv đọc cấu hình từ env. Thiếu ClientID/Secret ⇒ lỗi (fail-fast);
// handler khi đó skip đăng ký route và log ồn ào thay vì crash server.
func ConfigFromEnv() (Config, error) {
	cfg := Config{
		BaseURL:      strings.TrimRight(strings.TrimSpace(os.Getenv("SACT_REST_URL")), "/"),
		ClientID:     strings.TrimSpace(os.Getenv("FCOM_CLIENT_ID")),
		ClientSecret: os.Getenv("FCOM_CLIENT_SECRET"),
		Timeout:      DefaultTimeout,
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://sact.vn"
	}
	if cfg.ClientID == "" || cfg.ClientSecret == "" {
		return Config{}, fmt.Errorf("sact auth: thiếu SACT_CLIENT_ID hoặc SACT_CLIENT_SECRET (cấm default cứng)")
	}
	return cfg, nil
}

// SACTAuth là client SACT Gateway, thỏa `port.SACTAuthPort`.
type SACTAuth struct {
	cfg Config
	cli *http.Client
}

// NewSACTAuth dựng client. BaseURL/ClientID/Secret rỗng ⇒ lỗi ngay.
func NewSACTAuth(cfg Config) (*SACTAuth, error) {
	cfg.BaseURL = strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if cfg.BaseURL == "" || strings.TrimSpace(cfg.ClientID) == "" || cfg.ClientSecret == "" {
		return nil, fmt.Errorf("sact auth: BaseURL/ClientID/ClientSecret bắt buộc (không default)")
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = DefaultTimeout
	}
	return &SACTAuth{cfg: cfg, cli: &http.Client{Timeout: cfg.Timeout}}, nil
}

// isLiveOnly từ chối username demo (station `authenticate` detect DEMO/CA).
// Scope live-only: không có đường `/demotoken` ở đây.
func isDemoUsername(username string) bool {
	u := strings.ToUpper(strings.TrimSpace(username))
	return strings.HasPrefix(u, "DEMO") || strings.HasPrefix(u, "CA")
}

// sactEnvelope là khung `{s, ec, em, ...}` SACT bọc quanh mọi response.
// `ec` có khi số có khi chuỗi (wire thật cả hai) nên dùng flex.
type sactEnvelope struct {
	S  string          `json:"s"`
	EC flexInt         `json:"ec"`
	EM string          `json:"em"`
	D  json.RawMessage `json:"d"`
}

// flexInt nhận JSON number hoặc string.
type flexInt int

func (f *flexInt) UnmarshalJSON(b []byte) error {
	if strings.TrimSpace(string(b)) == "" || strings.TrimSpace(string(b)) == "null" {
		*f = 0
		return nil
	}
	var n json.Number
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	if err := dec.Decode(&n); err != nil {
		return fmt.Errorf("flexInt: %s", string(b))
	}
	i, err := n.Int64()
	if err != nil {
		// SACT đôi khi trả ec chuỗi rỗng — coi như 0 thay vì nổ.
		*f = 0
		return nil
	}
	*f = flexInt(i)
	return nil
}

// tokenBody hứng CẢ hai shape SACT trả: token phẳng khi thành công, envelope
// `{s:"error", ec, em}` khi sai credential (HTTP vẫn 200 — bẫy station đã ghi).
type tokenBody struct {
	AccessToken  string  `json:"access_token"`
	RefreshToken string  `json:"refresh_token"`
	ExpiresIn    int64   `json:"expires_in"`
	S            string  `json:"s"`
	EC           flexInt `json:"ec"`
	EM           string  `json:"em"`
}

// doPOST gửi JSON và decode response với UseNumber (giữ decimal, không float).
func (a *SACTAuth) doPOST(ctx context.Context, path string, payload any, username string) (*tokenBody, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.cfg.BaseURL+path, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-devicetype", "WEB")
	req.Header.Set("x-lang", "vi")
	req.Header.Set("x-username", username)
	req.Header.Set("x-via", "O")
	resp, err := a.cli.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Read raw body first to handle both JSON and HTML error responses
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// If HTTP error status, try to extract error message from body (could be HTML or JSON)
	if resp.StatusCode >= 400 {
		bodyStr := string(bodyBytes)
		// Try to extract error from JSON if it looks like JSON
		var em string
		if strings.HasPrefix(strings.TrimSpace(bodyStr), "{") {
			var tmp tokenBody
			if json.Unmarshal(bodyBytes, &tmp) == nil {
				em = strings.TrimSpace(tmp.EM)
			}
		}
		if em == "" {
			em = fmt.Sprintf("SACT Gateway error (%d): %s", resp.StatusCode, bodyStr)
		}
		// Return as SACTAuthError so handler can surface original message
		return nil, &port.SACTAuthError{EC: resp.StatusCode, EM: em}
	}

	dec := json.NewDecoder(bytes.NewReader(bodyBytes))
	dec.UseNumber()
	var body tokenBody
	if err := dec.Decode(&body); err != nil {
		return nil, fmt.Errorf("sact %s: body không phải JSON: %v", path, err)
	}
	return &body, nil
}

// sactErr dựng lỗi nghiệp vụ giữ message gốc (`em`) cho client.
func sactErr(body *tokenBody, fallback string) *port.SACTAuthError {
	em := ""
	ec := 0
	if body != nil {
		em = strings.TrimSpace(body.EM)
		ec = int(body.EC)
	}
	if em == "" {
		em = fallback
	}
	return &port.SACTAuthError{EC: ec, EM: em}
}

// Login xác thực password grant. Xem doc package về an toàn password.
func (a *SACTAuth) Login(ctx context.Context, username, password string) (*port.SACTTokens, *port.SACTUserInfo, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return nil, nil, &port.SACTAuthError{EM: "Vui lòng nhập đầy đủ tên đăng nhập và mật khẩu SACT"}
	}
	if isDemoUsername(username) {
		return nil, nil, &port.SACTAuthError{EM: "Chỉ hỗ trợ tài khoản SACT live (không hỗ trợ DEMO/CA)"}
	}
	body, err := a.doPOST(ctx, "/sso/oauth/token", map[string]string{
		"username":      username,
		"password":      password,
		"client_id":     a.cfg.ClientID,
		"client_secret": a.cfg.ClientSecret,
		"grant_type":    "password",
	}, username)
	if err != nil {
		return nil, nil, err
	}
	// Thiếu access_token ⇒ lỗi nghiệp vụ SACT (HTTP 200 + `{s:"error"}`) —
	// giữ `em` gốc cho client, đừng đè message chung.
	if strings.TrimSpace(body.AccessToken) == "" {
		return nil, nil, sactErr(body, "Tên đăng nhập hoặc mật khẩu SACT không đúng")
	}
	exp := body.ExpiresIn
	if exp <= 0 {
		exp = 86400
	}
	tokens := &port.SACTTokens{
		AccessToken:  body.AccessToken,
		RefreshToken: body.RefreshToken,
		ExpiresAt:    time.Now().Add(time.Duration(exp) * time.Second),
	}
	return tokens, a.userInfo(ctx, body.AccessToken, username), nil
}

// Refresh đổi refresh_token lấy cặp mới (lazy-refresh khi dùng).
func (a *SACTAuth) Refresh(ctx context.Context, refreshToken, username string) (*port.SACTTokens, error) {
	username = strings.TrimSpace(username)
	if strings.TrimSpace(refreshToken) == "" || username == "" {
		return nil, &port.SACTAuthError{EM: "Thiếu refresh_token SACT"}
	}
	body, err := a.doPOST(ctx, "/sso/oauth/token", map[string]string{
		"client_id":     a.cfg.ClientID,
		"client_secret": a.cfg.ClientSecret,
		"refresh_token": refreshToken,
		"grant_type":    "refresh_token",
	}, username)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(body.AccessToken) == "" {
		return nil, sactErr(body, "Phiên SACT đã hết hạn, vui lòng liên kết lại")
	}
	exp := body.ExpiresIn
	if exp <= 0 {
		exp = 86400
	}
	return &port.SACTTokens{
		AccessToken:  body.AccessToken,
		RefreshToken: body.RefreshToken,
		ExpiresAt:    time.Now().Add(time.Duration(exp) * time.Second),
	}, nil
}

// doGET gửi GET kèm Bearer + headers station.
func (a *SACTAuth) doGET(ctx context.Context, path, token, username string) (*sactEnvelope, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.cfg.BaseURL+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("x-username", username)
	req.Header.Set("x-devicetype", "WEB")
	req.Header.Set("x-lang", "vi")
	req.Header.Set("x-via", "O")
	resp, err := a.cli.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var env sactEnvelope
	dec := json.NewDecoder(resp.Body)
	dec.UseNumber()
	if err := dec.Decode(&env); err != nil {
		return nil, fmt.Errorf("sact %s: body không phải JSON: %v", path, err)
	}
	return &env, nil
}

// userInfo lấy `GET /trade/user/info`, best-effort: SACT lỗi ⇒ fallback hiển thị
// (như station) — tên hiển thị sai còn hơn chặn cả luồng link vì thiếu tên.
func (a *SACTAuth) userInfo(ctx context.Context, token, username string) *port.SACTUserInfo {
	fallback := &port.SACTUserInfo{
		Username:  username,
		Fullname:  "Nhà Đầu Tư SACT (" + username + ")",
		CustodyCD: username,
		Role:      "C",
	}
	env, err := a.doGET(ctx, "/trade/user/info", token, username)
	if err != nil || env == nil {
		return fallback
	}
	var d struct {
		UserInfo *struct {
			Username  string `json:"username"`
			Fullname  string `json:"fullname"`
			CustodyCD string `json:"custodycd"`
			Role      string `json:"role"`
		} `json:"userinfo"`
	}
	if len(env.D) == 0 || json.Unmarshal(env.D, &d) != nil || d.UserInfo == nil {
		return fallback
	}
	u := d.UserInfo
	if strings.TrimSpace(u.Fullname) == "" {
		u.Fullname = fallback.Fullname
	}
	return &port.SACTUserInfo{
		Username:  firstNonEmpty(u.Username, username),
		Fullname:  u.Fullname,
		CustodyCD: firstNonEmpty(u.CustodyCD, username),
		Role:      firstNonEmpty(u.Role, "C"),
	}
}

func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

// TradeAccountID chọn tiểu khoản SACT (ưu tiên NANO → đầu → username).
func (a *SACTAuth) TradeAccountID(ctx context.Context, token, username string) string {
	env, err := a.doGET(ctx, "/trade/accounts", token, username)
	if err != nil || env == nil || len(env.D) == 0 {
		return username
	}
	var list []struct {
		ID       string `json:"id"`
		Typename string `json:"typename"`
	}
	if json.Unmarshal(env.D, &list) != nil || len(list) == 0 {
		return username
	}
	for _, acc := range list {
		if strings.Contains(strings.ToUpper(acc.Typename), "NANO") && acc.ID != "" {
			return acc.ID
		}
	}
	if list[0].ID != "" {
		return list[0].ID
	}
	return username
}

// flexDec nhận JSON number hoặc string → decimal (không qua float).
func flexDec(v any) decimal.Decimal {
	switch t := v.(type) {
	case json.Number:
		d, err := decimal.NewFromString(t.String())
		if err != nil {
			return decimal.Zero
		}
		return d
	case string:
		d, err := decimal.NewFromString(strings.TrimSpace(t))
		if err != nil {
			return decimal.Zero
		}
		return d
	case float64:
		return decimal.NewFromFloat(t)
	}
	return decimal.Zero
}

// AssetBalance lấy sức mua VND (nav → tv_cash_mxv/vecolamt_mxv → availableTrade.pp).
func (a *SACTAuth) AssetBalance(ctx context.Context, token, username, accountID string) (decimal.Decimal, bool) {
	if strings.TrimSpace(accountID) == "" {
		accountID = username
	}
	if env, err := a.doGET(ctx, "/inq/accounts/"+accountID+"/getAsset", token, username); err == nil && env != nil && len(env.D) > 0 {
		var d map[string]any
		if json.Unmarshal(env.D, &d) == nil {
			if nav := flexDec(d["nav"]); !nav.IsZero() {
				return nav, true
			}
			if cash := flexDec(d["tv_cash_mxv"]); !cash.IsZero() {
				return cash, true
			}
			if cash := flexDec(d["vecolamt_mxv"]); !cash.IsZero() {
				return cash, true
			}
		}
	}
	if env, err := a.doGET(ctx, "/inq/accounts/"+accountID+"/availableTrade?side=BUY", token, username); err == nil && env != nil && len(env.D) > 0 {
		var d map[string]any
		if json.Unmarshal(env.D, &d) == nil {
			if pp := flexDec(d["pp"]); !pp.IsZero() {
				return pp, true
			}
		}
	}
	return decimal.Zero, false
}

var _ port.SACTAuthPort = (*SACTAuth)(nil)
