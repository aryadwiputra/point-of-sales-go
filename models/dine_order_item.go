package models

import "time"

// DineOrderItem is one product line of a dine order.
type DineOrderItem struct {
	ID               int64      `json:"id"`
	TenantID         int64      `json:"tenant_id"`
	DineOrderID      int64      `json:"dine_order_id"`
	DineBillID       *int64     `json:"dine_bill_id"`
	ProductID        int64      `json:"product_id"`
	UnitID           *int64     `json:"unit_id"`
	ConversionFactor float64    `json:"conversion_factor" db:",default"`
	Qty              int        `json:"qty" db:",default"`
	Price            int64      `json:"price" db:",default"`
	UnitCost         int64      `json:"unit_cost" db:",default"`
	Note             *string    `json:"note"`
	VoidedAt         *time.Time `json:"voided_at"`
	VoidedBy         *int64     `json:"voided_by"`
	VoidReason       *string    `json:"void_reason"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`

	DineOrder *DineOrder `json:"dine_order,omitzero" model:"belongs_to"`
	Product   *Product   `json:"product,omitzero" model:"belongs_to"`
}
