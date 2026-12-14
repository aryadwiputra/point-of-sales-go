package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestRegistrationCreatesTenantAdminOutletAndWarehouse(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":        {"Admin User"},
		"email":       {"admin@example.com"},
		"tenant_name": {"Acme Registered"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")

	user, err := model.Query[models.User]().Where("email", "=", "admin@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if user.TenantID == nil {
		t.Fatal("expected user to have a tenant")
	}
	if user.Role != "admin" {
		t.Errorf("expected admin role, got %q", user.Role)
	}

	tenant, err := model.Find[models.Tenant](client.Context(), *user.TenantID)
	if err != nil {
		t.Fatal(err)
	}
	if tenant.Name != "Acme Registered" {
		t.Errorf("expected tenant Acme Registered, got %q", tenant.Name)
	}

	outlets, err := model.Query[models.Outlet]().Where("tenant_id", "=", tenant.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(outlets) != 1 || outlets[0].Code != "PUSAT" {
		t.Errorf("expected one PUSAT outlet, got %+v", outlets)
	}

	warehouses, err := model.Query[models.Warehouse]().Where("tenant_id", "=", tenant.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(warehouses) != 1 || warehouses[0].Code != "PUSAT" || warehouses[0].Type != "main" {
		t.Errorf("expected one PUSAT main warehouse, got %+v", warehouses)
	}

	client.AssertDatabaseHas("user_outlets", db.Values{
		"user_id":    user.ID,
		"outlet_id":  outlets[0].ID,
		"is_default": true,
	})
}
