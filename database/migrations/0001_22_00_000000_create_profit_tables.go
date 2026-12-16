package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createProfitTables adds the profit trail of a transaction: one row per
// sold line with its computed margin (net sell minus cost), plus the cost
// snapshot columns used to compute it.
func createProfitTables(ctx context.Context) error {
	if err := schema.Create(ctx, "profits", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("tenant_id")
		table.ForeignID("transaction_id").Constrained().CascadeOnDelete().References("transactions")
		table.BigInteger("total").Default(0)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "modifiers", func(table *schema.Blueprint) {
		table.Integer("cost").Default(0)
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "cart_modifiers", func(table *schema.Blueprint) {
		table.Integer("cost").Default(0)
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "transaction_detail_modifiers", func(table *schema.Blueprint) {
		table.Integer("cost").Default(0)
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "transaction_details", func(table *schema.Blueprint) {
		table.BigInteger("cost").Default(0)
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "dine_order_items", func(table *schema.Blueprint) {
		table.BigInteger("unit_cost").Default(0)
	}); err != nil {
		return err
	}

	return nil
}
