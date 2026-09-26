package security

// Input validation cho đầu vào handler/WS/order (OWASP A03 injection, A07 auth,
// A02 money). Quy tắc: tiền luôn decimal (Rule #1 — không float); định danh
// whitelist [A-Za-z0-9_-] + giới hạn độ dài; text tự do bỏ ký tự điều khiển.

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/shopspring/decimal"
)

const (
	// MaxIDLen — giới hạn tối đa cho sub_account_no / contract_code /
	// client_order_id / X-User-ID (phòng chuỗi khổng lồ vào lookup/log).
	MaxIDLen = 64
	// MaxFreeTextLen — giới hạn mặc định cho text tự do (note/reason).
	MaxFreeTextLen = 500
)

var idPattern = regexp.MustCompile(`^[A-Za-z0-9_\-]+$`)

// amountPattern — số thập phân canonical: optional '-', chữ số, optional '.chữ số'.
// Chặn ký pháp khoa học ("1e3" — cách viết của float), NaN/Inf, dấu '+', separator
// nghìn (Rule #1: tiền chỉ nhận decimal string canonical).
var amountPattern = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?$`)

// ValidateID kiểm tra định danh (sub_account_no, contract_code, client_order_id,
// X-User-ID): bắt buộc, chỉ [A-Za-z0-9_-], không quá MaxIDLen ký tự — chặn ký tự
// điều khiển / chuỗi lạ đưa vào lookup hoặc log (A03/A07).
func ValidateID(s string) error {
	if strings.TrimSpace(s) == "" {
		return errors.New("id is required")
	}
	if len(s) > MaxIDLen {
		return errors.New("id exceeds max length " + strconv.Itoa(MaxIDLen))
	}
	if !idPattern.MatchString(s) {
		return errors.New("id contains invalid characters (allowed: A-Z a-z 0-9 _ -)")
	}
	return nil
}

// SanitizeText loại bỏ ký tự điều khiển (trừ \n \r \t) và cắt về tối đa maxLen
// (maxLen <= 0: không giới hạn). Dùng cho ghi chú/lý do tự do.
func SanitizeText(s string, maxLen int) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if maxLen > 0 && len(out) > maxLen {
		out = out[:maxLen]
	}
	return out
}

// ValidateAmount kiểm tra chuỗi số tiền canonical (Rule #1 — không float) rồi parse bằng
// decimal. Ký pháp khoa học "1e3", NaN, Inf bị từ chối ngay ở whitelist format trước khi
// parse (decimal.Parse tự nó CHẤP NHẬN "1e3" nên cần bước này). Trả về decimal đã parse.
// Tính hợp lệ nghiệp vụ (dương, theo loại lệnh) do entity/usecase quyết định.
func ValidateAmount(s string) (decimal.Decimal, error) {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return decimal.Zero, errors.New("amount is required")
	}
	if !amountPattern.MatchString(trimmed) {
		return decimal.Zero, errors.New("amount must be a canonical decimal string (no float/exponent)")
	}
	d, err := decimal.NewFromString(trimmed)
	if err != nil {
		return decimal.Zero, errors.New("amount must be a decimal string (no float)")
	}
	return d, nil
}
