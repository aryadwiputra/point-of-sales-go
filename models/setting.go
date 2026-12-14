package models

import "time"

// Setting is a tenant-level key-value configuration (loyalty thresholds,
// receivable approval threshold, WhatsApp gateway toggle, ...). Values are
// stored as text; callers parse them per use.
type Setting struct {
	ID        int64     `json:"id"`
	TenantID  int64     `json:"tenant_id"`
	Key       string    `json:"key"`
	Value     string    `json:"value"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
