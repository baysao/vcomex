package risk

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"github.com/shopspring/decimal"
)

var (
	ErrUnauthorized      = errors.New("unauthorized: missing required risk manager or admin role")
	ErrViolationNotFound = errors.New("margin violation record not found")
	ErrViolationResolved = errors.New("violation has already been processed or resolved")
)

type RiskService struct {
	repo      port.RiskRepository
	orderRepo port.OrderRepository
}

func NewRiskService(repo port.RiskRepository, orderRepo port.OrderRepository) *RiskService {
	return &RiskService{
		repo:      repo,
		orderRepo: orderRepo,
	}
}

// canManageRisk — vai trò được phép thao tác ký quy.
//
// BUG THẬT (09-26): 4 chỗ kiểm tra trước đây so với chuỗi `"ROLE_ADMIN"` /
// `"ROLE_RISK_MANAGER"`, nhưng token đăng nhập phát `entity.UserRoleAdmin`
// (`"ADMIN"`) và `entity.UserRoleRiskManager` (`"RISK_MANAGER"`) — xem
// `entity/permission.go`. `permission_service.go` cũng kiểm bằng đúng hằng đó.
// ⇒ **mọi** endpoint ký quy sẽ trả 403 với token thật. Unit test cũ truyền
// `"ROLE_RISK_MANAGER"` nên xanh, giống hệt lỗi đã gặp ở `SystemAdminService`.
//
// Vì sao không dùng `security.RoleAdmin` (= `"ROLE_ADMIN"`)? Vì đó là từ vựng
// của `RBACGuard`/`security.Actor` (đường customer/loan/order), không phải của
// token đăng nhập. Service này so chuỗi trực tiếp nên phải theo từ vựng token.
//
// Đã bỏ `"ROLE_BROKER"`: không tồn tại trong bảng user/token (`permission_service.go`
// chỉ nhận ADMIN, RISK_MANAGER, CHECKER, MAKER) ⇒ không token nào mang giá trị
// đó, nên nhánh cho phép là code chết.
func canManageRisk(userRole string) bool {
	return userRole == entity.UserRoleAdmin || userRole == entity.UserRoleRiskManager
}

// Account Risk Status Monitoring (HDSD 2.8.1)
func (s *RiskService) SaveOrUpdateRiskStatus(ctx context.Context, status *entity.AccountRiskStatus) error {
	status.UpdatedAt = time.Now()
	return s.repo.SaveAccountRiskStatus(ctx, status)
}

func (s *RiskService) ListAccountRiskStatus(ctx context.Context, userRole, riskLevel string) ([]*entity.AccountRiskStatus, error) {
	if !canManageRisk(userRole) {
		return nil, ErrUnauthorized
	}
	return s.repo.ListAccountRiskStatus(ctx, riskLevel)
}

// GetAccountRiskStatus đọc AF ratio + số dư của MỘT tiểu khoản.
//
// 09-26: thêm `userRole`. Trước đây method này **không** kiểm quyền, nên bất kỳ
// token đăng nhập nào (kể cả MAKER) cũng đọc được số dư và tỷ lệ ký quỹ của
// tiểu khoản bất kỳ. Danh sách (`ListAccountRiskStatus`) đã chặn từ trước nên
// đây là lỗ hổng lệch — chặn cho khớp. Chỉ handler gọi method này.
func (s *RiskService) GetAccountRiskStatus(ctx context.Context, userRole, subAccountID string) (*entity.AccountRiskStatus, error) {
	if !canManageRisk(userRole) {
		return nil, ErrUnauthorized
	}
	return s.repo.GetAccountRiskStatus(ctx, subAccountID)
}

// Call Margin & Force Close Violations (HDSD 2.8.2 - 2.8.5)
func (s *RiskService) CreateMarginViolation(ctx context.Context, violation *entity.MarginViolation) error {
	if violation.ID == "" {
		violation.ID = fmt.Sprintf("vio-%d", time.Now().UnixNano())
	}
	violation.Status = entity.ViolationStatusPending
	violation.DetectedAt = time.Now()
	return s.repo.CreateMarginViolation(ctx, violation)
}

