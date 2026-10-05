package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/security"
)

// newSecurityTestHandler dựng handler trên repo RAM có sẵn `n` bản ghi nối
// chuỗi hợp lệ, trả về handler + repo để test đọc lại/thao tác.
func newSecurityTestHandler(t *testing.T, n int) (*SecurityHandler, *inmemory.InMemoryAuditTrailRepository) {
	t.Helper()
	repo := inmemory.NewInMemoryAuditTrailRepository()
	svc, err := security.NewHashChainService(repo)
	if err != nil {
		t.Fatalf("NewHashChainService: %v", err)
	}
	actor := entity.AuditActor{UserID: 1, Username: "checker01", Role: "CHECKER", ClientIP: "10.0.0.1"}
	for i := 0; i < n; i++ {
		if _, err := svc.AppendLog(context.Background(), "AUD-"+strconv.Itoa(i),
			actor,
			entity.AuditAction{Operation: "APPROVE", Resource: "cash_transactions", ResourceID: strconv.Itoa(1000 + i)},
			map[string]any{"severity": "SEV-1", "violation_type": "SOD_SELF_APPROVAL_BREACH"},
			map[string]any{"result": "DENIED"},
		); err != nil {
			t.Fatalf("AppendLog %d: %v", i, err)
		}
	}
	return NewSecurityHandler(repo, svc), repo
}

// getAuditTrail gọi endpoint và trả thân vừa decode.
func getAuditTrail(t *testing.T, mux *http.ServeMux, query string) auditTrailResponse {
	t.Helper()
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/backoffice/security/audit"+query, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("HTTP %d: %s", rec.Code, rec.Body.String())
	}
	var env struct {
		Data auditTrailResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode envelope: %v (%s)", err, rec.Body.String())
	}
	return env.Data
}

// TestSecurityHandler_ChainVerified là khẳng định huy hiệu "Hash Chain Verified"
// trên UI là **kết quả tính được**, không phải nhãn dán. Trước 09-28 màn hình
// hiện huy hiệu xanh cứng bất kể dữ liệu thế nào.
func TestSecurityHandler_ChainVerified(t *testing.T) {
	h, _ := newSecurityTestHandler(t, 3)
	mux := http.NewServeMux()
	h.Register(mux)

	data := getAuditTrail(t, mux, "")
	if !data.Chain.Verified {
		t.Fatalf("chuoi hop le phai verified=true, got false (reason=%q)", data.Chain.Reason)
	}
	if data.Chain.Length != 3 || data.Chain.BrokenAt != -1 {
		t.Errorf("length/broken_at sai: %d/%d (cần 3/-1)", data.Chain.Length, data.Chain.BrokenAt)
	}
	if data.Chain.Head == "" {
		t.Error("thiếu hash đỉnh chuỗi")
	}
}

// TestSecurityHandler_BrokenChainIsReported là phần quan trọng hơn: khi chuỗi
// **thực sự** hỏng, endpoint phải báo hỏng. Nếu handler cứ trả `verified=true`
// thì huy hiệu xanh chỉ là hình vẽ — đúng thứ 09-28 đang sửa.
func TestSecurityHandler_BrokenChainIsReported(t *testing.T) {
	h, repo := newSecurityTestHandler(t, 3)

	// Sửa đổi một bản ghi đã lưu ⇒ hash tính lại không khớp. Dùng chính repo để
	// ghi (không chỉnh tay object trong RAM) để đúng mô hình "ai đó sửa DB".
	logs, err := repo.GetChain(context.Background(), 0)
	if err != nil || len(logs) != 3 {
		t.Fatalf("GetChain: n=%d err=%v", len(logs), err)
	}
	tampered := *logs[1]
	tampered.AfterState = map[string]any{"result": "ALLOWED"} // giả mạo kết quả
	if err := repo.Append(context.Background(), &tampered); err != nil {
		t.Fatalf("ghi bản ghi đã sửa: %v", err)
	}

	mux := http.NewServeMux()
	h.Register(mux)
	data := getAuditTrail(t, mux, "")
	if data.Chain.Verified {
		t.Fatal("chuoi đã bị sửa mà vẫn báo verified=true — huy hiệu UI là giả")
	}
	if data.Chain.Reason == "" {
		t.Error("phải kèm lý do hỏng để điều tra được")
	}
}

