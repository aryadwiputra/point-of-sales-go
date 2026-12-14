package models

import "time"

// StockOpname is one physical stock count session at one warehouse: draft
// until finalized, then it adjusts stock and writes mutations.
type StockOpname struct {
	ID          int64      `json:"id"`
	TenantID    int64      `json:"tenant_id"`
	Code        string     `json:"code"`
	WarehouseID *int64     `json:"warehouse_id"`
	Status      string     `json:"status" db:",default"`
	Notes       *string    `json:"notes"`
	CreatedBy   *int64     `json:"created_by"`
	FinalizedBy *int64     `json:"finalized_by"`
	FinalizedAt *time.Time `json:"finalized_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Warehouse *Warehouse        `json:"warehouse,omitzero" model:"belongs_to"`
	Items     []StockOpnameItem `json:"items,omitzero" model:"has_many"`
}
