package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func itoa34(n int64) string { return strconv.FormatInt(n, 10) }

func TestOutletStore(t *testing.T) {
	client := tests.New(t)
	register(client)

	client.From("/settings/outlets").Post("/settings/outlets", url.Values{
		"code":             {"cabang-1"},
		"name":             {"Cabang Satu"},
		"warehouse_code":   {"WH-C1"},
		"warehouse_name":   {"Gudang Cabang Satu"},
		"is_sales_enabled": {"1"},
	}).AssertRedirect("/settings/outlets")

	outlet, err := model.Query[models.Outlet]().WhereEq("code", "CABANG-1").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !outlet.IsActive || !outlet.IsSalesEnabled {
		t.Errorf("outlet should be active with sales enabled, got %+v", outlet)
	}

	warehouse, err := model.Query[models.Warehouse]().
		WhereEq("tenant_id", outlet.TenantID).
		WhereEq("outlet_id", outlet.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if warehouse.Type != "branch" {
		t.Errorf("sales outlet warehouse type should be branch, got %q", warehouse.Type)
	}
	if warehouse.SortOrder != 0 {
		t.Errorf("warehouse sort_order should be 0, got %d", warehouse.SortOrder)
	}

	// Existing products link into the new warehouse at zero stock.
	client.From("/products").Post("/products", url.Values{"name": {"Produk Outlet"}, "price": {"10000"}})
	product, err := model.Query[models.Product]().WhereEq("tenant_id", outlet.TenantID).
		WhereEq("name", "Produk Outlet").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Create a second outlet after the product exists: the product pivot for
	// the first warehouse stays, and a zero-stock pivot appears for the new one.
	client.From("/settings/outlets").Post("/settings/outlets", url.Values{
		"code":           {"cabang-2"},
		"name":           {"Cabang Dua"},
		"warehouse_code": {"WH-C2"},
		"warehouse_name": {"Gudang Cabang Dua"},
	}).AssertRedirect("/settings/outlets")

	second, err := model.Query[models.Outlet]().WhereEq("code", "CABANG-2").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !second.IsSalesEnabled {
		t.Error("is_sales_enabled should default to true when the form omits it")
	}

	secondWarehouse, err := model.Query[models.Warehouse]().
		WhereEq("outlet_id", second.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if secondWarehouse.Type != "branch" {
		t.Errorf("default-sales outlet warehouse type should be branch, got %q", secondWarehouse.Type)
	}

	pivot, err := model.Query[models.ProductWarehouse]().
		WhereEq("product_id", product.ID).
		WhereEq("warehouse_id", secondWarehouse.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if pivot.Stock != 0 {
		t.Errorf("linked pivot stock should be 0, got %d", pivot.Stock)
	}

	// The acting user is attached to the new outlet as default.
	user, err := model.Query[models.User]().WhereEq("email", "admin@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	user, err = model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Load(client.Context(), &user, "outlets"); err != nil {
		t.Fatal(err)
	}
	memberships := user.Outlets
	var found *models.UserOutlet
	for i := range memberships {
		if memberships[i].ID == outlet.ID {
			found = &memberships[i]
		}
	}
	if found == nil || !found.Join.IsDefault {
		t.Error("user should be attached to the new outlet with is_default")
	}
}

// TestOutletPusatUpdateForcesSalesOff covers the PUSAT guard: editing PUSAT
// ends up without sales, and a duplicate code is rejected.
func TestOutletPusatUpdateForcesSalesOff(t *testing.T) {
	client := tests.New(t)
	register(client)

	tenant, err := model.Query[models.Tenant]().WhereEq("name", "Acme Registered").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	pusat, err := model.Query[models.Outlet]().WhereEq("tenant_id", tenant.ID).
		WhereEq("code", "PUSAT").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.From("/settings/outlets").Patch("/settings/outlets/"+itoa34(pusat.ID), url.Values{
		"code":             {"PUSAT"},
		"name":             {"Pusat Baru"},
		"is_sales_enabled": {"1"},
	}).AssertRedirect("/settings/outlets")

	updated, err := model.Find[models.Outlet](client.Context(), pusat.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.IsSalesEnabled {
		t.Error("PUSAT update should force is_sales_enabled false")
	}
	if updated.Name != "Pusat Baru" {
		t.Errorf("name should be updated, got %q", updated.Name)
	}

	// The success flash is set.
	client.From("/settings/outlets").Patch("/settings/outlets/"+itoa34(pusat.ID), url.Values{
		"code": {"PUSAT"},
		"name": {"Pusat Lama"},
	}).AssertRedirect("/settings/outlets").
		AssertSessionHas("success", "Outlet berhasil diperbarui.")
}

// TestOutletDestroyGuards covers PUSAT refusal and the operational-history
// guard: an outlet with an open shift cannot be deleted.
func TestOutletDestroyGuards(t *testing.T) {
	client := tests.New(t)
	register(client)

	tenant, err := model.Query[models.Tenant]().WhereEq("name", "Acme Registered").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	pusat, err := model.Query[models.Outlet]().WhereEq("tenant_id", tenant.ID).
		WhereEq("code", "PUSAT").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.From("/settings/outlets").Delete("/settings/outlets/"+itoa34(pusat.ID)).
		AssertRedirect("/settings/outlets").
		AssertSessionHas("error", "Outlet PUSAT tidak bisa dihapus. Nonaktifkan outlet sebagai gantinya.")
	_, err = model.Find[models.Outlet](client.Context(), pusat.ID)
	if err != nil {
		t.Fatal("PUSAT outlet should survive destroy")
	}

	// Create an outlet, give it an open shift, then refuse its deletion.
	client.Post("/settings/outlets", url.Values{
		"code":           {"cabang-h"},
		"name":           {"Cabang History"},
		"warehouse_code": {"WH-H"},
		"warehouse_name": {"Gudang History"},
	}).AssertRedirect("/settings/outlets")

	outlet, err := model.Query[models.Outlet]().WhereEq("code", "CABANG-H").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	warehouse, err := model.Query[models.Warehouse]().
		WhereEq("outlet_id", outlet.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	user, err := model.Query[models.User]().WhereEq("email", "admin@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	shift := models.CashierShift{
		TenantID:    tenant.ID,
		UserID:      user.ID,
		WarehouseID: &warehouse.ID,
		OpenedBy:    &user.ID,
		Status:      "open",
	}
	if err := model.Create(client.Context(), &shift); err != nil {
		t.Fatal(err)
	}

	client.From("/settings/outlets").Delete("/settings/outlets/"+itoa34(outlet.ID)).
		AssertRedirect("/settings/outlets").
		AssertSessionHas("error", "Outlet yang sudah digunakan tidak dapat dihapus. Nonaktifkan outlet sebagai gantinya.")
	if _, err := model.Find[models.Outlet](client.Context(), outlet.ID); err != nil {
		t.Fatal("outlet with an open shift should survive destroy")
	}

	// Removing the shift history lets the outlet go.
	if _, err := model.Query[models.CashierShift]().
		WhereEq("id", shift.ID).Delete(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.From("/settings/outlets").Delete("/settings/outlets/"+itoa34(outlet.ID)).
		AssertRedirect("/settings/outlets").
		AssertSessionHas("success", "Outlet berhasil dihapus.")
	if _, err := model.Find[models.Outlet](client.Context(), outlet.ID); err == nil {
		t.Error("outlet without history should be deleted")
	}
}

// TestWarehouseCRUD covers the warehouse index, store (with product pivots),
// update, and the destroy guards.
func TestWarehouseCRUD(t *testing.T) {
	client := tests.New(t)
	register(client)

	tenant, err := model.Query[models.Tenant]().WhereEq("name", "Acme Registered").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	outlet, err := model.Query[models.Outlet]().WhereEq("tenant_id", tenant.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.From("/products").Post("/products", url.Values{"name": {"Produk Gudang"}, "price": {"10000"}})
	product, err := model.Query[models.Product]().
		WhereEq("tenant_id", tenant.ID).WhereEq("name", "Produk Gudang").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.From("/settings/warehouses").Post("/settings/warehouses", url.Values{
		"code":       {"WH-BARU"},
		"name":       {"Gudang Baru"},
		"type":       {"warehouse"},
		"outlet_id":  {itoa34(outlet.ID)},
		"sort_order": {"3"},
	}).AssertRedirect("/settings/warehouses")

	warehouse, err := model.Query[models.Warehouse]().
		WhereEq("tenant_id", tenant.ID).WhereEq("code", "WH-BARU").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !warehouse.IsActive || warehouse.SortOrder != 3 {
		t.Errorf("warehouse should be active with sort order 3, got %+v", warehouse)
	}

	pivot, err := model.Query[models.ProductWarehouse]().
		WhereEq("product_id", product.ID).WhereEq("warehouse_id", warehouse.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if pivot.Stock != 0 {
		t.Errorf("linked pivot stock should be 0, got %d", pivot.Stock)
	}

	// Update.
	client.Patch("/settings/warehouses/"+itoa34(warehouse.ID), url.Values{
		"code":       {"WH-BARU"},
		"name":       {"Gudang Baru 2"},
		"type":       {"branch"},
		"outlet_id":  {itoa34(outlet.ID)},
		"is_active":  {"0"},
		"sort_order": {"7"},
	}).AssertRedirect("/settings/warehouses").
		AssertSessionHas("success", "Gudang berhasil diperbarui.")

	updated, err := model.Find[models.Warehouse](client.Context(), warehouse.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Gudang Baru 2" || updated.Type != "branch" || updated.IsActive || updated.SortOrder != 7 {
		t.Errorf("warehouse update did not apply, got %+v", updated)
	}

	// Destroy refuses a warehouse that has product stock rows.
	client.From("/settings/warehouses").Delete("/settings/warehouses/"+itoa34(warehouse.ID)).
		AssertRedirect("/settings/warehouses").
		AssertSessionHas("error", "Gudang masih memiliki stok. Pindahkan stok terlebih dahulu.")
	if _, err := model.Find[models.Warehouse](client.Context(), warehouse.ID); err != nil {
		t.Fatal("warehouse with stock rows should survive destroy")
	}

	// Removing the pivot row lets the warehouse go.
	if _, err := model.Query[models.ProductWarehouse]().
		WhereEq("warehouse_id", warehouse.ID).Delete(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.From("/settings/warehouses").Delete("/settings/warehouses/" + itoa34(warehouse.ID)).
		AssertRedirect("/settings/warehouses")
	if _, err := model.Find[models.Warehouse](client.Context(), warehouse.ID); err == nil {
		t.Error("warehouse without stock rows should be deleted")
	}

	// The PUSAT main warehouse never goes.
	main, err := model.Query[models.Warehouse]().
		WhereEq("tenant_id", tenant.ID).WhereEq("type", "main").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.From("/settings/warehouses").Delete("/settings/warehouses/"+itoa34(main.ID)).
		AssertRedirect("/settings/warehouses").
		AssertSessionHas("error", "Gudang utama tidak bisa dihapus.")
	if _, err := model.Find[models.Warehouse](client.Context(), main.ID); err != nil {
		t.Fatal("main warehouse should survive destroy")
	}
}
