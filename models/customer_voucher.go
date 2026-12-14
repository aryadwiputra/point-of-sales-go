package models

import "time"

// CustomerVoucher is one voucher issued to a customer, with a unique code,
// discount, minimum order, and validity window.
type CustomerVoucher struct {
	ID                int64      `json:"id"`
	TenantID          int64      `json:"tenant_id"`
	CustomerID        int64      `json:"customer_id"`
	OutletID          *int64     `json:"outlet_id"`
	Code              string     `json:"code"`
	Name              string     `json:"name"`
	DiscountType      string     `json:"discount_type"`
	DiscountValue     int64      `json:"discount_value" db:",default"`
	MinimumOrder      int64      `json:"minimum_order" db:",default"`
	IsActive          bool       `json:"is_active" db:",default"`
	IsUsed            bool       `json:"is_used" db:",default"`
	StartsAt          *time.Time `json:"starts_at"`
	ExpiresAt         *time.Time `json:"expires_at"`
	UsedAt            *time.Time `json:"used_at"`
	UsedTransactionID *int64     `json:"used_transaction_id"`
	Notes             *string    `json:"notes"`
	CreatedBy         *int64     `json:"created_by"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`

	Customer *Customer `json:"customer,omitzero" model:"belongs_to"`
}
