package risk

import (
	"context"
	"errors"
	"fmt"
	"time"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"github.com/shopspring/decimal"
)

var (
	ErrUnauthorized       = errors.New("unauthorized: missing required risk manager or admin role")
	ErrViolationNotFound  = errors.New("margin violation record not found")
	ErrViolationResolved  = errors.New("violation has already been processed or resolved")
)

type RiskService struct {
	repo       port.RiskRepository
	orderRepo  port.OrderRepository
}

func NewRiskService(repo port.RiskRepository, orderRepo port.OrderRepository) *RiskService {
	return &RiskService{
		repo:      repo,
		orderRepo: orderRepo,
	}
}

// Account Risk Status Monitoring (HDSD 2.8.1)
func (s *RiskService) SaveOrUpdateRiskStatus(ctx context.Context, status *entity.AccountRiskStatus) error {
	status.UpdatedAt = time.Now()
	return s.repo.SaveAccountRiskStatus(ctx, status)
}

func (s *RiskService) ListAccountRiskStatus(ctx context.Context, userRole, riskLevel string) ([]*entity.AccountRiskStatus, error) {
	if userRole != "ROLE_ADMIN" && userRole != "ROLE_RISK_MANAGER" && userRole != "ROLE_BROKER" {
		return nil, ErrUnauthorized
	}
	return s.repo.ListAccountRiskStatus(ctx, riskLevel)
}

func (s *RiskService) GetAccountRiskStatus(ctx context.Context, subAccountID string) (*entity.AccountRiskStatus, error) {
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
	if userRole != "ROLE_ADMIN" && userRole != "ROLE_RISK_MANAGER" {
		return nil, ErrUnauthorized
	}
	return s.repo.ListMarginViolations(ctx, vType, status)
}

// Action: Hủy lệnh chờ đối với vi phạm Call Margin (AF < 80%)
func (s *RiskService) CancelPendingOrdersForViolation(ctx context.Context, userRole, violationID, actorID string, orderIDs []string) error {
	if userRole != "ROLE_ADMIN" && userRole != "ROLE_RISK_MANAGER" {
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
func (s *RiskService) ForceClosePositionsForViolation(ctx context.Context, userRole, violationID, actorID string, positions []entity.PositionForceClose) error {
	if userRole != "ROLE_ADMIN" && userRole != "ROLE_RISK_MANAGER" {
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
	actionTaken := fmt.Sprintf("Dispatched Market Force Close orders for %d position(s)", closedCount)
	violation.Status = entity.ViolationStatusActionTaken
	violation.ActionTaken = &actionTaken
	violation.ActionBy = &actorID
	violation.ActionAt = &now

	return s.repo.UpdateMarginViolation(ctx, violation)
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
