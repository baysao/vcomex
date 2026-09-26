package inmemory

import (
	"context"
	"errors"
	"sync"
	"time"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

var (
	ErrBranchNotFound   = errors.New("branch not found")
	ErrCalendarNotFound = errors.New("calendar date not found")
	ErrTemplateNotFound = errors.New("template not found")
	ErrSessionNotFound  = errors.New("session not found")
)

type InMemorySystemAdminRepository struct {
	mu        sync.RWMutex
	branches  map[string]*entity.Branch
	calendars map[string]*entity.TradingCalendar
	templates map[string]*entity.MessageTemplate
	sessions  map[string]*entity.SystemSession
}

func NewInMemorySystemAdminRepository() port.SystemAdminRepository {
	return &InMemorySystemAdminRepository{
		branches:  make(map[string]*entity.Branch),
		calendars: make(map[string]*entity.TradingCalendar),
		templates: make(map[string]*entity.MessageTemplate),
		sessions:  make(map[string]*entity.SystemSession),
	}
}

// Branch operations
func (r *InMemorySystemAdminRepository) CreateBranch(ctx context.Context, branch *entity.Branch) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.branches[branch.ID] = branch
	return nil
}

func (r *InMemorySystemAdminRepository) UpdateBranch(ctx context.Context, branch *entity.Branch) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.branches[branch.ID]; !exists {
		return ErrBranchNotFound
	}
	r.branches[branch.ID] = branch
	return nil
}

func (r *InMemorySystemAdminRepository) GetBranchByID(ctx context.Context, id string) (*entity.Branch, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if b, ok := r.branches[id]; ok {
		return b, nil
	}
	return nil, ErrBranchNotFound
}

func (r *InMemorySystemAdminRepository) GetBranchByCode(ctx context.Context, code string) (*entity.Branch, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, b := range r.branches {
		if b.BranchCode == code {
			return b, nil
		}
	}
	return nil, ErrBranchNotFound
}

func (r *InMemorySystemAdminRepository) ListBranches(ctx context.Context) ([]*entity.Branch, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]*entity.Branch, 0, len(r.branches))
	for _, b := range r.branches {
		list = append(list, b)
	}
	return list, nil
}

// Calendar operations
func (r *InMemorySystemAdminRepository) SaveCalendarDate(ctx context.Context, cal *entity.TradingCalendar) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.calendars[cal.CalendarDate] = cal
	return nil
}

func (r *InMemorySystemAdminRepository) GetCalendarDate(ctx context.Context, dateStr string) (*entity.TradingCalendar, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if c, ok := r.calendars[dateStr]; ok {
		return c, nil
	}
	return nil, ErrCalendarNotFound
}

func (r *InMemorySystemAdminRepository) ListCalendarDates(ctx context.Context, startDate, endDate string) ([]*entity.TradingCalendar, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]*entity.TradingCalendar, 0)
	for _, c := range r.calendars {
		if (startDate == "" || c.CalendarDate >= startDate) && (endDate == "" || c.CalendarDate <= endDate) {
			list = append(list, c)
		}
	}
	return list, nil
}

// Template operations
func (r *InMemorySystemAdminRepository) SaveTemplate(ctx context.Context, tmpl *entity.MessageTemplate) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.templates[tmpl.TemplateCode] = tmpl
	return nil
}

func (r *InMemorySystemAdminRepository) GetTemplateByCode(ctx context.Context, code string) (*entity.MessageTemplate, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if t, ok := r.templates[code]; ok {
		return t, nil
	}
	return nil, ErrTemplateNotFound
}

func (r *InMemorySystemAdminRepository) ListTemplates(ctx context.Context) ([]*entity.MessageTemplate, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]*entity.MessageTemplate, 0, len(r.templates))
	for _, t := range r.templates {
		list = append(list, t)
	}
	return list, nil
}

// Session operations
func (r *InMemorySystemAdminRepository) SaveSession(ctx context.Context, sess *entity.SystemSession) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.sessions[sess.SessionID] = sess
	return nil
}

func (r *InMemorySystemAdminRepository) GetSessionByID(ctx context.Context, sessionID string) (*entity.SystemSession, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if s, ok := r.sessions[sessionID]; ok {
		return s, nil
	}
	return nil, ErrSessionNotFound
}

func (r *InMemorySystemAdminRepository) ListSessions(ctx context.Context, status string) ([]*entity.SystemSession, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]*entity.SystemSession, 0)
	for _, s := range r.sessions {
		if status == "" || string(s.Status) == status {
			list = append(list, s)
		}
	}
	return list, nil
}

func (r *InMemorySystemAdminRepository) KillSession(ctx context.Context, sessionID string, killedBy string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	sess, ok := r.sessions[sessionID]
	if !ok {
		return ErrSessionNotFound
	}

	now := time.Now()
	sess.Status = entity.SessionStatusKilled
	sess.KilledBy = &killedBy
	sess.KilledAt = &now
	return nil
}

func (r *InMemorySystemAdminRepository) KillUserSessions(ctx context.Context, userID string, killedBy string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	for _, s := range r.sessions {
		if s.UserID == userID && s.Status == entity.SessionStatusActive {
			s.Status = entity.SessionStatusKilled
			s.KilledBy = &killedBy
			s.KilledAt = &now
		}
	}
	return nil
}
