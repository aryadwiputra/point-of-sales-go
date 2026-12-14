package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createSalesReturnTables adds sales_returns + sales_return_items: the
// return document (draft → completed, refund cash or store credit) and its
// lines tied to transaction details.
func createSalesReturnTables(ctx context.Context) error {
	if err := schema.Create(ctx, "sales_returns", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete().References("tenants")
		table.String("code").Unique()
		table.ForeignID("transaction_id").Constrained().CascadeOnDelete().References("transactions")
		table.ForeignID("warehouse_id").Nullable().Constrained().References("warehouses")
		table.ForeignID("customer_id").Nullable().Constrained().References("customers")
		table.ForeignID("cashier_id").Nullable().Constrained().References("users")
		table.ForeignID("cashier_shift_id").Nullable().Constrained().References("cashier_shifts")
		table.String("status").Default("draft")
		table.String("return_type").Default("refund_cash")
		table.BigInteger("refund_amount").Default(0)
		table.BigInteger("credited_amount").Default(0)
		table.BigInteger("total_return_amount").Default(0)
		table.Text("notes").Nullable()
		table.Timestamp("completed_at").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	// The credit issued by a return points at the return document.
	if err := schema.Alter(ctx, "customer_credits", func(table *schema.Blueprint) {
		table.ForeignID("sales_return_id").Nullable().Constrained().References("sales_returns")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "sales_return_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete().References("tenants")
		table.ForeignID("sales_return_id").Constrained().CascadeOnDelete().References("sales_returns")
		table.ForeignID("transaction_detail_id").Constrained().CascadeOnDelete().References("transaction_details")
		table.ForeignID("product_id").Constrained().CascadeOnDelete().References("products")
		table.Integer("qty_sold").Default(0)
		table.Integer("qty_returned_before").Default(0)
		table.Integer("qty_return").Default(0)
		table.BigInteger("unit_price").Default(0)
		table.BigInteger("subtotal").Default(0)
		table.String("return_reason")
		table.Boolean("restock_to_inventory").Default(true)
		table.Timestamps()
	})
}
