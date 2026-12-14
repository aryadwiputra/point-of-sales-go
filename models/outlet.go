package models

import "time"

// Outlet is a physical branch of a tenant, with its own stock, shifts, and
// dine-in areas. PUSAT is the non-sales central warehouse/outlet.
type Outlet struct {
	ID             int64     `json:"id"`
	TenantID       int64     `json:"tenant_id"`
	Code           string    `json:"code"`
	Name           string    `json:"name"`
	IsActive       bool      `json:"is_active" db:",default"`
	IsSalesEnabled bool      `json:"is_sales_enabled" db:",default"`
	Address        *string   `json:"address"`
	Phone          *string   `json:"phone"`
	Email          *string   `json:"email"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	Tenant     *Tenant      `json:"tenant,omitzero" model:"belongs_to"`
	Warehouses []Warehouse  `json:"warehouses,omitzero" model:"has_many"`
	Users      []UserOutlet `json:"users,omitzero" model:"belongs_to_many,table=user_outlets"`
}
