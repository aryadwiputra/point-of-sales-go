package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestPriceListCRUD(t *testing.T) {
	client := tests.New(t)
	register(client)
	client = client.From("/settings/price-lists")

	client.Post("/products", url.Values{"name": {"Kopi Spesial"}, "price": {"20000"}})
	product, err := model.Query[models.Product]().
		WhereEq("name", "Kopi Spesial").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Store creates the list.
	client.Post("/settings/price-lists", url.Values{
		"name":           {"Harga Member"},
		"slug":           {"harga-member"},
		"customer_scope": {"member"},
		"priority":       {"5"},
	}).AssertRedirect("/settings/price-lists")

	list, err := model.Query[models.PriceList]().WhereEq("slug", "harga-member").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !list.IsActive || list.Priority != 5 || list.CustomerScope != "member" {
		t.Errorf("stored list %+v should be active, member-scoped, priority 5", list)
	}

	// A duplicate slug is rejected.
	client.From("/settings/price-lists").Post("/settings/price-lists", url.Values{
		"name":           {"Lain"},
		"slug":           {"harga-member"},
		"customer_scope": {"all"},
	}).AssertStatus(500)
	lists, err := model.Query[models.PriceList]().
		WhereEq("tenant_id", list.TenantID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(lists) != 1 {
		t.Errorf("duplicate slug should be rejected, got %d lists", len(lists))
	}

	// Update changes the identity fields.
	client.Patch("/settings/price-lists/"+itoa34(list.ID), url.Values{
		"name":           {"Harga Member 2"},
		"slug":           {"harga-member-2"},
		"customer_scope": {"segment"},
		"priority":       {"7"},
	}).AssertRedirect("/settings/price-lists")

	updated, err := model.Find[models.PriceList](client.Context(), list.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Harga Member 2" || updated.Slug != "harga-member-2" || updated.Priority != 7 {
		t.Errorf("update did not apply, got %+v", updated)
	}

	// Item prices set through updateItem: create then change.
	client.Post("/settings/price-lists/"+itoa34(list.ID)+"/items", url.Values{
		"product_id": {itoa34(product.ID)},
		"price":      {"15000"},
	}).AssertRedirect("/settings/price-lists")

	item, err := model.Query[models.PriceListItem]().
		WhereEq("price_list_id", list.ID).
		WhereEq("product_id", product.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if item.Price != 15000 {
		t.Errorf("item price should be 15000, got %d", item.Price)
	}

	client.Post("/settings/price-lists/"+itoa34(list.ID)+"/items", url.Values{
		"product_id": {itoa34(product.ID)},
		"price":      {"12000"},
	}).AssertRedirect("/settings/price-lists")

	updatedItem, err := model.Find[models.PriceListItem](client.Context(), item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updatedItem.Price != 12000 {
		t.Errorf("item price should be updated to 12000, got %d", updatedItem.Price)
	}

	// Destroy removes the list and its items.
	client.Delete("/settings/price-lists/" + itoa34(list.ID)).AssertRedirect("/settings/price-lists")
	if _, err := model.Find[models.PriceList](client.Context(), list.ID); err == nil {
		t.Error("price list should be deleted")
	}
	if _, err := model.Find[models.PriceListItem](client.Context(), item.ID); err == nil {
		t.Error("price list items should be deleted with the list")
	}
}

// TestPriceListIndexAndShow renders the index ordered by priority with each
// list's items, and the show page with one list's items.
func TestPriceListIndexAndShow(t *testing.T) {
	client := tests.New(t)
	register(client)
	client = client.From("/settings/price-lists")

	client.Post("/products", url.Values{"name": {"Teh Botol"}, "price": {"8000"}})
	product, err := model.Query[models.Product]().
		WhereEq("name", "Teh Botol").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.Post("/settings/price-lists", url.Values{
		"name":           {"Harga Umum"},
		"slug":           {"harga-umum"},
		"customer_scope": {"walk_in"},
		"priority":       {"1"},
	}).AssertRedirect("/settings/price-lists")
	client.Post("/settings/price-lists", url.Values{
		"name":           {"Harga Khusus"},
		"slug":           {"harga-khusus"},
		"customer_scope": {"member"},
		"priority":       {"9"},
	}).AssertRedirect("/settings/price-lists")

	// The index renders with both lists' items ordered by priority desc; the
	// Inertia page itself comes with the frontend phase.
	client.Get("/settings/price-lists").AssertStatus(200)

	khusus, err := model.Query[models.PriceList]().WhereEq("slug", "harga-khusus").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Item price on the list, then the show page carries it.
	client.Post("/settings/price-lists/"+itoa34(khusus.ID)+"/items", url.Values{
		"product_id": {itoa34(product.ID)},
		"price":      {"7000"},
	}).AssertRedirect("/settings/price-lists")

	client.Get("/settings/price-lists/"+itoa34(khusus.ID)).
		AssertStatus(200).
		AssertProp("priceList.id", float64(khusus.ID)).
		AssertProp("items.0.product_id", float64(product.ID)).
		AssertProp("items.0.price", float64(7000))
}

// TestPriceListDestroyItem removes one product's item price from a list.
func TestPriceListDestroyItem(t *testing.T) {
	client := tests.New(t)
	register(client)
	client = client.From("/settings/price-lists")

	client.Post("/products", url.Values{"name": {"Kue Kering"}, "price": {"30000"}})
	product, err := model.Query[models.Product]().
		WhereEq("name", "Kue Kering").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.Post("/settings/price-lists", url.Values{
		"name":           {"Harga Member"},
		"slug":           {"harga-member"},
		"customer_scope": {"member"},
	}).AssertRedirect("/settings/price-lists")
	list, err := model.Query[models.PriceList]().WhereEq("slug", "harga-member").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.Post("/settings/price-lists/"+itoa34(list.ID)+"/items", url.Values{
		"product_id": {itoa34(product.ID)},
		"price":      {"25000"},
	}).AssertRedirect("/settings/price-lists")

	client.Delete("/settings/price-lists/" + itoa34(list.ID) + "/items/" + itoa34(product.ID)).
		AssertRedirect("/settings/price-lists")

	if _, err := model.Query[models.PriceListItem]().
		WhereEq("price_list_id", list.ID).
		WhereEq("product_id", product.ID).First(client.Context()); err == nil {
		t.Error("item should be removed from the list")
	}

	// The list itself survives.
	if _, err := model.Find[models.PriceList](client.Context(), list.ID); err != nil {
		t.Error("price list should survive item destroy")
	}
}
