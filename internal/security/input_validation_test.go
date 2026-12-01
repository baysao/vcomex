package security

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateID_Valid(t *testing.T) {
	valid := []string{
		"045C100001-1",          // sub_account_no (dev seed)
		"ZLEK26",                // contract_code
		"RAM-1-3-1690000000000", // client_order_id k6 ramp
		"SPK-1-0-1690000000000", // client_order_id k6 spike
		"K6-U-1",                // X-User-ID k6
		"1001",                  // X-User-ID backoffice test
		"KH100200",              // customer_code
		"A",                     // tối thiểu 1 ký tự
	}
	for _, s := range valid {
		assert.NoError(t, ValidateID(s), "should accept %q", s)
	}
}

func TestValidateID_Invalid(t *testing.T) {
	invalid := []string{
		"",                      // rỗng
		"   ",                   // chỉ khoảng trắng
		strings.Repeat("a", 65), // quá MaxIDLen
		"sub; DROP TABLE",       // injection-ish
		"sub\u0000null",         // ký tự điều khiển
		"a b c",                 // khoảng trắng giữa
		"sub/../path",           // path traversal
		"sub@example.com",       // @ không thuộc whitelist
	}
	for _, s := range invalid {
		assert.Error(t, ValidateID(s), "should reject %q", s)
	}
}

func TestSanitizeText_StripsControlChars(t *testing.T) {
	in := "note\u0000with\u0001control\r\nand text"
	got := SanitizeText(in, 0)
	assert.NotContains(t, got, "\u0000")
	assert.NotContains(t, got, "\u0001")
	assert.Contains(t, got, "\r\n") // \r \n được giữ
	assert.Contains(t, got, "and text")
}

func TestSanitizeText_Truncates(t *testing.T) {
	in := "0123456789"
	assert.Equal(t, "01234", SanitizeText(in, 5))
	assert.Equal(t, in, SanitizeText(in, 0)) // maxLen<=0: không giới hạn
}

func TestValidateAmount_Valid(t *testing.T) {
	d, err := ValidateAmount("1040.5000")
	require.NoError(t, err)
	assert.Equal(t, "1040.5", d.String())

	d, err = ValidateAmount("0.0001")
	require.NoError(t, err)
	assert.Equal(t, "0.0001", d.String())
}

func TestValidateAmount_Invalid(t *testing.T) {
	invalid := []string{
		"",        // rỗng
		"  ",      // khoảng trắng
		"abc",     // không phải số
		"1e3",     // khoa học / float-ish → decimal từ chối
		"NaN",     // NaN
		"Inf",     // Inf
		"-1040.5", // hợp lệ định dạng nhưng âm — nghiệp vụ chặn ở entity (không float)
	}
	for _, s := range invalid {
		_, err := ValidateAmount(s)
		if s == "-1040.5" {
			// âm vẫn parse được thành decimal; hợp lệ form, entity quyết định nghiệp vụ
			assert.NoError(t, err, "negative amount parses as decimal (business check upstream)")
			continue
		}
		assert.Error(t, err, "should reject %q", s)
	}
}

// --- AC-2 header evidence (A05): middleware gắn header bảo mật cho MỌI response ---

func TestSecurityHeadersMiddleware_SetsHeaders(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"success":true}`))
	})

	rec := httptest.NewRecorder()
	SecurityHeadersMiddleware(next).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/orders", nil))

	assert.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
	assert.Equal(t, "DENY", rec.Header().Get("X-Frame-Options"))
	assert.Equal(t, "default-src 'none'; frame-ancestors 'none'", rec.Header().Get("Content-Security-Policy"))
	assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
	// HSTS KHÔNG set ở đây: chỉ có ý nghĩa khi chạy sau TLS thật → WAIVED (10-05/UNIFY).
	assert.Empty(t, rec.Header().Get("Strict-Transport-Security"))
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"success":true}`, rec.Body.String())
}

func TestSetSecurityHeaders_DirectUse(t *testing.T) {
	// Handler dùng trực tiếp (không qua middleware) vẫn phải có header.
	rec := httptest.NewRecorder()
	SetSecurityHeaders(rec)

	assert.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
	assert.Equal(t, "DENY", rec.Header().Get("X-Frame-Options"))
	assert.NotEmpty(t, rec.Header().Get("Content-Security-Policy"))
}
