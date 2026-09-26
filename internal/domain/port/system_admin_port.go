package port

import (
	"context"

	"fcom-trading-platform/internal/domain/entity"
)

type SystemAdminRepository interface {
	// Branch Management
	CreateBranch(ctx context.Context, branch *entity.Branch) error
	UpdateBranch(ctx context.Context, branch *entity.Branch) error
	GetBranchByID(ctx context.Context, id string) (*entity.Branch, error)
	GetBranchByCode(ctx context.Context, code string) (*entity.Branch, error)
	ListBranches(ctx context.Context) ([]*entity.Branch, error)

	// Trading Calendar Management
	SaveCalendarDate(ctx context.Context, cal *entity.TradingCalendar) error
	GetCalendarDate(ctx context.Context, dateStr string) (*entity.TradingCalendar, error)
	ListCalendarDates(ctx context.Context, startDate, endDate string) ([]*entity.TradingCalendar, error)

	// Message Template Management
	SaveTemplate(ctx context.Context, tmpl *entity.MessageTemplate) error
	GetTemplateByCode(ctx context.Context, code string) (*entity.MessageTemplate, error)
	ListTemplates(ctx context.Context) ([]*entity.MessageTemplate, error)

	// Session Management
	SaveSession(ctx context.Context, sess *entity.SystemSession) error
	GetSessionByID(ctx context.Context, sessionID string) (*entity.SystemSession, error)
	ListSessions(ctx context.Context, status string) ([]*entity.SystemSession, error)
	KillSession(ctx context.Context, sessionID string, killedBy string) error
	KillUserSessions(ctx context.Context, userID string, killedBy string) error
}
