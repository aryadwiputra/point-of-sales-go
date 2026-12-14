package models

import "time"

// LoyaltyTier is a membership tier (Regular, Silver, Gold, Platinum) with a
// minimum-total-spent threshold. Tier definitions come from settings, but a
// table lets tenants override thresholds and track tier history.
type LoyaltyTier struct {
	ID           int64     `json:"id"`
	TenantID     int64     `json:"tenant_id"`
	Name         string    `json:"name"`
	Label        string    `json:"label"`
	MinimumSpent int64     `json:"minimum_spent" db:",default"`
	IsDefault    bool      `json:"is_default" db:",default"`
	SortOrder    int       `json:"sort_order" db:",default"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