// TestSecurityHandler_NewestFirst va limit: màn hình là bảng "gần đây nhất",
// và phải cắt SAU khi đảo — cắt trước khi đảo sẽ trả bản ghi cũ nhất.
func TestSecurityHandler_NewestFirstAndLimit(t *testing.T) {
	h, _ := newSecurityTestHandler(t, 5)
	mux := http.NewServeMux()
	h.Register(mux)

	all := getAuditTrail(t, mux, "")
	if len(all.Entries) != 5 {
		t.Fatalf("mặc định lấy hết, got %d", len(all.Entries))
	}
	// AUD-004 là bản ghi mới nhất ⇒ phải đứng đầu.
	if all.Entries[0].AuditUUID != "AUD-4" {
		t.Errorf("phải mới nhất trước, đầu là %q (cần AUD-4)", all.Entries[0].AuditUUID)
	}

	limited := getAuditTrail(t, mux, "?limit=2")
	if len(limited.Entries) != 2 {
		t.Fatalf("limit=2 mà trả %d", len(limited.Entries))
	}
	if limited.Entries[0].AuditUUID != "AUD-4" || limited.Entries[1].AuditUUID != "AUD-3" {
		t.Errorf("limit phải cắt phần mới nhất, got %q,%q", limited.Entries[0].AuditUUID, limited.Entries[1].AuditUUID)
	}
	// Xác thực vẫn chạy trên **toàn** chuỗi dù chỉ trả 2 dòng — nếu cắt trước
	// rồi xác thực thì bản ghi đầu luôn "đứt link" giả.
	if !limited.Chain.Verified || limited.Chain.Length != 5 {
		t.Errorf("limit khong được làm hỏng xác thực chuỗi: verified=%v length=%d",
			limited.Chain.Verified, limited.Chain.Length)
	}
}

// TestSecurityHandler_SeverityFromBeforeState khoá cách suy `severity`: bảng
// `audit_logs` không có cột đó, giá trị nằm trong `before_state`.
func TestSecurityHandler_SeverityFromBeforeState(t *testing.T) {
	h, _ := newSecurityTestHandler(t, 1)
	mux := http.NewServeMux()
	h.Register(mux)
	if got := getAuditTrail(t, mux, "").Entries[0].Severity; got != "SEV-1" {
		t.Errorf("severity=%q, cần SEV-1 lấy từ before_state", got)
	}

	// Bản ghi không nhúng severity ⇒ INFO, không phải chuỗi rỗng.
	repo := inmemory.NewInMemoryAuditTrailRepository()
	svc, _ := security.NewHashChainService(repo)
	if _, err := svc.AppendLog(context.Background(), "PLAIN",
		entity.AuditActor{UserID: 2, Username: "u", Role: "ADMIN", ClientIP: "10.0.0.2"},
		entity.AuditAction{Operation: "PLACE_ORDER", Resource: "orders", ResourceID: "o-1"},
		nil, nil); err != nil {
		t.Fatalf("AppendLog: %v", err)
	}
	mux2 := http.NewServeMux()
	NewSecurityHandler(repo, svc).Register(mux2)
	if got := getAuditTrail(t, mux2, "").Entries[0].Severity; got != "INFO" {
		t.Errorf("bản ghi thường phải là INFO, got %q", got)
	}
}

// TestSecurityHandler_NilServiceNeverReportsVerified — handler dựng thiếu
// service phải báo "chưa kiểm tra", KHÔNG mặc định xanh.
func TestSecurityHandler_NilServiceNeverReportsVerified(t *testing.T) {
	repo := inmemory.NewInMemoryAuditTrailRepository()
	mux := http.NewServeMux()
	NewSecurityHandler(repo, nil).Register(mux)

	data := getAuditTrail(t, mux, "")
	if data.Chain.Verified {
		t.Fatal("chưa xác thực được mà báo verified=true")
	}
	if data.Chain.Reason == "" {
		t.Error("phải nói rõ là vì chưa xác thực được")
	}
}

// TestSecurityHandler_BadLimitRejected — tham số sai phải ra 400 chứ không
// âm thầm rơi về mặc định (giấu lỗi client).
func TestSecurityHandler_BadLimitRejected(t *testing.T) {
	h, _ := newSecurityTestHandler(t, 1)
	mux := http.NewServeMux()
	h.Register(mux)

	for _, q := range []string{"?limit=abc", "?limit=0", "?limit=-3"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/backoffice/security/audit"+q, nil))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s => HTTP %d, cần 400", q, rec.Code)
		}
	}

	// Vượt trần thì kẹp, không lỗi.
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/backoffice/security/audit?limit=99999", nil))
	if rec.Code != http.StatusOK {
		t.Errorf("limit vượt trần phải kẹp chứ không lỗi, got HTTP %d", rec.Code)
	}
}

// TestSecurityHandler_EmptyChainIsHonest — bảng rỗng: `entries` phải là mảng
// rỗng (không phải null để vỡ `.map`), và chuỗi rỗng coi là hợp lệ (Genesis).
func TestSecurityHandler_EmptyChainIsHonest(t *testing.T) {
	repo := inmemory.NewInMemoryAuditTrailRepository()
	svc, _ := security.NewHashChainService(repo)
	mux := http.NewServeMux()
	NewSecurityHandler(repo, svc).Register(mux)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/backoffice/security/audit", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("HTTP %d", rec.Code)
	}
	if body := rec.Body.String(); !strings.Contains(body, `"entries":[]`) {
		t.Errorf("entries rỗng phải là [] không phải null, body=%s", body)
	}
	var env struct {
		Data auditTrailResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !env.Data.Chain.Verified || env.Data.Chain.Length != 0 {
		t.Errorf("chuỗi rỗng phải verified, length=0; got verified=%v length=%d",
			env.Data.Chain.Verified, env.Data.Chain.Length)
	}
}
