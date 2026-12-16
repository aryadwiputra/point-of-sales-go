package models

import "time"

// Profit is the computed margin of one sold line: net sell price minus the
// cost at the time of sale. A negative row reverses margin on a return.
type Profit struct {
	ID            int64     `json:"id"`
	TenantID      int64     `json:"tenant_id"`
	TransactionID int64     `json:"transaction_id"`
	Total         int64     `json:"total" db:",default"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	Transaction *Transaction `json:"transaction,omitzero" model:"belongs_to"`
}
