package models

import "time"

// KitchenStationCategory maps a product category to a kitchen station.
type KitchenStationCategory struct {
	ID               int64     `json:"id"`
	TenantID         int64     `json:"tenant_id"`
	KitchenStationID int64     `json:"kitchen_station_id"`
	Category         string    `json:"category"`
	CategoryID       *int64    `json:"category_id"`
	SortOrder        int       `json:"sort_order" db:",default"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	Station *KitchenStation `json:"station,omitzero" model:"belongs_to"`
}
