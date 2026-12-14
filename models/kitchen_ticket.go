package models

import "time"

// KitchenTicket is one kitchen work order for a station: open → ready →
// closed (or cancelled). Items snapshot display data only.
type KitchenTicket struct {
	ID               int64      `json:"id"`
	TenantID         int64      `json:"tenant_id"`
	KitchenStationID int64      `json:"kitchen_station_id"`
	DineOrderID      *int64     `json:"dine_order_id"`
	TransactionID    *int64     `json:"transaction_id"`
	Status           string     `json:"status" db:",default"`
	OrderType        string     `json:"order_type" db:",default"`
	PlacedAt         *time.Time `json:"placed_at"`
	ReadyAt          *time.Time `json:"ready_at"`
	ClosedAt         *time.Time `json:"closed_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`

	Station *KitchenStation     `json:"station,omitzero" model:"belongs_to"`
	Items   []KitchenTicketItem `json:"items,omitzero" model:"has_many"`
}
