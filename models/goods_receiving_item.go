package models

import "time"

// GoodsReceivingItem is one received product line of a goods receiving.
type GoodsReceivingItem struct {
	ID                  int64     `json:"id"`
	TenantID            int64     `json:"tenant_id"`
	GoodsReceivingID    int64     `json:"goods_receiving_id"`
	PurchaseOrderItemID int64     `json:"purchase_order_item_id"`
	ProductID           int64     `json:"product_id"`
	QtyReceived         int       `json:"qty_received" db:",default"`
	Notes               *string   `json:"notes"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`

	GoodsReceiving    *GoodsReceiving    `json:"goods_receiving,omitzero" model:"belongs_to"`
	PurchaseOrderItem *PurchaseOrderItem `json:"purchase_order_item,omitzero" model:"belongs_to"`
	Product           *Product           `json:"product,omitzero" model:"belongs_to"`
}
