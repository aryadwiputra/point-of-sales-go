package models

import "time"

// ProductWarehouse is the stock of one product in one warehouse: the pivot
// that keeps per-warehouse quantities. A row is created when a product is
// given stock in a warehouse.
type ProductWarehouse struct {
	_           struct{}  `json:"-"`
	ID          int64     `json:"id"`
	TenantID    int64     `json:"tenant_id"`
	ProductID   int64     `json:"product_id"`
	WarehouseID int64     `json:"warehouse_id"`
	Stock       int       `json:"stock" db:",default"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Product   *Product   `json:"product,omitzero" model:"belongs_to"`
	Warehouse *Warehouse `json:"warehouse,omitzero" model:"belongs_to"`
}

// TableName pins the pivot's table; the default pluralization would look for
// "product_warehouses".
func (ProductWarehouse) TableName() string {
	return "product_warehouse"
}
