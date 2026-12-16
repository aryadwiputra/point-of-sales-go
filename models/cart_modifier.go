package models

import "time"

// CartModifier is one selected modifier option attached to a cart line. It
// snapshots the option (name, price delta) so the line keeps its meaning even
// if the option changes.
type CartModifier struct {
	ID              int64     `json:"id"`
	TenantID        int64     `json:"tenant_id"`
	CartID          int64     `json:"cart_id"`
	ModifierID      int64     `json:"modifier_id"`
	ModifierGroupID int64     `json:"modifier_group_id"`
	Name            string    `json:"name"`
	PriceDelta      int64     `json:"price_delta" db:",default"`
	Cost            int64     `json:"cost" db:",default"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	Cart     *Cart     `json:"cart,omitzero" model:"belongs_to"`
	Modifier *Modifier `json:"modifier,omitzero" model:"belongs_to"`
}
