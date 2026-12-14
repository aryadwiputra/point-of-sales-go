package models

import "time"

// AuditLog is one audited change: who did what to which record, with the
// before/after payloads. It is append-only; the UI shows it per tenant.
type AuditLog struct {
	ID            int64     `json:"id"`
	TenantID      int64     `json:"tenant_id"`
	UserID        *int64    `json:"user_id"`
	Event         string    `json:"event"`
	Module        string    `json:"module"`
	AuditableType *string   `json:"auditable_type"`
	AuditableID   *int64    `json:"auditable_id"`
	Description   string    `json:"description"`
	Before        *string   `json:"before"`
	After         *string   `json:"after"`
	Meta          *string   `json:"meta"`
	IPAddress     *string   `json:"ip_address"`
	UserAgent     *string   `json:"user_agent"`
	CreatedAt     time.Time `json:"created_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}
