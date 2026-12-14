package models

import "time"

// Warehouse stores stock. Type distinguishes the central `main` warehouse of
// the PUSAT outlet from branch/warehouse stock.
type Warehouse struct {
	ID        int64     `json:"id"`
	TenantID  int64     `json:"tenant_id"`
	OutletID  int64     `json:"outlet_id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Type      string    `json:"type" db:",default"`
	Address   *string   `json:"address"`
	Phone     *string   `json:"phone"`
	IsActive  bool      `json:"is_active" db:",default"`
	SortOrder int64     `json:"sort_order" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Tenant *Tenant `json:"tenant,omitzero" model:"belongs_to"`
	Outlet *Outlet `json:"outlet,omitzero" model:"belongs_to"`
}
