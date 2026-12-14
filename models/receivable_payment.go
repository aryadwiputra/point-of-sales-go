package models

import "time"

// ReceivablePayment is one payment against a receivable. Payments above the
// approval threshold stay pending until approved; only approved payments
// count toward the receivable's paid balance.
type ReceivablePayment struct {
	ID             int64      `json:"id"`
	TenantID       int64      `json:"tenant_id"`
	ReceivableID   int64      `json:"receivable_id"`
	PaidAt         *time.Time `json:"paid_at"`
	Amount         int64      `json:"amount" db:",default"`
	Method         *string    `json:"method"`
	UserID         *int64     `json:"user_id"`
	Note           *string    `json:"note"`
	ApprovalStatus string     `json:"approval_status" db:",default"`
	ApprovedBy     *int64     `json:"approved_by"`
	ApprovedAt     *time.Time `json:"approved_at"`
	ApprovalNote   *string    `json:"approval_note"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	Receivable *Receivable `json:"receivable,omitzero" model:"belongs_to"`
}
