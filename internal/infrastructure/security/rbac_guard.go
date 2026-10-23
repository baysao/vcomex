package security

import (
	"context"
	"errors"
	"fmt"
	"time"

	"fcom-trading-platform/internal/domain/entity"
)

// Sentinel errors cho RBAC Guard
var (
	ErrForbidden    = errors.New("ERR_FORBIDDEN: access denied by RBAC guard")
	ErrUnauthorized = errors.New("ERR_UNAUTHORIZED: missing or invalid authentication")
)

// Định nghĩa 3 tầng vai trò chuẩn Backoffice 9999
const (
	RoleMaker       = "ROLE_MAKER"        // Tầng 1: Giao dịch viên / Kế toán viên
	RoleChecker     = "ROLE_CHECKER"      // Tầng 2: Kiểm soát viên / Kế toán trưởng
	RoleAdmin       = "ROLE_ADMIN"        // Tầng 3: Quản trị hệ thống
	RoleRiskManager = "ROLE_RISK_MANAGER" // Tầng 3: Giám sát rủi ro
)

// Định nghĩa các hành động nghiệp vụ
const (
	ActionCreate  = "CREATE"
	ActionApprove = "APPROVE"
	ActionReject  = "REJECT"
	ActionView    = "VIEW"
	ActionManage  = "MANAGE"
	// ActionUpdate — 09-46: "sửa tham số" cần Checker trở lên. Tạo/Xem/Phê duyệt
	// đã có action riêng; ghi tham số tài chính (PUT/DELETE) thiếu action mức 2
	// nên trước đây phải trộn vào ActionManage (min 3, chỉ ADMIN).
	ActionUpdate = "UPDATE"
)

// roleLevel ánh xạ vai trò thành cấp bậc thẩm quyền.
//
// 09-46: token thật mang từ vựng A (`backoffice_users.role` =
// ADMIN/CHECKER/MAKER/RISK_MANAGER — xem `auth_handler.go`), còn 4 hằng
// `Role*` phía trên là từ vựng B (`ROLE_*`). Thiếu alias ⇒ `Enforce` luôn
// trả "unknown role" 403 với token thật — phân quyền chết lặng lẽ trong khi
// test xanh (test tự đặt header theo từ vung B). Alias giữ từ vung goc trong
// log (vi phạm vẫn ghi role token) chỉ thêm khoá tra cứu.
var roleLevel = map[string]int{
	RoleMaker:       1,
	RoleChecker:     2,
	RoleAdmin:       3,
	RoleRiskManager: 3,
	// Từ vựng A (token thật) — cùng cấp với biến `Role*` tương ứng.
	"MAKER":        1,
	"CHECKER":      2,
	"ADMIN":        3,
	"RISK_MANAGER": 3,
}

// actionMinRole ánh xạ hành động tối thiểu theo vai trò
var actionMinRole = map[string]int{
	ActionCreate:  1, // Maker trở lên
	ActionView:    1, // Maker trở lên
	ActionApprove: 2, // Checker trở lên
	ActionReject:  2, // Checker trở lên
	ActionUpdate:  2, // Checker trở lên — ghi tham số (09-46)
	ActionManage:  3, // Admin trở lên
}

// Actor đại diện cho người thực thi hành động trong hệ thống
type Actor struct {
	UserID    string
	Username  string
	Role      string
	IPAddress string
}

type actorContextKey struct{}

func WithActor(ctx context.Context, actor Actor) context.Context {
	return context.WithValue(ctx, actorContextKey{}, actor)
}

func ActorFromContext(ctx context.Context) Actor {
	if actor, ok := ctx.Value(actorContextKey{}).(Actor); ok {
		return actor
	}
	return Actor{}
}

// AuditLogger interface cho WORM Audit Log
type AuditLogger interface {
	LogSecurityViolation(entry SecurityViolationEntry) error
}

// SecurityViolationEntry bản ghi vi phạm bảo mật SEV-1
type SecurityViolationEntry struct {
	Timestamp         time.Time `json:"timestamp"`
	Severity          string    `json:"severity"`
	ViolationType     string    `json:"violation_type"`
	ActorUserID       string    `json:"actor_user_id"`
	ActorUsername     string    `json:"actor_username"`
	ActorRole         string    `json:"actor_role"`
	AttemptedAction   string    `json:"attempted_action"`
	AttemptedResource string    `json:"attempted_resource"`
	IPAddress         string    `json:"ip_address"`
	Message           string    `json:"message"`
}

// DynamicPermissionChecker interface cho dynamic permission lookup
type DynamicPermissionChecker interface {
	EnforceDynamicPermission(ctx context.Context, userID string, functionCode string, action string) (bool, error)
}

// RBACGuard thực thi phân quyền 3 tầng và bảo vệ nguyên tắc Bất kiêm nhiệm
type RBACGuard struct {
	auditLogger    AuditLogger
	dynamicChecker DynamicPermissionChecker
}

// NewRBACGuard khởi tạo RBAC Guard với WORM Audit Logger
func NewRBACGuard(logger AuditLogger) *RBACGuard {
	return &RBACGuard{auditLogger: logger}
}

