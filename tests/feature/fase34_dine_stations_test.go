package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func itoa34F(n int64) string { return strconv.FormatInt(n, 10) }

// TestDineAreaCRUD covers the area index, store, update, and the guard that
// refuses deleting an area with tables in it.
func TestDineAreaCRUD(t *testing.T) {
	client := tests.New(t)
	register(client)

	tenant, err := model.Query[models.Tenant]().WhereEq("name", "Acme Registered").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.From("/dine-areas").Post("/dine-areas", url.Values{
		"name":       {"Indoor"},
		"sort_order": {"2"},
	}).AssertRedirect("/dine-areas").
		AssertSessionHas("success", "Area berhasil ditambahkan.")

	area, err := model.Query[models.DineArea]().WhereEq("tenant_id", tenant.ID).
		WhereEq("name", "Indoor").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if area.SortOrder != 2 {
		t.Errorf("area sort_order should be 2, got %d", area.SortOrder)
	}

	// The area index renders with the tenant's areas.
	client.Get("/dine-areas").AssertStatus(200)

	// Update renames the area.
	client.From("/dine-areas").Patch("/dine-areas/"+itoa34F(area.ID), url.Values{
		"name":       {"Indoor Utama"},
		"sort_order": {"5"},
	}).AssertRedirect("/dine-areas").
		AssertSessionHas("success", "Area berhasil diperbarui.")

	updated, err := model.Find[models.DineArea](client.Context(), area.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Indoor Utama" || updated.SortOrder != 5 {
		t.Errorf("area update did not apply, got %+v", updated)
	}

	// Destroy refuses while tables sit in the area.
	if err := model.Create(client.Context(), &models.DiningTable{
		TenantID: tenant.ID, DineAreaID: &area.ID, Name: "M1", Token: "tok-m1",
	}); err != nil {
		t.Fatal(err)
	}
	client.From("/dine-areas").Delete("/dine-areas/"+itoa34F(area.ID)).
		AssertRedirect("/dine-areas").
		AssertSessionHas("error", "Area memiliki meja. Hapus atau pindahkan meja terlebih dahulu.")
	if _, err := model.Find[models.DineArea](client.Context(), area.ID); err != nil {
		t.Fatal("area with tables should survive destroy")
	}

	// Removing the tables lets the area go.
	if _, err := model.Query[models.DiningTable]().
		WhereEq("dine_area_id", area.ID).Delete(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.From("/dine-areas").Delete("/dine-areas/"+itoa34F(area.ID)).
		AssertRedirect("/dine-areas").
		AssertSessionHas("success", "Area berhasil dihapus.")
	if _, err := model.Find[models.DineArea](client.Context(), area.ID); err == nil {
		t.Error("area without tables should be deleted")
	}
}

// TestDineAreaValidationRejectsBadName covers the required-name rule: an
// area without a name bounces back with errors.
func TestDineAreaValidationRejectsBadName(t *testing.T) {
	client := tests.New(t)
	register(client)

	client.From("/dine-areas").Post("/dine-areas", url.Values{
		"name": {""},
	}).AssertRedirectBackWithErrors("name")
}

// TestDineTableCRUD covers the table store (token set, capacity default),
// update, and the guard that refuses deleting a table with session history.
func TestDineTableCRUD(t *testing.T) {
	client := tests.New(t)
	register(client)

	tenant, err := model.Query[models.Tenant]().WhereEq("name", "Acme Registered").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// An area owned by the tenant: the table's area reference is validated
	// against the tenant's areas.
	area := models.DineArea{TenantID: tenant.ID, Name: "Indoor"}
	if err := model.Create(client.Context(), &area); err != nil {
		t.Fatal(err)
	}

	client.From("/dine-tables").Post("/dine-tables", url.Values{
		"dine_area_id": {itoa34F(area.ID)},
		"name":         {"Meja 1"},
		"capacity":     {"4"},
		"pos_x":        {"3"},
		"pos_y":        {"2"},
		"shape":        {"circle"},
		"sort_order":   {"1"},
	}).AssertRedirect("/dine-tables").
		AssertSessionHas("success", "Meja berhasil ditambahkan.")

	table, err := model.Query[models.DiningTable]().WhereEq("tenant_id", tenant.ID).
		WhereEq("name", "Meja 1").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if table.Token == "" {
		t.Error("stored table should carry a non-empty QR token")
	}
	if table.DineAreaID == nil || *table.DineAreaID != area.ID {
		t.Errorf("table should belong to the area, got %v", table.DineAreaID)
	}
	if table.Capacity != 4 || table.PosX != 3 || table.PosY != 2 || table.Shape != "circle" || table.SortOrder != 1 {
		t.Errorf("table attributes did not apply, got %+v", table)
	}

	// The table index renders.
	client.Get("/dine-tables").AssertStatus(200)

	// Destroy refuses while the table has session history.
	session := models.DineSession{TenantID: tenant.ID, DineTableID: table.ID, Status: "open"}
	if err := model.Create(client.Context(), &session); err != nil {
		t.Fatal(err)
	}
	client.From("/dine-tables").Delete("/dine-tables/"+itoa34F(table.ID)).
		AssertRedirect("/dine-tables").
		AssertSessionHas("error", "Meja memiliki riwayat sesi dan tidak dapat dihapus.")
	if _, err := model.Find[models.DiningTable](client.Context(), table.ID); err != nil {
		t.Fatal("table with sessions should survive destroy")
	}

	// Removing the session history lets the table go.
	if _, err := model.Query[models.DineSession]().
		WhereEq("dine_table_id", table.ID).Delete(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.From("/dine-tables").Delete("/dine-tables/"+itoa34F(table.ID)).
		AssertRedirect("/dine-tables").
		AssertSessionHas("success", "Meja berhasil dihapus.")
	if _, err := model.Find[models.DiningTable](client.Context(), table.ID); err == nil {
		t.Error("table without sessions should be deleted")
	}
}

// TestDineTableDefaultsAndForeignArea covers the store defaults: a table
// without capacity lands at capacity 2, and an area from another tenant 404s.
func TestDineTableDefaultsAndForeignArea(t *testing.T) {
	client := tests.New(t)
	register(client)

	tenant, err := model.Query[models.Tenant]().WhereEq("name", "Acme Registered").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.From("/dine-tables").Post("/dine-tables", url.Values{
		"name": {"Meja Default"},
	}).AssertRedirect("/dine-tables")

	table, err := model.Query[models.DiningTable]().WhereEq("tenant_id", tenant.ID).
		WhereEq("name", "Meja Default").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if table.Capacity != 2 {
		t.Errorf("default capacity should be 2, got %d", table.Capacity)
	}
	if table.DineAreaID != nil {
		t.Errorf("table without area should have a nil area, got %v", table.DineAreaID)
	}

	// Another tenant's area id is not this tenant's: 404.
	other := models.Tenant{Name: "Tenant Lain"}
	if err := model.Create(client.Context(), &other); err != nil {
		t.Fatal(err)
	}
	foreign := models.DineArea{TenantID: other.ID, Name: "Foreign"}
	if err := model.Create(client.Context(), &foreign); err != nil {
		t.Fatal(err)
	}
	client.From("/dine-tables").Post("/dine-tables", url.Values{
		"dine_area_id": {itoa34F(foreign.ID)},
		"name":         {"Meja Foreign"},
	}).AssertNotFound()
}

// TestKitchenStationCRUD covers the station index, store, update, and the
// guard that refuses deleting a station with kitchen tickets.
func TestKitchenStationCRUD(t *testing.T) {
	client := tests.New(t)
	register(client)

	tenant, err := model.Query[models.Tenant]().WhereEq("name", "Acme Registered").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.From("/kitchen-stations").Post("/kitchen-stations", url.Values{
		"name":       {"Bar"},
		"sort_order": {"1"},
	}).AssertRedirect("/kitchen-stations").
		AssertSessionHas("success", "Station dapur dibuat.")

	station, err := model.Query[models.KitchenStation]().WhereEq("tenant_id", tenant.ID).
		WhereEq("name", "Bar").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if station.SortOrder != 1 {
		t.Errorf("station sort_order should be 1, got %d", station.SortOrder)
	}

	client.Get("/kitchen-stations").AssertStatus(200)

	// Update renames the station.
	client.From("/kitchen-stations").Patch("/kitchen-stations/"+itoa34F(station.ID), url.Values{
		"name":       {"Bar Utama"},
		"sort_order": {"3"},
	}).AssertRedirect("/kitchen-stations").
		AssertSessionHas("success", "Station dapur diperbarui.")

	updated, err := model.Find[models.KitchenStation](client.Context(), station.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Bar Utama" || updated.SortOrder != 3 {
		t.Errorf("station update did not apply, got %+v", updated)
	}

	// Destroy refuses while tickets reference the station.
	ticket := models.KitchenTicket{TenantID: tenant.ID, KitchenStationID: station.ID, Status: "open", OrderType: "dine_in"}
	if err := model.Create(client.Context(), &ticket); err != nil {
		t.Fatal(err)
	}
	client.From("/kitchen-stations").Delete("/kitchen-stations/"+itoa34F(station.ID)).
		AssertRedirect("/kitchen-stations").
		AssertSessionHas("error", "Station memiliki tiket dapur. Nonaktifkan station sebagai gantinya.")
	if _, err := model.Find[models.KitchenStation](client.Context(), station.ID); err != nil {
		t.Fatal("station with tickets should survive destroy")
	}

	// Removing the tickets lets the station go.
	if _, err := model.Query[models.KitchenTicket]().
		WhereEq("kitchen_station_id", station.ID).Delete(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.From("/kitchen-stations").Delete("/kitchen-stations/"+itoa34F(station.ID)).
		AssertRedirect("/kitchen-stations").
		AssertSessionHas("success", "Station dapur dihapus.")
	if _, err := model.Find[models.KitchenStation](client.Context(), station.ID); err == nil {
		t.Error("station without tickets should be deleted")
	}
}
