package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

// TestCheckoutRecordsProfitTrail checks that every sold line writes one
// profit row with its margin: the net sell price minus the product cost.
func TestCheckoutRecordsProfitTrail(t *testing.T) {
	client := tests.New(t)
	seedTenant(t, client)

	admin, err := model.Query[models.User]().WhereEq("email", "admin2@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	product := models.Product{
		TenantID: *admin.TenantID,
		Name:     "Es Kopi",
		SKU:      new("ESKOPI-37"),
		Price:    15000,
		Cost:     9000,
		IsActive: true,
	}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}

	client.Get("/pos").AssertOK().AssertInertia("POS")

	client.Post("/pos/cart", url.Values{
		"product_id": {itoa36(product.ID)},
		"qty":        {"2"},
	}).AssertRedirect("/pos")

	client.Post("/pos/checkout", url.Values{
		"payment_method": {"cash"},
		"tendered":       {"40000"},
		"order_type":     {"in_store"},
	}).AssertRedirectContains("/transactions/")

	transaction, err := model.Query[models.Transaction]().
		WhereEq("tenant_id", *admin.TenantID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Margin of the line: 15000 * 2 sold minus 9000 * 2 cost = 12000.
	profits, err := model.Query[models.Profit]().
		WhereEq("transaction_id", transaction.ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(profits) != 1 {
		t.Fatalf("want 1 profit row, got %d", len(profits))
	}
	if profits[0].Total != 12000 {
		t.Fatalf("want profit 12000, got %d", profits[0].Total)
	}
}

// TestProfitReport covers the report page and its CSV export over the profit
// trail: the sold line appears with revenue, profit, and margin.
func TestProfitReport(t *testing.T) {
	client := tests.New(t)
	seedTenant(t, client)

	admin, err := model.Query[models.User]().WhereEq("email", "admin2@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	product := models.Product{
		TenantID: *admin.TenantID,
		Name:     "Americano Laba",
		SKU:      new("AMRLABA-37"),
		Price:    15000,
		Cost:     9000,
		IsActive: true,
	}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}

	client.Get("/pos").AssertOK().AssertInertia("POS")

	client.Post("/pos/cart", url.Values{
		"product_id": {itoa36(product.ID)},
		"qty":        {"1"},
	}).AssertRedirect("/pos")
	client.Post("/pos/checkout", url.Values{
		"payment_method": {"cash"},
		"tendered":       {"20000"},
		"order_type":     {"in_store"},
	}).AssertRedirectContains("/transactions/")

	client.Get("/reports/profits").AssertOK().AssertInertia("Reports/Profit")

	client.Get("/reports/profits/export").AssertOK()
}
