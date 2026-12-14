package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPosCoreTables(ctx context.Context) error {
	if err := createProductsTable(ctx); err != nil {
		return err
	}
	if err := createCashierShiftsTable(ctx); err != nil {
		return err
	}
	if err := createShiftCashMovementsTable(ctx); err != nil {
		return err
	}
	if err := createTransactionsTable(ctx); err != nil {
		return err
	}
	if err := createTransactionDetailsTable(ctx); err != nil {
		return err
	}
	if err := createTransactionTendersTable(ctx); err != nil {
		return err
	}
	return createCartsTable(ctx)
}

func createCashierShiftsTable(ctx context.Context) error {
	return schema.Create(ctx, "cashier_shifts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("warehouse_id").Nullable().Constrained()
		table.ForeignID("opened_by").Nullable().References("users")
		table.ForeignID("closed_by").Nullable().References("users")
		table.Timestamp("opened_at").Nullable()
		table.Timestamp("closed_at").Nullable()
		table.BigInteger("opening_cash").Default(0)
		table.BigInteger("expected_cash").Default(0)
		table.BigInteger("actual_cash").Default(0)
		table.BigInteger("cash_sales_total").Default(0)
		table.BigInteger("non_cash_sales_total").Default(0)
		table.BigInteger("cash_refund_total").Default(0)
		table.BigInteger("non_cash_refund_total").Default(0)
		table.Integer("transactions_count").Default(0)
		table.Integer("sales_returns_count").Default(0)
		table.BigInteger("cash_difference").Default(0)
		table.Text("notes").Nullable()
		table.Text("close_notes").Nullable()
		table.String("status").Default("open")
		table.Timestamps()
	})
}

func createShiftCashMovementsTable(ctx context.Context) error {
	return schema.Create(ctx, "shift_cash_movements", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("cashier_shift_id").Constrained().CascadeOnDelete()
		table.String("type")
		table.BigInteger("amount").Default(0)
		table.Text("note").Nullable()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Timestamps()
	})
}

func createTransactionsTable(ctx context.Context) error {
	return schema.Create(ctx, "transactions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("cashier_id").Constrained().References("users").CascadeOnDelete()
		table.ForeignID("cashier_shift_id").Nullable().Constrained()
		table.ForeignID("warehouse_id").Nullable().Constrained()
		table.ForeignID("customer_id").Nullable().Constrained().References("users")
		table.String("invoice").Unique()
		table.String("client_uuid").Nullable().Index()
		table.BigInteger("cash").Default(0)
		table.BigInteger("change").Default(0)
		table.BigInteger("discount").Default(0)
		table.BigInteger("grand_total").Default(0)
		table.String("payment_method").Default("cash")
		table.String("payment_status").Default("paid")
		table.String("payment_reference").Nullable()
		table.String("order_type").Default("in_store")
		table.Text("note").Nullable()
		table.Timestamps()
		table.Index("cashier_shift_id")
	})
}

func createTransactionDetailsTable(ctx context.Context) error {
	return schema.Create(ctx, "transaction_details", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("transaction_id").Constrained().CascadeOnDelete()
		table.ForeignID("product_id").Constrained().CascadeOnDelete()
		table.Integer("qty").Default(1)
		table.BigInteger("price").Default(0)
		table.Text("note").Nullable()
		table.Timestamps()
	})
}

func createTransactionTendersTable(ctx context.Context) error {
	return schema.Create(ctx, "transaction_tenders", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("transaction_id").Constrained().CascadeOnDelete()
		table.String("method").Default("cash")
		table.BigInteger("amount").Default(0)
		table.BigInteger("cash_received").Nullable()
		table.BigInteger("change").Default(0)
		table.String("payment_status").Default("paid")
		table.Timestamp("paid_at").Nullable()
		table.Timestamps()
	})
}

func createCartsTable(ctx context.Context) error {
	return schema.Create(ctx, "carts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("cashier_id").Constrained().References("users").CascadeOnDelete()
		table.ForeignID("warehouse_id").Nullable().Constrained()
		table.ForeignID("product_id").Constrained().CascadeOnDelete()
		table.Integer("qty").Default(1)
		table.BigInteger("price").Default(0)
		table.String("hold_id").Nullable().Index()
		table.Timestamp("held_at").Nullable()
		table.Text("note").Nullable()
		table.Timestamps()
	})
}

func createProductsTable(ctx context.Context) error {
	return schema.Create(ctx, "products", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("sku").Nullable()
		table.String("barcode").Nullable()
		table.BigInteger("price").Default(0)
		table.BigInteger("cost").Default(0)
		table.Boolean("is_active").Default(true)
		table.Timestamps()
		table.Unique("tenant_id", "sku")
		table.Unique("tenant_id", "barcode")
	})
}
