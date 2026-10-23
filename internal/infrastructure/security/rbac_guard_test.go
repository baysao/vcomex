package security

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockAuditLogger captures SEV-1 security violation entries for test verification
type mockAuditLogger struct {
	entries []SecurityViolationEntry
}

func (m *mockAuditLogger) LogSecurityViolation(entry SecurityViolationEntry) error {
	m.entries = append(m.entries, entry)
	return nil
}

func TestRBACGuard_MakerCanCreate(t *testing.T) {
	logger := &mockAuditLogger{}
	guard := NewRBACGuard(logger)

	actor := Actor{
		UserID:    "user-001",
		Username:  "maker01",
		Role:      RoleMaker,
		IPAddress: "10.0.0.1",
	}

	err := guard.Enforce(actor, ActionCreate, "cash_transactions")
	assert.NoError(t, err, "Maker should be allowed to CREATE")
	assert.Empty(t, logger.entries, "No SEV-1 log should be generated")
}

func TestRBACGuard_CheckerCanApprove(t *testing.T) {
	logger := &mockAuditLogger{}
	guard := NewRBACGuard(logger)

	actor := Actor{
		UserID:    "user-002",
		Username:  "checker01",
		Role:      RoleChecker,
		IPAddress: "10.0.0.2",
	}

	err := guard.Enforce(actor, ActionApprove, "cash_transactions")
	assert.NoError(t, err, "Checker should be allowed to APPROVE")
	assert.Empty(t, logger.entries, "No SEV-1 log should be generated")
}

func TestRBACGuard_TC_BO_RBAC_01_MakerCannotApprove(t *testing.T) {
	// TC_BO_RBAC_01: Maker cố tình gọi APPROVE -> 403 Forbidden + SEV-1 WORM
	logger := &mockAuditLogger{}
	guard := NewRBACGuard(logger)

	actor := Actor{
		UserID:    "user-001",
		Username:  "maker01",
		Role:      RoleMaker,
		IPAddress: "192.168.1.100",
	}

	err := guard.Enforce(actor, ActionApprove, "cash_transactions")

	require.Error(t, err, "Maker MUST be denied APPROVE access")
	assert.True(t, errors.Is(err, ErrForbidden), "Error must be ErrForbidden (HTTP 403)")
	assert.Contains(t, err.Error(), "ERR_FORBIDDEN")

	// Xác thực SEV-1 audit log được sinh ra
	require.Len(t, logger.entries, 1, "Exactly 1 SEV-1 audit entry must be logged")
	entry := logger.entries[0]
	assert.Equal(t, "SEV-1", entry.Severity)
	assert.Equal(t, "SOD_MAKER_CHECKER_BREACH", entry.ViolationType)
	assert.Equal(t, "user-001", entry.ActorUserID)
	assert.Equal(t, "maker01", entry.ActorUsername)
	assert.Equal(t, RoleMaker, entry.ActorRole)
	assert.Equal(t, ActionApprove, entry.AttemptedAction)
	assert.Equal(t, "cash_transactions", entry.AttemptedResource)
	assert.Equal(t, "192.168.1.100", entry.IPAddress)
	assert.Contains(t, entry.Message, "SECURITY ALERT")
}

func TestRBACGuard_NoTokenReturnsUnauthorized(t *testing.T) {
	logger := &mockAuditLogger{}
	guard := NewRBACGuard(logger)

	// Actor thiếu thông tin xác thực
	actor := Actor{}

	err := guard.Enforce(actor, ActionView, "cash_transactions")

	require.Error(t, err, "Empty actor must be denied")
	assert.True(t, errors.Is(err, ErrUnauthorized), "Error must be ErrUnauthorized (HTTP 401)")
}

func TestRBACGuard_AdminCanManage(t *testing.T) {
	logger := &mockAuditLogger{}
	guard := NewRBACGuard(logger)

	actor := Actor{
		UserID:    "admin-001",
		Username:  "admin01",
		Role:      RoleAdmin,
		IPAddress: "10.0.0.99",
	}

	err := guard.Enforce(actor, ActionManage, "users")
	assert.NoError(t, err, "Admin should be allowed to MANAGE")
}

func TestRBACGuard_CheckerCannotManage(t *testing.T) {
	logger := &mockAuditLogger{}
	guard := NewRBACGuard(logger)

	actor := Actor{
		UserID:    "user-002",
		Username:  "checker01",
		Role:      RoleChecker,
		IPAddress: "10.0.0.2",
	}

	err := guard.Enforce(actor, ActionManage, "users")

	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrForbidden))
	require.Len(t, logger.entries, 1)
	assert.Equal(t, "SEV-1", logger.entries[0].Severity)
}

