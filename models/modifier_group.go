package models

import "time"

// ModifierGroup is a set of choices for a product (size, sugar level).
type ModifierGroup struct {
	ID            int64     `json:"id"`
	TenantID      int64     `json:"tenant_id"`
	Name          string    `json:"name"`
	SelectionType string    `json:"selection_type" db:",default"`
	MinSelect     int       `json:"min_select" db:",default"`
	MaxSelect     int       `json:"max_select" db:",default"`
	IsActive      bool      `json:"is_active" db:",default"`
	SortOrder     int       `json:"sort_order" db:",default"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	Modifiers []Modifier `json:"modifiers,omitzero" model:"has_many"`
}
