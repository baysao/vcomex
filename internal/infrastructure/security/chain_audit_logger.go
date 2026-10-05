package security

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// ChainAuditLogger nối `RBACGuard`/`SecurityViolationEntry` (tầng hạ tầng, dùng
// `string` cho user id) vào `HashChainService` (tầng domain, `int64` + hash chain).
//
// **Vì sao cần:** `RBACGuard.auditLogger` trước đây luôn là `nil` ở cả 3 chỗ
// dựng trong `main.go` ⇒ `logViolation` và `EnforceSoD` gặp vi phạm SoD rồi **vứt
// bản ghi đi im lặng**. Đây là lớp nối duy nhất biến vi phạm SEV-1 thành dòng
// trong `audit_logs`.
//
// **Không tự tính hash.** `HashChainService.AppendLog` đã gọi
// `entity.NewAuditLog` (tính SHA-256 + nối mắt xích). Lớp này chỉ **dịch kiểu**
// và gọi lên — không tạo thêm nơi sinh hash.
//
// **Về `Entity.AuditActor.UserID` là `int64` còn `Actor.UserID` là `string`:**
// chuyển bằng `strconv.ParseInt`, không parse được thì dùng 0 và ghi rõ trong
// `actor_username` để bản ghi vẫn truy vết được (không mất dấu vết chỉ vì id
// không định dạng số).
type ChainAuditLogger struct {
	mu   sync.Mutex
	repo port.AuditTrailRepository
	// svc giữ `latestHash` trong bộ nhớ và tự đồng bộ lúc dựng. Giữ một instance
	// lâu dài để mọi lần ghi nối đúng một chuỗi.
	svc *HashChainService
	// seq đảm bảo `audit_uuid` (VARCHAR(50), UNIQUE) không trùng khi hai vi phạm
	// xảy ra trong cùng một nanosecond.
	seq int64
}

// NewChainAuditLogger dựng logger ghi vào chuỗi băm qua `auditRepo`.
func NewChainAuditLogger(auditRepo port.AuditTrailRepository) (*ChainAuditLogger, error) {
	if auditRepo == nil {
		return nil, fmt.Errorf("audit repository nil: sẽ mọi vi phạm SEV-1 đều bị vứt đi")
	}
	svc, err := NewHashChainService(auditRepo)
	if err != nil {
		return nil, fmt.Errorf("khởi tạo hash chain: %w", err)
	}
	return &ChainAuditLogger{repo: auditRepo, svc: svc}, nil
}

// LogSecurityViolation ghi một vi phạm SEV-1 vào chuỗi bất biến.
//
// Trả lỗi nếu ghi thất bại — `RBACGuard` bỏ qua giá trị trả về (`_ =`) vì không
// muốn chặn luồng nghiệp vụ bằng sự cố kiểm toán; xem `logViolation`.
func (l *ChainAuditLogger) LogSecurityViolation(entry SecurityViolationEntry) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.seq++
	uuid := fmt.Sprintf("SEC-%d-%d", entry.Timestamp.UTC().UnixNano(), l.seq)

	actor := entity.AuditActor{
		UserID:    parseUserID(entry.ActorUserID),
		Username:  entry.ActorUsername,
		Role:      entry.ActorRole,
		ClientIP:  entry.IPAddress,
		UserAgent: "",
	}
	// `NewAuditLog` từ chối actor thiếu `ClientIP` — vi phạm SoD đôi khi không có
	// IP (test, lời gọi nội bộ). Ghi "unknown" để bản ghi **vẫn được lưu** thay vì
	// âm thầm mất dấu vết.
	if strings.TrimSpace(actor.ClientIP) == "" {
		actor.ClientIP = "unknown"
	}
	if strings.TrimSpace(actor.Username) == "" {
		actor.Username = actorRoleOrUnknown(entry.ActorRole)
	}
	if strings.TrimSpace(actor.Role) == "" {
		actor.Role = "UNKNOWN"
	}
	// `EnforceSoD` chỉ truyền **chuỗi id** (`usr_1791189501190641000`), không có
	// username/IP/role ⇒ `parseUserID` thất bại và `actor_user_id` xuống NULL.
	// Nếu chỉ ghi "unknown" thì hàng kiểm toán không tự nhận diện được thủ phạm:
	// id chỉ nằm rải rác trong `after_state.message`, không tra được theo cột.
	// ⇒ giữ chính chuỗi id đó làm `actor_username` (đây là định danh duy nhất
	// ta có), để bản ghi tự mô tả và lọc được.
	if actor.UserID == 0 && strings.TrimSpace(entry.ActorUserID) != "" {
		actor.Username = strings.TrimSpace(entry.ActorUserID)
	}

	action := entity.AuditAction{
		Operation:  entry.AttemptedAction,
		Resource:   resourceOf(entry.AttemptedResource),
		ResourceID: entry.AttemptedResource,
	}
	before := map[string]any{"severity": entry.Severity, "violation_type": entry.ViolationType}
	after := map[string]any{"result": "DENIED", "message": entry.Message}

	ctx := context.Background()
	if _, err := l.svc.AppendLog(ctx, uuid, actor, action, before, after); err != nil {
		return fmt.Errorf("ghi vi phạm SEV-1 vào audit chain: %w", err)
	}
	return nil
}

// LatestHash để kiểm tra/test: đỉnh hiện tại của chuỗi.
func (l *ChainAuditLogger) LatestHash() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.svc.LatestHash()
}

// parseUserID chuyển string → int64; không phải số thì 0.
func parseUserID(s string) int64 {
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil {
		return 0
	}
	return n
}

func actorRoleOrUnknown(role string) string {
	if r := strings.TrimSpace(role); r != "" {
		return r
	}
	return "unknown"
}

// resourceOf rút nhóm tài nguyên từ chuỗi `AttemptedResource`
// (`cash_transactions/10004` → `cash_transactions`). Cột `resource` là VARCHAR(50)
// và index `(resource, resource_id)`, nên giữ nguyên toàn bộ chuỗi ở `resource_id`.
func resourceOf(s string) string {
	if i := strings.IndexByte(s, '/'); i > 0 {
		return s[:i]
	}
	if s == "" {
		return "unknown"
	}
	return s
}

// Compile-time check: ChainAuditLogger thỏa AuditLogger của RBACGuard.
var _ AuditLogger = (*ChainAuditLogger)(nil)
