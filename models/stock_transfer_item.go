package models

import "time"

// StockTransferItem is one product line of a stock transfer.
type StockTransferItem struct {
	ID              int64     `json:"id"`
	TenantID        int64     `json:"tenant_id"`
	StockTransferID int64     `json:"stock_transfer_id"`
	ProductID       int64     `json:"product_id"`
	Qty             int       `json:"qty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	StockTransfer *StockTransfer `json:"stock_transfer,omitzero" model:"belongs_to"`
	Product       *Product       `json:"product,omitzero" model:"belongs_to"`
}
