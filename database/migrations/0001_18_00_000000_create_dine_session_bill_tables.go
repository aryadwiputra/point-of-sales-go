package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createDineSessionBillTables adds dine_sessions and dine_bills (bill per
// session, settled as one transaction) and links dine orders to them.
func createDineSessionBillTables(ctx context.Context) error {
	if err := schema.Create(ctx, "dine_sessions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete().References("tenants")
		table.ForeignID("dine_table_id").Constrained().CascadeOnDelete().References("dine_tables")
		table.String("status").Default("open") // open, closed
		table.Integer("guest_count").Default(0)
		table.BigInteger("opened_by").Nullable().Constrained().References("users")
		table.Timestamp("opened_at").Nullable()
		table.Timestamp("closed_at").Nullable()
		table.BigInteger("merged_into_session_id").Nullable().Constrained().References("dine_sessions")
		table.Text("notes").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "dine_bills", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete().References("tenants")
		table.ForeignID("dine_session_id").Constrained().CascadeOnDelete().References("dine_sessions")
		table.Integer("sequence").Default(1)
		table.String("status").Default("open") // open, pending_approval, settled, void
		table.BigInteger("customer_id").Nullable().Constrained().References("customers")
		table.BigInteger("subtotal").Default(0)
		table.BigInteger("discount_total").Default(0)
		table.BigInteger("tax_total").Default(0)
		table.BigInteger("grand_total").Default(0)
		table.BigInteger("transaction_id").Nullable().Constrained().References("transactions")
		table.Timestamp("settled_at").Nullable()
		table.BigInteger("created_by").Nullable().Constrained().References("users")
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "dine_orders", func(table *schema.Blueprint) {
		table.ForeignID("dine_session_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("dine_bill_id").Nullable().Constrained().CascadeOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "dine_order_items", func(table *schema.Blueprint) {
		table.ForeignID("dine_bill_id").Nullable().Constrained().CascadeOnDelete()
	}); err != nil {
		return err
	}

	return nil
}
