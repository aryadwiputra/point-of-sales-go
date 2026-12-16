package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createCustomerSegmentTables adds the CRM segmentation: named segments
// (manual or auto-rule based) and their customer memberships. Segments carry
// the tenant so two tenants can define the same rule set independently.
func createCustomerSegmentTables(ctx context.Context) error {
	if err := schema.Create(ctx, "customer_segments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().References("tenants")
		table.String("name")
		table.String("slug").Unique()
		table.String("type") // manual | auto
		table.Boolean("is_active").Default(true)
		table.Text("description").Nullable()
		table.String("auto_rule_type").Nullable()
		table.JSON("rule_config").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "customer_segment_memberships", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("customer_id").Constrained().CascadeOnDelete().References("customers")
		table.ForeignID("customer_segment_id").Constrained().CascadeOnDelete().References("customer_segments")
		table.String("source") // manual | auto
		table.Timestamp("matched_at").Nullable()
		table.Timestamps()
	})
}

// createCustomerCampaignTables adds the CRM campaign trail: campaigns with
// their audience filters and snapshot, plus one log per targeted customer
// (the WhatsApp send status lives on the log).
func createCustomerCampaignTables(ctx context.Context) error {
	if err := schema.Create(ctx, "customer_campaigns", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().References("tenants")
		table.String("name")
		table.String("type") // promo_broadcast | invoice_share | due_date_reminder | repeat_order_reminder
		table.String("status").Default("draft")
		table.String("channel").Default("internal") // internal | whatsapp_link
		table.String("context_key").Nullable().Unique()
		table.JSON("audience_filters").Nullable()
		table.JSON("audience_snapshot").Nullable()
		table.Text("message_template").Nullable()
		table.Timestamp("processed_at").Nullable()
		table.ForeignID("created_by").Nullable().Constrained().References("users")
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "customer_campaign_logs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("customer_campaign_id").Constrained().CascadeOnDelete().References("customer_campaigns")
		table.ForeignID("customer_id").Nullable().Constrained().References("customers")
		table.ForeignID("transaction_id").Nullable().Constrained().References("transactions")
		table.ForeignID("receivable_id").Nullable().Constrained().References("receivables")
		table.String("channel")
		table.String("status") // pending | ready_to_send | sent | skipped
		table.JSON("payload").Nullable()
		table.Timestamp("sent_at").Nullable()
		table.Timestamps()
	})
}
