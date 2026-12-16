package models

import "time"

// Modifier is one option inside a modifier group, with a price delta.
type Modifier struct {
	ID              int64     `json:"id"`
	TenantID        int64     `json:"tenant_id"`
	ModifierGroupID int64     `json:"modifier_group_id"`
	Name            string    `json:"name"`
	PriceDelta      int64     `json:"price_delta" db:",default"`
	Cost            int64     `json:"cost" db:",default"`
	IsDefault       bool      `json:"is_default" db:",default"`
	IsActive        bool      `json:"is_active" db:",default"`
	SortOrder       int       `json:"sort_order" db:",default"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	Group *ModifierGroup `json:"group,omitzero" model:"belongs_to"`
}
