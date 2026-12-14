package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPaymentTables(ctx context.Context) error {
	if err := createPaymentSettingsTable(ctx); err != nil {
		return err
	}

	return addTenderPaymentColumns(ctx)
}

func createPaymentSettingsTable(ctx context.Context) error {
	return schema.Create(ctx, "payment_settings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().References("tenants")
		table.String("default_gateway").Default("midtrans")
		table.Boolean("bank_transfer_enabled").Default(true)
		table.Boolean("midtrans_enabled").Default(false)
		table.Text("midtrans_server_key").Nullable()
		table.Text("midtrans_client_key").Nullable()
		table.Boolean("midtrans_production").Default(false)
		table.Boolean("xendit_enabled").Default(false)
		table.Text("xendit_secret_key").Nullable()
		table.Text("xendit_public_key").Nullable()
		table.Text("xendit_callback_token").Nullable()
		table.Boolean("xendit_production").Default(false)
		table.Timestamps()
	})
}

func addTenderPaymentColumns(ctx context.Context) error {
	return schema.Alter(ctx, "transaction_tenders", func(table *schema.Blueprint) {
		table.Text("payment_reference").Nullable()
		table.Text("payment_url").Nullable()
		table.Text("qr_string").Nullable()
		table.Text("order_reference").Nullable()
	})
}
