package models

import "time"

// Receivable is what a customer owes, from a pay_later transaction: total,
// paid, due date, and status (unpaid/partial/paid/overdue).
type Receivable struct {
	ID            int64      `json:"id"`
	TenantID      int64      `json:"tenant_id"`
	CustomerID    *int64     `json:"customer_id"`
	TransactionID *int64     `json:"transaction_id"`
	Invoice       string     `json:"invoice"`
	Total         int64      `json:"total" db:",default"`
	Paid          int64      `json:"paid" db:",default"`
	DueDate       *time.Time `json:"due_date"`
	Status        string     `json:"status" db:",default"`
	Note          *string    `json:"note"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`

	Customer    *Customer           `json:"customer,omitzero" model:"belongs_to"`
	Transaction *Transaction        `json:"transaction,omitzero" model:"belongs_to"`
	Payments    []ReceivablePayment `json:"payments,omitzero" model:"has_many"`
}

// Remaining is the unpaid balance.
func (r Receivable) Remaining() int64 {
	remaining := r.Total - r.Paid
	if remaining < 0 {
		return 0
	}

	return remaining
}
