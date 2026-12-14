package models

import "time"

// LoyaltyPointHistory is the earn/redeem trail of a member's points.
type LoyaltyPointHistory struct {
	ID            int64     `json:"id"`
	TenantID      int64     `json:"tenant_id"`
	CustomerID    int64     `json:"customer_id"`
	TransactionID *int64    `json:"transaction_id"`
	Type          string    `json:"type"`
	PointsDelta   int       `json:"points_delta"`
	BalanceAfter  int       `json:"balance_after"`
	AmountDelta   int64     `json:"amount_delta" db:",default"`
	Reference     *string   `json:"reference"`
	Notes         *string   `json:"notes"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	Customer    *Customer    `json:"customer,omitzero" model:"belongs_to"`
	Transaction *Transaction `json:"transaction,omitzero" model:"belongs_to"`
}
