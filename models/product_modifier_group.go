package models

import "time"

// ProductModifierGroup attaches a modifier group to a product.
type ProductModifierGroup struct {
	ID              int64     `json:"id"`
	TenantID        int64     `json:"tenant_id"`
	ProductID       int64     `json:"product_id"`
	ModifierGroupID int64     `json:"modifier_group_id"`
	SortOrder       int       `json:"sort_order" db:",default"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	Product *Product       `json:"product,omitzero" model:"belongs_to"`
	Group   *ModifierGroup `json:"group,omitzero" model:"belongs_to"`
}
