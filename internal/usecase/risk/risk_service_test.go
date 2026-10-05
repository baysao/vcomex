package risk_test

import (
	"context"
	"errors"
	"testing"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/usecase/risk"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestRiskService_RoleVocabulary_TokenNotRBACGuard khoá lại hợp đồng vai trò
// sau bug 09-26: service này phải theo từ vựng **token đăng nhập**
// (`entity.UserRole*`) chứ không phải `"ROLE_*"` của `security.RBACGuard`.
//
// Hai từ vựng cùng tồn tại trong codebase và trước đây bị lẫn: `security.RoleAdmin`
// = `"ROLE_ADMIN"`, còn token phát `"ADMIN"`. Nếu service dùng nhầm thì **mọi**
// endpoint ký quy trả 403 với token thật mà unit test vẫn xanh — đúng bài học
// đã dính ở `SystemAdminService`.
func TestRiskService_RoleVocabulary_TokenNotRBACGuard(t *testing.T) {
	svc := risk.NewRiskService(inmemory.NewInMemoryRiskRepository(), nil)
	ctx := context.Background()

	for _, role := range []string{entity.UserRoleAdmin, entity.UserRoleRiskManager} {
		if _, err := svc.ListMarginViolations(ctx, role, entity.ViolationMXVCallMargin, ""); err != nil {
			t.Errorf("vai trò token %q phải được phép, nhận %v", role, err)
		}
	}

	// Từ vựng RBACGuard phải bị từ chối — nếu ai đó "sửa" ngược lại thì test này đỏ.
	for _, role := range []string{"ROLE_ADMIN", "ROLE_RISK_MANAGER", "ROLE_BROKER", entity.UserRoleMaker, entity.UserRoleChecker} {
		if _, err := svc.ListMarginViolations(ctx, role, entity.ViolationMXVCallMargin, ""); !errors.Is(err, risk.ErrUnauthorized) {
			t.Errorf("vai trò %q phải bị từ chối, nhận %v", role, err)
		}
	}
}

func TestRiskService_EvaluateAndTriggerViolations(t *testing.T) {
	repo := inmemory.NewInMemoryRiskRepository()
	svc := risk.NewRiskService(repo, nil)
	ctx := context.Background()

	// 1. Account with AF = 75% -> Call Margin Violation
	statusCall := &entity.AccountRiskStatus{
		ID:           "s-01",
		SubAccountID: "00010001-01",
		CustomerName: "Nguyễn Văn A",
		AFRatio:      decimal.NewFromFloat(75.00),
	}
	err := svc.EvaluateAndTriggerViolations(ctx, statusCall)
	require.NoError(t, err)

	updatedCall, err := repo.GetAccountRiskStatus(ctx, "00010001-01")
	require.NoError(t, err)
	assert.Equal(t, entity.RiskLevelCallMargin, updatedCall.Status)

	violationsCall, err := repo.ListMarginViolations(ctx, entity.ViolationMXVCallMargin, "PENDING")
	require.NoError(t, err)
	assert.Len(t, violationsCall, 1)

	// 2. Account with AF = 65% -> Force Close Violation
	statusForce := &entity.AccountRiskStatus{
		ID:           "s-02",
		SubAccountID: "00010001-02",
		CustomerName: "Trần Thị B",
		AFRatio:      decimal.NewFromFloat(65.00),
	}
	err = svc.EvaluateAndTriggerViolations(ctx, statusForce)
	require.NoError(t, err)

	updatedForce, err := repo.GetAccountRiskStatus(ctx, "00010001-02")
	require.NoError(t, err)
	assert.Equal(t, entity.RiskLevelForceClose, updatedForce.Status)

	violationsForce, err := repo.ListMarginViolations(ctx, entity.ViolationMXVForceClose, "PENDING")
	require.NoError(t, err)
	assert.Len(t, violationsForce, 1)
}

func TestRiskService_ActionsWithRoleAuthorization(t *testing.T) {
	repo := inmemory.NewInMemoryRiskRepository()
	svc := risk.NewRiskService(repo, nil)
	ctx := context.Background()

	v := &entity.MarginViolation{
		SubAccountID:       "00010001-05",
		CustomerName:       "Lê Văn C",
		ViolationType:      entity.ViolationMXVCallMargin,
		AFRatioAtViolation: decimal.NewFromFloat(78.00),
	}
	require.NoError(t, svc.CreateMarginViolation(ctx, v))

	// Vai trò lấy từ token đăng nhập = `entity.UserRole*` (`entity/permission.go`),
	// KHÔNG phải `"ROLE_*"` của RBACGuard — xem `canManageRisk`.
	violations, err := svc.ListMarginViolations(ctx, entity.UserRoleRiskManager, entity.ViolationMXVCallMargin, "PENDING")
	require.NoError(t, err)
	require.Len(t, violations, 1)

	// Maker không được phép huỷ lệnh chờ.
	err = svc.CancelPendingOrdersForViolation(ctx, entity.UserRoleMaker, violations[0].ID, "USER1", []string{"ord-1"})
	assert.Equal(t, risk.ErrUnauthorized, err)

	// Risk Manager thì được.
	err = svc.CancelPendingOrdersForViolation(ctx, entity.UserRoleRiskManager, violations[0].ID, "RISK01", []string{"ord-1", "ord-2"})
	require.NoError(t, err)

	updatedV, err := repo.GetMarginViolation(ctx, violations[0].ID)
	require.NoError(t, err)
	assert.Equal(t, entity.ViolationStatusActionTaken, updatedV.Status)
	assert.Equal(t, "RISK01", *updatedV.ActionBy)
}
