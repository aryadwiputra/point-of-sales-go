package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createComplexPricingTables adds pricing_rule_bundle_items and
// pricing_rule_buy_get_items: the participants of bundle and buy-X-get-Y
// rules evaluated by the pricing engine's complex stage.
func createComplexPricingTables(ctx context.Context) error {
	if err := schema.Create(ctx, "pricing_rule_bundle_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("pricing_rule_id").Constrained().CascadeOnDelete().References("pricing_rules")
		table.ForeignID("product_id").Constrained().CascadeOnDelete().References("products")
		table.Integer("qty").Default(1)
		table.Integer("sort_order").Default(0)
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "pricing_rule_buy_get_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("pricing_rule_id").Constrained().CascadeOnDelete().References("pricing_rules")
		table.ForeignID("product_id").Constrained().CascadeOnDelete().References("products")
		table.String("role").Default("buy")
		table.Integer("qty").Default(1)
		table.Integer("sort_order").Default(0)
		table.Timestamps()
	})
}
