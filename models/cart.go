package models

import "time"

// Cart is one open POS line: cashier, product, qty, price. Lines with a
// hold_id are parked (held); the rest are the active cart.
type Cart struct {
	ID               int64      `json:"id"`
	TenantID         int64      `json:"tenant_id"`
	CashierID        int64      `json:"cashier_id"`
	WarehouseID      *int64     `json:"warehouse_id"`
	ProductID        int64      `json:"product_id"`
	Qty              int        `json:"qty" db:",default"`
	Price            int64      `json:"price" db:",default"`
	HoldID           *string    `json:"hold_id"`
	HoldLabel        *string    `json:"hold_label"`
	HeldAt           *time.Time `json:"held_at"`
	Note             *string    `json:"note"`
	UnitID           *int64     `json:"unit_id"`
	ConversionFactor float64    `json:"conversion_factor" db:",default"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`

	Warehouse *Warehouse     `json:"warehouse,omitzero" model:"belongs_to"`
	Unit      *Unit          `json:"unit,omitzero" model:"belongs_to"`
	Modifiers []CartModifier `json:"modifiers,omitzero" model:"has_many"`
}
