package models

import (
	"time"
)

// CashierShift is one cashier's working session at one warehouse.
type CashierShift struct {
	ID                 int64      `json:"id"`
	TenantID           int64      `json:"tenant_id"`
	UserID             int64      `json:"user_id"`
	WarehouseID        *int64     `json:"warehouse_id"`
	OpenedBy           *int64     `json:"opened_by"`
	ClosedBy           *int64     `json:"closed_by"`
	OpenedAt           *time.Time `json:"opened_at"`
	ClosedAt           *time.Time `json:"closed_at"`
	OpeningCash        int64      `json:"opening_cash" db:",default"`
	ExpectedCash       int64      `json:"expected_cash" db:",default"`
	ActualCash         int64      `json:"actual_cash" db:",default"`
	CashSalesTotal     int64      `json:"cash_sales_total" db:",default"`
	NonCashSalesTotal  int64      `json:"non_cash_sales_total" db:",default"`
	CashRefundTotal    int64      `json:"cash_refund_total" db:",default"`
	NonCashRefundTotal int64      `json:"non_cash_refund_total" db:",default"`
	TransactionsCount  int        `json:"transactions_count" db:",default"`
	SalesReturnsCount  int        `json:"sales_returns_count" db:",default"`
	CashDifference     int64      `json:"cash_difference" db:",default"`
	Notes              *string    `json:"notes"`
	CloseNotes         *string    `json:"close_notes"`
	Status             string     `json:"status" db:",default"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`

	User         *User               `json:"user,omitzero" model:"belongs_to"`
	Transactions []Transaction       `json:"transactions,omitzero" model:"has_many"`
	Movements    []ShiftCashMovement `json:"movements,omitzero" model:"has_many"`
}
