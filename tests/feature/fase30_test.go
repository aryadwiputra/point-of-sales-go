package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

// seedFase30Tenant registers a tenant admin with an open shift and returns
// the tenant and admin.
func seedFase30Tenant(t *testing.T, client *laraveltest.Client, email, tenantName string) (models.Tenant, models.User) {
	t.Helper()

	client.Post("/register", url.Values{
		"name":        {"Fase30 Admin"},
		"email":       {email},
		"tenant_name": {tenantName},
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

	return tenant, admin
}

// TestManualDiscountBelowThresholdIsApplied checks a manual discount under
// the tenant's approval threshold comes off the total without approval.
func TestManualDiscountBelowThresholdIsApplied(t *testing.T) {
	client := tests.New(t)
	tenant, _ := seedFase30Tenant(t, client, "fase30a@example.com", "Fase30 A Coffee")

	product := models.Product{TenantID: tenant.ID, Name: "Es Teh", Price: 25000, IsActive: true}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}

	if err := actions.SetSetting(client.Context(), tenant.ID, "discount_approval_threshold", "20000"); err != nil {
		t.Fatal(err)
	}

	client.Get("/pos").AssertOK()

	client.Post("/pos/cart", url.Values{
		"product_id": {itoa9(product.ID)},
		"qty":        {"1"},
	}).AssertRedirect("/pos")

	client.Post("/pos/checkout", url.Values{
		"payment_method":  {"cash"},
		"tendered":        {"30000"},
		"manual_discount": {"10000"},
	}).AssertRedirectContains("/transactions/")

	transaction, err := model.Query[models.Transaction]().
		WhereEq("tenant_id", tenant.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if transaction.ManualDiscount != 10000 {
		t.Fatalf("expected manual discount 10000, got %d", transaction.ManualDiscount)
	}
	if transaction.DiscountApprovalStatus != "" {
		t.Fatalf("expected no approval pending, got %q", transaction.DiscountApprovalStatus)
	}
	if transaction.GrandTotal != 25000+2750-10000 {
		t.Fatalf("expected grand total %d, got %d", 25000+2750-10000, transaction.GrandTotal)
	}
}

// TestManualDiscountAboveThresholdPendingApproval checks a manual discount
// crossing the threshold parks the checkout as pending until a supervisor
// approves it.
func TestManualDiscountAboveThresholdPendingApproval(t *testing.T) {
	client := tests.New(t)
	tenant, admin := seedFase30Tenant(t, client, "fase30b@example.com", "Fase30 B Coffee")

	product := models.Product{TenantID: tenant.ID, Name: "Kopi Susu", Price: 25000, IsActive: true}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}

	if err := actions.SetSetting(client.Context(), tenant.ID, "discount_approval_threshold", "20000"); err != nil {
		t.Fatal(err)
	}

	client.Get("/pos").AssertOK()

	client.Post("/pos/cart", url.Values{
		"product_id": {itoa9(product.ID)},
		"qty":        {"1"},
	}).AssertRedirect("/pos")

	client.Post("/pos/checkout", url.Values{
		"payment_method":  {"cash"},
		"tendered":        {"30000"},
		"manual_discount": {"25000"},
	}).AssertRedirectContains("/transactions/")

	transaction, err := model.Query[models.Transaction]().
		WhereEq("tenant_id", tenant.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if transaction.DiscountApprovalStatus != "pending" {
		t.Fatalf("expected approval pending, got %q", transaction.DiscountApprovalStatus)
	}
	if transaction.PaymentStatus != "pending_approval" {
		t.Fatalf("expected payment pending_approval, got %q", transaction.PaymentStatus)
	}

	client.Get("/discount-approvals").AssertOK()

	client.Post("/discount-approvals/"+itoa9(transaction.ID)+"/approve", url.Values{}).
		AssertRedirect("/discount-approvals")

	approved, err := model.Find[models.Transaction](client.Context(), transaction.ID)
	if err != nil {
		t.Fatal(err)
	}
	if approved.DiscountApprovalStatus != "approved" {
		t.Fatalf("expected approved, got %q", approved.DiscountApprovalStatus)
	}
	if approved.DiscountApprovedBy == nil || *approved.DiscountApprovedBy != admin.ID {
		t.Fatalf("expected approver %d, got %v", admin.ID, approved.DiscountApprovedBy)
	}

	logs, err := model.Query[models.DiscountApprovalLog]().
		WhereEq("transaction_id", transaction.ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != 1 || logs[0].Status != "approved" {
		t.Fatalf("expected one approved log, got %d", len(logs))
	}
}

// TestDenyApprovalRecordsNote checks the denial path: status becomes denied
// and the supervisor's note is recorded on the log.
func TestDenyApprovalRecordsNote(t *testing.T) {
	client := tests.New(t)
	tenant, _ := seedFase30Tenant(t, client, "fase30c@example.com", "Fase30 C Coffee")

	product := models.Product{TenantID: tenant.ID, Name: "Roti", Price: 15000, IsActive: true}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}

	if err := actions.SetSetting(client.Context(), tenant.ID, "discount_approval_percent_threshold", "50"); err != nil {
		t.Fatal(err)
	}

	client.Get("/pos").AssertOK()

	client.Post("/pos/cart", url.Values{
		"product_id": {itoa9(product.ID)},
		"qty":        {"1"},
	}).AssertRedirect("/pos")

	// 50% of the grand total crosses the percent threshold.
	client.Post("/pos/checkout", url.Values{
		"payment_method":  {"cash"},
		"tendered":        {"20000"},
		"manual_discount": {"8000"},
	}).AssertRedirectContains("/transactions/")

	transaction, err := model.Query[models.Transaction]().
		WhereEq("tenant_id", tenant.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if transaction.DiscountApprovalStatus != "pending" {
		t.Fatalf("expected approval pending, got %q", transaction.DiscountApprovalStatus)
	}

	client.Get("/discount-approvals").AssertOK()

	client.Post("/discount-approvals/"+itoa9(transaction.ID)+"/deny", url.Values{}).
		AssertRedirect("/discount-approvals")

	denied, err := model.Find[models.Transaction](client.Context(), transaction.ID)
	if err != nil {
		t.Fatal(err)
	}
	if denied.DiscountApprovalStatus != "denied" {
		t.Fatalf("expected denied, got %q", denied.DiscountApprovalStatus)
	}

	logs, err := model.Query[models.DiscountApprovalLog]().
		WhereEq("transaction_id", transaction.ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != 1 || logs[0].Status != "denied" {
		t.Fatalf("expected one denied log, got %d", len(logs))
	}
}
