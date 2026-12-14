package models

import "time"

// TransactionTender is one payment against a transaction. A transaction may
// have several tenders (split payment).
type TransactionTender struct {
	ID               int64      `json:"id"`
	TenantID         int64      `json:"tenant_id"`
	TransactionID    int64      `json:"transaction_id"`
	Method           string     `json:"method" db:",default"`
	Amount           int64      `json:"amount" db:",default"`
	CashReceived     *int64     `json:"cash_received"`
	Change           int64      `json:"change" db:",default"`
	PaymentStatus    string     `json:"payment_status" db:",default"`
	PaymentReference *string    `json:"payment_reference"`
	PaymentURL       *string    `json:"payment_url"`
	QRString         *string    `json:"qr_string"`
	OrderReference   *string    `json:"order_reference"`
	PaidAt           *time.Time `json:"paid_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`

	Transaction *Transaction `json:"transaction,omitzero" model:"belongs_to"`
}
