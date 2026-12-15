package models

import "time"

// DiningTable is one table with a QR token customers scan to self-order.
type DiningTable struct {
	ID         int64     `json:"id"`
	TenantID   int64     `json:"tenant_id"`
	DineAreaID *int64    `json:"dine_area_id"`
	Name       string    `json:"name"`
	Token      string    `json:"token"`
	Capacity   int       `json:"capacity" db:",default"`
	PosX       int       `json:"pos_x" db:",default"`
	PosY       int       `json:"pos_y" db:",default"`
	Shape      string    `json:"shape" db:",default"`
	SortOrder  int       `json:"sort_order" db:",default"`
	IsActive   bool      `json:"is_active" db:",default"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Area   *DineArea   `json:"area,omitzero" model:"belongs_to,foreign_key=dine_area_id"`
	Orders []DineOrder `json:"orders,omitzero" model:"has_many"`
}

// TableName pins the table; the default pluralization would look for
// "dining_tables".
func (DiningTable) TableName() string {
	return "dine_tables"
}