func (s *RiskService) ListMarginViolations(ctx context.Context, userRole string, vType entity.ViolationType, status string) ([]*entity.MarginViolation, error) {
	if !canManageRisk(userRole) {
		return nil, ErrUnauthorized
	}
	return s.repo.ListMarginViolations(ctx, vType, status)
}

// Action: Hủy lệnh chờ đối với vi phạm Call Margin (AF < 80%)
func (s *RiskService) CancelPendingOrdersForViolation(ctx context.Context, userRole, violationID, actorID string, orderIDs []string) error {
	if !canManageRisk(userRole) {
		return ErrUnauthorized
	}

	violation, err := s.repo.GetMarginViolation(ctx, violationID)
	if err != nil {
		return err
	}

	if violation.Status == entity.ViolationStatusActionTaken {
		return ErrViolationResolved
	}

	// Process each order cancellation
	cancelledCount := 0
	for _, orderID := range orderIDs {
		// Update order status in order engine / repo to CANCELED
		if s.orderRepo != nil {
			_ = s.orderRepo.UpdateOrderStatus(ctx, orderID, entity.OrderStatusCanceled, actorID, "CANCEL_MARGIN_CALL_VIOLATION")
		}
		cancelledCount++
	}

	now := time.Now()
	actionTaken := fmt.Sprintf("Cancelled %d pending orders via Call Margin Risk Engine", cancelledCount)
	violation.Status = entity.ViolationStatusActionTaken
	violation.ActionTaken = &actionTaken
	violation.ActionBy = &actorID
	violation.ActionAt = &now

	return s.repo.UpdateMarginViolation(ctx, violation)
}

// Action: Ép đóng vị thế đối với vi phạm Force Close (AF < 70%)
// `reason` là thông điệp ghi vào vết kiểm toán `action_taken`.
//
// 09-26: thêm tham số `reason`. Trước đây thông điệp ghi cứng
// "Dispatched Market Force Close orders for N position(s)" — mất lý do nghiệp vụ
// (vốn là thứ auditor cần đọc). `reason` rỗng thì rơi về thông điệp cũ để không
// phá vỡ test cũ.
func (s *RiskService) ForceClosePositionsForViolation(ctx context.Context, userRole, violationID, actorID string, positions []entity.PositionForceClose, reason string) error {
	if !canManageRisk(userRole) {
		return ErrUnauthorized
	}

	violation, err := s.repo.GetMarginViolation(ctx, violationID)
	if err != nil {
		return err
	}

	if violation.Status == entity.ViolationStatusActionTaken {
		return ErrViolationResolved
	}

	closedCount := 0
	for _, pos := range positions {
		// Record force close position item
		pfc := pos
		if pfc.ID == "" {
			pfc.ID = fmt.Sprintf("pfc-%d-%s", time.Now().UnixNano(), pfc.ContractCode)
		}
		pfc.ViolationID = violationID
		pfc.Status = "CLOSED"
		_ = s.repo.AddPositionForceClose(ctx, &pfc)
		closedCount++
	}

	now := time.Now()
	actionTaken := strings.TrimSpace(reason)
	if actionTaken == "" {
		actionTaken = fmt.Sprintf("Dispatched Market Force Close orders for %d position(s)", closedCount)
	}
	violation.Status = entity.ViolationStatusActionTaken
	violation.ActionTaken = &actionTaken
	violation.ActionBy = &actorID
	violation.ActionAt = &now

	return s.repo.UpdateMarginViolation(ctx, violation)
}

// ── Đọc chi tiết + quản lý hạng mục ký quy (09-26 Task 2) ────────────────────
//
// 5 method dưới đây là phần bổ sung để phục vụ route `/risk/*`. Chúng đặt quyền
// qua `canManageRisk` **giống hệt** các method có sẵn, vì handler không tự
// phân quyền (xem `risk_handler.go`).

