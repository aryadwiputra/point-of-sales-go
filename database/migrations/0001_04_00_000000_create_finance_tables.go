package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFinanceTables(ctx context.Context) error {
	if err := createCustomersTable(ctx); err != nil {
		return err
	}
	if err := createSuppliersTable(ctx); err != nil {
		return err
	}
	if err := createReceivablesTable(ctx); err != nil {
		return err
	}
	if err := createReceivablePaymentsTable(ctx); err != nil {
		return err
	}
	if err := createPurchaseOrdersTable(ctx); err != nil {
		return err
	}
	if err := createPayablesTable(ctx); err != nil {
		return err
	}
	if err := createPayablePaymentsTable(ctx); err != nil {
		return err
	}
	if err := createPurchaseOrderItemsTable(ctx); err != nil {
		return err
	}
	if err := createGoodsReceivingsTable(ctx); err != nil {
		return err
	}
	return createGoodsReceivingItemsTable(ctx)
}

func createCustomersTable(ctx context.Context) error {
	return schema.Create(ctx, "customers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("no_telp").Nullable()
		table.Text("address").Nullable()
		table.Boolean("is_loyalty_member").Default(false)
		table.String("member_code").Nullable()
		table.String("loyalty_tier").Nullable()
		table.Integer("loyalty_points").Default(0)
		table.BigInteger("loyalty_total_spent").Default(0)
		table.Integer("loyalty_transaction_count").Default(0)
		table.Timestamp("loyalty_member_since").Nullable()
		table.Timestamp("last_purchase_at").Nullable()
		table.Timestamps()
		table.Unique("tenant_id", "member_code")
	})
}

func createSuppliersTable(ctx context.Context) error {
	return schema.Create(ctx, "suppliers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("phone").Nullable()
		table.String("email").Nullable()
		table.Text("address").Nullable()
		table.Timestamps()
	})
}

func createReceivablesTable(ctx context.Context) error {
	return schema.Create(ctx, "receivables", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("customer_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("transaction_id").Nullable().Constrained().CascadeOnDelete()
		table.String("invoice").Index()
		table.BigInteger("total").Default(0)
		table.BigInteger("paid").Default(0)
		table.Date("due_date").Nullable()
		table.String("status").Default("unpaid")
		table.Text("note").Nullable()
		table.Timestamps()
	})
}

func createReceivablePaymentsTable(ctx context.Context) error {
	return schema.Create(ctx, "receivable_payments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("receivable_id").Constrained().CascadeOnDelete()
		table.Date("paid_at").Nullable()
		table.BigInteger("amount").Default(0)
		table.String("method").Nullable()
		table.ForeignID("user_id").Nullable().Constrained().References("users")
		table.Text("note").Nullable()
		table.String("approval_status").Default("approved")
		table.ForeignID("approved_by").Nullable().Constrained().References("users")
		table.Timestamp("approved_at").Nullable()
		table.Text("approval_note").Nullable()
		table.Timestamps()
	})
}

func createPayablesTable(ctx context.Context) error {
	return schema.Create(ctx, "payables", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("supplier_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("purchase_order_id").Nullable().Constrained().CascadeOnDelete()
		table.String("document_number").Index()
		table.BigInteger("total").Default(0)
		table.BigInteger("paid").Default(0)
		table.Date("due_date").Nullable()
		table.String("status").Default("unpaid")
		table.Text("note").Nullable()
		table.Timestamps()
	})
}

func createPayablePaymentsTable(ctx context.Context) error {
	return schema.Create(ctx, "payable_payments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("payable_id").Constrained().CascadeOnDelete()
		table.Date("paid_at").Nullable()
		table.BigInteger("amount").Default(0)
		table.String("method").Nullable()
		table.ForeignID("user_id").Nullable().Constrained().References("users")
		table.Text("note").Nullable()
		table.Timestamps()
	})
}

func createPurchaseOrdersTable(ctx context.Context) error {
	return schema.Create(ctx, "purchase_orders", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("supplier_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("warehouse_id").Nullable().Constrained()
		table.String("document_number").Index()
		table.String("status").Default("draft")
		table.Text("notes").Nullable()
		table.ForeignID("created_by").Nullable().Constrained().References("users")
		table.Timestamp("ordered_at").Nullable()
		table.Timestamp("completed_at").Nullable()
		table.Timestamps()
	})
}

func createPurchaseOrderItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "purchase_order_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("purchase_order_id").Constrained().CascadeOnDelete()
		table.ForeignID("product_id").Constrained().CascadeOnDelete()
		table.Integer("qty_ordered").Default(0)
		table.Integer("qty_received").Default(0)
		table.BigInteger("unit_price").Default(0)
		table.Timestamps()
	})
}

func createGoodsReceivingsTable(ctx context.Context) error {
	return schema.Create(ctx, "goods_receivings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("purchase_order_id").Constrained().CascadeOnDelete()
		table.ForeignID("supplier_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("warehouse_id").Nullable().Constrained()
		table.String("document_number").Index()
		table.Text("notes").Nullable()
		table.ForeignID("received_by").Nullable().Constrained().References("users")
		table.Timestamp("received_at").Nullable()
		table.Timestamps()
	})
}

func createGoodsReceivingItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "goods_receiving_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("goods_receiving_id").Constrained().CascadeOnDelete()
		table.ForeignID("purchase_order_item_id").Constrained().CascadeOnDelete()
		table.ForeignID("product_id").Constrained().CascadeOnDelete()
		table.Integer("qty_received").Default(0)
		table.Text("notes").Nullable()
		table.Timestamps()
	})
}
