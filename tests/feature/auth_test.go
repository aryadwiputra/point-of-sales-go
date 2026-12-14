package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

func register(client *laraveltest.Client) {
	client.Post("/register", url.Values{
		"name":        {"Admin User"},
		"email":       {"admin@example.com"},
		"tenant_name": {"Acme Registered"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")
}

func TestLoginRedirectsGuestsToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")
}

func TestRegisteredUserCanLogIn(t *testing.T) {
	client := tests.New(t)
	register(client)

	client.Post("/logout", url.Values{}).AssertRedirect("/login")

	client.Post("/login", url.Values{
		"email":    {"admin@example.com"},
		"password": {"password"},
	}).AssertRedirect("/dashboard")

	client.Get("/dashboard").AssertOK().AssertInertia("Dashboard")
}

func TestWrongPasswordFails(t *testing.T) {
	client := tests.New(t)
	register(client)
	client.Post("/logout", url.Values{})

	client.Post("/login", url.Values{
		"email":    {"admin@example.com"},
		"password": {"wrong"},
	}).AssertInvalid("email")
}

func TestTenantIsolationBetweenRegistrations(t *testing.T) {
	client := tests.New(t)

	register(client)

	tenantA, err := model.Query[models.Tenant]().Where("name", "=", "Acme Registered").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.Post("/logout", url.Values{})
	client.Post("/register", url.Values{
		"name":        {"Other Admin"},
		"email":       {"other@example.com"},
		"tenant_name": {"Beta Retail"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")

	tenantB, err := model.Query[models.Tenant]().Where("name", "=", "Beta Retail").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if tenantA.ID == tenantB.ID {
		t.Fatal("expected two distinct tenants")
	}

	outlets, err := model.Query[models.Outlet]().Where("tenant_id", "=", tenantA.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(outlets) != 1 {
		t.Errorf("expected tenant A to have exactly one outlet, got %d", len(outlets))
	}
}

func TestPlatformAdminSeesAllTenants(t *testing.T) {
	client := tests.New(t)

	platform, err := model.Query[models.User]().Where("email", "=", "platform@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&platform).
		Get("/platform").AssertOK().AssertInertia("Platform/Tenants").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("tenants", 2)
		})
}

func TestTenantAdminCannotSeePlatform(t *testing.T) {
	client := tests.New(t)
	register(client)

	client.Get("/platform").AssertStatus(403)
}
