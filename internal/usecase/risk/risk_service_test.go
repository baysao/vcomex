package risk_test

import (
	"context"
	"testing"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/usecase/risk"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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

	violations, err := svc.ListMarginViolations(ctx, "ROLE_RISK_MANAGER", entity.ViolationMXVCallMargin, "PENDING")
	require.NoError(t, err)
	require.Len(t, violations, 1)

	// User role cannot cancel orders
	err = svc.CancelPendingOrdersForViolation(ctx, "ROLE_USER", violations[0].ID, "USER1", []string{"ord-1"})
	assert.Equal(t, risk.ErrUnauthorized, err)

	// Risk Manager role can cancel orders
	err = svc.CancelPendingOrdersForViolation(ctx, "ROLE_RISK_MANAGER", violations[0].ID, "RISK01", []string{"ord-1", "ord-2"})
	require.NoError(t, err)

	updatedV, err := repo.GetMarginViolation(ctx, violations[0].ID)
	require.NoError(t, err)
	assert.Equal(t, entity.ViolationStatusActionTaken, updatedV.Status)
	assert.Equal(t, "RISK01", *updatedV.ActionBy)
}
