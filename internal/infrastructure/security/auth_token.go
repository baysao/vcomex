package security

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// TokenIssuer cấp và xác minh token phiên stateless bằng HMAC-SHA256 thuần
// stdlib (09-18 option-a: không thêm dependency).
//
// ĐỊNH DẠNG (không mã hoá, chỉ ký — không bỏ secret vào payload):
//
//	base64url(userID + "\n" + role + "\n" + expiryUnix) + "." + base64url(HMAC(secret, phần-trước))
//
// Giới hạn đã biết: không thu hồi đơn lẻ được — xoay secret hoặc chờ hết hạn.
type TokenIssuer struct {
	secret []byte
}

// NewTokenIssuerFromEnv đọc BACKOFFICE_AUTH_SECRET. Rỗng ⇒ error để caller
// fail-closed, không bao giờ dùng secret mặc định.
func NewTokenIssuerFromEnv() (*TokenIssuer, error) {
	secret := strings.TrimSpace(os.Getenv("BACKOFFICE_AUTH_SECRET"))
	if secret == "" {
		return nil, errors.New("security: BACKOFFICE_AUTH_SECRET is required")
	}
	return &TokenIssuer{secret: []byte(secret)}, nil
}

// NewTokenIssuer khởi tạo trực tiếp (cho test). Secret rỗng ⇒ error.
func NewTokenIssuer(secret string) (*TokenIssuer, error) {
	if strings.TrimSpace(secret) == "" {
		return nil, errors.New("security: token secret must not be empty")
	}
	return &TokenIssuer{secret: []byte(secret)}, nil
}

// Issue ký token mới có hiệu lực ttl. Mỗi lần gọi sinh nonce ngẫu nhiên để
// hai token cùng user/khác thời điểm không trùng nhau.
func (t *TokenIssuer) Issue(userID, role string, ttl time.Duration) (token string, expiresAt time.Time, err error) {
	if strings.TrimSpace(userID) == "" {
		return "", time.Time{}, errors.New("security: userID is required")
	}
	if ttl <= 0 {
		return "", time.Time{}, errors.New("security: ttl must be positive")
	}
	expiresAt = time.Now().UTC().Add(ttl)
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return "", time.Time{}, fmt.Errorf("security: cannot generate token nonce: %w", err)
	}
	payload := strings.Join([]string{
		userID,
		role,
		strconv.FormatInt(expiresAt.Unix(), 10),
		base64.RawURLEncoding.EncodeToString(nonce[:]),
	}, "\n")
	encoded := base64.RawURLEncoding.EncodeToString([]byte(payload))
	mac := hmac.New(sha256.New, t.secret)
	_, _ = mac.Write([]byte(encoded))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return encoded + "." + sig, expiresAt, nil
}

// HashToken băm token thành SHA-256 hex để lưu trong denylist. DB leak hash
// không lộ phiên đang dùng (không đảo được SHA-256 để lấy token gốc).
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// Expiry verify chữ ký rồi trả thời điểm hết hạn (dùng khi revoke: denylist
// chỉ cần giữ tới lúc token tự chết).
func (t *TokenIssuer) Expiry(token string) (time.Time, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return time.Time{}, errors.New("security: malformed token")
	}
	mac := hmac.New(sha256.New, t.secret)
	_, _ = mac.Write([]byte(parts[0]))
	want := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if subtle.ConstantTimeCompare([]byte(parts[1]), []byte(want)) != 1 {
		return time.Time{}, errors.New("security: invalid token signature")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return time.Time{}, errors.New("security: malformed token payload")
	}
	fields := strings.Split(string(raw), "\n")
	if len(fields) != 4 {
		return time.Time{}, errors.New("security: malformed token payload")
	}
	expiry, err := strconv.ParseInt(fields[2], 10, 64)
	if err != nil {
		return time.Time{}, errors.New("security: malformed token expiry")
	}
	return time.Unix(expiry, 0).UTC(), nil
}

// Verify kiểm tra chữ ký + hạn dùng. Trả userID/role nếu hợp lệ.
func (t *TokenIssuer) Verify(token string) (userID, role string, err error) {
	parts := strings.Split(token, ".")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", errors.New("security: malformed token")
	}
	mac := hmac.New(sha256.New, t.secret)
	_, _ = mac.Write([]byte(parts[0]))
	want := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if subtle.ConstantTimeCompare([]byte(parts[1]), []byte(want)) != 1 {
		return "", "", errors.New("security: invalid token signature")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return "", "", errors.New("security: malformed token payload")
	}
	fields := strings.Split(string(raw), "\n")
	if len(fields) != 4 || fields[0] == "" {
		return "", "", errors.New("security: malformed token payload")
	}
	expiry, err := strconv.ParseInt(fields[2], 10, 64)
	if err != nil {
		return "", "", errors.New("security: malformed token expiry")
	}
	if time.Now().UTC().Unix() >= expiry {
		return "", "", errors.New("security: token expired")
	}
	return fields[0], fields[1], nil
}
