package models

import "time"

// PaymentSetting configures the tenant's payment gateway: Midtrans (Snap) or
// Xendit invoice, with keys and sandbox/production flags. One row per tenant
// (outlet-scoped later, like Dikasir's PaymentSetting::forOutlet).
type PaymentSetting struct {
	ID                  int64     `json:"id"`
	TenantID            int64     `json:"tenant_id"`
	DefaultGateway      string    `json:"default_gateway" db:",default"`
	BankTransferEnabled bool      `json:"bank_transfer_enabled" db:",default"`
	MidtransEnabled     bool      `json:"midtrans_enabled" db:",default"`
	MidtransServerKey   *string   `json:"midtrans_server_key"`
	MidtransClientKey   *string   `json:"midtrans_client_key"`
	MidtransProduction  bool      `json:"midtrans_production" db:",default"`
	XenditEnabled       bool      `json:"xendit_enabled" db:",default"`
	XenditSecretKey     *string   `json:"xendit_secret_key"`
	XenditPublicKey     *string   `json:"xendit_public_key"`
	XenditCallbackToken *string   `json:"xendit_callback_token"`
	XenditProduction    bool      `json:"xendit_production" db:",default"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// Gateway names.
const (
	GatewayMidtrans = "midtrans"
	GatewayXendit   = "xendit"
	GatewayBank     = "bank_transfer"
)

// MidtransReady reports whether Midtrans can take a charge.
func (s PaymentSetting) MidtransReady() bool {
	return s.MidtransEnabled && s.MidtransServerKey != nil && *s.MidtransServerKey != ""
}

// XenditReady reports whether Xendit can take a charge.
func (s PaymentSetting) XenditReady() bool {
	return s.XenditEnabled && s.XenditSecretKey != nil && *s.XenditSecretKey != ""
}
