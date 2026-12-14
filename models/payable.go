package models

import "time"

// Payable is what the tenant owes a supplier, usually created automatically
// from a goods receiving.
type Payable struct {
	ID              int64      `json:"id"`
	TenantID        int64      `json:"tenant_id"`
	SupplierID      *int64     `json:"supplier_id"`
	PurchaseOrderID *int64     `json:"purchase_order_id"`
	DocumentNumber  string     `json:"document_number"`
	Total           int64      `json:"total" db:",default"`
	Paid            int64      `json:"paid" db:",default"`
	DueDate         *time.Time `json:"due_date"`
	Status          string     `json:"status" db:",default"`
	Note            *string    `json:"note"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Supplier *Supplier        `json:"supplier,omitzero" model:"belongs_to"`
	Payments []PayablePayment `json:"payments,omitzero" model:"has_many"`
}

// Remaining is the unpaid balance.
func (p Payable) Remaining() int64 {
	remaining := p.Total - p.Paid
	if remaining < 0 {
		return 0
	}

	return remaining
}
