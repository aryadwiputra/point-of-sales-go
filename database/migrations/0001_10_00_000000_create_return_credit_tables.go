package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createReturnCreditTables adds supplier_returns (+ items) and
// customer_credits: the purchasing-chain return document and the store
// credit issued to customers.
func createReturnCreditTables(ctx context.Context) error {
	if err := schema.Create(ctx, "supplier_returns", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("supplier_id").Nullable().Constrained()
		table.ForeignID("warehouse_id").Nullable().Constrained()
		table.ForeignID("goods_receiving_id").Nullable().Constrained()
		table.ForeignID("payable_id").Nullable().Constrained()
		table.String("document_number")
		table.String("status").Default("draft")
		table.Text("notes").Nullable()
		table.Timestamp("returned_at").Nullable()
		table.ForeignID("created_by").Nullable().Constrained().References("users")
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "supplier_return_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("supplier_return_id").Constrained().CascadeOnDelete()
		table.ForeignID("product_id").Constrained()
		table.Integer("qty").Default(0)
		table.BigInteger("unit_price").Default(0)
		table.BigInteger("subtotal").Default(0)
		table.Text("notes").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "customer_credits", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("customer_id").Constrained().CascadeOnDelete()
		table.BigInteger("amount").Default(0)
		table.BigInteger("balance").Default(0)
		table.Text("notes").Nullable()
		table.Timestamps()
	})
}
