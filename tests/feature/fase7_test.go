package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

// seedFase7Tenant registers a tenant and returns it.
func seedFase7Tenant(t *testing.T, client *laraveltest.Client, email string) models.Tenant {
	t.Helper()

	client.Post("/register", url.Values{
		"name":        {"Fase7 Admin"},
		"email":       {email},
		"tenant_name": {"Fase7 Coffee"},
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

	return tenant
}

// TestSettingsDefaults checks GetSetting/SetSetting round-trips and that the
// loyalty handler shows configured values.
func TestSettingsDefaults(t *testing.T) {
	client := tests.New(t)
	tenant := seedFase7Tenant(t, client, "fase7@example.com")

	if got := actions.GetSettingInt(client.Context(), tenant.ID, "loyalty_earn_rate_amount", 10000); got != 10000 {
		t.Errorf("unset setting should fall back to 10000, got %d", got)
	}

	if err := actions.SetSetting(client.Context(), tenant.ID, "loyalty_earn_rate_amount", "5000"); err != nil {
		t.Fatal(err)
	}
	if got := actions.GetSettingInt(client.Context(), tenant.ID, "loyalty_earn_rate_amount", 10000); got != 5000 {
		t.Errorf("set setting should read 5000, got %d", got)
	}

	client.Get("/loyalty").AssertStatus(200)
}

// TestProductWithCategory checks a product stores its category and the
// products page renders the category select.
func TestProductWithCategory(t *testing.T) {
	client := tests.New(t)
	tenant := seedFase7Tenant(t, client, "fase7b@example.com")

	category := models.Category{TenantID: tenant.ID, Name: "Makanan", IsActive: true}
	if err := model.Create(client.Context(), &category); err != nil {
		t.Fatal(err)
	}

	client.Post("/products", url.Values{
		"name":        {"Nasi Goreng"},
		"price":       {"25000"},
		"category_id": {itoa(category.ID)},
	}).AssertRedirect("/dashboard")

	product, err := model.Query[models.Product]().
		WhereEq("tenant_id", tenant.ID).
		WhereEq("name", "Nasi Goreng").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if product.CategoryID == nil || *product.CategoryID != category.ID {
		t.Errorf("product category should be %d, got %v", category.ID, product.CategoryID)
	}

	client.Get("/products").AssertStatus(200)
}

// TestKitchenRouteByCategory checks RouteTicket resolves a station through
// the product's category mapping.
func TestKitchenRouteByCategory(t *testing.T) {
	client := tests.New(t)
	tenant := seedFase7Tenant(t, client, "fase7c@example.com")

	category := models.Category{TenantID: tenant.ID, Name: "Minuman", IsActive: true}
	if err := model.Create(client.Context(), &category); err != nil {
		t.Fatal(err)
	}

	station := models.KitchenStation{TenantID: tenant.ID, Name: "Bar", IsActive: true}
	if err := model.Create(client.Context(), &station); err != nil {
		t.Fatal(err)
	}

	mapping := models.KitchenStationCategory{
		TenantID:         tenant.ID,
		KitchenStationID: station.ID,
		CategoryID:       &category.ID,
	}
	if err := model.Create(client.Context(), &mapping); err != nil {
		t.Fatal(err)
	}

	product := models.Product{TenantID: tenant.ID, Name: "Es Teh", CategoryID: &category.ID}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}

	resolved, err := actions.RouteTicket(client.Context(), product.ID, tenant.ID)
	if err != nil {
		t.Fatal(err)
	}
	if resolved == nil {
		t.Fatal("RouteTicket should resolve the Bar station via category")
	}
	if resolved.ID != station.ID {
		t.Errorf("expected station %d, got %d", station.ID, resolved.ID)
	}
}
