package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSettingsAndCategoriesTables(ctx context.Context) error {
	if err := createSettingsTable(ctx); err != nil {
		return err
	}
	if err := createCategoriesTable(ctx); err != nil {
		return err
	}
	if err := addCategoryColumns(ctx); err != nil {
		return err
	}

	return nil
}

func createSettingsTable(ctx context.Context) error {
	return schema.Create(ctx, "settings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().References("tenants")
		table.String("key")
		table.Text("value")
		table.Timestamps()
	})
}

func createCategoriesTable(ctx context.Context) error {
	return schema.Create(ctx, "categories", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().References("tenants")
		table.String("name")
		table.Integer("sort_order").Default(0)
		table.Boolean("is_active").Default(true)
		table.Timestamps()
	})
}

// addCategoryColumns points products, kitchen station categories, and pricing
// rules at the new categories table instead of free-text category labels.
func addCategoryColumns(ctx context.Context) error {
	if err := schema.Alter(ctx, "products", func(table *schema.Blueprint) {
		table.ForeignID("category_id").Nullable().Constrained().References("categories")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "kitchen_station_categories", func(table *schema.Blueprint) {
		table.ForeignID("category_id").Nullable().Constrained().References("categories")
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "pricing_rules", func(table *schema.Blueprint) {
		table.ForeignID("category_id").Nullable().Constrained().References("categories")
	})
}
