package models

import "time"

// DineSession is one table's occupancy: orders and bills hang off it until
// the session closes.
type DineSession struct {
	ID                  int64      `json:"id"`
	TenantID            int64      `json:"tenant_id"`
	DineTableID         int64      `json:"dine_table_id"`
	Status              string     `json:"status" db:",default"`
	GuestCount          int        `json:"guest_count" db:",default"`
	OpenedBy            *int64     `json:"opened_by"`
	OpenedAt            *time.Time `json:"opened_at"`
	ClosedAt            *time.Time `json:"closed_at"`
	MergedIntoSessionID *int64     `json:"merged_into_session_id"`
	Notes               *string    `json:"notes"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`

	Table        *DiningTable `json:"table,omitzero" model:"belongs_to"`
	Bills        []DineBill   `json:"bills,omitzero" model:"has_many"`
	OpenedByUser *User        `json:"opened_by_user,omitzero" model:"belongs_to"`
}
