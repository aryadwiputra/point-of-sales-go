package models

import "time"

// SubscriptionStatus is the lifecycle state of a subscription.
type SubscriptionStatus string

const (
	SubscriptionActive  SubscriptionStatus = "active"
	SubscriptionPastDue SubscriptionStatus = "past_due"
	SubscriptionEnded   SubscriptionStatus = "ended"
)

// Subscription links a tenant to a plan.
type Subscription struct {
	ID        int64              `json:"id"`
	TenantID  int64              `json:"tenant_id"`
	PlanID    int64              `json:"plan_id"`
	Status    SubscriptionStatus `json:"status" db:",default"`
	StartsAt  *time.Time         `json:"starts_at"`
	EndsAt    *time.Time         `json:"ends_at"`
	CreatedAt time.Time          `json:"created_at"`
	UpdatedAt time.Time          `json:"updated_at"`

	Tenant *Tenant `json:"tenant,omitzero" model:"belongs_to"`
	Plan   *Plan   `json:"plan,omitzero" model:"belongs_to"`
}
