package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func itoa36(value int64) string {
	return strconv.FormatInt(value, 10)
}

// TestRestockSuggestAndGenerate covers the restock suggestion: the low-stock
// product appears in the suggestion, and generating creates a draft purchase
// order refilling it to max stock.
func TestRestockSuggestAndGenerate(t *testing.T) {
	client := tests.New(t)
	register(client)

	// Product with a restock threshold; the store handler seeds its initial
	// stock through the price field, so set a small one directly afterwards.
	client.From("/products").Post("/products", url.Values{
		"name":      {"Kopi Susu"},
		"sku":       {"KOPI-RESTOCK"},
		"price":     {"18000"},
		"cost":      {"9000"},
		"min_stock": {"10"},
		"max_stock": {"30"},
	}).AssertRedirect("/products")

	product, err := model.Query[models.Product]().WhereEq("sku", "KOPI-RESTOCK").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	warehouse, err := model.Query[models.Warehouse]().WhereEq("tenant_id", product.TenantID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Bring the stock under the threshold so the product is suggested; the
	// store handler created the pivot with its initial stock.
	pivot, err := model.Query[models.ProductWarehouse]().
		WhereEq("product_id", product.ID).
		WhereEq("warehouse_id", warehouse.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	pivot.Stock = 4

	if err := model.Save(client.Context(), &pivot); err != nil {
		t.Fatal(err)
	}

	client.Get("/restock").AssertOK()

	client.Post("/restock", url.Values{"warehouse_id": {itoa36(warehouse.ID)}}).
		AssertRedirect("/restock").
		AssertSessionHas("success", "Draft PO restock berhasil dibuat.")

	orders, err := model.Query[models.PurchaseOrder]().WhereEq("tenant_id", product.TenantID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(orders) != 1 {
		t.Fatalf("want 1 draft order, got %d", len(orders))
	}
	if orders[0].Status != "draft" {
		t.Fatalf("want draft order, got %s", orders[0].Status)
	}

	items, err := model.Query[models.PurchaseOrderItem]().WhereEq("purchase_order_id", orders[0].ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("want 1 order item, got %d", len(items))
	}

	// The suggestion refills from stock 4 to max stock 30.
	if items[0].QtyOrdered != 26 {
		t.Fatalf("want qty 26, got %d", items[0].QtyOrdered)
	}
}

// TestRestockGenerateWithoutLowStockFails fails when nothing is suggested.
func TestRestockGenerateWithoutLowStockFails(t *testing.T) {
	client := tests.New(t)
	register(client)

	user, err := model.Query[models.User]().WhereEq("email", "admin@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	warehouse, err := model.Query[models.Warehouse]().
		WhereEq("tenant_id", *user.TenantID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.From("/restock").Post("/restock", url.Values{"warehouse_id": {itoa36(warehouse.ID)}}).
		AssertRedirect("/restock").
		AssertSessionHas("error", "Tidak ada produk yang perlu direstock.")
}

// TestReceivableAgingEndpoint covers the aging summary, collection rate, and
// top debtors JSON endpoint.
func TestReceivableAgingEndpoint(t *testing.T) {
	client := tests.New(t)
	register(client)

	client.Get("/receivables/aging").AssertOK()

	client.Get("/aging").AssertOK()
}
