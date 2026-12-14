package feature_test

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

func sha256Hex9(s string) string {
	sum := sha256.Sum256([]byte(s))

	return hex.EncodeToString(sum[:])
}

// seedFase9Tenant registers a tenant and returns it with its admin.
func seedFase9Tenant(t *testing.T, client *laraveltest.Client, email string) (models.Tenant, models.User) {
	t.Helper()

	client.Post("/register", url.Values{
		"name":        {"Fase9 Admin"},
		"email":       {email},
		"tenant_name": {"Fase9 Tenant"},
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

func itoa9(n int64) string {
	return strconv.FormatInt(n, 10)
}

// TestTenantSwitch switches an admin between the tenants they belong to and
// verifies the active tenant follows the chosen one.
func TestTenantSwitch(t *testing.T) {
	client := tests.New(t)
	tenantA, admin := seedFase9Tenant(t, client, "owner-a@example.com")

	tenantB := models.Tenant{Name: "Tenant B"}
	if err := model.Create(client.Context(), &tenantB); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.TenantMembership{
		TenantID:  tenantB.ID,
		UserID:    admin.ID,
		IsDefault: false,
	}); err != nil {
		t.Fatal(err)
	}

	client.Get("/switch-tenant/" + itoa9(tenantB.ID)).AssertRedirect("/dashboard")

	user, err := model.Find[models.User](client.Context(), admin.ID)
	if err != nil {
		t.Fatal(err)
	}
	if user.TenantID == nil || *user.TenantID != tenantB.ID {
		t.Errorf("active tenant = %v, want %d", user.TenantID, tenantB.ID)
	}

	// Switch back.
	client.Get("/switch-tenant/" + itoa9(tenantA.ID)).AssertRedirect("/dashboard")

	user, err = model.Find[models.User](client.Context(), admin.ID)
	if err != nil {
		t.Fatal(err)
	}
	if user.TenantID == nil || *user.TenantID != tenantA.ID {
		t.Errorf("active tenant after switch back = %v, want %d", user.TenantID, tenantA.ID)
	}
}

// TestSyncCreatesTransactionOffline replays an offline checkout via the API
// and asserts idempotency on client_uuid.
func TestSyncCreatesTransactionOffline(t *testing.T) {
	client := tests.New(t)
	tenant, admin := seedFase9Tenant(t, client, "owner-sync@example.com")

	product := models.Product{
		TenantID: tenant.ID,
		Name:     "Offline Product",
		Price:    5000,
		IsActive: true,
	}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}

	shift := models.CashierShift{
		TenantID: tenant.ID,
		UserID:   admin.ID,
		Status:   "open",
	}
	if err := model.Create(client.Context(), &shift); err != nil {
		t.Fatal(err)
	}

	token := "api-token-sync"
	hashed := sha256Hex9(token)
	admin.APIToken = &token
	admin.APITokenHash = &hashed
	if err := model.Save(client.Context(), &admin); err != nil {
		t.Fatal(err)
	}

	payload := map[string]any{
		"client_uuid": "uuid-sync-1",
		"lines": []map[string]any{
			{"product_id": product.ID, "qty": 2, "price": product.Price},
		},
		"payment_method": "cash",
		"tendered":       12000,
	}

	sync := client.WithToken(token)
	sync.PostJSON("/api/v1/pos/transactions/sync", payload).AssertStatus(200)

	transactions, err := model.Query[models.Transaction]().
		WhereEq("client_uuid", "uuid-sync-1").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(transactions) != 1 {
		t.Fatalf("transactions = %d, want 1", len(transactions))
	}
	if transactions[0].GrandTotal != 11100 {
		t.Errorf("grand total = %d, want 11100", transactions[0].GrandTotal)
	}

	// Replaying the same uuid returns the existing transaction, not a new one.
	sync.PostJSON("/api/v1/pos/transactions/sync", payload).AssertStatus(200)

	again, err := model.Query[models.Transaction]().
		WhereEq("client_uuid", "uuid-sync-1").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(again) != 1 {
		t.Errorf("transactions after replay = %d, want 1", len(again))
	}
}

// TestSessionSyncFlush replays a queued checkout through the session
// endpoint the browser flush uses, with CSRF from the test client.
func TestSessionSyncFlush(t *testing.T) {
	client := tests.New(t)
	tenant, admin := seedFase9Tenant(t, client, "owner-flush@example.com")

	product := models.Product{
		TenantID: tenant.ID,
		Name:     "Flush Product",
		Price:    7000,
		IsActive: true,
	}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}

	shift := models.CashierShift{
		TenantID: tenant.ID,
		UserID:   admin.ID,
		Status:   "open",
	}
	if err := model.Create(client.Context(), &shift); err != nil {
		t.Fatal(err)
	}

	client.PostJSON("/pos/sync", map[string]any{
		"client_uuid": "flush-uuid-1",
		"lines": []map[string]any{
			{"product_id": product.ID, "qty": 1, "price": product.Price},
		},
		"payment_method": "cash",
		"tendered":       12000,
	}).AssertStatus(200)

	transactions, err := model.Query[models.Transaction]().
		WhereEq("client_uuid", "flush-uuid-1").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(transactions) != 1 {
		t.Fatalf("transactions = %d, want 1", len(transactions))
	}
}

// TestRegistrationCreatesMembership checks a new tenant's admin gets a
// default membership row.
func TestRegistrationCreatesMembership(t *testing.T) {
	client := tests.New(t)
	tenant, admin := seedFase9Tenant(t, client, "owner-membership@example.com")

	membership, err := model.Query[models.TenantMembership]().
		WhereEq("user_id", admin.ID).
		WhereEq("tenant_id", tenant.ID).
		WhereEq("is_default", true).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if membership.ID == 0 {
		t.Error("expected a default membership row")
	}
}
