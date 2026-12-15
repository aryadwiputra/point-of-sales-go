package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createPricingRuleQtyBreaksTable adds pricing_rule_qty_breaks: the tiered
// discount steps of a qty-break pricing rule.
func createPricingRuleQtyBreaksTable(ctx context.Context) error {
	return schema.Create(ctx, "pricing_rule_qty_breaks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("pricing_rule_id").Constrained().CascadeOnDelete().References("pricing_rules")
		table.Integer("min_qty").Default(1)
		table.String("discount_type")
		table.BigInteger("discount_value").Default(0)
		table.Integer("sort_order").Default(0)
		table.Timestamps()
	})
}
