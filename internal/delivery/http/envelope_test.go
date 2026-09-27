package http

// Test của 14-06 cho envelope (Rule #5).
//
// AC-1 yêu cầu test khẳng định **TÊN KHOÁ JSON**, không phải chỉ mã HTTP — vì
// mã 200 với khoá sai vẫn là bug, và client sẽ chỉ biết khi chạy thật. Vì vậy
// phần lớn test ở đây decode thẳng ra `map[string]any` rồi hỏi tên khoá.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// decodeEnvelopeBody giải mã body thành map để hỏi tên khoá thô.
func decodeEnvelopeBody(t *testing.T, rr *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var raw map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &raw); err != nil {
		t.Fatalf("body không phải JSON object: %v\nbody: %s", err, rr.Body.String())
	}
	return raw
}

// requireKeys khẳng định mọi khoá trong `keys` có mặt ở cấp `obj`.
func requireKeys(t *testing.T, obj map[string]any, keys ...string) {
	t.Helper()
	for _, k := range keys {
		if _, ok := obj[k]; !ok {
			t.Errorf("thiếu khoá JSON %q; thực tế có: %v", k, keysOf(obj))
		}
	}
}

func keysOf(obj map[string]any) []string {
	out := make([]string, 0, len(obj))
	for k := range obj {
		out = append(out, k)
	}
	return out
}

func TestEnvelope_KeyNames_MatchSpec(t *testing.T) {
	// Danh sách khoá đúng theo fcom-api-endpoints-v2.md §1.3. Thêm/bớt/đổi tên
	// ở đây là phá hợp đồng với mọi client — test này là cái ghim.
	want := []string{"code", "message", "data", "meta", "timestamp", "trace_id"}

	rr := httptest.NewRecorder()
	WritePaged(rr, map[string]string{"k": "v"}, NewMeta(1, 20, 0))

	body := decodeEnvelopeBody(t, rr)
	requireKeys(t, body, want...)

	if len(body) != len(want) {
		t.Errorf("envelope có %d khoá, spec §1.3 quy định %d (%v)", len(body), len(want), want)
	}
}

func TestEnvelope_MetaKeyNames_MatchSpec(t *testing.T) {
	rr := httptest.NewRecorder()
	WritePaged(rr, nil, NewMeta(2, 10, 95))

	body := decodeEnvelopeBody(t, rr)
	meta, ok := body["meta"].(map[string]any)
	if !ok {
		t.Fatalf("meta phải là object, thực tế %T", body["meta"])
	}
	requireKeys(t, meta, "page", "limit", "total_records", "total_pages")

	if len(meta) != 4 {
		t.Errorf("meta có %d khoá, spec quy định 4 (%v)", len(meta), keysOf(meta))
	}
	if got := meta["page"]; got != float64(2) {
		t.Errorf("meta.page = %v, muốn 2", got)
	}
	if got := meta["limit"]; got != float64(10) {
		t.Errorf("meta.limit = %v, muốn 10", got)
	}
	if got := meta["total_records"]; got != float64(95) {
		t.Errorf("meta.total_records = %v, muốn 95", got)
	}
	// 95/10 = 9.5 ⇒ làm tròn LÊN thành 10; làm tròn xuống 9 sẽ giấu mất dòng
	// thứ 95 khỏi trang cuối.
	if got := meta["total_pages"]; got != float64(10) {
		t.Errorf("meta.total_pages = %v, muốn 10 (làm tròn lên)", got)
	}
}

func TestEnvelope_SuccessFields_MatchSpec(t *testing.T) {
	rr := httptest.NewRecorder()
	WriteSuccess(rr, map[string]string{"facility_id": "FAC-CR-001"})

	if rr.Code != http.StatusOK {
		t.Errorf("status = %d, muốn 200", rr.Code)
	}
	body := decodeEnvelopeBody(t, rr)
	if body["code"] != CodeSuccess {
		t.Errorf("code = %v, muốn %q", body["code"], CodeSuccess)
	}
	if body["message"] != MessageSuccess {
		t.Errorf("message = %v, muốn %q", body["message"], MessageSuccess)
	}
	if body["message"] != "Xử lý thành công" {
		t.Errorf("message phải đúng chuỗi trong spec §1.3, thực tế %q", body["message"])
	}
}

