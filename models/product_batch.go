package models

import "time"

// ProductBatch is one FEFO stock lot in a warehouse: sales allocate the
// oldest-expiring batches first.
type ProductBatch struct {
	ID          int64      `json:"id"`
	TenantID    int64      `json:"tenant_id"`
	ProductID   int64      `json:"product_id"`
	WarehouseID *int64     `json:"warehouse_id"`
	BatchNumber string     `json:"batch_number"`
	ExpiredAt   *time.Time `json:"expired_at"`
	ReceivedAt  *time.Time `json:"received_at"`
	Stock       int        `json:"stock" db:",default"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Product   *Product   `json:"product,omitzero" model:"belongs_to"`
	Warehouse *Warehouse `json:"warehouse,omitzero" model:"belongs_to"`
}