// GetMarginViolationForRead đọc MỘT phiếu vi phạm.
//
// 09-26: có `userRole` vì test handler bắt được MAKER đọc được phiếu của tiểu
// khoản khác (`GET /margin-violations/{id}` không qua bộ lọc danh sách nên không
// được che bởi `ListMarginViolations`).
func (s *RiskService) GetMarginViolationForRead(ctx context.Context, userRole, id string) (*entity.MarginViolation, error) {
	if !canManageRisk(userRole) {
		return nil, ErrUnauthorized
	}
	return s.repo.GetMarginViolation(ctx, id)
}

func (s *RiskService) ListPendingCancelsForViolation(ctx context.Context, userRole, violationID string) ([]*entity.PendingOrderCancel, error) {
	if !canManageRisk(userRole) {
		return nil, ErrUnauthorized
	}
	return s.repo.ListPendingOrdersForViolation(ctx, violationID)
}

func (s *RiskService) ListForceClosuresForViolation(ctx context.Context, userRole, violationID string) ([]*entity.PositionForceClose, error) {
	if !canManageRisk(userRole) {
		return nil, ErrUnauthorized
	}
	return s.repo.ListPositionsForViolation(ctx, violationID)
}

// UpdatePendingCancelStatus / UpdateForceClosureStatus ghi trạng thái hạng mục.
// Không tự kiểm luật chuyển trạng thái ở đây: `RiskService` không có bảng luật,
// và CHECK của PostgreSQL là nơi chặn giá trị sai (handler đã chặn ở biên).
func (s *RiskService) UpdatePendingCancelStatus(ctx context.Context, userRole, id, status string) error {
	if !canManageRisk(userRole) {
		return ErrUnauthorized
	}
	return s.repo.UpdatePendingOrderCancelStatus(ctx, id, status)
}

func (s *RiskService) UpdateForceClosureStatus(ctx context.Context, userRole, id, status string) error {
	if !canManageRisk(userRole) {
		return ErrUnauthorized
	}
	return s.repo.UpdatePositionForceCloseStatus(ctx, id, status)
}

// Automatic threshold checker & violation generator
func (s *RiskService) EvaluateAndTriggerViolations(ctx context.Context, status *entity.AccountRiskStatus) error {
	af := status.AFRatio

	// Thresholds: AF < 70% => FORCE_CLOSE, AF < 80% => CALL_MARGIN
	if af.LessThan(decimal.NewFromFloat(70.0)) {
		status.Status = entity.RiskLevelForceClose
		_ = s.SaveOrUpdateRiskStatus(ctx, status)

		// Trigger Force Close Violation
		v := &entity.MarginViolation{
			SubAccountID:       status.SubAccountID,
			CustomerName:       status.CustomerName,
			ViolationType:      entity.ViolationMXVForceClose,
			AFRatioAtViolation: af,
		}
		return s.CreateMarginViolation(ctx, v)
	} else if af.LessThan(decimal.NewFromFloat(80.0)) {
		status.Status = entity.RiskLevelCallMargin
		_ = s.SaveOrUpdateRiskStatus(ctx, status)

		// Trigger Call Margin Violation
		v := &entity.MarginViolation{
			SubAccountID:       status.SubAccountID,
			CustomerName:       status.CustomerName,
			ViolationType:      entity.ViolationMXVCallMargin,
			AFRatioAtViolation: af,
		}
		return s.CreateMarginViolation(ctx, v)
	} else if af.LessThan(decimal.NewFromFloat(100.0)) {
		status.Status = entity.RiskLevelWarning
		return s.SaveOrUpdateRiskStatus(ctx, status)
	} else {
		status.Status = entity.RiskLevelSafe
		return s.SaveOrUpdateRiskStatus(ctx, status)
	}
}
