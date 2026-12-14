package feature

import (
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func itoa(n int64) string {
	return strconv.FormatInt(n, 10)
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// seedCRM registers a tenant and returns its tenant + admin user.
func seedCRM(t *testing.T, client *laraveltest.Client, email string) (models.Tenant, models.User) {
	t.Helper()

	client.Post("/register", url.Values{
		"name":        {"CRM Admin"},
		"email":       {email},
		"tenant_name": {"CRM Coffee"},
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

	return tenant, admin
}

// TestUpgradeMember promotes a customer and issues a member code.
func TestUpgradeMember(t *testing.T) {
	t.Parallel()

	client := tests.New(t)
	tenant, admin := seedCRM(t, client, "crm6@example.com")

	customer := models.Customer{TenantID: tenant.ID, Name: "Member Baru"}
	if err := model.Create(client.Context(), &customer); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Post("/members/upgrade", url.Values{
		"customer_id": {itoa(customer.ID)},
	}).AssertRedirect("/dashboard")

	updated, err := model.Find[models.Customer](client.Context(), customer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !updated.IsLoyaltyMember {
		t.Errorf("customer should be a member after upgrade")
	}
	if updated.MemberCode == nil {
		t.Errorf("member code should be issued after upgrade")
	}
}

// TestVoucherIssue creates a voucher for a customer.
func TestVoucherIssue(t *testing.T) {
	t.Parallel()

	client := tests.New(t)
	tenant, admin := seedCRM(t, client, "crm7@example.com")

	customer := models.Customer{TenantID: tenant.ID, Name: "Voucher Customer"}
	if err := model.Create(client.Context(), &customer); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Post("/vouchers", url.Values{
		"customer_id":    {itoa(customer.ID)},
		"code":           {"HEMAT5000"},
		"name":           {"Diskon 5000"},
		"discount_type":  {"fixed"},
		"discount_value": {"5000"},
		"minimum_order":  {"0"},
	}).AssertRedirect("/dashboard")

	vouchers, err := model.Query[models.CustomerVoucher]().
		WhereEq("tenant_id", tenant.ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(vouchers) != 1 {
		t.Errorf("one voucher expected, got %d", len(vouchers))
	}
}

// TestAPITokenGuard checks that the Bearer token resolves the user and
// the API endpoints return tenant data.
func TestAPITokenGuard(t *testing.T) {
	t.Parallel()

	client := tests.New(t)
	tenant, admin := seedCRM(t, client, "crm8@example.com")

	product := models.Product{TenantID: tenant.ID, Name: "API Produk", Price: 10000}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}

	token := "api-token-crm8"
	hashed := sha256Hex(token)
	admin.APIToken = &token
	admin.APITokenHash = &hashed
	if err := model.Save(client.Context(), &admin); err != nil {
		t.Fatal(err)
	}

	// With token: the API resolves the user and lists tenant products.
	client.WithToken(token).GetJSON("/api/v1/products").AssertStatus(200).
		AssertJSON(map[string]any{"data": []any{map[string]any{"id": float64(product.ID), "name": "API Produk"}}})
}
