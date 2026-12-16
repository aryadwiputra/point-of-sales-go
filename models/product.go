package models

import "time"

// Product is a sellable item. Phase 2 keeps it minimal (catalog for the POS);
// units, batches, and stock arrive in the inventory phase.
type Product struct {
	ID         int64     `json:"id"`
	TenantID   int64     `json:"tenant_id"`
	Name       string    `json:"name"`
	SKU        *string   `json:"sku"`
	Barcode    *string   `json:"barcode"`
	Price      int64     `json:"price" db:",default"`
	Cost       int64     `json:"cost" db:",default"`
	CategoryID *int64    `json:"category_id"`
	MinStock   int       `json:"min_stock" db:",default"`
	MaxStock   int       `json:"max_stock" db:",default"`
	TaxType    string    `json:"tax_type" db:",default"`
	TaxRate    float64   `json:"tax_rate" db:",default"`
	IsActive   bool      `json:"is_active" db:",default"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Category *Category `json:"category,omitzero" model:"belongs_to"`
}
