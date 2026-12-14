package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTenantsTable(ctx context.Context) error {
	return schema.Create(ctx, "tenants", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Timestamps()
	})
}

func createPlansTable(ctx context.Context) error {
	return schema.Create(ctx, "plans", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("slug").Unique()
		table.BigInteger("price").Default(0)
		table.Timestamps()
	})
}

func createSubscriptionsTable(ctx context.Context) error {
	return schema.Create(ctx, "subscriptions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("plan_id").Constrained()
		table.String("status").Default("active")
		table.Timestamp("starts_at").Nullable()
		table.Timestamp("ends_at").Nullable()
		table.Timestamps()
	})
}

func createOutletsTable(ctx context.Context) error {
	return schema.Create(ctx, "outlets", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.String("code")
		table.String("name")
		table.Boolean("is_active").Default(true)
		table.Boolean("is_sales_enabled").Default(true)
		table.Text("address").Nullable()
		table.String("phone").Nullable()
		table.String("email").Nullable()
		table.Timestamps()
	})
}

func createWarehousesTable(ctx context.Context) error {
	return schema.Create(ctx, "warehouses", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("outlet_id").Constrained().CascadeOnDelete()
		table.String("code")
		table.String("name")
		table.String("type").Default("warehouse")
		table.Text("address").Nullable()
		table.String("phone").Nullable()
		table.Boolean("is_active").Default(true)
		table.Integer("sort_order").Default(0)
		table.Timestamps()
	})
}

func createUserOutletsTable(ctx context.Context) error {
	return schema.Create(ctx, "user_outlets", func(table *schema.Blueprint) {
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("outlet_id").Constrained().CascadeOnDelete()
		table.Boolean("is_default").Default(false)
		table.Timestamps()
		table.Unique("user_id", "outlet_id")
	})
}

// createTenantMembershipsTable adds tenant-scoped membership to user_outlets:
// one user may belong to several tenants, and Resolve picks the active one
// from the session.
func createTenantMembershipsTable(ctx context.Context) error {
	return schema.Create(ctx, "tenant_memberships", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Boolean("is_default").Default(false)
		table.Timestamps()
		table.Unique("tenant_id", "user_id")
	})
}
