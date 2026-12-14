package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createAuditLogTable adds audit_logs: the append-only trail of audited
// changes (who, what, which record, before/after payloads).
func createAuditLogTable(ctx context.Context) error {
	return schema.Create(ctx, "audit_logs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete().References("tenants")
		table.ForeignID("user_id").Nullable().Constrained().References("users")
		table.String("event")
		table.String("module")
		table.String("auditable_type").Nullable()
		table.ForeignID("auditable_id").Nullable()
		table.String("description")
		table.Text("before").Nullable()
		table.Text("after").Nullable()
		table.Text("meta").Nullable()
		table.String("ip_address").Nullable()
		table.String("user_agent").Nullable()
		table.Timestamp("created_at")
	})
}