func TestRBACGuard_EnforceSoD_SelfApprovalBlocked(t *testing.T) {
	logger := &mockAuditLogger{}
	guard := NewRBACGuard(logger)

	err := guard.EnforceSoD("user-001", "user-001", "cash_transactions/123")

	require.Error(t, err, "Self-approval must be blocked")
	assert.Contains(t, err.Error(), "unauthorized checker")

	require.Len(t, logger.entries, 1)
	assert.Equal(t, "SEV-1", logger.entries[0].Severity)
	assert.Equal(t, "SOD_SELF_APPROVAL_BREACH", logger.entries[0].ViolationType)
}

func TestRBACGuard_EnforceSoD_DifferentUsersAllowed(t *testing.T) {
	logger := &mockAuditLogger{}
	guard := NewRBACGuard(logger)

	err := guard.EnforceSoD("user-002", "user-001", "cash_transactions/123")

	assert.NoError(t, err, "Different maker/checker should pass SoD")
	assert.Empty(t, logger.entries)
}

type mockDynamicChecker struct {
	allowed bool
}

func (m *mockDynamicChecker) EnforceDynamicPermission(ctx context.Context, userID string, functionCode string, action string) (bool, error) {
	return m.allowed, nil
}

func TestRBACGuard_EnforceDynamic(t *testing.T) {
	logger := &mockAuditLogger{}
	guard := NewRBACGuard(logger)
	guard.SetDynamicChecker(&mockDynamicChecker{allowed: true})

	actor := Actor{
		UserID:   "usr_01",
		Username: "gdv_an",
		Role:     RoleMaker,
	}

	err := guard.EnforceDynamic(context.Background(), actor, "ORDER_MGMT", ActionCreate)
	assert.NoError(t, err)

	// Case where dynamic checker returns false
	guard.SetDynamicChecker(&mockDynamicChecker{allowed: false})
	err = guard.EnforceDynamic(context.Background(), actor, "ORDER_MGMT", ActionCreate)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "denied action")
}

// 09-46: token thật mang từ vựng A (backoffice_users.role =
// ADMIN/CHECKER/MAKER/RISK_MANAGER). Trước khi thêm alias, Enforce trả
// "unknown role" 403 cho MỌI token thật — phân quyền chết lặng lẽ vì test
// tự đặt header theo từ vựng B (ROLE_*).
func TestRBACGuard_TuVungTokenThatVaoRoleLevel(t *testing.T) {
	cases := []struct {
		name      string
		role      string
		action    string
		wantAllow bool
	}{
		{"tu vung A ADMIN duoc UPDATE", "ADMIN", ActionUpdate, true},
		{"tu vung A CHECKER duoc UPDATE", "CHECKER", ActionUpdate, true},
		{"tu vung A MAKER bi chan UPDATE", "MAKER", ActionUpdate, false},
		{"tu vung A RISK_MANAGER duoc MANAGE", "RISK_MANAGER", ActionManage, true},
		{"tu vung A MAKER van duoc VIEW", "MAKER", ActionView, true},
		// Từ vựng B (Role*) phải giữ nguyên hành vi — không hồi quy.
		{"tu vung B ROLE_CHECKER duoc UPDATE", RoleChecker, ActionUpdate, true},
		{"tu vung B ROLE_MAKER bi chan UPDATE", RoleMaker, ActionUpdate, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			logger := &mockAuditLogger{}
			guard := NewRBACGuard(logger)
			err := guard.Enforce(Actor{UserID: "u1", Role: tc.role}, tc.action, "params/system")
			if tc.wantAllow {
				assert.NoError(t, err)
				assert.Empty(t, logger.entries)
			} else {
				require.Error(t, err)
				assert.ErrorIs(t, err, ErrForbidden)
				require.Len(t, logger.entries, 1, "vi phạm phải ghi SEV-1")
				assert.Equal(t, "SEV-1", logger.entries[0].Severity)
			}
		})
	}
}

// Role lạ = 403 + SEV-1 UNKNOWN_ROLE (không im lặng bỏ qua).
func TestRBACGuard_RoleLa403VaSEV1(t *testing.T) {
	logger := &mockAuditLogger{}
	guard := NewRBACGuard(logger)

	err := guard.Enforce(Actor{UserID: "u9", Role: "GHOST_ROLE"}, ActionUpdate, "params/system")
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrForbidden)
	assert.Contains(t, err.Error(), "unknown role")
	require.Len(t, logger.entries, 1)
	assert.Equal(t, "UNKNOWN_ROLE", logger.entries[0].ViolationType)
	assert.Equal(t, "SEV-1", logger.entries[0].Severity)
}
