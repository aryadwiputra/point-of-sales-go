package models

import "time"

// TenantMembership is one row of tenant_memberships: a user's membership of a
// tenant, with the is_default flag. One account can sign into several
// tenants; tenants.Resolve picks the active one from the session.
type TenantMembership struct {
	ID        int64     `json:"id"`
	TenantID  int64     `json:"tenant_id"`
	UserID    int64     `json:"user_id"`
	IsDefault bool      `json:"is_default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Tenant *Tenant `json:"tenant,omitzero" model:"belongs_to"`
	User   *User   `json:"user,omitzero" model:"belongs_to"`
}
