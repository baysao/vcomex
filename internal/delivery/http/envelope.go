package http

// ==============================================================================
// 14-06 — Envelope chuẩn của API (Rule #5)
//
// Nguồn duy nhất: `fcom-api-endpoints-v2.md` §1.3 (L39-53). Tên khoá JSON ở
// đây được test ghim bằng `envelope_test.go` — KHÔNG được đổi khác đi, vì mọi
// client (Backoffice, mobile, đối tác) đọc đúng những tên này.
//
//	{
//	  "code": "SUCCESS",
//	  "message": "Xử lý thành công",
//	  "data": {},
//	  "meta": { "page": 1, "limit": 20, "total_records": 100, "total_pages": 5 },
//	  "timestamp": "2026-09-23T11:20:00.123Z",
//	  "trace_id": "req-98f2a10b-4c53-4811"
//	}
//
// BA ĐIỀU PHẢI NÊU:
//
// (A) SAI LỆCH ENVELOPE SẴN CÓ. `cmd/server/main.go` (`orderHandler`, `writeErr`)
//     và `internal/delivery/http/customer_handler.go` vẫn trả
//     `{success, data}` / `{success, error}` — KHÔNG có `code`, `message`,
//     `meta`, `timestamp`, `trace_id`. Đó là sai lệch CÓ SẴN TỪ TRƯỚC, không
//     do phase này. Ta KHÔNG sửa: `orderHandler` là bề mặt load-test mà
//     benchmark Phase 10/13 đo (P99 đã công bố), đụng vào là hủy kết quả đo.
//     Nợ kỹ thuật này ghi vào 14-06-SUMMARY.md + backlog để người sau xử lý
//     có chủ đích, thay vì ta sửa lặng lẽ rồi lại công bố số đo mới.
//
// (B) `data` KHÔNG dùng `omitempty`. Spec luôn có khoá `data`, và client đọc
//     kiểu "có khoá `data` hay không" để phân biệt rỗng với thiếu. Bỏ khoá khi
//     nil sẽ biến "thành công không trả dữ liệu" thành "thành công, có thể là
//     lỗi parse". `meta` thì ngược lại: chỉ có ở response phân trang.
// ==============================================================================

import (
	"encoding/json"
	"net/http"
	"time"

	appsec "fcom-trading-platform/internal/security"
)

// CodeSuccess là mã thành công theo spec §1.3.
const CodeSuccess = "SUCCESS"

// CodeInternalError là mã lỗi chung (mã nghiệp vụ `ERR_LOAN_00x` nằm ở
// `loan_handler.go`). Mã lỗi theo convention `ERR_<MIEN>_NNN` đã có sẵn trong
// repo, ví dụ `ERR_AUTH_001` — giữ convention đó để client tra cứu được.
const CodeInternalError = "ERR_LOAN_000"

// MessageSuccess là thông điệp thành công theo spec §1.3 (tiếng Việt, có dấu).
const MessageSuccess = "Xử lý thành công"

// HeaderTraceID là header mang định danh truy vết do gateway/load balancer gửi
// xuống. Tên header lấy theo thông lệ của hệ (không phải `traceparent` của
// W3C Trace Context — hệ này chưa dùng OpenTelemetry).
const HeaderTraceID = "X-Request-ID"

// Meta là khối phân trang của spec §1.3.
//
// Đặt con trỏ trong `Envelope` + `omitempty`: response không phân trang không
// được thừa khối rỗng, và client kiểm tra `meta != null` trước khi đọc.
type Meta struct {
	Page         int `json:"page"`
	Limit        int `json:"limit"`
	TotalRecords int `json:"total_records"`
	TotalPages   int `json:"total_pages"`
}

// Envelope là lớp vỏ chuẩn của MỌI response nghiệp vụ vay.
type Envelope struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	Data      any    `json:"data"`
	Meta      *Meta  `json:"meta,omitempty"`
	Timestamp string `json:"timestamp"`
	TraceID   string `json:"trace_id"`
}

