package models

import "time"

// SupplierReturnItem is one product line returned to the supplier.
type SupplierReturnItem struct {
	ID               int64     `json:"id"`
	TenantID         int64     `json:"tenant_id"`
	SupplierReturnID int64     `json:"supplier_return_id"`
	ProductID        int64     `json:"product_id"`
	Qty              int       `json:"qty" db:",default"`
	UnitPrice        int64     `json:"unit_price" db:",default"`
	Subtotal         int64     `json:"subtotal" db:",default"`
	Notes            *string   `json:"notes"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	SupplierReturn *SupplierReturn `json:"supplier_return,omitzero" model:"belongs_to"`
	Product        *Product        `json:"product,omitzero" model:"belongs_to"`
}
