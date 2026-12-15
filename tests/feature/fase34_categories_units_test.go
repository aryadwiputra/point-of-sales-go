package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func catUnitTenant(t *testing.T, client *laraveltest.Client) models.Tenant {
	t.Helper()

	user, err := model.Query[models.User]().WhereEq("email", "admin@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	tenant, err := model.Find[models.Tenant](client.Context(), *user.TenantID)
	if err != nil {
		t.Fatal(err)
	}

	return tenant
}

func createCategory(t *testing.T, client *laraveltest.Client, name string) models.Category {
	t.Helper()

	client.From("/categories").Post("/categories", url.Values{
		"name": {name},
	}).AssertRedirect("/categories").
		AssertSessionHas("success", "Kategori berhasil ditambahkan.")

	category, err := model.Query[models.Category]().WhereEq("name", name).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return category
}

// TestCategoryStore creates a tenant category through the ported handler:
// name required, sort_order and is_active defaulting when omitted.
func TestCategoryStore(t *testing.T) {
	client := tests.New(t)
	register(client)
	tenant := catUnitTenant(t, client)

	client.From("/categories").Post("/categories", url.Values{
		"name":       {"Kopi"},
		"sort_order": {"3"},
	}).AssertRedirect("/categories").
		AssertSessionHas("success", "Kategori berhasil ditambahkan.")

	category, err := model.Query[models.Category]().WhereEq("tenant_id", tenant.ID).
		WhereEq("name", "Kopi").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if category.SortOrder != 3 {
		t.Errorf("sort_order should be 3, got %d", category.SortOrder)
	}
	if !category.IsActive {
		t.Error("is_active should default to true when the form omits it")
	}

	// A missing name fails validation and creates nothing.
	client.From("/categories").Post("/categories", url.Values{
		"name": {""},
	})
	count, err := model.Query[models.Category]().WhereEq("tenant_id", tenant.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Errorf("empty name should not create a category, got %d rows", count)
	}
}

// TestCategoryUpdate renames a category and changes its ordering and active
// flag.
func TestCategoryUpdate(t *testing.T) {
	client := tests.New(t)
	register(client)

	category := createCategory(t, client, "Teh")

	client.From("/categories").Patch("/categories/"+itoa34(category.ID), url.Values{
		"name":       {"Teh Pucuk"},
		"sort_order": {"7"},
		"is_active":  {"0"},
	}).AssertRedirect("/categories").
		AssertSessionHas("success", "Kategori berhasil diperbarui.")

	updated, err := model.Find[models.Category](client.Context(), category.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Teh Pucuk" {
		t.Errorf("name should be updated, got %q", updated.Name)
	}
	if updated.SortOrder != 7 {
		t.Errorf("sort_order should be 7, got %d", updated.SortOrder)
	}
	if updated.IsActive {
		t.Error("is_active should be false")
	}
}

// TestCategoryDestroy deletes a category and detaches the rows pointing at
// it: the category_id foreign keys are no-action, so products, pricing
// rules, and kitchen station categories keep their rows with a NULL category.
func TestCategoryDestroy(t *testing.T) {
	client := tests.New(t)
	register(client)
	tenant := catUnitTenant(t, client)

	category := createCategory(t, client, "Roti")

	client.From("/categories").Post("/products", url.Values{
		"name":        {"Roti Tawar"},
		"price":       {"15000"},
		"category_id": {itoa34(category.ID)},
	})
	product, err := model.Query[models.Product]().
		WhereEq("tenant_id", tenant.ID).WhereEq("name", "Roti Tawar").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if product.CategoryID == nil || *product.CategoryID != category.ID {
		t.Fatalf("product should point at the category, got %+v", product.CategoryID)
	}

	rule := models.PricingRule{TenantID: tenant.ID, Name: "Rule Roti", Kind: "promo", TargetType: "category", CategoryID: &category.ID}
	if err := model.Create(client.Context(), &rule); err != nil {
		t.Fatal(err)
	}
	station := models.KitchenStation{TenantID: tenant.ID, Name: "Dapur", IsActive: true}
	if err := model.Create(client.Context(), &station); err != nil {
		t.Fatal(err)
	}
	ksc := models.KitchenStationCategory{TenantID: tenant.ID, KitchenStationID: station.ID, Category: "Roti", CategoryID: &category.ID}
	if err := model.Create(client.Context(), &ksc); err != nil {
		t.Fatal(err)
	}

	client.From("/categories").Delete("/categories/"+itoa34(category.ID)).
		AssertRedirect("/categories").
		AssertSessionHas("success", "Kategori berhasil dihapus.")

	if _, err := model.Find[models.Category](client.Context(), category.ID); err == nil {
		t.Error("category should be deleted")
	}

	product, err = model.Find[models.Product](client.Context(), product.ID)
	if err != nil {
		t.Fatal(err)
	}
	if product.CategoryID != nil {
		t.Errorf("product category_id should be detached, got %d", *product.CategoryID)
	}

	detached, err := model.Query[models.PricingRule]().WhereEq("id", rule.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if detached.CategoryID != nil {
		t.Errorf("pricing rule category_id should be detached, got %d", *detached.CategoryID)
	}

	detachedKSC, err := model.Query[models.KitchenStationCategory]().WhereEq("id", ksc.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if detachedKSC.CategoryID != nil {
		t.Errorf("kitchen station category_id should be detached, got %d", *detachedKSC.CategoryID)
	}
}

func createUnit(t *testing.T, client *laraveltest.Client, code, name, symbol string) models.Unit {
	t.Helper()

	client.From("/settings/units").Post("/settings/units", url.Values{
		"code":   {code},
		"name":   {name},
		"symbol": {symbol},
	}).AssertRedirect("/settings/units").
		AssertSessionHas("success", "Satuan berhasil ditambahkan.")

	unit, err := model.Query[models.Unit]().WhereEq("code", code).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return unit
}

// TestUnitStore creates a global unit and rejects a code already taken by
// any unit (units are not tenant-scoped).
func TestUnitStore(t *testing.T) {
	client := tests.New(t)
	register(client)

	unit := createUnit(t, client, "SAK", "Sak", "sak")
	if unit.Name != "Sak" || unit.Symbol != "sak" {
		t.Errorf("unit fields wrong: %+v", unit)
	}

	// PCS comes from the migration seed; the code is unique across ALL units.
	client.From("/settings/units").Post("/settings/units", url.Values{
		"code":   {"PCS"},
		"name":   {"Pieces Duplikat"},
		"symbol": {"pcs"},
	}).AssertStatus(500)

	count, err := model.Query[models.Unit]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 9 {
		t.Errorf("duplicate code should not create a unit, got %d units", count)
	}

	// A missing symbol fails validation.
	client.From("/settings/units").Post("/settings/units", url.Values{
		"code": {"LTR"},
		"name": {"Literan"},
	})
	if _, err := model.Query[models.Unit]().WhereEq("code", "LTR").First(client.Context()); err == nil {
		t.Error("missing symbol should not create a unit")
	}
}

// TestUnitUpdate changes a unit's code, name, or symbol and rejects a
// duplicate code.
func TestUnitUpdate(t *testing.T) {
	client := tests.New(t)
	register(client)

	unit := createUnit(t, client, "SAK", "Sak", "sak")

	client.From("/settings/units").Patch("/settings/units/"+itoa34(unit.ID), url.Values{
		"code":   {"SK"},
		"name":   {"Sak Kecil"},
		"symbol": {"sk"},
	}).AssertRedirect("/settings/units").
		AssertSessionHas("success", "Satuan berhasil diperbarui.")

	updated, err := model.Find[models.Unit](client.Context(), unit.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Code != "SK" || updated.Name != "Sak Kecil" || updated.Symbol != "sk" {
		t.Errorf("unit update did not apply: %+v", updated)
	}

	// Renaming onto another unit's code is rejected.
	client.From("/settings/units").Patch("/settings/units/"+itoa34(unit.ID), url.Values{
		"code":   {"KG"},
		"name":   {"Sak Lagi"},
		"symbol": {"sk"},
	}).AssertStatus(500)

	still, err := model.Find[models.Unit](client.Context(), unit.ID)
	if err != nil {
		t.Fatal(err)
	}
	if still.Code != "SK" {
		t.Errorf("duplicate code should leave the unit untouched, got %+v", still)
	}
}

// TestUnitDestroy deletes an unused unit; a unit referenced by product_units
// pivots is rejected with an error flash.
func TestUnitDestroy(t *testing.T) {
	client := tests.New(t)
	register(client)

	// KARTON comes from the seed and no pivot references it.
	karton, err := model.Query[models.Unit]().WhereEq("code", "KARTON").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.From("/settings/units").Delete("/settings/units/"+itoa34(karton.ID)).
		AssertRedirect("/settings/units").
		AssertSessionHas("success", "Satuan berhasil dihapus.")
	if _, err := model.Find[models.Unit](client.Context(), karton.ID); err == nil {
		t.Error("unused unit should be deleted")
	}

	// PCS is referenced by a product pivot, so it stays.
	pcs, err := model.Query[models.Unit]().WhereEq("code", "PCS").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	tenant := catUnitTenant(t, client)
	product := models.Product{TenantID: tenant.ID, Name: "Kopi Sachet", Price: 5000, IsActive: true}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}
	pivot := models.ProductUnit{ProductID: product.ID, UnitID: pcs.ID, IsBase: true, ConversionFactor: 1}
	if err := model.Create(client.Context(), &pivot); err != nil {
		t.Fatal(err)
	}

	client.From("/settings/units").Delete("/settings/units/"+itoa34(pcs.ID)).
		AssertRedirect("/settings/units").
		AssertSessionHas("error", "Satuan masih dipakai produk. Lepaskan dari produk terlebih dahulu.")
	if _, err := model.Find[models.Unit](client.Context(), pcs.ID); err != nil {
		t.Fatal("unit in use should survive destroy")
	}

	// Detaching the pivot lets the unit go.
	if _, err := model.Query[models.ProductUnit]().WhereEq("unit_id", pcs.ID).Delete(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.From("/settings/units").Delete("/settings/units/"+itoa34(pcs.ID)).
		AssertRedirect("/settings/units").
		AssertSessionHas("success", "Satuan berhasil dihapus.")
	if _, err := model.Find[models.Unit](client.Context(), pcs.ID); err == nil {
		t.Error("unit without pivots should be deleted")
	}
}
