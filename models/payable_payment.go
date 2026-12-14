package models

import "time"

// PayablePayment is one payment against a payable.
type PayablePayment struct {
	ID        int64      `json:"id"`
	TenantID  int64      `json:"tenant_id"`
	PayableID int64      `json:"payable_id"`
	PaidAt    *time.Time `json:"paid_at"`
	Amount    int64      `json:"amount" db:",default"`
	Method    *string    `json:"method"`
	UserID    *int64     `json:"user_id"`
	Note      *string    `json:"note"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	Payable *Payable `json:"payable,omitzero" model:"belongs_to"`
}
