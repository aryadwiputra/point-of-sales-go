package models

import "time"

// TransactionDetailBatchAllocation records how a sold line's qty was drawn
// from batches (FEFO), preserving the stock trail.
type TransactionDetailBatchAllocation struct {
	ID                  int64     `json:"id"`
	TenantID            int64     `json:"tenant_id"`
	TransactionDetailID int64     `json:"transaction_detail_id"`
	ProductBatchID      int64     `json:"product_batch_id"`
	Qty                 int       `json:"qty" db:",default"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`

	TransactionDetail *TransactionDetail `json:"transaction_detail,omitzero" model:"belongs_to"`
	ProductBatch      *ProductBatch      `json:"product_batch,omitzero" model:"belongs_to"`
}

// DineOrderItemBatchAllocation is the dine-order twin of the detail
// allocation.
type DineOrderItemBatchAllocation struct {
	ID              int64     `json:"id"`
	TenantID        int64     `json:"tenant_id"`
	DineOrderItemID int64     `json:"dine_order_item_id"`
	ProductBatchID  int64     `json:"product_batch_id"`
	Qty             int       `json:"qty" db:",default"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	DineOrderItem *DineOrderItem `json:"dine_order_item,omitzero" model:"belongs_to"`
	ProductBatch  *ProductBatch  `json:"product_batch,omitzero" model:"belongs_to"`
}
