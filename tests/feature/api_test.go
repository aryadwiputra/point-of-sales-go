package feature_test

import (
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"strconv"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestTheAPIReportsLaravelsVersion(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/version").AssertOK().AssertJSON(map[string]string{"laravel": laravel.Version})
}

// TestMobilePOSApi exercises the mobile endpoints: shift lifecycle over the
// token guard and transaction history.
func itoaMobile(n int64) string { return strconv.FormatInt(n, 10) }

func sha256HexMobile(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func seedMobile(t *testing.T, client *laraveltest.Client, email string) (models.Tenant, models.User) {
	t.Helper()

	client.Post("/register", url.Values{
		"name":        {"Mobile Admin"},
		"email":       {email},
		"tenant_name": {"Mobile Coffee"},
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

func TestMobilePOSApi(t *testing.T) {
	client := tests.New(t)
	tenant, admin := seedMobile(t, client, "api-mobile@example.com")

	token := "api-token-mobile"
	hashed := sha256HexMobile(token)
	admin.APIToken = &token
	admin.APITokenHash = &hashed
	if err := model.Save(client.Context(), &admin); err != nil {
		t.Fatal(err)
	}

	api := client.WithToken(token)

	// No shift yet.
	api.GetJSON("/api/v1/shift").AssertStatus(200).
		AssertJSON(map[string]any{"data": map[string]any{"status": "none"}})

	// Open a shift with opening cash.
	api.PostJSON("/api/v1/shift/open", map[string]any{"opening_cash": 30000}).AssertStatus(200)

	_ = actions.ShiftSummary

	shift, err := model.Query[models.CashierShift]().
		WhereEq("user_id", admin.ID).
		WhereEq("status", "open").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if shift.OpeningCash != 30000 {
		t.Fatalf("expected opening cash 30000, got %d", shift.OpeningCash)
	}

	// Sell one product through the sync endpoint, then read it back.
	product := models.Product{TenantID: tenant.ID, Name: "Kopi API", Price: 12000, IsActive: true}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}

	if warehouse, err := model.Query[models.Warehouse]().
		WhereEq("tenant_id", tenant.ID).
		First(client.Context()); err == nil && warehouse.ID != 0 {
		if _, err := actions.AddInitialStock(client.Context(), product.ID, warehouse.ID, 10, admin.ID); err != nil {
			t.Fatal(err)
		}
	}

	api.PostJSON("/api/v1/pos/transactions/sync", map[string]any{
		"client_uuid":    "uuid-api-mobile",
		"lines":          []map[string]any{{"product_id": product.ID, "qty": 1, "price": 12000}},
		"payment_method": "cash",
		"tendered":       15000,
	}).AssertStatus(200)

	api.GetJSON("/api/v1/transactions").AssertStatus(200)

	list, err := model.Query[models.Transaction]().
		WhereEq("tenant_id", tenant.ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 transaction, got %d", len(list))
	}

	api.GetJSON("/api/v1/transactions/" + itoaMobile(list[0].ID)).AssertStatus(200)

	// Close the shift.
	api.PostJSON("/api/v1/shift/close", map[string]any{"actual_cash": 30000}).AssertStatus(200)

	closed, err := model.Find[models.CashierShift](client.Context(), shift.ID)
	if err != nil {
		t.Fatal(err)
	}
	if closed.Status != "closed" {
		t.Fatalf("expected closed, got %s", closed.Status)
	}
}
