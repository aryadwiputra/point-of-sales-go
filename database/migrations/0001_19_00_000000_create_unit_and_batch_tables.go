package migrations

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createUnitAndBatchTables adds units + product_units (multi-unit catalogue),
// product_batches (FEFO stock), batch allocations on sale details, and the
// unit/conversion columns on carts and transaction details.
func createUnitAndBatchTables(ctx context.Context) error {
	if err := schema.Create(ctx, "units", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Unique()
		table.String("name")
		table.String("symbol")
		table.Timestamps()
	}); err != nil {
		return err
	}

	units := []struct{ code, name, symbol string }{
		{"PCS", "Pieces", "pcs"},
		{"BOX", "Box", "box"},
		{"KARTON", "Karton", "karton"},
		{"KG", "Kilogram", "kg"},
		{"LITER", "Liter", "ltr"},
		{"METER", "Meter", "m"},
		{"PAK", "Pak", "pak"},
		{"DUS", "Dus", "dus"},
	}

	now := time.Now()
	for _, unit := range units {
		if err := db.Table("units").Insert(ctx, db.Values{
			"code":       unit.code,
			"name":       unit.name,
			"symbol":     unit.symbol,
			"created_at": now,
			"updated_at": now,
		}); err != nil {
			return err
		}
	}

	if err := schema.Create(ctx, "product_units", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("product_id").Constrained().CascadeOnDelete().References("products")
		table.ForeignID("unit_id").Constrained().CascadeOnDelete().References("units")
		table.Boolean("is_base").Default(false)
		table.Decimal("conversion_factor", 15, 4).Default(1)
		table.BigInteger("buy_price").Nullable()
		table.BigInteger("sell_price").Nullable()
		table.String("barcode").Nullable()
		table.String("sku_suffix").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "product_batches", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete().References("tenants")
		table.ForeignID("product_id").Constrained().CascadeOnDelete().References("products")
		table.ForeignID("warehouse_id").Nullable().Constrained().References("warehouses")
		table.String("batch_number")
		table.Date("expired_at").Nullable()
		table.Date("received_at").Nullable()
		table.Integer("stock").Default(0)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "transaction_detail_batch_allocations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete().References("tenants")
		table.ForeignID("transaction_detail_id").Constrained().CascadeOnDelete().References("transaction_details")
		table.ForeignID("product_batch_id").Constrained().CascadeOnDelete().References("product_batches")
		table.Integer("qty").Default(0)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "dine_order_item_batch_allocations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete().References("tenants")
		table.ForeignID("dine_order_item_id").Constrained().CascadeOnDelete().References("dine_order_items")
		table.ForeignID("product_batch_id").Constrained().CascadeOnDelete().References("product_batches")
		table.Integer("qty").Default(0)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "carts", func(table *schema.Blueprint) {
		table.ForeignID("unit_id").Nullable().Constrained().References("units")
		table.Decimal("conversion_factor", 15, 4).Default(1)
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "transaction_details", func(table *schema.Blueprint) {
		table.ForeignID("unit_id").Nullable().Constrained().References("units")
		table.ForeignID("product_batch_id").Nullable().Constrained().References("product_batches")
		table.Decimal("conversion_factor", 15, 4).Default(1)
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "dine_order_items", func(table *schema.Blueprint) {
		table.ForeignID("unit_id").Nullable().Constrained().References("units")
		table.Decimal("conversion_factor", 15, 4).Default(1)
	})
}
