package models

import "time"

// KitchenStation is a kitchen display destination (Bar, Grill, Pastry).
type KitchenStation struct {
	ID        int64     `json:"id"`
	TenantID  int64     `json:"tenant_id"`
	Name      string    `json:"name"`
	SortOrder int       `json:"sort_order" db:",default"`
	IsActive  bool      `json:"is_active" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Tickets []KitchenTicket `json:"tickets,omitzero" model:"has_many"`
}
