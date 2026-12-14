package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createModifierSnapshotTables adds cart_modifiers (modifier options chosen on
// a cart line) and transaction_detail_modifiers (the receipt trail of those
// options). Both snapshot name + price delta so history stays intact when an
// option changes.
func createModifierSnapshotTables(ctx context.Context) error {
	if err := schema.Create(ctx, "cart_modifiers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().References("tenants")
		table.ForeignID("cart_id").Constrained().References("carts")
		table.ForeignID("modifier_id").Constrained().References("modifiers")
		table.ForeignID("modifier_group_id").Constrained().References("modifier_groups")
		table.String("name")
		table.BigInteger("price_delta").Default(0)
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "transaction_detail_modifiers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().References("tenants")
		table.ForeignID("detail_id").Constrained().References("transaction_details")
		table.ForeignID("modifier_id").Constrained().References("modifiers")
		table.ForeignID("modifier_group_id").Constrained().References("modifier_groups")
		table.String("name")
		table.BigInteger("price_delta").Default(0)
		table.Timestamps()
	})
}
