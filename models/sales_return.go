package models

import "time"

// SalesReturn is one return of a transaction: a draft document with its
// items, completed into a refund (cash) or store credit.
type SalesReturn struct {
	ID                int64      `json:"id"`
	TenantID          int64      `json:"tenant_id"`
	Code              string     `json:"code"`
	TransactionID     int64      `json:"transaction_id"`
	WarehouseID       *int64     `json:"warehouse_id"`
	CustomerID        *int64     `json:"customer_id"`
	CashierID         *int64     `json:"cashier_id"`
	CashierShiftID    *int64     `json:"cashier_shift_id"`
	Status            string     `json:"status" db:",default"`
	ReturnType        string     `json:"return_type" db:",default"`
	RefundAmount      int64      `json:"refund_amount" db:",default"`
	CreditedAmount    int64      `json:"credited_amount" db:",default"`
	TotalReturnAmount int64      `json:"total_return_amount" db:",default"`
	Notes             *string    `json:"notes"`
	CompletedAt       *time.Time `json:"completed_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`

	Transaction *Transaction      `json:"transaction,omitzero" model:"belongs_to"`
	Customer    *Customer         `json:"customer,omitzero" model:"belongs_to"`
	Items       []SalesReturnItem `json:"items,omitzero" model:"has_many"`
}
