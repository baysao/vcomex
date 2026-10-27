package entity

import (
	"time"
)

type SmsEmail struct {
	ID           string    `json:"id"`
	CustomerID   string    `json:"customer_id"`
	Channel      string    `json:"channel"` // SMS, EMAIL
	TemplateCode string    `json:"template_code"`
	Recipient    string    `json:"recipient,omitempty"`
	Content      string    `json:"content,omitempty"`
	IsActive     bool      `json:"is_active"`
	VersionID    int64     `json:"version_id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
