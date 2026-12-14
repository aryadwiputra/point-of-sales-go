package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

// fase10Fixture holds the ids a fase-10 test needs after registering a
// tenant, opening a shift, and creating a modifier group with one option
// attached to a product.
type fase10Fixture struct {
	Tenant  models.Tenant
	Admin   models.User
	Shift   models.CashierShift
	Product models.Product
	Group   models.ModifierGroup
	Option  models.Modifier
}

func seedFase10(t *testing.T, client *laraveltest.Client, email string) fase10Fixture {
	t.Helper()

	client.Post("/register", url.Values{
		"name":        {"Fase10 Admin"},
		"email":       {email},
		"tenant_name": {"Fase10 Coffee"},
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

	shift := models.CashierShift{
		TenantID:    tenant.ID,
		UserID:      admin.ID,
		WarehouseID: &warehouse.ID,
		OpenedBy:    &admin.ID,
		OpeningCash: 0,
		Status:      "open",
	}
	if err := model.Create(client.Context(), &shift); err != nil {
		t.Fatal(err)
	}

	product := models.Product{
		TenantID: tenant.ID,
		Name:     "Kopi Susu",
		Price:    18000,
		Cost:     12000,
		IsActive: true,
	}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}

	group := models.ModifierGroup{
		TenantID:      tenant.ID,
		Name:          "Ukuran",
		SelectionType: "single",
		MinSelect:     1,
		MaxSelect:     1,
		IsActive:      true,
		SortOrder:     1,
	}
	if err := model.Create(client.Context(), &group); err != nil {
		t.Fatal(err)
	}

	option := models.Modifier{
		TenantID:        tenant.ID,
		ModifierGroupID: group.ID,
		Name:            "Large",
		PriceDelta:      5000,
		IsActive:        true,
		SortOrder:       1,
	}
	if err := model.Create(client.Context(), &option); err != nil {
		t.Fatal(err)
	}

	if err := model.Create(client.Context(), &models.ProductModifierGroup{
		TenantID:        tenant.ID,
		ProductID:       product.ID,
		ModifierGroupID: group.ID,
		SortOrder:       1,
	}); err != nil {
		t.Fatal(err)
	}

	return fase10Fixture{
		Tenant:  tenant,
		Admin:   admin,
		Shift:   shift,
		Product: product,
		Group:   group,
		Option:  option,
	}
}

// TestModifierAddsToCartWithPriceDelta checks a line added with an option
// carries the delta in its unit price and attaches the option snapshot.
func TestModifierAddsToCartWithPriceDelta(t *testing.T) {
	client := tests.New(t)
	fixture := seedFase10(t, client, "fase10-modifier@example.com")

	client.Get("/pos").AssertOK()

	client.Post("/pos/cart", url.Values{
		"product_id":                      {itoa9(fixture.Product.ID)},
		"qty":                             {"1"},
		"modifiers[0][modifier_id]":       {itoa9(fixture.Option.ID)},
		"modifiers[0][modifier_group_id]": {itoa9(fixture.Group.ID)},
	}).AssertRedirect("/pos")

	cart, err := model.Query[models.Cart]().
		WhereEq("tenant_id", fixture.Tenant.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if cart.Price != fixture.Product.Price+fixture.Option.PriceDelta {
		t.Fatalf("expected line price %d, got %d", fixture.Product.Price+fixture.Option.PriceDelta, cart.Price)
	}

	modifiers, err := model.Query[models.CartModifier]().
		WhereEq("cart_id", cart.ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(modifiers) != 1 {
		t.Fatalf("expected 1 cart modifier, got %d", len(modifiers))
	}
	if modifiers[0].Name != fixture.Option.Name {
		t.Fatalf("expected snapshot %q, got %q", fixture.Option.Name, modifiers[0].Name)
	}
}

// TestCheckoutAppliesPricingRule checks a standard-discount pricing rule
// lowers the grand total and records the discount on the transaction.
func TestCheckoutAppliesPricingRule(t *testing.T) {
	client := tests.New(t)
	fixture := seedFase10(t, client, "fase10-pricing@example.com")

	client.Get("/pos").AssertOK()

	rule := models.PricingRule{
		TenantID:      fixture.Tenant.ID,
		Name:          "Diskon 10%",
		Kind:          "standard_discount",
		IsActive:      true,
		Priority:      1,
		TargetType:    "all",
		CustomerScope: "all",
		DiscountType:  "percentage",
		DiscountValue: 10,
	}
	if err := model.Create(client.Context(), &rule); err != nil {
		t.Fatal(err)
	}

	client.Post("/pos/cart", url.Values{
		"product_id": {itoa9(fixture.Product.ID)},
		"qty":        {"1"},
	}).AssertRedirect("/pos")

	client.Post("/pos/checkout", url.Values{
		"payment_method": {"cash"},
		"tendered":       {"20000"},
	}).AssertRedirectContains("/transactions/")

	transaction, err := model.Query[models.Transaction]().
		WhereEq("tenant_id", fixture.Tenant.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if transaction.Discount != 1800 {
		t.Fatalf("expected discount 1800, got %d", transaction.Discount)
	}
	if transaction.GrandTotal != 17982 {
		t.Fatalf("expected grand total 17982 (16200 + PPN 1782), got %d", transaction.GrandTotal)
	}
}

// TestCheckoutWithModifierSnapshotsToDetail checks the modifier options of a
// line are copied onto the transaction detail (receipt trail).
func TestCheckoutWithModifierSnapshotsToDetail(t *testing.T) {
	client := tests.New(t)
	fixture := seedFase10(t, client, "fase10-snapshot@example.com")

	client.Get("/pos").AssertOK()

	client.Post("/pos/cart", url.Values{
		"product_id":                      {itoa9(fixture.Product.ID)},
		"qty":                             {"1"},
		"modifiers[0][modifier_id]":       {itoa9(fixture.Option.ID)},
		"modifiers[0][modifier_group_id]": {itoa9(fixture.Group.ID)},
	}).AssertRedirect("/pos")

	client.Post("/pos/checkout", url.Values{
		"payment_method": {"cash"},
		"tendered":       {"26000"},
	}).AssertRedirectContains("/transactions/")

	detail, err := model.Query[models.TransactionDetail]().
		WhereEq("tenant_id", fixture.Tenant.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	modifiers, err := model.Query[models.TransactionDetailModifier]().
		WhereEq("detail_id", detail.ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(modifiers) != 1 {
		t.Fatalf("expected 1 detail modifier, got %d", len(modifiers))
	}
	if modifiers[0].Name != fixture.Option.Name {
		t.Fatalf("expected snapshot %q, got %q", fixture.Option.Name, modifiers[0].Name)
	}
}
