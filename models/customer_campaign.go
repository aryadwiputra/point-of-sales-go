package models

import "time"

// CustomerCampaign is one marketing or share run: it targets an audience
// (filters + the snapshot of who matched) and keeps a log per customer.
// The context key makes auto-created campaigns (invoice share) idempotent.
type CustomerCampaign struct {
	ID               int64      `json:"id"`
	TenantID         int64      `json:"tenant_id"`
	Name             string     `json:"name"`
	Type             string     `json:"type"` // promo_broadcast | invoice_share | due_date_reminder | repeat_order_reminder
	Status           string     `json:"status" db:",default"`
	Channel          string     `json:"channel" db:",default"`
	ContextKey       *string    `json:"context_key"`
	AudienceFilters  *string    `json:"audience_filters"`
	AudienceSnapshot *string    `json:"audience_snapshot"`
	MessageTemplate  *string    `json:"message_template"`
	ProcessedAt      *time.Time `json:"processed_at"`
	CreatedBy        *int64     `json:"created_by"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`

	Logs []CustomerCampaignLog `json:"logs,omitzero" model:"has_many"`
}
