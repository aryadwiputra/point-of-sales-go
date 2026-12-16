package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addStockThresholdsToProducts adds the restock columns used by the reorder
// suggestion: min_stock and max_stock per product.
func addStockThresholdsToProducts(ctx context.Context) error {
	return schema.Alter(ctx, "products", func(table *schema.Blueprint) {
		table.Integer("min_stock").Default(0)
		table.Integer("max_stock").Default(0)
	})
}
