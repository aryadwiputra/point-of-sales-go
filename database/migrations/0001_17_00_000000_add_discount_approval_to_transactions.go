package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addDiscountApprovalToTransactions adds the manual-discount columns to
// transactions and the discount_approval_logs audit trail for supervisor
// approval of checkout discounts.
func addDiscountApprovalToTransactions(ctx context.Context) error {
	if err := schema.Alter(ctx, "transactions", func(table *schema.Blueprint) {
		table.BigInteger("manual_discount").Default(0)
		table.String("discount_approval_status").Nullable()
		table.BigInteger("discount_approved_by").Nullable()
		table.Timestamp("discount_approved_at").Nullable()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "discount_approval_logs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete().References("tenants")
		table.ForeignID("transaction_id").Constrained().CascadeOnDelete().References("transactions")
		table.ForeignID("cashier_id").Constrained().CascadeOnDelete().References("users")
		table.BigInteger("requested_discount").Default(0)
		table.String("status") // pending, approved, denied
		table.BigInteger("responded_by").Nullable()
		table.Timestamp("responded_at").Nullable()
		table.Text("notes").Nullable()
		table.Timestamps()
	})
}
