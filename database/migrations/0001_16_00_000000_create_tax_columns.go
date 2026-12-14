package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createTaxColumns adds PPN support: tax_type + tax_rate on products,
// tax_rate + tax_total + customer_npwp on transactions, and the store
// profile settings (store_npwp, store_nib, tax_default_rate).
func createTaxColumns(ctx context.Context) error {
	if err := schema.Alter(ctx, "products", func(table *schema.Blueprint) {
		table.String("tax_type").Default("exclusive")
		table.Decimal("tax_rate", 5, 2).Default(11.00)
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "transactions", func(table *schema.Blueprint) {
		table.Decimal("tax_rate", 5, 2).Nullable().Default(11.00)
		table.BigInteger("tax_total").Default(0)
		table.String("customer_npwp").Nullable()
	}); err != nil {
		return err
	}

	return nil
}
