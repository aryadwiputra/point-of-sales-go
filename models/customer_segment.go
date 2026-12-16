package models

import "time"

// CustomerSegment is one named customer group: either curated by hand
// (manual) or derived from a rule over the customer's activity (auto). The
// rule config is JSON keyed by the auto rule type.
type CustomerSegment struct {
	ID           int64     `json:"id"`
	TenantID     int64     `json:"tenant_id"`
	Name         string    `json:"name"`
	Slug         string    `json:"slug"`
	Type         string    `json:"type"` // manual | auto
	IsActive     bool      `json:"is_active" db:",default"`
	Description  *string   `json:"description"`
	AutoRuleType *string   `json:"auto_rule_type"`
	RuleConfig   *string   `json:"rule_config"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	Memberships []CustomerSegmentMembership `json:"memberships,omitzero" model:"has_many"`
}
