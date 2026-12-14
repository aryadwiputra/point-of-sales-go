package models

import "time"

// StockMutation is one inventory movement: the audit trail of stock. Every
// stock change (initial, sale, opname, transfer, purchase) writes one.
type StockMutation struct {
	ID            int64     `json:"id"`
	TenantID      int64     `json:"tenant_id"`
	ProductID     int64     `json:"product_id"`
	WarehouseID   *int64    `json:"warehouse_id"`
	ReferenceType string    `json:"reference_type"`
	ReferenceID   *int64    `json:"reference_id"`
	MutationType  string    `json:"mutation_type"`
	Qty           int       `json:"qty"`
	StockBefore   int       `json:"stock_before"`
	StockAfter    int       `json:"stock_after"`
	Notes         *string   `json:"notes"`
	CreatedBy     *int64    `json:"created_by"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	Product   *Product   `json:"product,omitzero" model:"belongs_to"`
	Warehouse *Warehouse `json:"warehouse,omitzero" model:"belongs_to"`
}
