package entity

import (
	"strings"
	"time"
)

type BranchStatus string

const (
	BranchStatusActive   BranchStatus = "ACTIVE"
	BranchStatusInactive BranchStatus = "INACTIVE"
	BranchStatusPending  BranchStatus = "PENDING_APPROVAL"
	BranchStatusRejected BranchStatus = "REJECTED"
)

// Branch represents an organizational branch in the platform
type Branch struct {
	ID         string       `json:"id"`
	BranchCode string       `json:"branch_code"`
	BranchName string       `json:"branch_name"`
	Address    string       `json:"address"`
	Phone      string       `json:"phone"`
	Email      string       `json:"email"`
	Status     BranchStatus `json:"status"`
	MakerID    string       `json:"maker_id"`
	CheckerID  *string      `json:"checker_id,omitempty"`
	ApprovedAt *time.Time   `json:"approved_at,omitempty"`
	RejectedAt *time.Time   `json:"rejected_at,omitempty"`
	CreatedAt  time.Time    `json:"created_at"`
	UpdatedAt  time.Time    `json:"updated_at"`
	VersionID  int64        `json:"version_id"`
}

// MarketHours maps exchange codes (e.g., "CBOT", "CME") to session time ranges
type MarketHours struct {
	ExchangeCode string `json:"exchange_code"`
	OpenTime     string `json:"open_time"`  // e.g. "07:00"
	CloseTime    string `json:"close_time"` // e.g. "17:00"
	IsOpen       bool   `json:"is_open"`
}

// TradingCalendar represents working and holiday dates for exchanges
type TradingCalendar struct {
	ID           string        `json:"id"`
	CalendarDate string        `json:"calendar_date"` // YYYY-MM-DD
	IsHoliday    bool          `json:"is_holiday"`
	HolidayName  string        `json:"holiday_name"`
	MarketHours  []MarketHours `json:"market_hours"`
	MakerID      string        `json:"maker_id"`
	CheckerID    *string       `json:"checker_id,omitempty"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
}

type TemplateChannel string

const (
	TemplateChannelSMS   TemplateChannel = "SMS"
	TemplateChannelEmail TemplateChannel = "EMAIL"
)

type TemplateVariable struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Example     string `json:"example"`
}

// MessageTemplate represents notification templates (SMS/Email)
type MessageTemplate struct {
	ID           string             `json:"id"`
	TemplateCode string             `json:"template_code"`
	TemplateName string             `json:"template_name"`
	Channel      TemplateChannel    `json:"channel"`
	Subject      string             `json:"subject"`
	Content      string             `json:"content"`
	Variables    []TemplateVariable `json:"variables"`
	Status       string             `json:"status"` // ACTIVE / INACTIVE
	MakerID      string             `json:"maker_id"`
	CheckerID    *string            `json:"checker_id,omitempty"`
	CreatedAt    time.Time          `json:"created_at"`
	UpdatedAt    time.Time          `json:"updated_at"`
}

// Render compiles the template content replacing {{var_name}} with values
func (mt *MessageTemplate) Render(params map[string]string) string {
	res := mt.Content
	for k, v := range params {
		res = strings.ReplaceAll(res, "{{"+k+"}}", v)
	}
	return res
}

type SessionStatus string

const (
	SessionStatusActive  SessionStatus = "ACTIVE"
	SessionStatusExpired SessionStatus = "EXPIRED"
	SessionStatusKilled  SessionStatus = "KILLED"
)

// SystemSession represents an active user session in the platform
type SystemSession struct {
	ID             string        `json:"id"`
	SessionID      string        `json:"session_id"`
	UserID         string        `json:"user_id"`
	UserRole       string        `json:"user_role"`
	IPAddress      string        `json:"ip_address"`
	UserAgent      string        `json:"user_agent"`
	LoginAt        time.Time     `json:"login_at"`
	LastActivityAt time.Time     `json:"last_activity_at"`
	Status         SessionStatus `json:"status"`
	KilledBy       *string       `json:"killed_by,omitempty"`
	KilledAt       *time.Time    `json:"killed_at,omitempty"`
}
