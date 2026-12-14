package models

import "time"

// SalesReturnItem is one returned line of a sales return, tied to the
// original transaction detail.
type SalesReturnItem struct {
	ID                  int64     `json:"id"`
	TenantID            int64     `json:"tenant_id"`
	SalesReturnID       int64     `json:"sales_return_id"`
	TransactionDetailID int64     `json:"transaction_detail_id"`
	ProductID           int64     `json:"product_id"`
	QtySold             int       `json:"qty_sold" db:",default"`
	QtyReturnedBefore   int       `json:"qty_returned_before" db:",default"`
	QtyReturn           int       `json:"qty_return" db:",default"`
	UnitPrice           int64     `json:"unit_price" db:",default"`
	Subtotal            int64     `json:"subtotal" db:",default"`
	ReturnReason        string    `json:"return_reason"`
	RestockToInventory  bool      `json:"restock_to_inventory" db:",default"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`

	SalesReturn *SalesReturn       `json:"sales_return,omitzero" model:"belongs_to"`
	Detail      *TransactionDetail `json:"detail,omitzero" model:"belongs_to"`
}
