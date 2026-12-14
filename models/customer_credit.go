package models

import "time"

// CustomerCredit is store credit issued to a customer (e.g. from a return):
// an amount with a balance that later purchases can draw down.
type CustomerCredit struct {
	ID            int64     `json:"id"`
	TenantID      int64     `json:"tenant_id"`
	CustomerID    int64     `json:"customer_id"`
	SalesReturnID *int64    `json:"sales_return_id"`
	Amount        int64     `json:"amount" db:",default"`
	Balance       int64     `json:"balance" db:",default"`
	Notes         *string   `json:"notes"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	Customer *Customer `json:"customer,omitzero" model:"belongs_to"`
}
