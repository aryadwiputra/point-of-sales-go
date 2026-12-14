package models

import "time"

// DineBill is one bill of a dine session: orders hang off it, settlement
// produces one transaction per bill.
type DineBill struct {
	ID            int64      `json:"id"`
	TenantID      int64      `json:"tenant_id"`
	DineSessionID int64      `json:"dine_session_id"`
	Sequence      int        `json:"sequence" db:",default"`
	Status        string     `json:"status" db:",default"`
	CustomerID    *int64     `json:"customer_id"`
	Subtotal      int64      `json:"subtotal" db:",default"`
	DiscountTotal int64      `json:"discount_total" db:",default"`
	TaxTotal      int64      `json:"tax_total" db:",default"`
	GrandTotal    int64      `json:"grand_total" db:",default"`
	TransactionID *int64     `json:"transaction_id"`
	SettledAt     *time.Time `json:"settled_at"`
	CreatedBy     *int64     `json:"created_by"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`

	Session     *DineSession `json:"session,omitzero" model:"belongs_to"`
	Customer    *Customer    `json:"customer,omitzero" model:"belongs_to"`
	Transaction *Transaction `json:"transaction,omitzero" model:"belongs_to"`
}