func TestEnvelope_MetaOmittedWhenNotPaged(t *testing.T) {
	rr := httptest.NewRecorder()
	WriteSuccess(rr, nil)

	body := decodeEnvelopeBody(t, rr)
	if _, has := body["meta"]; has {
		t.Error("response không phân trang phải KHÔNG có khoá meta")
	}
}

func TestEnvelope_DataKeyAlwaysPresent(t *testing.T) {
	// `data` không omitempty: client phân biệt "thành công không trả dữ liệu" với
	// "body hỏng" bằng cách hỏi khoá có mặt hay không. Vắng mặt khoá = mất tín
	// hiệu.
	rr := httptest.NewRecorder()
	WriteSuccess(rr, nil)

	body := decodeEnvelopeBody(t, rr)
	if _, has := body["data"]; !has {
		t.Error("khoá `data` phải luôn có mặt, kể cả khi null")
	}
}

func TestEnvelope_TimestampIsRFC3339NonEmpty(t *testing.T) {
	rr := httptest.NewRecorder()
	WriteSuccess(rr, nil)

	body := decodeEnvelopeBody(t, rr)
	raw, _ := body["timestamp"].(string)
	if raw == "" {
		t.Fatal("timestamp rỗng")
	}
	if _, err := time.Parse(time.RFC3339Nano, raw); err != nil {
		t.Errorf("timestamp %q không phải RFC3339Nano: %v", raw, err)
	}
}

func TestEnvelope_TimestampFormat_PinnedToUTC(t *testing.T) {
	// Ghim `nowFunc` để khẳng định ĐỊNH DẠNG, không khẳng định "gần bằng
	// time.Now()" — cách sau thì test trôi theo đồng hồ và không bắt được lỗi
	// định dạng.
	original := nowFunc
	t.Cleanup(func() { nowFunc = original })
	nowFunc = func() string {
		return time.Date(2026, 9, 23, 11, 20, 0, 123000000, time.UTC).Format(time.RFC3339Nano)
	}

	rr := httptest.NewRecorder()
	WriteSuccess(rr, nil)

	body := decodeEnvelopeBody(t, rr)
	want := "2026-09-23T11:20:00.123Z"
	if body["timestamp"] != want {
		t.Errorf("timestamp = %v, muốn %q (mẫu trong spec §1.3)", body["timestamp"], want)
	}
}

func TestEnvelope_TraceIDFromRequestHeader(t *testing.T) {
	// Spec §1.3 đưa ví dụ "req-98f2a10b-4c53-4811" ⇒ đây là header do
	// gateway/load-balancer cấp, handler chỉ chuyển tiếp chứ không sinh.
	r := httptest.NewRequest(http.MethodGet, "/x", nil)
	r.Header.Set(HeaderTraceID, "req-98f2a10b-4c53-4811")

	if got := TraceIDFrom(r); got != "req-98f2a10b-4c53-4811" {
		t.Errorf("TraceIDFrom = %q, muốn giữ nguyên giá trị header", got)
	}
}

func TestEnvelope_TraceIDEmptyWhenHeaderMissing(t *testing.T) {
	// KHÔNG sinh trace_id ngẫu nhiên: id bịa ra không truy ngược được về log
	// gateway, nên nó tạo cảm giác có truy vết mà không có truy vết.
	r := httptest.NewRequest(http.MethodGet, "/x", nil)

	if got := TraceIDFrom(r); got != "" {
		t.Errorf("TraceIDFrom = %q, muốn rỗng khi thiếu header", got)
	}
}

func TestEnvelope_EchoesTraceIDIntoBody(t *testing.T) {
	rr := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/x", nil)
	r.Header.Set(HeaderTraceID, "req-abc")

	env := NewSuccessEnvelope(nil)
	env.TraceID = TraceIDFrom(r)
	WriteJSON(rr, http.StatusOK, env)

	body := decodeEnvelopeBody(t, rr)
	requireKeys(t, body, "trace_id")
	if body["trace_id"] != "req-abc" {
		t.Errorf("trace_id = %v, muốn req-abc", body["trace_id"])
	}
}

