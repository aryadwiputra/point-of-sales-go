package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInventoryTables(ctx context.Context) error {
	if err := createProductWarehousesTable(ctx); err != nil {
		return err
	}
	if err := createStockMutationsTable(ctx); err != nil {
		return err
	}
	if err := createStockOpnamesTable(ctx); err != nil {
		return err
	}
	if err := createStockOpnameItemsTable(ctx); err != nil {
		return err
	}
	if err := createStockTransfersTable(ctx); err != nil {
		return err
	}
	return createStockTransferItemsTable(ctx)
}

func createProductWarehousesTable(ctx context.Context) error {
	return schema.Create(ctx, "product_warehouse", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("product_id").Constrained().CascadeOnDelete()
		table.ForeignID("warehouse_id").Constrained().CascadeOnDelete()
		table.Integer("stock").Default(0)
		table.Timestamps()
		table.Unique("product_id", "warehouse_id")
	})
}

func createStockMutationsTable(ctx context.Context) error {
	return schema.Create(ctx, "stock_mutations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("product_id").Constrained().CascadeOnDelete()
		table.ForeignID("warehouse_id").Nullable().Constrained()
		table.String("reference_type")
		table.BigInteger("reference_id").Nullable()
		table.String("mutation_type")
		table.Integer("qty")
		table.Integer("stock_before")
		table.Integer("stock_after")
		table.Text("notes").Nullable()
		table.ForeignID("created_by").Nullable().Constrained().References("users")
		table.Timestamps()
		table.Index("reference_type", "reference_id")
	})
}

func createStockOpnamesTable(ctx context.Context) error {
	return schema.Create(ctx, "stock_opnames", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.String("code").Unique()
		table.ForeignID("warehouse_id").Nullable().Constrained()
		table.String("status").Default("draft")
		table.Text("notes").Nullable()
		table.ForeignID("created_by").Nullable().Constrained().References("users")
		table.ForeignID("finalized_by").Nullable().Constrained().References("users")
		table.Timestamp("finalized_at").Nullable()
		table.Timestamps()
	})
}

func createStockOpnameItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "stock_opname_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("stock_opname_id").Constrained().CascadeOnDelete()
		table.ForeignID("product_id").Constrained().CascadeOnDelete()
		table.Integer("system_stock")
		table.Integer("physical_stock").Nullable()
		table.Integer("difference").Nullable()
		table.String("adjustment_reason").Nullable()
		table.Timestamps()
		table.Unique("stock_opname_id", "product_id")
	})
}

func createStockTransfersTable(ctx context.Context) error {
	return schema.Create(ctx, "stock_transfers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("source_warehouse_id").Constrained().References("warehouses").CascadeOnDelete()
		table.ForeignID("destination_warehouse_id").Constrained().References("warehouses").CascadeOnDelete()
		table.String("document_number").Unique()
		table.String("status").Default("draft")
		table.Text("notes").Nullable()
		table.ForeignID("created_by").Nullable().Constrained().References("users")
		table.Timestamp("completed_at").Nullable()
		table.Timestamps()
	})
}

func createStockTransferItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "stock_transfer_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("stock_transfer_id").Constrained().CascadeOnDelete()
		table.ForeignID("product_id").Constrained().CascadeOnDelete()
		table.Integer("qty")
		table.Timestamps()
	})
}
