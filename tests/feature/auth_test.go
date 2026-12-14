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

	client.ActingAs(&platform).Post("/confirm-password", url.Values{
		"password": {"password"},
	}).AssertRedirect("/dashboard")

	client.ActingAs(&platform).
		Get("/platform").AssertOK().AssertInertia("Platform/Tenants").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("tenants", 2)
		})
}

func TestTenantAdminCannotSeePlatform(t *testing.T) {
	client := tests.New(t)
	register(client)

	client.Post("/confirm-password", url.Values{
		"password": {"password"},
	}).AssertRedirect("/dashboard")

	client.Get("/platform").AssertStatus(403)
}

// TestPlatformAddsMemberToTenant checks the platform admin attaches an
// existing user to another tenant, and that the user then sees both tenants
// in the switcher.
func TestPlatformAddsMemberToTenant(t *testing.T) {
	client := tests.New(t)
	register(client)

	platform, err := model.Query[models.User]().Where("email", "=", "platform@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	beta, err := model.Query[models.Tenant]().Where("name", "=", "Beta Retail").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	admin, err := model.Query[models.User]().Where("email", "=", "admin@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&platform).Post("/confirm-password", url.Values{
		"password": {"password"},
	}).AssertRedirect("/dashboard")

	client.ActingAs(&platform).Get("/platform").AssertOK()

	client.ActingAs(&platform).Post("/platform/"+itoa9(beta.ID)+"/members", url.Values{
		"email": {"admin@example.com"},
	}).AssertRedirect("/platform")

	membership, err := model.Query[models.TenantMembership]().
		WhereEq("tenant_id", beta.ID).
		WhereEq("user_id", admin.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if membership.ID == 0 {
		t.Fatal("expected a membership to be created")
	}

	memberships, err := model.Query[models.TenantMembership]().WhereEq("user_id", admin.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(memberships) != 2 {
		t.Fatalf("expected 2 memberships, got %d", len(memberships))
	}
}

// TestPlatformAddsUnknownEmailCreatesUser checks a new email becomes a
// tenant-less account attached to the tenant.
func TestPlatformAddsUnknownEmailCreatesUser(t *testing.T) {
	client := tests.New(t)

	platform, err := model.Query[models.User]().Where("email", "=", "platform@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	acme, err := model.Query[models.Tenant]().Where("name", "=", "Acme Coffee").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&platform).Post("/confirm-password", url.Values{
		"password": {"password"},
	}).AssertRedirect("/dashboard")

	client.ActingAs(&platform).Get("/platform").AssertOK()

	client.ActingAs(&platform).Post("/platform/"+itoa9(acme.ID)+"/members", url.Values{
		"email": {"baru@example.com"},
	}).AssertRedirect("/platform")

	user, err := model.Query[models.User]().Where("email", "=", "baru@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if user.TenantID != nil {
		t.Fatalf("expected a tenant-less account, got tenant %d", *user.TenantID)
	}

	membership, err := model.Query[models.TenantMembership]().
		WhereEq("tenant_id", acme.ID).
		WhereEq("user_id", user.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if membership.ID == 0 {
		t.Fatal("expected a membership for the new user")
	}
}
