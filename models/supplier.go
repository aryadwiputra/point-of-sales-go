package models

import "time"

// Supplier is a vendor the tenant buys from: source of purchase orders and
// payables.
type Supplier struct {
	ID        int64     `json:"id"`
	TenantID  int64     `json:"tenant_id"`
	Name      string    `json:"name"`
	Phone     *string   `json:"phone"`
	Email     *string   `json:"email"`
	Address   *string   `json:"address"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Payables []Payable `json:"payables,omitzero" model:"has_many"`
}
