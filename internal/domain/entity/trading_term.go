package entity

import (
	"time"
)

type TradingTerm struct {
	ID               string     `json:"id"`
	CustomerID       string     `json:"customer_id"`
	AgreedTerms      bool       `json:"agreed_terms"`
	AgreedPrivacy    bool       `json:"agreed_privacy"`
	AgreedMxvSharing bool       `json:"agreed_mxv_sharing"`
	EffectiveDate    *time.Time `json:"effective_date,omitempty"`
	ExpiryDate       *time.Time `json:"expiry_date,omitempty"`
	VersionID        int64      `json:"version_id"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}
