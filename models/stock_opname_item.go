package models

import "time"

// StockOpnameItem is one counted product inside an opname session.
type StockOpnameItem struct {
	ID               int64     `json:"id"`
	TenantID         int64     `json:"tenant_id"`
	StockOpnameID    int64     `json:"stock_opname_id"`
	ProductID        int64     `json:"product_id"`
	SystemStock      int       `json:"system_stock"`
	PhysicalStock    *int      `json:"physical_stock"`
	Difference       *int      `json:"difference"`
	AdjustmentReason *string   `json:"adjustment_reason"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	StockOpname *StockOpname `json:"stock_opname,omitzero" model:"belongs_to"`
	Product     *Product     `json:"product,omitzero" model:"belongs_to"`
}
