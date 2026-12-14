package models

import "time"

// StockTransfer moves stock between warehouses: draft → in_transit →
// completed (or cancelled, returning stock to the source).
type StockTransfer struct {
	ID                     int64      `json:"id"`
	TenantID               int64      `json:"tenant_id"`
	SourceWarehouseID      int64      `json:"source_warehouse_id"`
	DestinationWarehouseID int64      `json:"destination_warehouse_id"`
	DocumentNumber         string     `json:"document_number"`
	Status                 string     `json:"status" db:",default"`
	Notes                  *string    `json:"notes"`
	CreatedBy              *int64     `json:"created_by"`
	CompletedAt            *time.Time `json:"completed_at"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`

	Source      *Warehouse          `json:"source,omitzero" model:"belongs_to"`
	Destination *Warehouse          `json:"destination,omitzero" model:"belongs_to"`
	Items       []StockTransferItem `json:"items,omitzero" model:"has_many"`
}
