package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFbTables(ctx context.Context) error {
	if err := createDineAreasTable(ctx); err != nil {
		return err
	}
	if err := createDineTablesTable(ctx); err != nil {
		return err
	}
	if err := createDineOrdersTable(ctx); err != nil {
		return err
	}
	if err := createDineOrderItemsTable(ctx); err != nil {
		return err
	}
	if err := createModifierGroupsTable(ctx); err != nil {
		return err
	}
	if err := createModifiersTable(ctx); err != nil {
		return err
	}
	if err := createProductModifierGroupsTable(ctx); err != nil {
		return err
	}
	if err := createKitchenStationsTable(ctx); err != nil {
		return err
	}
	if err := createKitchenStationCategoriesTable(ctx); err != nil {
		return err
	}
	if err := createKitchenTicketsTable(ctx); err != nil {
		return err
	}
	return createKitchenTicketItemsTable(ctx)
}

func createDineAreasTable(ctx context.Context) error {
	return schema.Create(ctx, "dine_areas", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Integer("sort_order").Default(0)
		table.Boolean("is_active").Default(true)
		table.Timestamps()
	})
}

func createDineTablesTable(ctx context.Context) error {
	return schema.Create(ctx, "dine_tables", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("dine_area_id").Nullable().Constrained()
		table.String("name")
		table.String("token").Unique()
		table.Integer("capacity").Default(2)
		table.Integer("pos_x").Default(0)
		table.Integer("pos_y").Default(0)
		table.String("shape").Default("square")
		table.Integer("sort_order").Default(0)
		table.Boolean("is_active").Default(true)
		table.Timestamps()
	})
}

func createDineOrdersTable(ctx context.Context) error {
	return schema.Create(ctx, "dine_orders", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("dine_table_id").Constrained().CascadeOnDelete()
		table.ForeignID("customer_id").Nullable().Constrained()
		table.String("access_token").Unique()
		table.String("status").Default("submitted")
		table.String("source").Default("qr")
		table.Text("notes").Nullable()
		table.String("payment_option").Default("pay_at_counter")
		table.String("payment_method").Nullable()
		table.String("payment_status").Nullable()
		table.String("payment_reference").Nullable()
		table.String("payment_url").Nullable()
		table.ForeignID("cashier_id").Nullable().Constrained().References("users")
		table.ForeignID("transaction_id").Nullable().Constrained().CascadeOnDelete()
		table.BigInteger("subtotal").Default(0)
		table.Integer("item_count").Default(0)
		table.Timestamp("submitted_at").Nullable()
		table.Timestamps()
	})
}

func createDineOrderItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "dine_order_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("dine_order_id").Constrained().CascadeOnDelete()
		table.ForeignID("product_id").Constrained().CascadeOnDelete()
		table.Integer("qty").Default(1)
		table.BigInteger("price").Default(0)
		table.Text("note").Nullable()
		table.Timestamp("voided_at").Nullable()
		table.ForeignID("voided_by").Nullable().Constrained().References("users")
		table.String("void_reason").Nullable()
		table.Timestamps()
	})
}

func createModifierGroupsTable(ctx context.Context) error {
	return schema.Create(ctx, "modifier_groups", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("selection_type").Default("single")
		table.Integer("min_select").Default(0)
		table.Integer("max_select").Default(1)
		table.Boolean("is_active").Default(true)
		table.Integer("sort_order").Default(0)
		table.Timestamps()
	})
}

func createModifiersTable(ctx context.Context) error {
	return schema.Create(ctx, "modifiers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("modifier_group_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.BigInteger("price_delta").Default(0)
		table.Boolean("is_default").Default(false)
		table.Boolean("is_active").Default(true)
		table.Integer("sort_order").Default(0)
		table.Timestamps()
	})
}

func createProductModifierGroupsTable(ctx context.Context) error {
	return schema.Create(ctx, "product_modifier_groups", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("product_id").Constrained().CascadeOnDelete()
		table.ForeignID("modifier_group_id").Constrained().CascadeOnDelete()
		table.Integer("sort_order").Default(0)
		table.Timestamps()
		table.Unique("product_id", "modifier_group_id")
	})
}

func createKitchenStationsTable(ctx context.Context) error {
	return schema.Create(ctx, "kitchen_stations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Integer("sort_order").Default(0)
		table.Boolean("is_active").Default(true)
		table.Timestamps()
	})
}

func createKitchenStationCategoriesTable(ctx context.Context) error {
	return schema.Create(ctx, "kitchen_station_categories", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("kitchen_station_id").Constrained().CascadeOnDelete()
		table.String("category")
		table.Integer("sort_order").Default(0)
		table.Timestamps()
		table.Unique("kitchen_station_id", "category")
	})
}

func createKitchenTicketsTable(ctx context.Context) error {
	return schema.Create(ctx, "kitchen_tickets", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("kitchen_station_id").Constrained().CascadeOnDelete()
		table.ForeignID("dine_order_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("transaction_id").Nullable().Constrained().CascadeOnDelete()
		table.String("status").Default("open")
		table.String("order_type").Default("in_store")
		table.Timestamp("placed_at").Nullable()
		table.Timestamp("ready_at").Nullable()
		table.Timestamp("closed_at").Nullable()
		table.Timestamps()
	})
}

func createKitchenTicketItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "kitchen_ticket_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("kitchen_ticket_id").Constrained().CascadeOnDelete()
		table.String("product_name")
		table.Integer("qty").Default(1)
		table.String("modifiers_text").Nullable()
		table.String("note").Nullable()
		table.String("status").Default("queued")
		table.String("cancel_reason").Nullable()
		table.Timestamp("started_at").Nullable()
		table.Timestamp("ready_at").Nullable()
		table.Timestamp("cancelled_at").Nullable()
		table.Timestamps()
	})
}
