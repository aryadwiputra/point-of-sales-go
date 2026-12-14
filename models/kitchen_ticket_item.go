package models

import "time"

// KitchenTicketItem is one product line on a kitchen ticket: queued →
// cooking → ready (or cancelled).
type KitchenTicketItem struct {
	ID              int64      `json:"id"`
	TenantID        int64      `json:"tenant_id"`
	KitchenTicketID int64      `json:"kitchen_ticket_id"`
	ProductName     string     `json:"product_name"`
	Qty             int        `json:"qty" db:",default"`
	ModifiersText   *string    `json:"modifiers_text"`
	Note            *string    `json:"note"`
	Status          string     `json:"status" db:",default"`
	CancelReason    *string    `json:"cancel_reason"`
	StartedAt       *time.Time `json:"started_at"`
	ReadyAt         *time.Time `json:"ready_at"`
	CancelledAt     *time.Time `json:"cancelled_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Ticket *KitchenTicket `json:"ticket,omitzero" model:"belongs_to"`
}
