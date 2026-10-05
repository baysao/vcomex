package http

import (
	"errors"
	"net/http"
	"strconv"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/security"
)

// Mã lỗi nghiệp vụ theo convention `ERR_<MIEN>_NNN`.
const (
	// ErrCodeSecurityValidation — đầu vào sai → 400
	ErrCodeSecurityValidation = "ERR_SECURITY_001"
	// ErrCodeSecurityUnavailable — không đọc được chuỗi audit → 500
	ErrCodeSecurityUnavailable = "ERR_SECURITY_002"
)

// defaultAuditLimit là số bản ghi mặc định trả về. Màn Backoffice là bảng danh
// sách nhỏ, không phân trang kiểu list-view nặng; đủ để thấy lịch sử gần đây
// mà không kéo cả bảng `audit_logs` (vốn tăng dần theo thời gian).
const defaultAuditLimit = 100

// SecurityHandler phục vụ màn "Quản trị hệ thống / RBAC & Audit Trail".
//
// Dùng thẳng `port.AuditTrailRepository` + `security.HashChainService`, không
// bọc service: đây là pass-through đọc, thêm tầng chỉ để gọi 2 method là thừa.
//
// **Điểm quan trọng — `chain.verified` là kết quả TÍNH, không phải nhãn dán.**
// Trước 09-28 màn `security/page.tsx` hiển thị huy hiệu "Hash Chain Verified" cứng
// và `simulateRBACViolation` tự chế dữ liệu tuân thủ giả. Nay endpoint gọi thật
// `HashChainService.VerifyFullChain` trên dữ liệu đọc từ PostgreSQL; nếu chuỗi
// đứt, UI sẽ báo đứt.
type SecurityHandler struct {
	audit port.AuditTrailRepository
	svc   *security.HashChainService
}

// NewSecurityHandler khởi tạo handler. `svc` dùng để xác thực chuỗi; nếu nil
// thì phần `chain` báo `verified=false` kèm lý do thay vì báo "xanh" giả.
func NewSecurityHandler(audit port.AuditTrailRepository, svc *security.HashChainService) *SecurityHandler {
	return &SecurityHandler{audit: audit, svc: svc}
}

// Register gắn route kiểm toán vào mux.
func (h *SecurityHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/backoffice/security/audit", h.ListAuditTrail)
}

// auditEntry là dòng hiển thị của màn RBAC & Audit Trail.
//
// `severity` không nằm trong `audit_logs` — bảng không có cột đó. Suy ra từ
// `before_state.severity` mà `ChainAuditLogger` ghi khi bản ghi là vi phạm
// SEV-1; bản ghi thường không có ⇒ `INFO`. Suy ra ở tầng đọc, **không** ghi
// vào DB: `before_state` là ảnh chụp trạng thái nghiệp vụ, định nghĩa bởi
// nghiệp vụ, không phải chỗ để nhồi metadata kiểm toán.
type auditEntry struct {
	LogID       int64  `json:"log_id"`
	AuditUUID   string `json:"audit_uuid"`
	Actor       string `json:"actor"`
	Role        string `json:"role"`
	ClientIP    string `json:"client_ip"`
	Operation   string `json:"operation"`
	Resource    string `json:"resource"`
	ResourceID  string `json:"resource_id"`
	Timestamp   string `json:"timestamp"`
	Severity    string `json:"severity"`
	CurrentHash string `json:"current_hash"`
	PrevHash    string `json:"prev_hash"`
	WORMStatus  string `json:"worm_status"`
}

// chainStatus là kết quả xác thực chuỗi băm.
type chainStatus struct {
	// Verified là kết quả thật của `VerifyFullChain`.
	Verified bool `json:"verified"`
	// Length là số bản ghi đã xác thực.
	Length int `json:"length"`
	// BrokenAt là chỉ số bản ghi hỏng (-1 nếu không hỏng) — để điều tra.
	BrokenAt int `json:"broken_at"`
	// Head là hash đỉnh chuỗi, dùng để đối chiếu với bản sao lưu S3.
	Head string `json:"head"`
	// Reason giải thích khi `verified=false`; rỗng khi chuỗi hợp lệ.
	Reason string `json:"reason,omitempty"`
}

// auditTrailResponse là payload của `GET /security/audit`.
type auditTrailResponse struct {
	Entries []auditEntry `json:"entries"`
	Chain   chainStatus  `json:"chain"`
}

