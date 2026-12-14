package models

import "time"

// ShiftCashMovement is cash in/out inside a shift.
type ShiftCashMovement struct {
	ID             int64     `json:"id"`
	TenantID       int64     `json:"tenant_id"`
	CashierShiftID int64     `json:"cashier_shift_id"`
	Type           string    `json:"type"`
	Amount         int64     `json:"amount" db:",default"`
	Note           *string   `json:"note"`
	UserID         int64     `json:"user_id"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	Shift *CashierShift `json:"shift,omitzero" model:"belongs_to"`
	User  *User         `json:"user,omitzero" model:"belongs_to"`
}
