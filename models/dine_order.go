package models

import "time"

// DineOrder is one customer order from a table QR: submitted → accepted →
// completed (or rejected/cancelled). Stock leaves at accept.
type DineOrder struct {
	ID               int64      `json:"id"`
	TenantID         int64      `json:"tenant_id"`
	DineTableID      int64      `json:"dine_table_id"`
	DineSessionID    *int64     `json:"dine_session_id"`
	DineBillID       *int64     `json:"dine_bill_id"`
	CustomerID       *int64     `json:"customer_id"`
	AccessToken      string     `json:"access_token"`
	Status           string     `json:"status" db:",default"`
	Source           string     `json:"source" db:",default"`
	Notes            *string    `json:"notes"`
	PaymentOption    string     `json:"payment_option" db:",default"`
	PaymentMethod    *string    `json:"payment_method"`
	PaymentStatus    *string    `json:"payment_status"`
	PaymentReference *string    `json:"payment_reference"`
	PaymentURL       *string    `json:"payment_url"`
	CashierID        *int64     `json:"cashier_id"`
	TransactionID    *int64     `json:"transaction_id"`
	Subtotal         int64      `json:"subtotal" db:",default"`
	ItemCount        int        `json:"item_count" db:",default"`
	SubmittedAt      *time.Time `json:"submitted_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`

	Table   *DiningTable    `json:"table,omitzero" model:"belongs_to"`
	Bill    *DineBill       `json:"bill,omitzero" model:"belongs_to"`
	Session *DineSession    `json:"session,omitzero" model:"belongs_to"`
	Items   []DineOrderItem `json:"items,omitzero" model:"has_many"`
}
