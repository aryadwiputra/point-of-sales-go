package models

import "time"

// PurchaseOrderItem is one product line of a purchase order.
type PurchaseOrderItem struct {
	ID              int64     `json:"id"`
	TenantID        int64     `json:"tenant_id"`
	PurchaseOrderID int64     `json:"purchase_order_id"`
	ProductID       int64     `json:"product_id"`
	QtyOrdered      int       `json:"qty_ordered" db:",default"`
	QtyReceived     int       `json:"qty_received" db:",default"`
	UnitPrice       int64     `json:"unit_price" db:",default"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	PurchaseOrder *PurchaseOrder `json:"purchase_order,omitzero" model:"belongs_to"`
	Product       *Product       `json:"product,omitzero" model:"belongs_to"`
}
