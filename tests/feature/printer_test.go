package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/services"
	"app/tests"
)

// TestThermalReceiptText renders a receipt for a 58mm printer and checks the
// key lines (store header, items, totals, thank-you footer).
func TestThermalReceiptText(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":        {"Print Admin"},
		"email":       {"print@example.com"},
		"tenant_name": {"Print Coffee"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")

	tenant, err := model.Query[models.Tenant]().WhereEq("name", "Print Coffee").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if err := actions.SetSetting(client.Context(), tenant.ID, "store_name", "Kopi Print"); err != nil {
		t.Fatal(err)
	}

	product := models.Product{TenantID: tenant.ID, Name: "Kopi Susu", Price: 18000, IsActive: true}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}

	admin, err := model.Query[models.User]().WhereEq("email", "print@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	shift := models.CashierShift{
		TenantID: tenant.ID, UserID: admin.ID, Status: "open",
		OpenedBy: &admin.ID,
	}
	if err := model.Create(client.Context(), &shift); err != nil {
		t.Fatal(err)
	}

	transaction := models.Transaction{
		TenantID: tenant.ID, CashierID: admin.ID, Invoice: "TRX-PRINT0001",
		GrandTotal: 18000, PaymentMethod: "cash", PaymentStatus: "paid",
	}
	if err := model.Create(client.Context(), &transaction); err != nil {
		t.Fatal(err)
	}

	detail := models.TransactionDetail{
		TenantID: tenant.ID, TransactionID: transaction.ID,
		ProductID: product.ID, Qty: 1, Price: 18000,
	}
	if err := model.Create(client.Context(), &detail); err != nil {
		t.Fatal(err)
	}

	transaction.Details = []models.TransactionDetail{detail}
	transaction.Cashier = &admin

	text, err := actions.ReceiptText(client.Context(), &transaction, "58mm")
	if err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{"KOPI PRINT", "TRX-PRINT0001", "Kopi Susu", "18.000", "TOTAL", "Terima kasih"} {
		if !strings.Contains(text, want) {
			t.Errorf("receipt missing %q; text:\n%s", want, text)
		}
	}

	// 58mm receipts stay within 32 columns.
	for _, line := range strings.Split(text, "\n") {
		if len(line) > 32 {
			t.Errorf("line exceeds 32 columns (%d): %q", len(line), line)
		}
	}
}

// TestPrinterSettingsUpdate stores the printer configuration and the gateway
// reads it back.
func TestPrinterSettingsUpdate(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":        {"Printer Admin"},
		"email":       {"printer-admin@example.com"},
		"tenant_name": {"Printer Tenant"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")

	tenant, err := model.Query[models.Tenant]().WhereEq("name", "Printer Tenant").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.Get("/settings/printer").AssertOK().AssertInertia("Printer/Settings")

	client.Post("/settings/printer", url.Values{
		"auto_print": {"1"},
		"paper_size": {"58mm"},
		"mode":       {"network"},
		"host":       {"127.0.0.1"},
		"port":       {"9100"},
	}).AssertRedirect("/settings/printer")

	client.Get("/settings/printer").AssertOK().AssertInertia("Printer/Settings")

	gateway := services.From(client.Context()).Printer

	if gateway.Mode(client.Context(), tenant.ID) != "network" {
		t.Errorf("expected mode network")
	}
	if gateway.PaperSize(client.Context(), tenant.ID) != "58mm" {
		t.Errorf("expected paper size 58mm")
	}
	if !gateway.Configured(client.Context(), tenant.ID) {
		t.Errorf("expected printer configured")
	}
	if !gateway.AutoPrint(client.Context(), tenant.ID) {
		t.Errorf("expected auto print enabled")
	}
}
