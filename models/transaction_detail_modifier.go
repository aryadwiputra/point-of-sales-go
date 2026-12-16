package models

import "time"

// TransactionDetailModifier snapshots a modifier option onto a transaction
// detail (receipt trail).
type TransactionDetailModifier struct {
	ID              int64     `json:"id"`
	TenantID        int64     `json:"tenant_id"`
	DetailID        int64     `json:"detail_id"`
	ModifierID      int64     `json:"modifier_id"`
	ModifierGroupID int64     `json:"modifier_group_id"`
	Name            string    `json:"name"`
	PriceDelta      int64     `json:"price_delta" db:",default"`
	Cost            int64     `json:"cost" db:",default"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	Detail *TransactionDetail `json:"detail,omitzero" model:"belongs_to"`
}
