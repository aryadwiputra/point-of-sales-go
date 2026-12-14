package models

import "time"

// Category groups products (F&B station routing, pricing rule targets, and
// catalog browsing).
type Category struct {
	ID        int64     `json:"id"`
	TenantID  int64     `json:"tenant_id"`
	Name      string    `json:"name"`
	SortOrder int       `json:"sort_order" db:",default"`
	IsActive  bool      `json:"is_active" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Products []Product `json:"products,omitzero" model:"has_many"`
}