func TestEnvelope_ErrorShape(t *testing.T) {
	rr := httptest.NewRecorder()
	WriteError(rr, http.StatusUnprocessableEntity, ErrCodeBusinessRule, "vượt hạn mức")

	if rr.Code != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, muốn 422", rr.Code)
	}
	body := decodeEnvelopeBody(t, rr)
	if body["code"] != ErrCodeBusinessRule {
		t.Errorf("code = %v, muốn %q", body["code"], ErrCodeBusinessRule)
	}
	if body["message"] != "vượt hạn mức" {
		t.Errorf("message = %v", body["message"])
	}
	// Lỗi thì không có dữ liệu để trả; `data` = null, KHÔNG phải vắng mặt.
	if v, has := body["data"]; !has || v != nil {
		t.Errorf("data phải có mặt và bằng null khi lỗi, thực tế %v (có=%v)", v, has)
	}
}

func TestEnvelope_ErrorUsesErrorCodeConvention(t *testing.T) {
	// Convention `ERR_<MIEN>_NNN` đã có sẵn trong repo (ví dụ ERR_AUTH_001).
	// Ghim lại để không ai vô tình trả mã trần như "NOT_FOUND" rồi client tra
	// cứu bảng mã lỗi không ra.
	codes := map[string]bool{
		CodeInternalError:   true,
		ErrCodeValidation:   true,
		ErrCodeNotFound:     true,
		ErrCodeBusinessRule: true,
		ErrCodeBadQuery:     true,
	}
	for code := range codes {
		if len(code) < 12 || code[:4] != "ERR_" {
			t.Errorf("mã lỗi %q không theo convention ERR_<MIEN>_NNN", code)
		}
	}
}

func TestWriteJSON_SetsSecurityHeadersAndJSONContentType(t *testing.T) {
	// Nhánh lỗi KHÔNG được phát text/plain — sẽ phá hợp đồng "mọi response đều
	// là envelope".
	rr := httptest.NewRecorder()
	WriteError(rr, http.StatusBadRequest, ErrCodeValidation, "sai")

	if got := rr.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
	if got := rr.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("thiếu header bảo mật X-Content-Type-Options (got %q)", got)
	}
	if got := rr.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, muốn no-store (dữ liệu tài chính)", got)
	}
}

func TestNewMeta_Computes(t *testing.T) {
	cases := []struct {
		name               string
		page, limit, total int
		wantTotalPages     int
	}{
		{"trang đầu chia hết", 1, 20, 100, 5},
		{"lễch 1 bản ghi", 1, 20, 1, 1},
		{"lễch đúng bội số", 1, 20, 100, 5},
		{"lễch 1 bản ghi ra 1 trang", 1, 20, 0, 0},
		{"trang cuối nửa chừng", 10, 10, 95, 10},
		{"limit <= 0 thì không phân trang", 1, 0, 100, 0},
		{"limit âm thì không phân trang", 1, -5, 100, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := NewMeta(tc.page, tc.limit, tc.total)
			if m.TotalPages != tc.wantTotalPages {
				t.Errorf("TotalPages = %d, muốn %d", m.TotalPages, tc.wantTotalPages)
			}
			if m.Page != tc.page || m.Limit != tc.limit || m.TotalRecords != tc.total {
				t.Errorf("NewMeta giữ sai tham số: %+v", m)
			}
		})
	}
}

func TestNewMeta_ZeroRecordsIsZeroPagesNotOne(t *testing.T) {
	// "0 kết quả" là khẳng định đúng. Trả 1 trang trống sẽ khiến UI vẽ khung
	// phân trang rỗng — vô nghĩa lẫn gây nhầm là còn dữ liệu ở trang sau.
	m := NewMeta(1, 20, 0)
	if m.TotalPages != 0 {
		t.Errorf("TotalPages = %d, muốn 0 khi không có bản ghi", m.TotalPages)
	}
}
