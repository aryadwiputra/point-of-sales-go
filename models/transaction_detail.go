package models

import "time"

// TransactionDetail is one sold line of a transaction.
type TransactionDetail struct {
	ID               int64     `json:"id"`
	TenantID         int64     `json:"tenant_id"`
	TransactionID    int64     `json:"transaction_id"`
	ProductID        int64     `json:"product_id"`
	Qty              int       `json:"qty" db:",default"`
	Price            int64     `json:"price" db:",default"`
	Cost             int64     `json:"cost" db:",default"`
	Note             *string   `json:"note"`
	UnitID           *int64    `json:"unit_id"`
	ProductBatchID   *int64    `json:"product_batch_id"`
	ConversionFactor float64   `json:"conversion_factor" db:",default"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	Transaction *Transaction `json:"transaction,omitzero" model:"belongs_to"`
}
