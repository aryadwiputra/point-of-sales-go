package models

import "time"

// SupplierReturn sends stock back to a supplier: document + items, stock
// decremented, and an optional payable offset.
type SupplierReturn struct {
	ID               int64      `json:"id"`
	TenantID         int64      `json:"tenant_id"`
	SupplierID       *int64     `json:"supplier_id"`
	WarehouseID      *int64     `json:"warehouse_id"`
	GoodsReceivingID *int64     `json:"goods_receiving_id"`
	PayableID        *int64     `json:"payable_id"`
	DocumentNumber   string     `json:"document_number"`
	Status           string     `json:"status" db:",default"`
	Notes            *string    `json:"notes"`
	ReturnedAt       *time.Time `json:"returned_at"`
	CreatedBy        *int64     `json:"created_by"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`

	Supplier  *Supplier            `json:"supplier,omitzero" model:"belongs_to"`
	Warehouse *Warehouse           `json:"warehouse,omitzero" model:"belongs_to"`
	Payable   *Payable             `json:"payable,omitzero" model:"belongs_to"`
	Items     []SupplierReturnItem `json:"items,omitzero" model:"has_many"`
}
