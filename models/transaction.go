package models

import "time"

// Transaction is one checkout: a document with tender, details, and totals.
type Transaction struct {
	ID                     int64      `json:"id"`
	TenantID               int64      `json:"tenant_id"`
	CashierID              int64      `json:"cashier_id"`
	CashierShiftID         *int64     `json:"cashier_shift_id"`
	WarehouseID            *int64     `json:"warehouse_id"`
	CustomerID             *int64     `json:"customer_id"`
	Invoice                string     `json:"invoice"`
	ClientUUID             *string    `json:"client_uuid"`
	Customer               *Customer  `json:"customer,omitzero" model:"belongs_to"`
	Cashier                *User      `json:"cashier,omitzero" model:"belongs_to"`
	Cash                   int64      `json:"cash" db:",default"`
	Change                 int64      `json:"change" db:",default"`
	Discount               int64      `json:"discount" db:",default"`
	ManualDiscount         int64      `json:"manual_discount" db:",default"`
	DiscountApprovalStatus string     `json:"discount_approval_status,omitzero"`
	DiscountApprovedBy     *int64     `json:"discount_approved_by"`
	DiscountApprovedAt     *time.Time `json:"discount_approved_at"`
	CreditUsed             int64      `json:"credit_used" db:",default"`
	GrandTotal             int64      `json:"grand_total" db:",default"`
	TaxRate                *float64   `json:"tax_rate"`
	TaxTotal               int64      `json:"tax_total" db:",default"`
	CustomerNPWP           *string    `json:"customer_npwp"`
	PaymentMethod          string     `json:"payment_method" db:",default"`
	PaymentStatus          string     `json:"payment_status" db:",default"`
	PaymentReference       *string    `json:"payment_reference"`
	OrderType              string     `json:"order_type" db:",default"`
	Note                   *string    `json:"note"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`

	Warehouse *Warehouse          `json:"warehouse,omitzero" model:"belongs_to"`
	Details   []TransactionDetail `json:"details,omitzero" model:"has_many"`
	Tenders   []TransactionTender `json:"tenders,omitzero" model:"has_many"`
}
