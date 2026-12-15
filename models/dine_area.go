package models

import "time"

// DineArea groups dining tables (Indoor, Outdoor, VIP).
type DineArea struct {
	ID        int64     `json:"id"`
	TenantID  int64     `json:"tenant_id"`
	Name      string    `json:"name"`
	SortOrder int       `json:"sort_order" db:",default"`
	IsActive  bool      `json:"is_active" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Tables []DiningTable `json:"tables,omitzero" model:"has_many,foreign_key=dine_area_id"`
}
