package security

// Security headers tối thiểu (OWASP A05 — Security Misconfiguration) cho mọi
// response HTTP: nosniff, X-Frame-Options DENY, CSP API tối giản, Cache-Control
// no-store (dữ liệu tài chính nhạy cảm). HSTS bỏ qua — cần TLS thật (UNIFY →
// Go-Live checklist 10-05).

import (
	"net/http"
)

// securityHeaderPairs — danh sách header bảo mật mặc định (slice, giữ thứ tự ổn định).
var securityHeaderPairs = [][2]string{
	{"X-Content-Type-Options", "nosniff"},
	{"X-Frame-Options", "DENY"},
	{"Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'"},
	{"Cache-Control", "no-store"},
}

// SetSecurityHeaders ghi trực tiếp các header bảo mật lên ResponseWriter.
// Dùng cho handler dùng trực tiếp (không qua middleware).
func SetSecurityHeaders(w http.ResponseWriter) {
	for _, kv := range securityHeaderPairs {
		w.Header().Set(kv[0], kv[1])
	}
}

// SecurityHeadersMiddleware bọc handler, gắn header bảo mật cho mọi response.
func SecurityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		SetSecurityHeaders(w)
		next.ServeHTTP(w, r)
	})
}
