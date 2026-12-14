package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCrmApiTables(ctx context.Context) error {
	if err := createLoyaltyPointHistoriesTable(ctx); err != nil {
		return err
	}
	if err := createCustomerVouchersTable(ctx); err != nil {
		return err
	}
	if err := createPricingRulesTable(ctx); err != nil {
		return err
	}
	if err := createPriceListsTable(ctx); err != nil {
		return err
	}
	if err := createPriceListItemsTable(ctx); err != nil {
		return err
	}
	if err := createLoyaltyTiersTable(ctx); err != nil {
		return err
	}

	return nil
}

func createLoyaltyPointHistoriesTable(ctx context.Context) error {
	return schema.Create(ctx, "loyalty_point_histories", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().References("tenants")
		table.ForeignID("customer_id").Constrained().References("customers")
		table.ForeignID("transaction_id").Nullable().Constrained().References("transactions")
		table.String("type")
		table.Integer("points_delta").Default(0)
		table.Integer("balance_after").Default(0)
		table.BigInteger("amount_delta").Default(0)
		table.String("reference").Nullable()
		table.Text("notes").Nullable()
		table.Timestamps()
	})
}

func createCustomerVouchersTable(ctx context.Context) error {
	return schema.Create(ctx, "customer_vouchers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().References("tenants")
		table.ForeignID("customer_id").Constrained().References("customers")
		table.ForeignID("outlet_id").Nullable().Constrained().References("outlets")
		table.String("code").Unique()
		table.String("name")
		table.String("discount_type")
		table.BigInteger("discount_value").Default(0)
		table.BigInteger("minimum_order").Default(0)
		table.Boolean("is_active").Default(true)
		table.Boolean("is_used").Default(false)
		table.Timestamp("starts_at").Nullable()
		table.Timestamp("expires_at").Nullable()
		table.Timestamp("used_at").Nullable()
		table.ForeignID("used_transaction_id").Nullable().Constrained().References("transactions")
		table.Text("notes").Nullable()
		table.ForeignID("created_by").Nullable().Constrained().References("users")
		table.Timestamps()
	})
}

func createPricingRulesTable(ctx context.Context) error {
	return schema.Create(ctx, "pricing_rules", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().References("tenants")
		table.ForeignID("outlet_id").Nullable().Constrained().References("outlets")
		table.String("name")
		table.String("kind")
		table.Boolean("is_active").Default(true)
		table.Integer("priority").Default(0)
		table.String("target_type")
		table.ForeignID("product_id").Nullable().Constrained().References("products")
		table.ForeignID("category_id").Nullable()
		table.String("customer_scope")
		table.JSON("eligible_loyalty_tiers").Nullable()
		table.String("discount_type")
		table.BigInteger("discount_value").Default(0)
		table.Timestamp("starts_at").Nullable()
		table.Timestamp("ends_at").Nullable()
		table.Integer("preview_quantity_multiplier").Default(0)
		table.Text("notes").Nullable()
		table.ForeignID("created_by").Nullable().Constrained().References("users")
		table.Timestamps()
	})
}

func createPriceListsTable(ctx context.Context) error {
	return schema.Create(ctx, "price_lists", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().References("tenants")
		table.ForeignID("outlet_id").Nullable().Constrained().References("outlets")
		table.String("name")
		table.String("slug").Unique()
		table.String("customer_scope")
		table.Boolean("is_active").Default(true)
		table.Integer("priority").Default(0)
		table.Text("notes").Nullable()
		table.Timestamps()
	})
}

func createPriceListItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "price_list_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().References("tenants")
		table.ForeignID("price_list_id").Constrained().References("price_lists")
		table.ForeignID("product_id").Constrained().References("products")
		table.BigInteger("price")
		table.Timestamps()
	})
}

func createLoyaltyTiersTable(ctx context.Context) error {
	return schema.Create(ctx, "loyalty_tiers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().References("tenants")
		table.String("name")
		table.String("label")
		table.BigInteger("minimum_spent").Default(0)
		table.Boolean("is_default").Default(false)
		table.Integer("sort_order").Default(0)
		table.Timestamps()
	})
}
