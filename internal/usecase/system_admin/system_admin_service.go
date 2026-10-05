package system_admin

import (
	"context"
	"errors"
	"fmt"
	"time"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

var (
	ErrUnauthorized        = errors.New("unauthorized: missing required admin role")
	ErrMakerCheckerSame    = errors.New("maker and checker cannot be the same user")
	ErrBranchAlreadyExists = errors.New("branch code already exists")
)

type SystemAdminService struct {
	repo port.SystemAdminRepository
}

func NewSystemAdminService(repo port.SystemAdminRepository) *SystemAdminService {
	return &SystemAdminService{repo: repo}
}

// Branch Management (Maker-Checker GD 9999/9998/9997)
func (s *SystemAdminService) CreateBranch(ctx context.Context, reqUserRole string, branch *entity.Branch) error {
	if reqUserRole != string(entity.UserRoleAdmin) {
		return ErrUnauthorized
	}

	existing, _ := s.repo.GetBranchByCode(ctx, branch.BranchCode)
	if existing != nil {
		return ErrBranchAlreadyExists
	}

	if branch.ID == "" {
		branch.ID = fmt.Sprintf("br-%d", time.Now().UnixNano())
	}
	branch.Status = entity.BranchStatusPending
	branch.CreatedAt = time.Now()
	branch.UpdatedAt = time.Now()
	branch.VersionID = 1

	return s.repo.CreateBranch(ctx, branch)
}

func (s *SystemAdminService) ApproveBranch(ctx context.Context, reqUserRole, branchID, checkerID string) error {
	if reqUserRole != string(entity.UserRoleAdmin) {
		return ErrUnauthorized
	}

	branch, err := s.repo.GetBranchByID(ctx, branchID)
	if err != nil {
		return err
	}

	// SoD Rule: Checker cannot be Maker
	if branch.MakerID == checkerID {
		return ErrMakerCheckerSame
	}

	now := time.Now()
	branch.Status = entity.BranchStatusActive
	branch.CheckerID = &checkerID
	branch.ApprovedAt = &now
	branch.UpdatedAt = now
	branch.VersionID++

	return s.repo.UpdateBranch(ctx, branch)
}

func (s *SystemAdminService) RejectBranch(ctx context.Context, reqUserRole, branchID, checkerID string) error {
	if reqUserRole != string(entity.UserRoleAdmin) {
		return ErrUnauthorized
	}

	branch, err := s.repo.GetBranchByID(ctx, branchID)
	if err != nil {
		return err
	}

	if branch.MakerID == checkerID {
		return ErrMakerCheckerSame
	}

	now := time.Now()
	branch.Status = entity.BranchStatusRejected
	branch.CheckerID = &checkerID
	branch.RejectedAt = &now
	branch.UpdatedAt = now
	branch.VersionID++

	return s.repo.UpdateBranch(ctx, branch)
}

func (s *SystemAdminService) ListBranches(ctx context.Context) ([]*entity.Branch, error) {
	return s.repo.ListBranches(ctx)
}

// Trading Calendar Management
func (s *SystemAdminService) SaveCalendarDate(ctx context.Context, reqUserRole string, cal *entity.TradingCalendar) error {
	if reqUserRole != string(entity.UserRoleAdmin) {
		return ErrUnauthorized
	}

	if cal.ID == "" {
		cal.ID = fmt.Sprintf("cal-%s", cal.CalendarDate)
	}
	cal.CreatedAt = time.Now()
	cal.UpdatedAt = time.Now()

	return s.repo.SaveCalendarDate(ctx, cal)
}

func (s *SystemAdminService) ListCalendarDates(ctx context.Context, startDate, endDate string) ([]*entity.TradingCalendar, error) {
	return s.repo.ListCalendarDates(ctx, startDate, endDate)
}

// Message Template Management
func (s *SystemAdminService) SaveTemplate(ctx context.Context, reqUserRole string, tmpl *entity.MessageTemplate) error {
	if reqUserRole != string(entity.UserRoleAdmin) {
		return ErrUnauthorized
	}

	if tmpl.ID == "" {
		tmpl.ID = fmt.Sprintf("tmpl-%d", time.Now().UnixNano())
	}
	if tmpl.Status == "" {
		tmpl.Status = "ACTIVE"
	}
	tmpl.CreatedAt = time.Now()
	tmpl.UpdatedAt = time.Now()

	return s.repo.SaveTemplate(ctx, tmpl)
}

func (s *SystemAdminService) RenderTemplate(ctx context.Context, code string, params map[string]string) (string, error) {
	tmpl, err := s.repo.GetTemplateByCode(ctx, code)
	if err != nil {
		return "", err
	}
	return tmpl.Render(params), nil
}

func (s *SystemAdminService) ListTemplates(ctx context.Context) ([]*entity.MessageTemplate, error) {
	return s.repo.ListTemplates(ctx)
}

// Session Management
func (s *SystemAdminService) CreateSession(ctx context.Context, sess *entity.SystemSession) error {
	if sess.ID == "" {
		sess.ID = fmt.Sprintf("sess-%d", time.Now().UnixNano())
	}
	sess.Status = entity.SessionStatusActive
	sess.LoginAt = time.Now()
	sess.LastActivityAt = time.Now()

	return s.repo.SaveSession(ctx, sess)
}

func (s *SystemAdminService) ListSessions(ctx context.Context, reqUserRole, status string) ([]*entity.SystemSession, error) {
	if reqUserRole != string(entity.UserRoleAdmin) {
		return nil, ErrUnauthorized
	}
	return s.repo.ListSessions(ctx, status)
}

func (s *SystemAdminService) KillSession(ctx context.Context, reqUserRole, sessionID, adminID string) error {
	if reqUserRole != string(entity.UserRoleAdmin) {
		return ErrUnauthorized
	}
	return s.repo.KillSession(ctx, sessionID, adminID)
}

func (s *SystemAdminService) KillAllUserSessions(ctx context.Context, reqUserRole, targetUserID, adminID string) error {
	if reqUserRole != string(entity.UserRoleAdmin) {
		return ErrUnauthorized
	}
	return s.repo.KillUserSessions(ctx, targetUserID, adminID)
}
