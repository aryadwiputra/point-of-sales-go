package models

import "time"

// GoodsReceiving records one delivery against a purchase order: items
// received, stock incremented, and a payable created.
type GoodsReceiving struct {
	ID              int64      `json:"id"`
	TenantID        int64      `json:"tenant_id"`
	PurchaseOrderID int64      `json:"purchase_order_id"`
	SupplierID      *int64     `json:"supplier_id"`
	WarehouseID     *int64     `json:"warehouse_id"`
	DocumentNumber  string     `json:"document_number"`
	Notes           *string    `json:"notes"`
	ReceivedBy      *int64     `json:"received_by"`
	ReceivedAt      *time.Time `json:"received_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	PurchaseOrder *PurchaseOrder       `json:"purchase_order,omitzero" model:"belongs_to"`
	Supplier      *Supplier            `json:"supplier,omitzero" model:"belongs_to"`
	Warehouse     *Warehouse           `json:"warehouse,omitzero" model:"belongs_to"`
	Items         []GoodsReceivingItem `json:"items,omitzero" model:"has_many"`
}