// ListAuditTrail trả danh sách bản ghi kiểm toán **mới nhất trước** kèm kết quả
// xác thực chuỗi băm.
//
// Vì sao đọc **toàn chuỗi** rồi mới đảo thứ tự hiển thị: `VerifyFullChain` chỉ
// đúng trên chuỗi liên tục từ Genesis — cắt bằng `LIMIT` rồi xác thực sẽ ra
// "broken link" giả ở bản ghi đầu tiên. Nên: đọc hết (chuỗi kiểm toán vốn nhỏ,
// và đây là màn quản trị), xác thực, rồi mới cắt để trả về.
func (h *SecurityHandler) ListAuditTrail(w http.ResponseWriter, r *http.Request) {
	limit, err := parseAuditLimit(r.URL.Query().Get("limit"))
	if err != nil {
		WriteError(w, http.StatusBadRequest, ErrCodeSecurityValidation, err.Error())
		return
	}

	logs, err := h.audit.GetChain(r.Context(), 0)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, ErrCodeSecurityUnavailable,
			"khong doc duoc chuoi audit: "+err.Error())
		return
	}

	chain := h.verify(logs)

	// Đảo để mới nhất trước, rồi mới cắt `limit` — cắt trên chuỗi đã đảo là cắt
	// đúng phần "gần đây nhất". Cắt trước khi đảo sẽ lấy bản ghi cũ nhất.
	total := len(logs)
	entries := make([]auditEntry, 0, min(total, limit))
	for i := total - 1; i >= 0 && len(entries) < limit; i-- {
		entries = append(entries, toAuditEntry(logs[i]))
	}

	WriteSuccess(w, auditTrailResponse{
		Entries: entries,
		Chain:   chain,
	})
}

// verify chạy `VerifyFullChain` và dịch kết quả ra payload.
//
// `svc == nil` (chỉ xảy ra ở test dựng handler rỗng) ⇒ `verified=false` + lý do.
// **Không** mặc định `true`: huy hiệu xanh khi chưa kiểm tra là đúng thứ đang
// phải diệt.
func (h *SecurityHandler) verify(logs []*entity.AuditLog) chainStatus {
	st := chainStatus{Verified: false, Length: len(logs), BrokenAt: -1}
	if h.svc == nil {
		st.Reason = "hash chain service khong khoi dong"
		return st
	}
	ok, idx, err := h.svc.VerifyFullChain(logs)
	st.Verified = ok
	st.BrokenAt = idx
	if err != nil {
		st.Reason = err.Error()
	}
	if n := len(logs); n > 0 {
		st.Head = logs[n-1].CurrentHash
	}
	return st
}

// toAuditEntry dựng dòng hiển thị từ entity.
func toAuditEntry(l *entity.AuditLog) auditEntry {
	return auditEntry{
		LogID:       l.LogID,
		AuditUUID:   l.AuditUUID,
		Actor:       l.Actor.Username,
		Role:        l.Actor.Role,
		ClientIP:    l.Actor.ClientIP,
		Operation:   l.Action.Operation,
		Resource:    l.Action.Resource,
		ResourceID:  l.Action.ResourceID,
		Timestamp:   l.Timestamp.UTC().Format("2006-01-02 15:04:05"),
		Severity:    severityOf(l),
		CurrentHash: l.CurrentHash,
		PrevHash:    l.PrevHash,
		WORMStatus:  l.WORMStatus,
	}
}

// severityOf đọc `severity` mà `ChainAuditLogger` nhúng trong `before_state`.
// Bản ghi không phải vi phạm ⇒ `INFO`.
func severityOf(l *entity.AuditLog) string {
	if m, ok := l.BeforeState.(map[string]any); ok {
		if s, ok := m["severity"].(string); ok && s != "" {
			return s
		}
	}
	return "INFO"
}

// maxAuditLimit chan client keo ca bang `audit_logs` vao RAM.
const maxAuditLimit = 1000

var (
	errLimitNotNumber   = errors.New("limit phai la so nguyen")
	errLimitNotPositive = errors.New("limit phai lon hon 0")
)

// parseAuditLimit doc tham so `limit`; rong => mac dinh. Tra loi khi khong phai
// so hoac khong duong - am thanh roi ve mac dinh se giu loi client. Vuot
// `maxAuditLimit` thi kep lai, khong phai loi: client van nhan du lieu dung.
func parseAuditLimit(raw string) (int, error) {
	if raw == "" {
		return defaultAuditLimit, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, errLimitNotNumber
	}
	if n <= 0 {
		return 0, errLimitNotPositive
	}
	if n > maxAuditLimit {
		n = maxAuditLimit
	}
	return n, nil
}
