package models

import "time"

// DiscountApprovalLog is one approval request raised by a checkout whose
// manual discount crossed the tenant's thresholds: the trail records what was
// requested and how the supervisor responded.
type DiscountApprovalLog struct {
	ID                int64      `json:"id"`
	TenantID          int64      `json:"tenant_id"`
	TransactionID     int64      `json:"transaction_id"`
	CashierID         int64      `json:"cashier_id"`
	RequestedDiscount int64      `json:"requested_discount" db:",default"`
	Status            string     `json:"status"` // pending, approved, denied
	RespondedBy       *int64     `json:"responded_by"`
	RespondedAt       *time.Time `json:"responded_at"`
	Notes             *string    `json:"notes"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`

	Transaction *Transaction `json:"transaction,omitzero" model:"belongs_to"`
}
