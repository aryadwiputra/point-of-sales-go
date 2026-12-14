package models

import "time"

// PriceList is a named set of product prices for a customer scope
// (all, walk_in, registered, member, or a segment).
type PriceList struct {
	ID            int64     `json:"id"`
	TenantID      int64     `json:"tenant_id"`
	OutletID      *int64    `json:"outlet_id"`
	Name          string    `json:"name"`
	Slug          string    `json:"slug"`
	CustomerScope string    `json:"customer_scope"`
	IsActive      bool      `json:"is_active" db:",default"`
	Priority      int       `json:"priority" db:",default"`
	Notes         *string   `json:"notes"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	Items []PriceListItem `json:"items,omitzero" model:"has_many"`
}

// PriceListItem is one product's special price inside a price list.
type PriceListItem struct {
	ID          int64     `json:"id"`
	TenantID    int64     `json:"tenant_id"`
	PriceListID int64     `json:"price_list_id"`
	ProductID   int64     `json:"product_id"`
	Price       int64     `json:"price"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	PriceList *PriceList `json:"price_list,omitzero" model:"belongs_to"`
	Product   *Product   `json:"product,omitzero" model:"belongs_to"`
}
