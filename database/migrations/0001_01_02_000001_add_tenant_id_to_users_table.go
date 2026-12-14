package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addTenantIDToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.ForeignID("tenant_id").Nullable().Constrained()
		table.String("role").Default("cashier")
	})
}