// SetAuditLogger gắn WORM audit logger SAU khi guard đã được dựng.
//
// 09-28: `RBACGuard` được dựng ở nhiều nơi trong `main.go` **trước** khi
// `dbPool` sẵn sàng, nên lúc đó chưa thể tạo logger cần pool. Thay vì dựng lại
// cả 4 guard (kéo theo dời hàng loạt lời gọi `NewXxxService`), setter này gắn
// logger vào đúng instance đang chạy.
//
// Cần thiết vì `auditLogger == nil` khiến `logViolation`/`EnforceSoD` **vứt im
// lặng** mọi vi phạm SEV-1 — một trạng thái "chạy được nhưng không kiểm toán".
// `SetAuditLogger` phải được gọi trước khi phục vụ request đầu tiên.
//
// Không đồng bộ: chỉ gọi lúc khởi động, trước khi server nhận traffic. Nếu sau
// này cần đổi logger khi đang chạy thì phải khoá lại — chưa cần, không thêm.
func (g *RBACGuard) SetAuditLogger(logger AuditLogger) {
	g.auditLogger = logger
}

// SetDynamicChecker thiết lập dynamic permission checker
func (g *RBACGuard) SetDynamicChecker(checker DynamicPermissionChecker) {
	g.dynamicChecker = checker
}

// Enforce kiểm tra thẩm quyền của actor đối với hành động trên tài nguyên
// Trả về nil nếu hợp lệ, ErrUnauthorized nếu thiếu xác thực, ErrForbidden nếu vi phạm
func (g *RBACGuard) Enforce(actor Actor, requiredAction string, resource string) error {
	// Kiểm tra xác thực cơ bản
	if actor.UserID == "" || actor.Role == "" {
		return fmt.Errorf("%w: missing user_id or role", ErrUnauthorized)
	}

	// Lấy cấp bậc thẩm quyền của actor
	actorLevel, known := roleLevel[actor.Role]
	if !known {
		g.logViolation(actor, requiredAction, resource, "UNKNOWN_ROLE")
		return fmt.Errorf("%w: unknown role %q", ErrForbidden, actor.Role)
	}

	// Lấy cấp bậc tối thiểu yêu cầu cho hành động
	minLevel, actionKnown := actionMinRole[requiredAction]
	if !actionKnown {
		return fmt.Errorf("%w: unknown action %q", ErrForbidden, requiredAction)
	}

	// So sánh thẩm quyền
	if actorLevel < minLevel {
		g.logViolation(actor, requiredAction, resource, "SOD_MAKER_CHECKER_BREACH")
		return fmt.Errorf("%w: role %s (level %d) cannot perform %s (requires level %d)",
			ErrForbidden, actor.Role, actorLevel, requiredAction, minLevel)
	}

	return nil
}

// EnforceDynamic kiểm tra cả thẩm quyền cấp bậc (Role) và quyền động theo ma trận phân quyền
func (g *RBACGuard) EnforceDynamic(ctx context.Context, actor Actor, functionCode string, action string) error {
	if err := g.Enforce(actor, action, functionCode); err != nil {
		return err
	}

	if g.dynamicChecker != nil {
		allowed, err := g.dynamicChecker.EnforceDynamicPermission(ctx, actor.UserID, functionCode, action)
		if err != nil {
			return err
		}
		if !allowed {
			g.logViolation(actor, action, functionCode, "DYNAMIC_PERMISSION_DENIED")
			return fmt.Errorf("%w: user %s denied action %s on function %s", ErrForbidden, actor.UserID, action, functionCode)
		}
	}
	return nil
}

// EnforceSoD kiểm tra nguyên tắc Bất kiêm nhiệm: Maker không được tự duyệt giao dịch của mình
func (g *RBACGuard) EnforceSoD(checkerID string, makerID string, resource string) error {
	if checkerID == makerID {
		if g.auditLogger != nil {
			_ = g.auditLogger.LogSecurityViolation(SecurityViolationEntry{
				Timestamp:         time.Now().UTC(),
				Severity:          "SEV-1",
				ViolationType:     "SOD_SELF_APPROVAL_BREACH",
				ActorUserID:       checkerID,
				AttemptedAction:   ActionApprove,
				AttemptedResource: resource,
				Message: fmt.Sprintf(
					"SECURITY ALERT: User %s attempted to approve own transaction on %s",
					checkerID, resource),
			})
		}
		return fmt.Errorf("%w: checker_id=%s equals maker_id=%s",
			entity.ErrUnauthorizedChecker, checkerID, makerID)
	}
	return nil
}

// logViolation ghi bản ghi SEV-1 SECURITY ALERT vào WORM Audit Chain
func (g *RBACGuard) logViolation(actor Actor, action string, resource string, violationType string) {
	if g.auditLogger == nil {
		return
	}
	_ = g.auditLogger.LogSecurityViolation(SecurityViolationEntry{
		Timestamp:         time.Now().UTC(),
		Severity:          "SEV-1",
		ViolationType:     violationType,
		ActorUserID:       actor.UserID,
		ActorUsername:     actor.Username,
		ActorRole:         actor.Role,
		AttemptedAction:   action,
		AttemptedResource: resource,
		IPAddress:         actor.IPAddress,
		Message: fmt.Sprintf(
			"SECURITY ALERT: %s (%s) attempted unauthorized %s on %s from %s",
			actor.Username, actor.Role, action, resource, actor.IPAddress),
	})
}
