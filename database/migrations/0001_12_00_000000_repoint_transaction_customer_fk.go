package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// repointTransactionCustomerFK fixes transactions.customer_id: it references
// the customers table, not users (the old FK name pluralized "customers" to
// "user"). The column is only ever set from a Customer id.
func repointTransactionCustomerFK(ctx context.Context) error {
	return schema.Alter(ctx, "transactions", func(table *schema.Blueprint) {
		table.DropForeign("transactions_customer_id_foreign")
		table.Foreign("customer_id").References("customers")
	})
}
