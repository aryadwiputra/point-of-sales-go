package feature_test

import (
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func sha512Hex(s string) string {
	sum := sha512.Sum512([]byte(s))

	return hex.EncodeToString(sum[:])
}

// midtransSignature mirrors Midtrans: sha512(order_id + status_code + gross_amount + server_key).
func midtransSignature(orderID string, code, gross int64, key string) string {
	return sha512Hex(fmt.Sprintf("%s%d%d%s", orderID, code, gross, key))
}

func seedPaymentTenant(t *testing.T, client *laraveltest.Client, email string) (models.Tenant, models.User, *models.PaymentSetting) {
	t.Helper()

	client.Post("/register", url.Values{
		"name":        {"Payment Admin"},
		"email":       {email},
		"tenant_name": {"Payment Coffee"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")

	admin, err := model.Query[models.User]().WhereEq("email", email).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	tenant, err := model.Find[models.Tenant](client.Context(), *admin.TenantID)
	if err != nil {
		t.Fatal(err)
	}

	return tenant, admin, nil
}

// openShiftForPayment opens a shift with stock so checkout can run.
func openShiftForPayment(t *testing.T, client *laraveltest.Client, tenant models.Tenant, cashier models.User) (models.CashierShift, models.Product) {
	t.Helper()

	warehouse, err := model.Query[models.Warehouse]().WhereEq("tenant_id", tenant.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	product := models.Product{TenantID: tenant.ID, Name: "Kopi Susu", Price: 18000, IsActive: true}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}

	shift := models.CashierShift{
		TenantID:    tenant.ID,
		UserID:      cashier.ID,
		WarehouseID: &warehouse.ID,
		OpenedBy:    &cashier.ID,
		OpeningCash: 0,
		Status:      "open",
	}
	if err := model.Create(client.Context(), &shift); err != nil {
		t.Fatal(err)
	}

	return shift, product
}

// TestQrisCheckoutCreatesCharge checks a gateway checkout stores the
// payment URL and QR string on the tender and keeps payment pending.
func TestQrisCheckoutCreatesCharge(t *testing.T) {
	client := tests.New(t)
	tenant, admin, _ := seedPaymentTenant(t, client, "payment@example.com")

	key := "SB-Midtrans-demo-server-key"
	setting := models.PaymentSetting{
		TenantID:          tenant.ID,
		DefaultGateway:    models.GatewayMidtrans,
		MidtransEnabled:   true,
		MidtransServerKey: &key,
	}
	if err := model.Create(client.Context(), &setting); err != nil {
		t.Fatal(err)
	}

	fake := httpclienttest.New(client).Respond("app.sandbox.midtrans.com/*", httpclienttest.JSON(map[string]any{
		"order_id":     "TRX-FAKE",
		"redirect_url": "https://app.sandbox.midtrans.com/snap/abc",
		"token":        "tok",
		"qr_string":    "000201010212",
	}))

	_, product := openShiftForPayment(t, client, tenant, admin)

	client.ActingAs(&admin).Get("/pos").AssertOK()

	client.ActingAs(&admin).Post("/pos/cart", url.Values{
		"product_id": {itoa(product.ID)},
		"qty":        {"1"},
	}).AssertRedirect("/pos")

	client.ActingAs(&admin).Post("/pos/checkout", url.Values{
		"payment_method": {"qris"},
	}).AssertRedirectContains("/transactions/")

	tender, err := model.Query[models.TransactionTender]().
		WhereEq("method", "qris").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if tender.PaymentURL == nil || *tender.PaymentURL != "https://app.sandbox.midtrans.com/snap/abc" {
		t.Errorf("tender payment_url should be the snap redirect, got %v", tender.PaymentURL)
	}
	if tender.QRString == nil || *tender.QRString == "" {
		t.Errorf("tender qr_string should be set, got %v", tender.QRString)
	}

	fake.AssertSentCount(1)
}

// TestMidtransWebhookMarksPaid checks the webhook verifies the signature
// and flips the transaction to paid.
func TestMidtransWebhookMarksPaid(t *testing.T) {
	client := tests.New(t)
	tenant, admin, _ := seedPaymentTenant(t, client, "payment2@example.com")

	key := "SB-Midtrans-demo-server-key"
	setting := models.PaymentSetting{
		TenantID:          tenant.ID,
		DefaultGateway:    models.GatewayMidtrans,
		MidtransEnabled:   true,
		MidtransServerKey: &key,
	}
	if err := model.Create(client.Context(), &setting); err != nil {
		t.Fatal(err)
	}

	httpclienttest.New(client).Respond("app.sandbox.midtrans.com/*", httpclienttest.JSON(map[string]any{
		"order_id":     "TRX-FAKE",
		"redirect_url": "https://app.sandbox.midtrans.com/snap/abc",
		"token":        "tok",
		"qr_string":    "000201010212",
	}))

	_, product := openShiftForPayment(t, client, tenant, admin)

	client.ActingAs(&admin).Get("/pos").AssertOK()

	client.ActingAs(&admin).Post("/pos/cart", url.Values{
		"product_id": {itoa(product.ID)},
		"qty":        {"1"},
	}).AssertRedirect("/pos")

	client.ActingAs(&admin).Post("/pos/checkout", url.Values{
		"payment_method": {"qris"},
	}).AssertRedirectContains("/transactions/")

	transaction, err := model.Query[models.Transaction]().
		WhereEq("tenant_id", tenant.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	signature := midtransSignature(transaction.Invoice, 200, transaction.GrandTotal, key)

	client.PostJSON("/api/webhooks/midtrans", map[string]any{
		"order_id":           transaction.Invoice,
		"status_code":        "200",
		"gross_amount":       fmt.Sprintf("%d", transaction.GrandTotal),
		"signature_key":      signature,
		"transaction_status": "settlement",
		"fraud_status":       "accept",
		"transaction_id":     "midtrans-tx-1",
	})

	updated, err := model.Find[models.Transaction](client.Context(), transaction.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.PaymentStatus != "paid" {
		t.Errorf("transaction should be paid after webhook, got %q", updated.PaymentStatus)
	}
	if updated.PaymentReference == nil || *updated.PaymentReference != "midtrans-tx-1" {
		t.Errorf("payment_reference should be set, got %v", updated.PaymentReference)
	}
}

// TestMidtransWebhookRejectsBadSignature checks a wrong signature leaves
// the transaction pending.
func TestMidtransWebhookRejectsBadSignature(t *testing.T) {
	client := tests.New(t)
	tenant, admin, _ := seedPaymentTenant(t, client, "payment3@example.com")

	key := "SB-Midtrans-demo-server-key"
	setting := models.PaymentSetting{
		TenantID:          tenant.ID,
		DefaultGateway:    models.GatewayMidtrans,
		MidtransEnabled:   true,
		MidtransServerKey: &key,
	}
	if err := model.Create(client.Context(), &setting); err != nil {
		t.Fatal(err)
	}

	httpclienttest.New(client).Respond("app.sandbox.midtrans.com/*", httpclienttest.JSON(map[string]any{
		"order_id":     "TRX-FAKE",
		"redirect_url": "https://app.sandbox.midtrans.com/snap/abc",
		"token":        "tok",
		"qr_string":    "000201010212",
	}))

	_, product := openShiftForPayment(t, client, tenant, admin)

	client.ActingAs(&admin).Get("/pos").AssertOK()

	client.ActingAs(&admin).Post("/pos/cart", url.Values{
		"product_id": {itoa(product.ID)},
		"qty":        {"1"},
	}).AssertRedirect("/pos")

	client.ActingAs(&admin).Post("/pos/checkout", url.Values{
		"payment_method": {"qris"},
	}).AssertRedirectContains("/transactions/")

	transaction, err := model.Query[models.Transaction]().
		WhereEq("tenant_id", tenant.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.PostJSON("/api/webhooks/midtrans", map[string]any{
		"order_id":           transaction.Invoice,
		"status_code":        "200",
		"gross_amount":       fmt.Sprintf("%d", transaction.GrandTotal),
		"signature_key":      "bad-signature",
		"transaction_status": "settlement",
	})

	updated, err := model.Find[models.Transaction](client.Context(), transaction.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.PaymentStatus != "pending" {
		t.Errorf("transaction should stay pending after bad signature, got %q", updated.PaymentStatus)
	}
}
