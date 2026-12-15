package models

import "time"

// ProductUnit is the pivot of a product's alternative units: is_base marks
// the stock unit, conversion_factor multiplies base qty into this unit.
type ProductUnit struct {
	ID               int64     `json:"id"`
	ProductID        int64     `json:"product_id"`
	UnitID           int64     `json:"unit_id"`
	IsBase           bool      `json:"is_base" db:",default"`
	ConversionFactor float64   `json:"conversion_factor" db:",default"`
	BuyPrice         *int64    `json:"buy_price"`
	SellPrice        *int64    `json:"sell_price"`
	Barcode          *string   `json:"barcode"`
	SkuSuffix        *string   `json:"sku_suffix"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	Product *Product `json:"product,omitzero" model:"belongs_to"`
	Unit    *Unit    `json:"unit,omitzero" model:"belongs_to"`
}
