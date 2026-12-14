package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func seedTenant(t *testing.T, client *laraveltest.Client) {
	client.Post("/register", url.Values{
		"name":        {"Cashier Admin"},
		"email":       {"admin2@example.com"},
		"tenant_name": {"Acme Coffee"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")

	// The registered admin is the cashier of the new tenant; open a shift so
	// the POS can sell.
	admin, err := model.Query[models.User]().WhereEq("email", "admin2@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	tenant, err := model.Find[models.Tenant](client.Context(), *admin.TenantID)
	if err != nil {
		t.Fatal(err)
	}

	warehouse, err := model.Query[models.Warehouse]().WhereEq("tenant_id", tenant.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	now := time.Now()
	shift := models.CashierShift{
		TenantID:    tenant.ID,
		UserID:      admin.ID,
		WarehouseID: &warehouse.ID,
		OpenedBy:    &admin.ID,
		OpenedAt:    &now,
		OpeningCash: 0,
		Status:      "open",
	}
	if err := model.Create(client.Context(), &shift); err != nil {
		t.Fatal(err)
	}
}

func TestPosRequiresLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/pos").AssertRedirect("/login")
}

func TestCashierCanCheckout(t *testing.T) {
	client := tests.New(t)
	seedTenant(t, client)

	// Open a shift for the cashier.
	client.Get("/pos").AssertOK().AssertInertia("POS")

	// Add a product to the cart.
	client.Post("/pos/cart", url.Values{
		"product_id": {"1"},
		"qty":        {"2"},
	}).AssertRedirect("/pos")

	// Checkout with cash.
	client.Post("/pos/checkout", url.Values{
		"payment_method": {"cash"},
		"tendered":       {"50000"},
		"order_type":     {"in_store"},
	}).AssertRedirectContains("/transactions/")

	client.Get("/transactions").AssertOK().AssertInertia("Transactions/Index")
}

func TestCheckoutWithoutShiftFails(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", url.Values{
		"name":        {"No Shift Admin"},
		"email":       {"noshift@example.com"},
		"tenant_name": {"No Shift Coffee"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")

	// No shift opened for this tenant's admin; checkout should fail.
	client.Post("/pos/checkout", url.Values{
		"payment_method": {"cash"},
		"tendered":       {"50000"},
	}).AssertStatus(500)
}

func TestTransactionDetailIsRecorded(t *testing.T) {
	client := tests.New(t)
	seedTenant(t, client)

	client.Post("/pos/cart", url.Values{
		"product_id": {"1"},
		"qty":        {"3"},
	})
	client.Post("/pos/checkout", url.Values{
		"payment_method": {"cash"},
		"tendered":       {"100000"},
	})

	transaction, err := model.Query[models.Transaction]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	details, err := model.Query[models.TransactionDetail]().
		WhereEq("transaction_id", transaction.ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(details) != 1 {
		t.Errorf("expected one detail, got %d", len(details))
	}

	tenders, err := model.Query[models.TransactionTender]().
		WhereEq("transaction_id", transaction.ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(tenders) != 1 {
		t.Errorf("expected one tender, got %d", len(tenders))
	}
}
