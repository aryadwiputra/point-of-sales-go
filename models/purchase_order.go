package models

import "time"

// PurchaseOrder is a formal order to a supplier: draft → ordered →
// partial_received/completed, or cancelled.
type PurchaseOrder struct {
	ID             int64      `json:"id"`
	TenantID       int64      `json:"tenant_id"`
	SupplierID     *int64     `json:"supplier_id"`
	WarehouseID    *int64     `json:"warehouse_id"`
	DocumentNumber string     `json:"document_number"`
	Status         string     `json:"status" db:",default"`
	Notes          *string    `json:"notes"`
	CreatedBy      *int64     `json:"created_by"`
	OrderedAt      *time.Time `json:"ordered_at"`
	CompletedAt    *time.Time `json:"completed_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	Supplier  *Supplier           `json:"supplier,omitzero" model:"belongs_to"`
	Warehouse *Warehouse          `json:"warehouse,omitzero" model:"belongs_to"`
	Items     []PurchaseOrderItem `json:"items,omitzero" model:"has_many"`
}