// NewMeta tính khối phân trang từ tổng bản ghi và cỡ trang.
//
// `limit <= 0` coi như không phân trang (màn hình Backoffice tải trọn một danh
// sách nhỏ) ⇒ `total_pages = 0` thay vì chia phép cho 0. `total <= 0` ⇒ 0
// trang, KHÔNG phải 1 trang trống: "0 kết quả" là khẳng định đúng, và client
// dùng `total_pages` để quyết định có vẽ khung phân trang hay không.
func NewMeta(page, limit, totalRecords int) *Meta {
	m := &Meta{Page: page, Limit: limit, TotalRecords: totalRecords}
	if limit > 0 && totalRecords > 0 {
		m.TotalPages = (totalRecords + limit - 1) / limit
	}
	return m
}

// nowFunc là điểm ghim thời gian để test khẳng định `timestamp` có định dạng
// đúng, thay vì so khớp chuỗi thời gian thật (test sẽ đổi theo ngày).
var nowFunc = func() string { return time.Now().UTC().Format(time.RFC3339Nano) }

// TraceIDFrom đọc định danh truy vết từ header `X-Request-ID`.
//
// Thiếu thì trả "" — CỐ Ý KHÔNG tự sinh giá trị ngẫu nhiên. Một `trace_id` bịa
// ra không truy ngược được về log của gateway, nên nó chỉ tạo cảm giác "có
// truy vết" mà không có truy vết; rỗng thì tầng trên biết chắc là thiếu.
func TraceIDFrom(r *http.Request) string {
	if r == nil {
		return ""
	}
	return r.Header.Get(HeaderTraceID)
}

// NewSuccessEnvelope dựng envelope thành công, không phân trang.
func NewSuccessEnvelope(data any) *Envelope {
	return &Envelope{
		Code:      CodeSuccess,
		Message:   MessageSuccess,
		Data:      data,
		Timestamp: nowFunc(),
	}
}

// NewPagedEnvelope dựng envelope thành công kèm khối phân trang.
func NewPagedEnvelope(data any, meta *Meta) *Envelope {
	env := NewSuccessEnvelope(data)
	env.Meta = meta
	return env
}

// NewErrorEnvelope dựng envelope lỗi.
//
// `data` cố ý để nil: client đọc `code` để quyết định nhánh xử lý, đọc `message`
// để hiển thị. Nhồi payload vào `data` lúc lỗi là cách làm dễ vỡ nhất — lỗi
// thì thường không có dữ liệu, và client sẽ phải thêm nhánh "data có thể vắng
// mặt" ở mọi chỗ.
func NewErrorEnvelope(code, message string) *Envelope {
	return &Envelope{
		Code:      code,
		Message:   message,
		Data:      nil,
		Timestamp: nowFunc(),
	}
}

// WriteJSON ghi body JSON với mã trạng thái cho trước.
//
// Gọi `SetSecurityHeaders` ở đây (thay vì bắt từng handler) vì envelope là
// đường thoát cuối cùng: nếu handler quên, response vẫn phải có header bảo
// mật. Nhánh lỗi KHÔNG dùng `http.Error` — thứ đó phát `text/plain`, phá
// luôn hợp đồng "mọi response đều là envelope".
func WriteJSON(w http.ResponseWriter, status int, env *Envelope) {
	appsec.SetSecurityHeaders(w)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if env == nil {
		env = NewErrorEnvelope(CodeInternalError, "nil envelope")
	}
	_ = json.NewEncoder(w).Encode(env)
}

// WriteSuccess trả 200 + envelope thành công.
func WriteSuccess(w http.ResponseWriter, data any) {
	WriteJSON(w, http.StatusOK, NewSuccessEnvelope(data))
}

// WriteCreated trả 201 + envelope thành công (lập hồ sơ, ghi bút toán).
func WriteCreated(w http.ResponseWriter, data any) {
	WriteJSON(w, http.StatusCreated, NewSuccessEnvelope(data))
}

// WritePaged trả 200 + envelope thành công kèm khối phân trang.
func WritePaged(w http.ResponseWriter, data any, meta *Meta) {
	WriteJSON(w, http.StatusOK, NewPagedEnvelope(data, meta))
}

// WriteError trả envelope lỗi với mã trạng thái tương ứng.
func WriteError(w http.ResponseWriter, status int, code, message string) {
	WriteJSON(w, status, NewErrorEnvelope(code, message))
}
