package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addCreditToTransactions lets a checkout draw store credit: the amount
// redeemed is recorded on the transaction and reduced from what the customer
// pays.
func addCreditToTransactions(ctx context.Context) error {
	return schema.Alter(ctx, "transactions", func(table *schema.Blueprint) {
		table.BigInteger("credit_used").Default(0)
	})
}
